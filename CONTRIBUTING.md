# Contribution and ownership policy

TRUPLE is a single-owner project. The sole authorized human GitHub owner is
[@therealjhay](https://github.com/therealjhay).

During the initial development phase, the project does not accept outside
contributors, additional collaborators, co-authors, or external forks as
contribution sources. AI coding tools may prepare patches and tests but must
not claim authorship, add `Co-authored-by` trailers, or impersonate the owner.

The owner reviews and personally authorizes official commits using their own
authenticated identity. Do not weaken repository protections or grant an
integration write access to bypass this policy. No automated merge or release
is authorized.

For owner-led changes, follow the development workflow in the project
specification: define the objective and threat model, implement tests, run
formatters and relevant checks, review the diff, scan changed files for
secrets, and document limitations. Do not mark a roadmap item complete until
implementation, tests, review, and owner approval have each been verified.

## Local checks

```sh
gofmt -w ./cmd ./internal
go test ./...
cargo fmt --all -- --check
cargo test --workspace --locked
```
