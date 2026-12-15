package idempotencyhttp

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/faustbrian/go-idempotency/v3"
)

const (
	// HeaderKey carries the caller's idempotency key.
	HeaderKey = "Idempotency-Key"
	// HeaderOutcome reports the semantic result of the request.
	HeaderOutcome = "Idempotency-Outcome"
	// HeaderReplayed is true when the response came from a durable record.
	HeaderReplayed = "Idempotency-Replayed"
	// MaxReplayResponseBytes is the largest handler body accepted for replay.
	MaxReplayResponseBytes = 700 * 1024
	// MaxReplayHeaderNames bounds configured response-header names.
	MaxReplayHeaderNames = 32
	// MaxReplayHeaderValues bounds retained response-header field values.
	MaxReplayHeaderValues = 64
	// MaxReplayHeaderNameBytes bounds each configured response-header name.
	MaxReplayHeaderNameBytes = 128
	// MaxReplayHeaderValueBytes bounds each retained response-header value.
	MaxReplayHeaderValueBytes = 8 * 1024
	// MaxReplayHeaderBytes bounds all retained response-header names and values.
	MaxReplayHeaderBytes     = 64 * 1024
	replaySchema             = 1
	defaultMaxBytes          = 64 * 1024
	defaultTransitionTimeout = 5 * time.Second
)

// ErrResponseTooLarge is returned to a handler whose body crosses its limit.
var ErrResponseTooLarge = errors.New("idempotencyhttp: response exceeds replay limit")

// KeyFunc maps a request and header value to an application-scoped key.
type KeyFunc func(*http.Request, string) (idempotency.Key, error)

// FingerprintFunc computes the application's canonical request fingerprint.
type FingerprintFunc func(*http.Request) (idempotency.Fingerprint, error)

// Options configures durable HTTP handler ownership and replay.
type Options struct {
	// Service owns the durable state machine.
	Service *idempotency.Service
	// Lease bounds one handler owner's authority.
	Lease time.Duration
	// MaxResponseBytes bounds the buffered handler body. Zero defaults to 64 KiB.
	MaxResponseBytes int
	// ReplayHeaders names response headers to persist and replay.
	ReplayHeaders []string
	// TransitionTimeout bounds detached panic cleanup. Zero defaults to five seconds.
	TransitionTimeout time.Duration
	// Key constructs the fully scoped semantic key.
	Key KeyFunc
	// Fingerprint supplies canonical business-request identity.
	Fingerprint FingerprintFunc
}

// Middleware durably elects a handler and replays its bounded response.
type Middleware struct {
	service           *idempotency.Service
	lease             time.Duration
	maxResponseBytes  int
	transitionTimeout time.Duration
	replayHeaders     []string
	key               KeyFunc
	fingerprint       FingerprintFunc
}

// New validates options and constructs middleware.
func New(options Options) (*Middleware, error) {
	if options.Service == nil {
		return nil, configurationError("service")
	}
	if options.Lease <= 0 || options.Lease > idempotency.MaxLease {
		return nil, configurationError("lease")
	}
	if options.Key == nil {
		return nil, configurationError("key")
	}
	if options.Fingerprint == nil {
		return nil, configurationError("fingerprint")
	}
	if options.MaxResponseBytes < 0 {
		return nil, configurationError("max_response_bytes")
	}
	if options.MaxResponseBytes == 0 {
		options.MaxResponseBytes = defaultMaxBytes
	}
	if options.MaxResponseBytes > MaxReplayResponseBytes {
		return nil, configurationError("max_response_bytes")
	}
	if options.TransitionTimeout < 0 {
		return nil, configurationError("transition_timeout")
	}
	if options.TransitionTimeout == 0 {
		options.TransitionTimeout = defaultTransitionTimeout
	}
	if len(options.ReplayHeaders) > MaxReplayHeaderNames {
		return nil, configurationError("replay_headers")
	}
	headers := make([]string, 0, len(options.ReplayHeaders))
	seen := make(map[string]struct{}, len(options.ReplayHeaders))
	for _, header := range options.ReplayHeaders {
		header = strings.TrimSpace(header)
		if len(header) == 0 || len(header) > MaxReplayHeaderNameBytes || !validHeaderName(header) {
			return nil, configurationError("replay_headers")
		}
		header = http.CanonicalHeaderKey(header)
		if _, exists := seen[header]; !exists {
			seen[header] = struct{}{}
			headers = append(headers, header)
		}
	}
	return &Middleware{
		service: options.Service, lease: options.Lease,
		maxResponseBytes:  options.MaxResponseBytes,
		transitionTimeout: options.TransitionTimeout,
		replayHeaders:     headers, key: options.Key, fingerprint: options.Fingerprint,
	}, nil
}

// Handler borrows next and buffers its synchronous response before persistence
// and transport output. Key/fingerprint callbacks are trusted, may inspect the
// same request body and are not panic-contained. Handler panics attempt detached
// release then re-panic; no lease renewal or forced termination is supplied.
// Header.Get selects the first key field value; duplicates are not rejected here.
func (m *Middleware) Handler(next http.Handler) http.Handler {
	return http.HandlerFunc(func(response http.ResponseWriter, request *http.Request) {
		m.serveHTTP(response, request, next)
	})
}

func (m *Middleware) serveHTTP(
	response http.ResponseWriter,
	request *http.Request,
	next http.Handler,
) {
	value := strings.TrimSpace(request.Header.Get(HeaderKey))
	if value == "" {
		writeOutcome(response, http.StatusBadRequest, idempotency.ReasonInvalidKey)
		return
	}
	key, err := m.key(request, value)
	if err != nil {
		writeOutcome(response, http.StatusBadRequest, reason(err))
		return
	}
	fingerprint, err := m.fingerprint(request)
	if err != nil {
		writeOutcome(response, http.StatusBadRequest, reason(err))
		return
	}
	begin, err := m.service.Begin(request.Context(), idempotency.BeginRequest{
		Acquire: idempotency.AcquireRequest{Key: key, Fingerprint: fingerprint, Lease: m.lease},
	})
	if err != nil {
		writeOutcome(response, http.StatusServiceUnavailable, idempotency.OutcomeUnavailable)
		return
	}
	switch begin.Outcome {
	case idempotency.OutcomeReplayed, idempotency.OutcomeTerminalFailure:
		m.replay(response, begin)
	case idempotency.OutcomeInProgress:
		writeOutcome(response, http.StatusConflict, begin.Outcome)
	case idempotency.OutcomeConflict:
		writeOutcome(response, http.StatusConflict, begin.Outcome)
	case idempotency.OutcomeAcquired, idempotency.OutcomeStaleOwnerTakeover:
		m.execute(response, request, next, begin)
	case idempotency.OutcomeUnavailable:
		// Begin fails closed here and reports unavailability as an error
		// above; never serve the request without durable ownership.
		writeOutcome(response, http.StatusServiceUnavailable, begin.Outcome)
	}
}

func (m *Middleware) execute(
	response http.ResponseWriter,
	request *http.Request,
	next http.Handler,
	begin idempotency.BeginResult,
) {
	capture := &responseCapture{header: make(http.Header), limit: m.maxResponseBytes}
	defer func(ctx context.Context) {
		if recovered := recover(); recovered != nil {
			_ = m.release(ctx, begin.Record.Ownership())
			panic(recovered)
		}
	}(request.Context())
	ownedRequest := request.WithContext(idempotency.WithOwnership(
		request.Context(), begin.Record.Ownership(),
	))
	next.ServeHTTP(capture, ownedRequest)

	if capture.oversized {
		m.failOversized(response, request, begin)
		return
	}
	if !replayHeadersFit(capture.header, m.replayHeaders) {
		m.failOversized(response, request, begin)
		return
	}
	snapshot := capture.snapshot(m.replayHeaders)
	encoded, _ := json.Marshal(snapshot)
	if len(encoded) > idempotency.MaxResultBytes {
		m.failOversized(response, request, begin)
		return
	}
	if _, err := m.service.Complete(request.Context(), idempotency.CompleteRequest{
		Ownership: begin.Record.Ownership(), Result: encoded,
	}); err != nil {
		writeOutcome(response, http.StatusServiceUnavailable, idempotency.OutcomeUnavailable)
		return
	}
	writeSnapshot(response, snapshot, begin.Outcome, false)
}

func (m *Middleware) release(ctx context.Context, ownership idempotency.Ownership) error {
	transitionCtx, cancel := context.WithTimeout(
		context.WithoutCancel(ctx), m.transitionTimeout,
	)
	defer cancel()
	_, err := m.service.Release(transitionCtx, ownership)
	return err
}

func (m *Middleware) failOversized(
	response http.ResponseWriter,
	request *http.Request,
	begin idempotency.BeginResult,
) {
	snapshot := responseSnapshot{
		Schema: replaySchema,
		Status: http.StatusInternalServerError,
		Header: http.Header{"Content-Type": {"text/plain; charset=utf-8"}},
		Body:   []byte("response exceeds idempotency replay limit\n"),
	}
	encoded, _ := json.Marshal(snapshot)
	if _, err := m.service.Fail(request.Context(), idempotency.FailRequest{
		Ownership: begin.Record.Ownership(), Result: encoded,
	}); err != nil {
		writeOutcome(response, http.StatusServiceUnavailable, idempotency.OutcomeUnavailable)
		return
	}
	writeSnapshot(response, snapshot, idempotency.OutcomeTerminalFailure, false)
}

// Stored replay is validated against global envelope/body/header budgets,
// not the currently configured smaller body limit or current header allowlist.
func (m *Middleware) replay(response http.ResponseWriter, begin idempotency.BeginResult) {
	snapshot, err := decodeSnapshot(begin.Record.Result)
	if err != nil {
		writeOutcome(response, http.StatusServiceUnavailable, idempotency.OutcomeUnavailable)
		return
	}
	writeSnapshot(response, snapshot, begin.Outcome, true)
}

func decodeSnapshot(encoded []byte) (responseSnapshot, error) {
	if len(encoded) > idempotency.MaxResultBytes {
		return responseSnapshot{}, &idempotency.Error{
			Reason: idempotency.ReasonLimitExceeded,
			Field:  "persisted_response",
		}
	}
	var snapshot responseSnapshot
	if err := json.Unmarshal(encoded, &snapshot); err != nil || !snapshot.valid() {
		return responseSnapshot{}, &idempotency.Error{
			Reason: idempotency.ReasonInvalidPayload,
			Field:  "persisted_response",
			Cause:  err,
		}
	}
	return snapshot, nil
}

type responseCapture struct {
	header    http.Header
	status    int
	body      bytes.Buffer
	limit     int
	oversized bool
}

func (c *responseCapture) Header() http.Header { return c.header }

func (c *responseCapture) WriteHeader(status int) {
	if c.status == 0 {
		c.status = status
	}
}

func (c *responseCapture) Write(value []byte) (int, error) {
	if c.status == 0 {
		c.status = http.StatusOK
	}
	if c.body.Len()+len(value) > c.limit {
		c.oversized = true
		return 0, ErrResponseTooLarge
	}
	return c.body.Write(value)
}

func (c *responseCapture) snapshot(headers []string) responseSnapshot {
	status := c.status
	if status == 0 {
		status = http.StatusOK
	}
	snapshot := responseSnapshot{
		Schema: replaySchema, Status: status, Header: make(http.Header), Body: c.body.Bytes(),
	}
	for _, header := range headers {
		for _, value := range c.header.Values(header) {
			snapshot.Header.Add(header, value)
		}
	}
	return snapshot
}

type responseSnapshot struct {
	Schema int         `json:"schema"`
	Status int         `json:"status"`
	Header http.Header `json:"header,omitempty"`
	Body   []byte      `json:"body,omitempty"`
}

func (s responseSnapshot) valid() bool {
	return s.Schema == replaySchema && s.Status >= 100 && s.Status <= 999 &&
		len(s.Body) <= MaxReplayResponseBytes && replayHeadersFit(s.Header, headerNames(s.Header))
}

func replayHeadersFit(header http.Header, names []string) bool {
	if len(names) > MaxReplayHeaderNames {
		return false
	}
	totalValues, totalBytes := 0, 0
	for _, name := range names {
		if len(name) == 0 || len(name) > MaxReplayHeaderNameBytes || !validHeaderName(name) {
			return false
		}
		values, found := header[name]
		if found {
			if len(values) > MaxReplayHeaderValues {
				return false
			}
			totalValues += len(values)
			if totalValues > MaxReplayHeaderValues {
				return false
			}
			totalBytes += len(name)
			if totalBytes > MaxReplayHeaderBytes {
				return false
			}
			for _, value := range values {
				if len(value) > MaxReplayHeaderValueBytes {
					return false
				}
				totalBytes += len(value)
				if totalBytes > MaxReplayHeaderBytes {
					return false
				}
			}
		}
	}
	return true
}

func headerNames(header http.Header) []string {
	names := make([]string, 0)
	for name := range header {
		names = append(names, name)
		if len(names) > MaxReplayHeaderNames {
			break
		}
	}
	return names
}

func validHeaderName(name string) bool {
	for index := range len(name) {
		if !strings.ContainsRune("!#$%&'*+-.^_`|~0123456789abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ", rune(name[index])) {
			return false
		}
	}
	return true
}

func writeSnapshot(
	response http.ResponseWriter,
	snapshot responseSnapshot,
	outcome idempotency.Outcome,
	replayed bool,
) {
	for header, values := range snapshot.Header {
		for _, value := range values {
			response.Header().Add(header, value)
		}
	}
	response.Header().Set(HeaderOutcome, string(outcome))
	if replayed {
		response.Header().Set(HeaderReplayed, "true")
	}
	response.WriteHeader(snapshot.Status)
	_, _ = response.Write(snapshot.Body)
}

func writeOutcome[T ~string](response http.ResponseWriter, status int, outcome T) {
	response.Header().Set(HeaderOutcome, string(outcome))
	response.WriteHeader(status)
}

func reason(err error) idempotency.Reason {
	var semantic *idempotency.Error
	if errors.As(err, &semantic) {
		return semantic.Reason
	}
	return idempotency.ReasonInvalidPayload
}

func configurationError(field string) error {
	return &idempotency.Error{Reason: idempotency.ReasonInvalidConfiguration, Field: field}
}
