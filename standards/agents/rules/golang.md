# Go

> Applies to: all Go services, CLIs, and packages.
> Load alongside the core `AGENTS.md`.

## Toolchain

| Concern | Choice |
|---|---|
| Formatter | `gofmt` (via `goimports` for import grouping) |
| Linter | `golangci-lint` — config committed at repo root |
| Audit | `govulncheck` in CI |

```yaml
# .golangci.yml — the floor is config-enforced, not convention
version: "2"
linters:
  enable:
    - errcheck # no ignored errors — core §9.4 made compile-time
    - forbidigo # bans fmt.Print*/println in application code
    - gofmt
    - goimports
    - govet
    - staticcheck
    - unused
  settings:
    errcheck:
      check-blank: true # `_ = f()` is still an ignored error
    forbidigo:
      forbid:
        - pattern: '^fmt\.Print'
        - pattern: '^print(ln)?$'
```

## Structure

- One concept per package. Package names short, lowercase, singular.
- No `util`, `common`, or `helpers` grab-bag packages — name the concept.
- Interfaces are defined by the consumer, not the implementer; keep them 1–3 methods.
- `main` stays thin: parse flags/env, wire dependencies, run. Logic lives in internal packages.

## Error Handling

```go
// Wrap to add context — %w preserves the cause chain (core §9.4)
if err := chargeCard(ctx, order); err != nil {
    return fmt.Errorf("checkout: charge card: %w", err)
}
```

- Every returned `error` is checked — `errcheck` makes an ignored one a lint failure, and `_ = err` is still ignoring it.
- Test wrapped errors with `errors.Is` / `errors.As`, never string matching.
- Sentinel errors (`var ErrNotFound = errors.New(...)`) for expected failures the caller must branch on; typed errors when the caller needs fields.
- No `panic` for expected failures — panic is for programmer bugs, recovered once at the process edge (core §9.6).
- No exceptions-style control flow: an `error` return is the mechanism, not a last resort.

## Logging

Use the reference implementation — module `nocturna.dev/coding-standards/logger/golang` (stdlib only, §14.9). **Never `fmt.Print*` or the `log` package for diagnostics.**

```go
import logger "nocturna.dev/coding-standards/logger/golang"

log := logger.NewLogger(logger.Options{Module: "api"})

log.InfoWith("order placed", logger.Meta{Data: map[string]any{"order_id": order.ID}})
log.ErrorWith("payment failed", logger.Meta{Err: err})
```

- Structured data, not format strings: `log.Info(fmt.Sprintf("order %d", id))` is wrong.
- Errors go in `Meta.Err` — never `err.Error()` into the message; the stack is preserved.
- `defer log.Recover()` at the top of `main` and every long-lived goroutine — the §9.6 fail-loud handler.
- Existing `log/slog` code: `slog.New(log.SlogHandler())` forwards records into the same sinks; CRITICAL is `logger.SlogLevelCritical`.
- Redaction, the `ERROR` production floor, and `LOG_LEVEL` (§9.2, §9.5) are enforced by the logger — do not bypass it with hand-rolled handlers.
- Pass `context.Context` through call stacks so trace IDs can flow into `Meta.TraceID` (§9.3).
- See core `AGENTS.md` §9 for level semantics and the swallowed-error table.

## Dependencies

- Prefer the standard library.
- Commit `go.mod` and `go.sum`; run `go mod tidy` before committing.
- `govulncheck` in CI; justify every new module in its PR.

## Testing

- stdlib `testing`. Table-driven tests with `t.Run` subtests.
- Golden files in `testdata/` for format-sensitive output, refreshed by an explicit `-update` flag.
- `t.TempDir()` for filesystem state; no real sleeps — inject a clock.
- Do not hit real third-party services — fake the HTTP boundary with `httptest.Server`.
- Coverage gate in CI per core §7.
