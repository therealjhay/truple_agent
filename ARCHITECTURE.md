# TRUPLE architecture

## Status and design principles

This document describes the intended architecture, not implemented
capabilities. At this foundation stage, only a small Go CLI (`version` and
`help`) and an empty Rust workspace crate exist. All scanner, persistence,
policy, and runtime components below remain planned.

Design principles:

- Local-first: source and reports remain on the host unless an explicitly
  configured integration is invoked.
- Deterministic checks remain usable without an AI provider. Model output is
  advisory evidence, never the final approval authority.
- Treat scanned files, archives, tool definitions, model output, and remote
  responses as untrusted input.
- Fail closed for required checks: unavailable checks produce an incomplete
  result, never a successful verdict.
- Keep the initial system modular and local; do not introduce service
  boundaries, PostgreSQL, Redis, or a complex UI without a demonstrated need.
- Make evidence, tool/version metadata, and limitations visible in results.

## Intended component layout

```text
cmd/truple/                 Go CLI entry point
internal/cli/               command dispatch and presentation
internal/config/            validated local configuration
internal/scan/              scan orchestration and result aggregation
internal/model/             stable findings and report types
internal/policy/            deterministic policy evaluation
internal/store/             SQLite persistence (when implemented)
internal/integrations/      optional external scanner/API adapters
crates/engine/              Rust security-sensitive inspection library
docs/                       user-facing operational documentation
```

The Rust crate is deliberately not exposed as a security engine until it has
real inspection behavior, an interface contract, and tests.

## Trust boundaries and data flow

1. The user selects a local project path and scan profile.
2. The Go coordinator validates configuration and filesystem scope before
   requesting inspection. Inputs are data, not instructions.
3. Go scanner adapters and the Rust engine inspect files without executing
   them. Any future execution of hostile input must occur in a disposable,
   separately isolated sandbox with network disabled by default.
4. Adapters return normalized findings with source evidence, tool identity,
   confidence, and check status. Tool output is untrusted until parsed and
   validated.
5. A deterministic policy evaluator combines findings and check completeness.
   An AI provider, if explicitly enabled, may suggest claims or evidence but
   cannot set the final verdict.
6. Reports are stored locally and redacted by default. External services must
   not receive source or secrets without explicit user configuration and
   authorization.

## Go and Rust boundary

Go owns CLI behavior, configuration, orchestration, integrations, persistence,
and report generation. Rust is reserved for security-sensitive parsing and
inspection where it provides a concrete safety or performance benefit.

The boundary is not implemented yet. Before connecting the languages, define a
versioned, bounded message format with explicit input/output limits, structured
errors, and no implicit execution or filesystem authority. Keep the engine
callable as a library for tests; avoid introducing a long-running service or
network listener without a need.

## Finding and verdict model

The planned finding record includes a stable identifier, category, severity,
confidence, file/region reference, evidence, scanner and scanner version,
verification state, and remediation guidance. Secret values must not be copied
into logs or reports; redact matched values by default.

Every scan report is intended to carry a scan ID and timestamp, project
identifier, inspected-file counts, completed and unavailable checks, findings,
tool versions, verification state, and policy version. Verdicts are:

- `PASS`: all policy-required checks completed and no blocking finding remains.
- `WARNING`: completed checks found non-blocking issues.
- `REVIEW_REQUIRED`: a human decision is required.
- `BLOCKED`: a policy-blocking condition was found.
- `INCOMPLETE`: at least one required check could not be completed.

The policy engine must make `PASS` impossible when a required check is
unavailable or has failed.

## Local persistence

SQLite is the initial persistence target; no schema or database is implemented
yet. The proposed schema is:

- `scans(id, project_id, started_at, completed_at, profile, verdict,
  policy_version)`
- `checks(id, scan_id, check_name, status, tool_name, tool_version, details)`
- `findings(id, scan_id, fingerprint, category, severity, confidence,
  evidence_json, verification_status, remediation)`

Use foreign keys, transactions, and migrations. Do not persist raw secrets.
Database encryption/key management requirements must be resolved before
persisting sensitive report data.

## CLI direction

Implemented: `truple version`, `truple help`.

Planned commands include `doctor`, `init`, `scan`, `verify`, `report`,
`config`, `policy`, `integrations`, and `sandbox`. A command is not available
until its behavior, errors, exit codes, and tests are implemented. The future
CLI must distinguish operational failure, blocked results, incomplete scans,
and successful scans, and support JSON and human-readable output.

## Scanner and integration strategy

Integrations should be optional adapters behind narrow interfaces. Planned
engines include established static analyzers, secret scanners, malware
signatures, dependency scanners, and SBOM tooling; none is currently wired in.
Record exact tool versions and invocation status. Never interpret a missing
tool as a clean scan. Signature matching and heuristics cannot prove absence
of malware.

AI providers are optional and provider-independent. Do not send project
contents to a provider unless the user has explicitly configured and
authorized that transfer. Model consensus is not verification.

## Sandbox direction

Untrusted programs must not run on the host. A future sandbox design must
provide disposable lifecycle, resource and time limits, restricted filesystem
access, process monitoring, and network isolation by default. A container
alone is not assumed to be a sufficient boundary for hostile workloads.
Sandbox support remains unimplemented; no runtime safety claim is made.

## Validation and release gates

Each component requires unit tests and controlled fixtures; integration tests
must exercise unavailable tools and malformed outputs. Security-sensitive
parsers should receive fuzz coverage. A production candidate additionally
requires evidence-backed policy behavior, sandbox isolation testing,
documentation, and owner review. The roadmap tracks these as future work and
does not imply they have passed.
