# TRUPLE 100-commit development roadmap

This is a plan, not an implementation record. The 100 entries below are
proposed independent engineering improvements, not a quota. Do not manufacture
commits or mark an entry complete until its changes and required tests pass,
the changes have been reviewed, and the owner has approved them. The owner
authors official commits. Where a listed file is not yet present, create it
only when that task is actually undertaken.

## Status key

- **Implementation:** planned (no completed implementation recorded)
- **Review:** not started
- **Owner approval:** pending

The initial foundation patch is in progress and is not an official owner commit.
Update per-entry status only after verifying implementation, tests, review, and
approval separately.

## Milestone 1 — Project foundation (001–010)

| # | Proposed commit subject | Improvement; planned files | Required tests/checks | Implementation / review / owner |
|---|---|---|---|---|
| 001 | Initialize repository structure | Define source, docs, and test layout; root manifests | Go and Cargo workspace checks | In progress / not started / pending |
| 002 | Add project README and specification | Explain purpose, status, setup, and non-goals; `README.md` | Verify commands and capability claims against code | In progress / not started / pending |
| 003 | Add licensing and governance documentation | Record license and single-owner rules; `LICENSE`, `CONTRIBUTING.md` | Review attribution and governance wording | In progress / not started / pending |
| 004 | Define system architecture | Document components, data flow, CLI, storage, integrations; `ARCHITECTURE.md` | Review designs against actual boundaries; no feature claims | In progress / not started / pending |
| 005 | Define initial threat model | Enumerate assets, trust boundaries, threats, controls; `THREAT_MODEL.md` | Review threats and ensure controls are identified as planned | In progress / not started / pending |
| 006 | Initialize Go module | Add Go module and command layout; `go.mod`, `cmd/` | `go test ./...`, `go vet ./...` | In progress / not started / pending |
| 007 | Initialize Rust workspace | Add Cargo workspace and engine crate; `Cargo.toml`, `crates/` | `cargo test --workspace --locked` | In progress / not started / pending |
| 008 | Configure development environment | Document toolchain and reproducible local checks; `CONTRIBUTING.md` | Run documented checks from a clean checkout | Planned / not started / pending |
| 009 | Add formatting and lint configuration | Set project format/lint policy and CI checks; root config, `.github/workflows/` | Verify Go and Rust format/lint commands | Planned / not started / pending |
| 010 | Add automated test infrastructure | Add focused Go and Rust test conventions; source/test files | Run tests for both workspaces | In progress / not started / pending |

## Milestone 2 — Go core and CLI (011–020)

| # | Proposed commit subject | Improvement; planned files | Required tests/checks | Implementation / review / owner |
|---|---|---|---|---|
| 011 | Add Go application entry point | Start executable; `cmd/truple/main.go` | CLI startup and exit-code tests | In progress / not started / pending |
| 012 | Implement configuration management | Parse, validate, and safely default local config; `internal/config/` | Valid, malformed, missing, and permission tests | Planned / not started / pending |
| 013 | Implement structured logging | Add redacted structured logs; `internal/logging/` | Verify fields and secret redaction | Planned / not started / pending |
| 014 | Implement command-line argument parsing | Define validated command/flag parsing; `internal/cli/` | Valid, invalid, conflicting flag tests | In progress / not started / pending |
| 015 | Implement version command | Report build version and provenance; `internal/cli/` | Version output and build metadata tests | In progress / not started / pending |
| 016 | Implement help and usage documentation | Document only implemented commands; `internal/cli/`, `docs/CLI.md` | Check help output and documented command parity | In progress / not started / pending |
| 017 | Implement project inspection command | Safely enumerate scoped files; `internal/scan/` | Symlink, traversal, permissions, and bounded-walk tests | Planned / not started / pending |
| 018 | Implement scan command | Coordinate explicit checks and report incompleteness; `internal/scan/` | Success, failed check, unavailable scanner tests | Planned / not started / pending |
| 019 | Implement structured scan result model | Define stable finding/check/report data; `internal/model/` | Serialization and validation tests | Planned / not started / pending |
| 020 | Add CLI integration tests | Test user-visible CLI behavior; `cmd/`, `internal/cli/` tests | Run subprocess and exit-code integration tests | Planned / not started / pending |

## Milestone 3 — Rust security engine (021–030)

| # | Proposed commit subject | Improvement; planned files | Required tests/checks | Implementation / review / owner |
|---|---|---|---|---|
| 021 | Initialize Rust security engine | Define crate API and lint baseline; `crates/engine/` | Cargo test, clippy, fmt checks | Planned / not started / pending |
| 022 | Implement safe file ingestion | Add bounded, non-executing file reads; `crates/engine/src/` | Empty, large, inaccessible, changing-file tests | Planned / not started / pending |
| 023 | Implement file type identification | Identify formats from content safely; `crates/engine/src/` | Known, ambiguous, and malformed file fixtures | Planned / not started / pending |
| 024 | Implement archive inspection | Inspect entries with path and expansion bounds; `crates/engine/src/` | Traversal, links, nested, and bomb-limit fixtures | Planned / not started / pending |
| 025 | Implement source-code language detection | Detect supported source formats; `crates/engine/src/` | Known extension/content and ambiguous fixtures | Planned / not started / pending |
| 026 | Implement file integrity checks | Hash files and bind results to scan inputs; `crates/engine/src/` | Determinism and mutation-during-read tests | Planned / not started / pending |
| 027 | Implement suspicious metadata analysis | Identify high-signal file metadata anomalies; `crates/engine/src/` | Benign and suspicious metadata fixtures | Planned / not started / pending |
| 028 | Implement Rust-Go communication interface | Add bounded versioned interface; `crates/engine/`, `internal/engine/` | Protocol compatibility and malformed-message tests | Planned / not started / pending |
| 029 | Add Rust unit tests | Add focused parser and invariant tests; `crates/engine/` | `cargo test --workspace --locked` | Planned / not started / pending |
| 030 | Add engine integration tests | Exercise Go-to-Rust boundary; `tests/` | Error, timeout, and resource-boundary cases | Planned / not started / pending |

## Milestone 4 — Static security analysis (031–040)

| # | Proposed commit subject | Improvement; planned files | Required tests/checks | Implementation / review / owner |
|---|---|---|---|---|
| 031 | Integrate Semgrep | Add optional adapter and version detection; `internal/integrations/semgrep/` | Stub-free invocation, unavailable, malformed output tests | Planned / not started / pending |
| 032 | Normalize vulnerability results | Map tools to stable evidence model; `internal/model/` | Severity/evidence mapping fixtures | Planned / not started / pending |
| 033 | Detect SQL injection | Add supported-rule integration; rules and tests | Vulnerable and benign fixtures | Planned / not started / pending |
| 034 | Detect command injection | Add supported-rule integration; rules and tests | Vulnerable and benign fixtures | Planned / not started / pending |
| 035 | Detect cross-site scripting | Add supported-rule integration; rules and tests | Contextual vulnerable and benign fixtures | Planned / not started / pending |
| 036 | Check insecure authentication | Add scoped checks for supported patterns; rules and tests | Positive and false-positive fixtures | Planned / not started / pending |
| 037 | Integrate secret scanning | Add local secret scanner adapter; `internal/integrations/` | Safe fake credentials and redaction tests | Planned / not started / pending |
| 038 | Analyze configuration security | Add format-aware secure configuration checks; `internal/scan/config/` | Unsafe, safe, malformed configuration fixtures | Planned / not started / pending |
| 039 | Classify finding severity | Define deterministic severity policy; `internal/policy/` | Boundary and precedence tests | Planned / not started / pending |
| 040 | Add static-analysis fixtures | Maintain controlled regression corpus; `testdata/` | Detection and false-positive regression suite | Planned / not started / pending |

## Milestone 5 — Malware and supply chain (041–050)

| # | Proposed commit subject | Improvement; planned files | Required tests/checks | Implementation / review / owner |
|---|---|---|---|---|
| 041 | Integrate YARA scanning | Add signature adapter with version/evidence; `internal/integrations/yara/` | Safe test signature and unavailable-tool tests | Planned / not started / pending |
| 042 | Integrate ClamAV | Add local scanner adapter; `internal/integrations/clamav/` | Harmless test artifact, status and timeout tests | Planned / not started / pending |
| 043 | Analyze suspicious scripts | Add bounded static script indicators; `internal/scan/scripts/` | Benign/suspicious fixtures and false-positive tests | Planned / not started / pending |
| 044 | Detect obfuscation indicators | Add explainable heuristic indicators; `internal/scan/` | Known benign minified and suspicious fixtures | Planned / not started / pending |
| 045 | Integrate OSV-Scanner | Add dependency vulnerability adapter; `internal/integrations/osv/` | Offline/unavailable and fixture database tests | Planned / not started / pending |
| 046 | Inspect dependency manifests | Parse supported manifests and lockfiles; `internal/scan/dependencies/` | Valid, malformed, pinned, and unpinned fixtures | Planned / not started / pending |
| 047 | Integrate Trivy | Add optional image/filesystem adapter; `internal/integrations/trivy/` | Unavailable, timeout, and normalized result tests | Planned / not started / pending |
| 048 | Generate SBOM | Add deterministic SBOM output; `internal/sbom/` | Schema, determinism, and redaction tests | Planned / not started / pending |
| 049 | Report dependency risk | Combine evidence without unsupported claims; `internal/policy/` | Risk classification and missing-evidence tests | Planned / not started / pending |
| 050 | Add supply-chain regression tests | Add safe dependency and scanner fixtures; `testdata/` | Regression and false-positive tests | Planned / not started / pending |

## Milestone 6 — AI security and hallucination (051–060)

| # | Proposed commit subject | Improvement; planned files | Required tests/checks | Implementation / review / owner |
|---|---|---|---|---|
| 051 | Define AI provider abstraction | Define opt-in provider interface; `internal/ai/` | Provider contract and disabled-by-default tests | Planned / not started / pending |
| 052 | Extract factual claims | Extract verifiable claims with provenance; `internal/verification/` | Claim parsing and unsupported-input tests | Planned / not started / pending |
| 053 | Verify claims against evidence | Add source/evidence lookup workflow; `internal/verification/` | Verified, contradicted, and insufficient evidence cases | Planned / not started / pending |
| 054 | Check API and function existence | Compare claims with available schemas/docs; `internal/verification/` | Existing, absent, and ambiguous symbol fixtures | Planned / not started / pending |
| 055 | Classify hallucination findings | Add four-state factual classification; `internal/model/` | VERIFIED/CONTRADICTED/UNVERIFIED/INSUFFICIENT tests | Planned / not started / pending |
| 056 | Detect prompt injection | Add bounded indicators for untrusted instructions; `internal/ai_security/` | Adversarial and benign prompt fixtures | Planned / not started / pending |
| 057 | Inspect system prompts | Analyze prompt handling and policy boundaries; `internal/ai_security/` | Secret-extraction and instruction override tests | Planned / not started / pending |
| 058 | Audit MCP tool definitions | Validate descriptions, schemas, and capabilities; `internal/mcp/` | Malformed and hostile schema fixtures | Planned / not started / pending |
| 059 | Audit agent permissions | Compare requested capabilities to policy; `internal/agents/` | Excessive and least-privilege fixtures | Planned / not started / pending |
| 060 | Add adversarial AI tests | Build safe prompt/tool regression cases; `testdata/ai_security/` | Detection, false-positive, and data-isolation tests | Planned / not started / pending |

## Milestone 7 — Sandbox and runtime security (061–070)

| # | Proposed commit subject | Improvement; planned files | Required tests/checks | Implementation / review / owner |
|---|---|---|---|---|
| 061 | Define isolated execution architecture | Specify boundary and threat assumptions; `docs/SANDBOX.md` | Security design review; no containment claims | Planned / not started / pending |
| 062 | Manage sandbox lifecycle | Add disposable lifecycle interface; `internal/sandbox/` | Cleanup on success, error, and interruption | Planned / not started / pending |
| 063 | Integrate gVisor or Firecracker | Add selected backend only after threat review; `internal/sandbox/` | Backend isolation and failure tests | Planned / not started / pending |
| 064 | Enforce execution time limits | Add hard deadlines and termination; `internal/sandbox/` | Timeout and cleanup tests | Planned / not started / pending |
| 065 | Enforce CPU and memory limits | Bound resource consumption; `internal/sandbox/` | Resource exhaustion tests | Planned / not started / pending |
| 066 | Restrict filesystem access | Mount only explicit temporary inputs; `internal/sandbox/` | Read/write escape and cleanup tests | Planned / not started / pending |
| 067 | Isolate network access | Deny network by default; `internal/sandbox/` | Connectivity denial and policy tests | Planned / not started / pending |
| 068 | Monitor processes | Bound and record child processes; `internal/sandbox/` | Fork/process-limit and teardown tests | Planned / not started / pending |
| 069 | Collect runtime events | Record bounded, redacted security events; `internal/sandbox/` | Event integrity, redaction, and limit tests | Planned / not started / pending |
| 070 | Test sandbox isolation | Add adversarial isolation suite; `tests/sandbox/` | Filesystem, network, process, and resource checks | Planned / not started / pending |

## Milestone 8 — Verification and reporting (071–080)

| # | Proposed commit subject | Improvement; planned files | Required tests/checks | Implementation / review / owner |
|---|---|---|---|---|
| 071 | Implement independent verification engine | Validate findings using separate evidence paths; `internal/verification/` | Independent evidence and scanner-failure tests | Planned / not started / pending |
| 072 | Evaluate deterministic policies | Make versioned policy decisions; `internal/policy/` | Deterministic replay and missing-check tests | Planned / not started / pending |
| 073 | Integrate OPA/Rego | Add optional policy adapter; `internal/integrations/opa/` | Policy fixtures and unavailable-engine tests | Planned / not started / pending |
| 074 | Implement PASS verdict | Require all required checks and no blockers; `internal/policy/` | Prove incomplete scans cannot pass | Planned / not started / pending |
| 075 | Implement WARNING and REVIEW_REQUIRED | Define non-blocking and human-review outcomes; `internal/policy/` | Boundary/precedence tests | Planned / not started / pending |
| 076 | Implement BLOCKED verdict | Enforce blocking findings; `internal/policy/` | Critical finding and override tests | Planned / not started / pending |
| 077 | Implement INCOMPLETE verdict | Record unavailable/failed required checks; `internal/policy/` | Missing, timeout, and tool-error tests | Planned / not started / pending |
| 078 | Produce evidence-backed reports | Link result to inputs, tools, evidence, and policy; `internal/report/` | Traceability, truncation, and redaction tests | Planned / not started / pending |
| 079 | Emit JSON and human-readable reports | Add stable machine and user output; `internal/report/` | Schema compatibility and output tests | Planned / not started / pending |
| 080 | Add verification regression tests | Cover verdict and evidence guarantees; `testdata/verification/` | Full policy regression suite | Planned / not started / pending |

## Milestone 9 — Integrations and user experience (081–090)

| # | Proposed commit subject | Improvement; planned files | Required tests/checks | Implementation / review / owner |
|---|---|---|---|---|
| 081 | Add read-only GitHub inspection | Fetch scoped public/private repository data read-only; `internal/integrations/github/` | Permission, privacy, and error tests | Planned / not started / pending |
| 082 | Inspect ZIP uploads | Add bounded archive input workflow; `internal/scan/` | Archive traversal and expansion-bound tests | Planned / not started / pending |
| 083 | Implement REST API | Add local API only for a defined use case; `internal/api/` | Auth, input validation, and local binding tests | Planned / not started / pending |
| 084 | Authenticate API access | Protect API endpoints and credentials; `internal/api/` | Unauthorized, replay, and secret-redaction tests | Planned / not started / pending |
| 085 | Ingest webhooks | Validate signatures and bound requests; `internal/webhook/` | Invalid signature and replay tests | Planned / not started / pending |
| 086 | Add CI security gate | Return safe status for policy outcomes; CI integration docs | Blocked/incomplete exit status tests | Planned / not started / pending |
| 087 | Add optional local dashboard foundation | Keep UI local and optional; `web/` | Local-only access and privacy tests | Planned / not started / pending |
| 088 | Store scan history | Persist local scans with retention controls; `internal/store/` | Migration, integrity, deletion tests | Planned / not started / pending |
| 089 | Export reports | Add safe report export and redaction; `internal/report/` | Redaction and path/format tests | Planned / not started / pending |
| 090 | Add end-to-end integration tests | Test a documented full workflow; `tests/e2e/` | Clean environment and unavailable dependency runs | Planned / not started / pending |

## Milestone 10 — Hardening and release readiness (091–100)

| # | Proposed commit subject | Improvement; planned files | Required tests/checks | Implementation / review / owner |
|---|---|---|---|---|
| 091 | Conduct internal security audit | Record verified findings and remediations; `SECURITY.md`, audit records | Independent review and regression tests | Planned / not started / pending |
| 092 | Conduct adversarial testing | Exercise hostile files, prompts, and tools; `tests/adversarial/` | Documented adversarial suite results | Planned / not started / pending |
| 093 | Review access control and secrets | Audit permissions, storage, and redaction; relevant code/docs | Secret scanning and access-control tests | Planned / not started / pending |
| 094 | Harden dependencies and containers | Pin and verify dependencies/images; manifests and workflows | Vulnerability and reproducibility checks | Planned / not started / pending |
| 095 | Add performance benchmarks | Measure scan time and resource use; benchmark files | Repeatable baseline with fixture corpus | Planned / not started / pending |
| 096 | Add fuzz testing | Fuzz security-sensitive parsers; Go/Rust fuzz targets | Bounded fuzz runs and regression corpus | Planned / not started / pending |
| 097 | Review errors and fail-closed behavior | Ensure failures surface as incomplete/blocked; code/docs | Injected failures cannot produce PASS | Planned / not started / pending |
| 098 | Complete operational documentation | Document CLI, API, scanners, sandbox, privacy; `docs/` | Validate examples and capability statements | Planned / not started / pending |
| 099 | Verify release readiness | Check build, tests, policies, ownership, and docs; release checklist | Clean reproducible full validation | Planned / not started / pending |
| 100 | Prepare owner-reviewed release candidate | Assemble evidence for owner decision; release notes | Final security and regression review; owner approval | Planned / not started / pending |
