.PHONY: check format format-check lint test build

check: format-check lint test build

format:
	gofmt -w ./cmd ./internal
	cargo fmt --all

format-check:
	@test -z "$$(gofmt -l ./cmd ./internal)" || { gofmt -l ./cmd ./internal; exit 1; }
	cargo fmt --all -- --check

lint:
	go vet ./...
	cargo clippy --workspace --all-targets --locked -- -D warnings

test:
	go test ./...
	cargo test --workspace --locked

build:
	@output=$$(mktemp); trap 'rm -f "$$output"' EXIT; go build -o "$$output" ./cmd/truple
	cargo build --workspace --locked
