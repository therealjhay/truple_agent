# TRUPLE threat model

## Status

This is an initial design threat model. The repository currently implements
only CLI version/help output; it does not inspect projects or enforce any
security policy. This document is not a claim that the listed mitigations are
already implemented.

## Security objectives

- Inspect untrusted project content without executing it during static scans.
- Preserve user control over local source, secrets, and external data transfers.
- Produce reproducible, evidence-backed findings and disclose uncertainty.
- Ensure that missing or failed required checks cannot result in `PASS`.
- Keep model-generated statements subordinate to deterministic checks and
  independently reviewable evidence.

## Assets

- User source code, project files, credentials, and local configuration.
- Scan findings, reports, policy decisions, and audit history.
- Host filesystem, processes, network, and credentials available to the user.
- Integrity of scanner binaries, rules, dependency metadata, and updates.
- Integrity of the final verdict and evidence linking it to inspected inputs.

## Adversaries and untrusted inputs

Assume scanned repositories may be malicious or intentionally malformed.
Potentially hostile inputs include source files, archives, binary metadata,
dependency manifests, MCP schemas, prompts, documentation, scanner output,
remote API responses, and AI model output. An attacker may attempt parser
exhaustion, path traversal, archive bombs, prompt injection, tool poisoning,
secret exfiltration, or to make a failed check appear successful.

TRUPLE itself, its build environment, the host OS, and configured scanners are
not presumed infallible. A compromised host or malicious scanner binary is
outside the protection of static checks and must be stated as a limitation.

## Trust boundaries

1. **User to CLI:** command arguments and paths are untrusted; normalize and
   constrain paths to the user-selected scope.
2. **Project to parsers:** every project byte is hostile; use bounded parsing,
   safe path handling, and resource limits.
3. **Coordinator to scanner:** scanner binaries and their outputs are
   separately trusted dependencies; pin/record versions, validate output,
   handle nonzero exit status, and mark unavailable tools incomplete.
4. **Application to AI provider:** external transfer is opt-in. Treat every
   response as untrusted advice and never use it as sole evidence or verdict.
5. **Application to host execution:** source is not executed during static
   scans. If runtime analysis is implemented, enforce a disposable sandbox
   with default-deny network and no host credentials.
6. **Application to persistence/report:** prevent secret disclosure, path
   leakage, and report tampering; define local data protection before storing
   sensitive findings.

## Threats and intended controls

| Threat | Intended controls | Remaining limitations |
|---|---|---|
| Malformed files or parser denial of service | Bounded inputs, safe parsers, time/resource limits, fuzz tests | Not implemented; parser bugs remain possible |
| Archive traversal or decompression bomb | Canonical path checks, entry/size/depth limits, reject unsafe links | Archive inspection not implemented |
| Malicious source execution | Never execute in static mode; future runtime mode isolated and disposable | Sandbox is not implemented |
| False clean result when tools are missing | Explicit check state; required-check failure forces `INCOMPLETE` | Verdict engine is not implemented |
| Prompt injection or tool poisoning | Treat prompts/descriptions as untrusted data; deterministic policy owns verdict | Detection is heuristic and not implemented |
| Secrets sent to an external provider | No automatic uploads; explicit configuration/authorization; redact logs | Provider integration and privacy controls are not implemented |
| Secret leakage in report/log | Redact values, minimize evidence, avoid raw secret persistence | Redaction is not implemented |
| Scanner output spoofing or malformed output | Validate schemas, bind results to tool/version/status, preserve raw status safely | Integrations are not implemented |
| Dependency or scanner supply-chain compromise | Pin and review dependencies, verify release provenance, record versions | Supply-chain checks are not implemented |
| Unsafe runtime network/file access | Default-deny network, restricted filesystem, resource limits, teardown | Sandbox is not implemented |
| Model hallucination treated as fact | Require independent evidence; model consensus is not proof | Verification subsystem is not implemented |

## Out of scope and assumptions

The initial design does not guarantee detection of all malware, vulnerabilities,
prompt injection, or fabricated claims. Static analysis cannot establish
runtime behavior or prove software safe. It does not defend a compromised
host, kernel, compiler, or authorized scanner. Human review remains necessary
for ambiguous or high-impact findings.

## Verification requirements

For each implemented control, tests must include benign and adversarial
fixtures, malformed input, resource-boundary cases, and unavailable-tool
behavior. Security findings need traceable evidence and false-positive
handling. Runtime isolation requires adversarial tests of filesystem, network,
process, and resource restrictions before any claim of containment.
