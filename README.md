# TRUPLE

**Trust Nothing. Verify Everything.**

TRUPLE is intended to be a local-first tool for inspecting and verifying
AI-generated software and agent systems. Its design prioritizes evidence,
deterministic checks, secure defaults, and honest reporting of unavailable or
incomplete checks.

## Project status

This repository is at its initial foundation stage. The only implemented
application behavior is `truple version` and basic help output. There is no
scanner, verifier, sandbox, API, database, or agent integration yet. Do not use
this repository as a security scanner or treat its output as a security
assessment.

See [ARCHITECTURE.md](ARCHITECTURE.md), [THREAT_MODEL.md](THREAT_MODEL.md), and
[DEVELOPMENT_ROADMAP.md](DEVELOPMENT_ROADMAP.md) for the intended design,
known limitations, and staged development plan.
The initial configuration loader and its limitations are described in
[docs/CONFIGURATION.md](docs/CONFIGURATION.md); configuration is not yet
connected to the CLI.

## Development

Requirements: Go 1.22 or newer, Rust stable with Cargo, and Make.

```sh
make check
```

`make check` runs formatting checks, Go vet and Rust Clippy, both test suites,
and builds both workspaces. Individual targets (`make format`, `make
format-check`, `make lint`, `make test`, and `make build`) are also available.
`make format` modifies source files; the other targets do not.

To run the current CLI directly:

```sh
go run ./cmd/truple version
```

The Go CLI currently supports:

```text
truple version
truple help
```

All scanning and verification commands in the roadmap are planned, not
available. No third-party Go or Rust dependencies are currently required.
See [CONTRIBUTING.md](CONTRIBUTING.md) for the development checks and toolchain
details.

## Governance

This is a single-owner project. The authorized repository owner is
[@therealjhay](https://github.com/therealjhay). Outside contributions and
additional collaborators are not accepted during the initial development
phase. See [CONTRIBUTING.md](CONTRIBUTING.md).

## License

Licensed under the Apache License, Version 2.0. See [LICENSE](LICENSE).
