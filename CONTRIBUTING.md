# Contributing

## Before Editing

1. Read [`AGENTS.md`](AGENTS.md) and the affected package's docs.
2. Run the affected package's deterministic Go tests as described below.
3. Identify dependants among this repository's modules (`.`, `compatibility/ecosystem`).
4. Preserve unrelated work and generated/corpus provenance.

## Changes

Keep commits focused and conventional. Update every affected changelog with
the behavior and migration impact. Public API changes require compatibility
evidence and documentation. Specification behavior requires a decision record,
fixture coverage, and interoperability evidence.

New direct dependencies and dependency updates must follow the
[dependency governance policy](AGENTS.md#dependencies-and-supply-chain). Package-local
update bots are forbidden; the root policy owns every module and action update.

Specification-backed changes must follow the
[specification governance contract](AGENTS.md#design), update
the affected stable decision entries, and complete the Specification Decisions
section of the pull request template. An unresolved interpretation or stale
source pin is release-blocking; peer behavior cannot silently select policy.
The [specification decision register](docs/specification-decisions.md) and its
machine bindings preserve superseded entries and append a digest whenever a
recorded decision changes.

Mutation testing is optional and local, not required for an ordinary local or
pull-request check.

Do not add package-local workflows, permanent replacements, machine-specific
paths, bypass flags, broad mutation exclusions, or aggregate quality metrics
that hide a failing package.

## Verification

Use the Go version in `.go-version`; both module/API minima remain Go 1.27.0.
An isolated checkout needs no sibling repositories. Start with deterministic
tests and, when its hostile-input boundary changes, one explicit active fuzz
target:

```bash
GOWORK=off go test ./...
GOWORK=off go test ./canonical -run '^$' -fuzz '^FuzzJSONIsIdempotent$' -fuzztime=2s -timeout=2m
```

The first command includes fuzz seeds/corpus, not active fuzzing. Backend tests
skip when `POSTGRES_URL` or `VALKEY_ADDR` is absent; a direct unconfigured Go
test run does not establish backend qualification. Cluster/failover tests use
the additional backend configuration documented by their suites.

`scripts/check.sh` runs the same checks as CI for the root module and
`compatibility/ecosystem`: `go vet`, `go test` (with `-race` for the root
module), the glippy lint configured in `.glippy.toml`, govulncheck and gosec.
Tool versions are pinned in `tools/go.mod`, so the Go toolchain is the only
prerequisite. Run one step with `scripts/check.sh test` (or `vet`, `lint`,
`vuln`, `gosec`). `API_BASE=<commit> scripts/check.sh api` fails on
incompatible root-module API changes since that commit; CI runs it against
the pull request's base. CI provides PostgreSQL and Valkey service containers,
compares canonical JSON with the locked JavaScript JCS peer
(`npm ci --ignore-scripts && node ./scripts/check-jcs-differential.mjs`) and
runs a 10000-iteration fuzz smoke for each of the nine fuzz targets. Run the
owned public-contract harness from `compatibility/ecosystem` with
`GOWORK=off go test ./...` when composition changes; it binds the current
published majors of its dependencies.

Report unavailable or failing commands and never describe a local pass alone
as release qualification.

glippy accepts the existing findings recorded in each module's
`.glippy-baseline.json`; new findings fail. Fix a finding, or suppress it
inline with `//glippy:ignore <rule> <reason>`. Secret scanning runs gitleaks
with `.gitleaks.toml`; reviewed false positives go in `.gitleaksignore` as
exact finding fingerprints.

## Adding A Module

Follow [repository structure policy](AGENTS.md#repository-structure). New modules
require an explicit purpose, ownership boundary, dependency review, full
quality gates, documentation, changelog, license, security policy and
compatibility plan.
