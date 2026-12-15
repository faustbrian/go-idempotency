# Upstream authority review history

This append-only record preserves reviewed changes to the authorities monitored
by [`monitoring.json`](monitoring.json). A monitoring digest changes only after
the corresponding upstream delta has been classified against the applicable
specification decisions.

## 2026-12-15: Idempotency-Key draft-09

- **Authorities:** `idempotency-key-07-source` replaced by
  `idempotency-key-09-source`, and `idempotency-key-releases`
- **URLs:** https://www.ietf.org/archive/id/draft-ietf-httpapi-idempotency-key-header-09.txt
  and https://datatracker.ietf.org/api/v1/doc/document/?name=draft-ietf-httpapi-idempotency-key-header
- **Previous SHA-256:**
  `956a446923d6b6cd0ab72b0dbc552937c5b0fcf443da6b47c055d17dcdfa542f` (draft-07)
  and `eea1c769757b6badb8553b61cd5ff5034c23b7b17e6d2f77748eec22cb0757aa`
  (Datatracker)
- **Reviewed SHA-256:**
  `475394a0f46c04e544e1ec73816425ebb6148dfd82a87d3a6421fd789aadd643` (draft-09)
  and `d6faad35e6fcd84949696d3013073fb6355aa4ff4b82a70a1ec42c908031ba27`
  (Datatracker)
- **Retrieved and reviewed:** 2026-12-15
- **Applicability:** `IDEMPOTENCY-DEC-010`, `IDEMPOTENCY-DEC-011`,
  `IDEMPOTENCY-DEC-012` and `IDEMPOTENCY-DEC-013`
- **Disposition:** Behavior-neutral; the comparison source moves to draft-09.

Draft-09 was published on 2026-11-21. Compared with draft-07:

- Section 2.1 cites RFC 9651 instead of RFC 8941 for the same String item.
  The middleware does not parse structured fields (DEC-010).
- Section 2.2 says keys are opaque and compared exactly unless the resource
  defines uniqueness. `Key` is the resource-defined scope and compares the
  exact value (DEC-010).
- Section 2.4 says a fingerprint mismatch fails without returning the
  original result, and that different keys are distinct requests even when
  fingerprints match. Conflicts never replay, and distinct keys are separate
  records (DEC-011, DEC-013). Section 2.7 still recommends 422, so the
  recorded 409 difference is unchanged.
- Section 2.5.2 relaxes publishing idempotency behavior from MUST to SHOULD,
  and Section 2.6 asks that a retried completed request get a response
  consistent with the user's intent. Replay returns the stored result
  (DEC-012, DEC-013).
- The remaining changes update references (RFC 9110, RFC 9457, RFC 9562) and
  wording.

No selected behavior, conformance binding or executable evidence changes.

## 2026-12-15: RFC 9110 errata

- **Authority:** `rfc9110-errata`
- **URL:** https://errata.rfc-editor.org/rfc9110
- **Previous SHA-256:**
  `cec32fd170146656d933f627b512f2e027ae5c3592f5ec7760c3627493b30505`
- **Reviewed SHA-256:**
  `bdd312bd1c1dc5b04ac86286bf6f1eca35fb70371c3900d8638fe98ba16c963f`
- **Retrieved and reviewed:** 2026-12-15
- **Applicability:** `IDEMPOTENCY-DEC-011` and `IDEMPOTENCY-DEC-012`
- **Disposition:** Behavior-neutral because both changed entries were rejected.

[Errata ID 9162](https://errata.rfc-editor.org/eid9162/) (Section 5.2 field
line combination) and [Errata ID 9164](https://errata.rfc-editor.org/eid9164/)
(Appendix A collected ABNF) were rejected on 2026-11-13. RFC 9110 is
unchanged and the package does not combine field lines or parse the ABNF.

## 2026-12-15: RFC 8259 errata

- **Authority:** `rfc8259-errata`
- **URL:** https://errata.rfc-editor.org/rfc8259
- **Previous SHA-256:**
  `5819db2e0233addf17ed540db88cf92cbefda5a60c38877e0d4cbf6b876b7cf4`
- **Reviewed SHA-256:**
  `41d580ba3fbe2147b00e8197897d7a36a38cae16e56d4bf05b50b314f1de5933`
- **Retrieved and reviewed:** 2026-12-15
- **Applicability:** `IDEMPOTENCY-DEC-001`, `IDEMPOTENCY-DEC-006` and
  `IDEMPOTENCY-DEC-007`
- **Disposition:** Behavior-neutral because the entry only affects the media
  type registration note and is held for a document update.

[Errata ID 9095](https://errata.rfc-editor.org/eid9095/) was held for document
update on 2026-12-02. It concerns the Section 11 note about a `charset`
parameter on the `application/json` registration. The package canonicalizes
JSON bytes and does not register, emit or interpret a JSON media type
parameter. Reconsider this disposition if a revision of RFC 8259 changes the
JSON text grammar.

## 2026-09-09: RFC 9110 errata

- **Authority:** `rfc9110-errata`
- **URL:** https://errata.rfc-editor.org/rfc9110
- **Previous SHA-256:**
  `1f6790054c0cdb2f2a70a94fa2b9c73b09a4ee0578a32b4a3006ed0ecfaac86d`
- **Reviewed SHA-256:**
  `cec32fd170146656d933f627b512f2e027ae5c3592f5ec7760c3627493b30505`
- **Retrieved and reviewed:** 2026-09-09
- **Applicability:** `IDEMPOTENCY-DEC-011` and `IDEMPOTENCY-DEC-012`
- **Disposition:** Behavior-neutral because the package does not parse the
  collected RFC 9110 ABNF or define HTTP wire serialization.

[Errata ID 9164](https://errata.rfc-editor.org/eid9164/) was reported on
2026-09-07 against RFC 9110 Appendix A. It documents semantically equivalent
normalizations between the collected ABNF and the rules in the body. The
idempotency HTTP adapter uses Go's `net/http`, persists configured response
header values separately, and does not parse or regenerate the RFC grammar.
The immutable RFC 9110 text remains byte-identical to the recorded source
digest. No selected behavior, decision, conformance binding, or executable
evidence changes. Reconsider this disposition if Errata ID 9164 is verified
with a semantic grammar change or the package begins parsing HTTP ABNF.

## 2026-09-03: RFC 9110 errata

- **Authority:** `rfc9110-errata`
- **URL:** https://errata.rfc-editor.org/rfc9110
- **Previous SHA-256:**
  `38bd006c96f8963d58573f704c5313a5f81968b90738c03ade0b036ec7bbdf4b`
- **Reviewed SHA-256:**
  `1f6790054c0cdb2f2a70a94fa2b9c73b09a4ee0578a32b4a3006ed0ecfaac86d`
- **Retrieved and reviewed:** 2026-09-03
- **Applicability:** `IDEMPOTENCY-DEC-011` and `IDEMPOTENCY-DEC-012`
- **Disposition:** Behavior-neutral because repeated response-header values
  remain separate and wire serialization belongs to Go's `net/http`.

[Errata ID 9162](https://errata.rfc-editor.org/eid9162/) was reported on
2026-09-01 against RFC 9110 Section 5.2. It proposes comma-space rather than
comma when repeated field-line values are combined. The adapter preserves each
configured response-header value separately and delegates wire serialization
to Go's `net/http`; it does not define combined-field-value syntax. The erratum
remains Reported, and current source and tests confirm that no selected
behavior, decision, or conformance binding changes. Reconsider this disposition
if Errata ID 9162 becomes Verified or the adapter begins combining repeated
field values itself.
