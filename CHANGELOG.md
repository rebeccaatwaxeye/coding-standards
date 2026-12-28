# Changelog

Notable changes to the `@nocturna/logger` packages and their release pipeline.

## Unreleased

### Fixes

- Python (`logger/python`):
  - Global crash hooks call `logger.critical(...)` (previously called a
    nonexistent `critical_with`) and accept `force=True` to rebind hooks
    to a new logger.
  - `format_json` uses a safe `default=` fallback for `Path`/`PathLike`,
    numpy-like `.item()` scalars, and custom objects so `json_sink` is no
    longer disabled on non-JSON-serialisable values (valid JSON output is
    byte-identical to the parity fixtures).
  - Default sinks honour `LOG_FORMAT=json` with `[json_sink()]`; dict
    errors pass through redaction; `file_sink` honours `LOG_DIR` and
    reports prune failures as stderr warnings instead of silently passing.
  - Package docstring example updated to positional `LogMeta` and covered
    by an executing test.
- TypeScript (`logger/node`):
  - Browser `console` args now include redacted `data`, a `{ traceId,
    operation }` context object, and the error object.
  - Default sinks select `jsonSink` only for `LOG_FORMAT=json` on Node
    servers (never in a browser with `window` defined); `fileSink` honours
    `LOG_DIR`.
  - Sink failure reporting falls back to `console.error` when
    `process.stderr` is unavailable instead of throwing.
  - Exported `./configs/biome.json` subpath and fixed the ESLint snippet
    usage comment to register the TypeScript plugin and parser.
- Go (`logger/golang`): `slog` handler context now propagates a trace ID
  via `WithTraceID` / `TraceIDFromContext` unless an explicit trace
  attribute is present.

### Documentation

- Standards slices (`python.md`, `typescript.md`): reference
  `nocturna-logger` as default Python logger with positional `LogMeta`
  (structlog marked opt-in), bare `raise` rethrow allowed with cause
  preserved for new wrappers, `consoleSink()` shown in the shared TS
  example with `fileSink` marked server-only, `npm test` or `pnpm test`
  documented, and Prettier tab-preservation note added.

## 0.2.2

### Fixes

- File sinks (TS, Rust, Python, PHP): a retention of `0` now actually
  disables age pruning as documented — previously `retainDays: 0` with a
  positive size cap deleted every log file older than ~0 ms on the first
  write of the day. A size cap of `0` disables the size prune. The Go sink
  already had safe semantics (0 = default, negative = disable); §14.7 now
  specifies the disable values per stack.
- `logger/golang`: the slog adapter promotes top-level string attributes
  keyed `traceId`/`trace_id` and `operation`/`op` to the entry's contract
  fields instead of burying them in data; `Meta.Data` now documents its
  JSON normalisation (`[]byte` → base64).

### Testing

- Format parity expectations moved into one canonical file,
  `logger/parity-fixtures.json`, loaded at test time by all five core
  suites (TS, Rust, Python, PHP, Go) — byte-parity is now enforced from a
  single source instead of hand-mirrored literals per language.

## 0.2.1

### Fixes

- `logger/golang`: the `slog.Handler` adapter now flattens `slog.Group`
  attributes recursively into dotted data keys (matching `WithGroup`
  handling) instead of storing the raw group value, which JSON-marshalled
  to `{}`. Empty group keys inline their attributes. Flattened keys still
  redact by substring.

## 0.2.0

### New reference implementation (§14.9)

- `logger/golang` — Go module `nocturna.dev/coding-standards/logger/golang`,
  stdlib-only: six-level contract with the SILENT disable switch, mandatory
  redaction, console/file/JSON sinks producing byte-identical output (parity
  fixtures in `format_test.go`), `runtime.Caller` caller locations, a
  `slog.Handler` adapter (`SlogLevelCritical` for the sixth level), and a
  deferred `Recover` panic handler per §14.8.

### Release pipeline

- `scripts/release.sh` now also creates the `logger/golang/vX.Y.Z` tag — Go
  resolves a subdirectory module's version from its prefixed tag (go.mod
  carries no version, so there is no seventh manifest to bump).
- CI gained a fifth parallel job, `go` (gofmt + `go vet` → `go test -race
  -cover` in `logger/golang`).
- The Go module distributes via git tags from the OneDev host, which serves
  go-import metadata; consumers set `GOPRIVATE=nocturna.dev` and reuse their
  git credentials. Documented in README "Installing the Loggers".

## 0.1.9

### Packages

- The `@nocturna/logger/configs` Biome fragment now carries formatter settings
  (single quotes, `semicolons: "asNeeded"`, `trailingCommas: "none"`,
  `lineWidth: 100`), matching the §8.1 style rule change (standards v1.10.0).
  Lint rules unchanged; no code changes.

## 0.1.8

### Repository

- Repo restructured into `standards/` and `logger/` top-level folders. No code
  changes to any package. Git-tag installs must match the new layout: pip uses
  `#subdirectory=logger/python`; cargo git dependencies and Composer VCS installs
  are unaffected (resolved through the root workspace/manifests). Tags up to
  v0.1.7 keep the old layout and keep working as pinned.
- `repository` metadata in the npm and cargo manifests corrected to point at the
  real repository and new package directories.
- CI: the monolithic job split into four parallel jobs (ts / rust / python / php);
  Publish pipeline unchanged.
- Publishing: logger packages now also publish to the OneDev PyPI and Cargo
  registries — 0.1.8 is the first release on both (published manually; the Publish
  job gained `publish-pypi` / `publish-cargo` steps for future releases). Git tags
  remain the PHP distribution and a fallback for the rest.

## 0.1.7

### Release pipeline

- The GitHub mirror step now fetches all branches and tags from the OneDev
  origin before pushing (the tag checkout is partial, so pushes were silent
  no-ops) and verifies main and the built tag actually landed on GitHub,
  failing the step loudly if they did not.

## 0.1.6

### Release pipeline

- The GitHub mirror step now pushes tags one at a time: GitHub skips push
  events when a single push updates more than three tags, which silently
  left the mirrored Actions workflow untriggered on first-time mirrors.

## 0.1.5

### Release pipeline

- The Publish job now mirrors the whole repository (all branches and tags,
  force-pushed) to the GitHub mirror `rebeccaatwaxeye/coding-standards` after
  the npm publish step succeeds; the mirror token lives in a OneDev secret
  (`github-mirror-token`).
- A GitHub Actions workflow (`.github/workflows/publish.yml`) on the mirror
  attaches the npm tarballs and the Python sdist/wheel to a GitHub Release
  for each `v*` tag. npm is not published to GitHub Packages (its scope must
  match the repo owner); Rust/PHP remain git-tag-only installs.

## 0.1.1

First release the pipeline can fully prove. v0.1.0 was tagged before the
publish pipeline worked and was never published.

### Packages

- `formatMessage()` and `normaliseError()` are now exported from
  `@nocturna/logger`; the Electron renderer bridge reuses them instead of
  duplicating the logic, so renderer error payloads gain `code` and
  record-input handling parity with core.
- Shipped Biome config fragment (`@nocturna/logger/configs`) migrated to the
  Biome 2.5 schema; the no-console rule now bans all console methods
  (`allow: []`), matching the ESLint twin.

### New reference implementations (§14.9)

- `nocturna-logger` (Rust crate, `rust-cli/`) — levels, thresholds, redaction,
  console/file/JSON sinks, `#[track_caller]` locations, panic hook. Deps:
  chrono, regex, serde_json.
- `nocturna-logger-tauri` (Rust crate, `rust-tauri/`) — `app_data_dir()` file
  sink (7-day retention), webview→main IPC command with per-module logger
  cache, re-exports the core.
- `nocturna-logger` (Python, `python/`) — stdlib-only; `create_logger`,
  `sys.excepthook`/`threading.excepthook` handlers, coverage gate at 90%.
- `nocturna/logger` (PHP, `php/`) — ext-json only; `LoggerFactory::create`,
  `$log(...)` invoke shorthand, exception/error/shutdown handlers.

All six packages share one version and produce byte-identical output —
format parity fixtures are asserted in every test suite.

### Tooling

- CI: builds both TS packages before typechecking/testing (electron resolves
  core types through `dist/`), added a lint step; Rust clippy/fmt/test,
  Python ruff/pytest, PHP PHPUnit steps for the new packages.
- Publish job: version-parity check across all six packages
  (`scripts/check-versions.mjs`) and a tarball smoke test (installs the
  packed core, verifies electron tarball contents) run before publishing.
- Tests added for the console, file, and JSON sinks, the four formatters,
  and the message helpers; coverage thresholds (90% statements/functions/
  lines, 80% branches) enforced on every TS/Python test run.
- Per-package `biome.json` configs so lint runs deterministically.
- Root workspace scripts (`pnpm build` / `test` / `typecheck` / `lint`),
  `packageManager` pin, pre-commit lint hook, `.editorconfig`, and
  `scripts/release.sh` for one-command releases (bumps all six packages).

## 0.1.0

Tagged but never published — the publish pipeline was broken at this point.
Superseded by 0.1.1.
