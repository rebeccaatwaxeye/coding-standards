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

Use `log/slog` (stdlib). **Never `fmt.Print*` or the `log` package for diagnostics.**

```go
log := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: level}))

log.Error("payment failed", slog.Int("order_id", order.ID), slog.Any("error", err))
log.Info("server listening", slog.Int("port", 8000))
```

- Structured attributes, not format strings: `log.Info(fmt.Sprintf("order %d", id))` is wrong.
- `slog.Any("error", err)` to attach the error — never `err.Error()` into the message.
- Six-level contract (§9.1): DEBUG/INFO/WARN/ERROR map to `slog.LevelDebug`/`Info`/`Warn`/`Error`; define `LevelCritical = slog.Level(12)` for CRITICAL, followed by exit per §9.6.
- Production handler: `slog.NewJSONHandler` with the floor from `LOG_LEVEL` (§9.2); development: `slog.NewTextHandler` at `LevelDebug`.
- `slog` ships no redactor: wrap the `slog.Handler` to replace secret keys with `[REDACTED]` before delegating — mandatory per §9.5, not opt-in.
- Pass `context.Context` through and use the `*Context` variants (`log.ErrorContext`) so `traceId` correlates (§9.3).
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
