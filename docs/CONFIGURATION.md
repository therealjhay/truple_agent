# Configuration

The Go package `internal/config` provides the initial configuration-loading
foundation. Configuration files use JSON, are limited to 1 MiB, must be
regular files, and reject unknown fields, trailing JSON values, and unsupported
schema versions. A missing or empty path returns defaults. External AI use is
disabled by default.

The current CLI does not load or display configuration, and no AI provider or
network integration is implemented. `allow_external_ai` is currently only a
stored opt-in setting; it does not initiate or authorize any data transfer by
itself. Do not treat this package as complete privacy enforcement.

Example:

```json
{
  "schema_version": 1,
  "allow_external_ai": false
}
```
