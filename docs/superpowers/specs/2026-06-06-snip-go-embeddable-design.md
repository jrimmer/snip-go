# snip-go — Embeddable Filter Library Design

**Date:** 2026-06-06
**Status:** Approved (design)
**Consumer:** `../scout` (Go backend agent, in-process import)

## Problem

`../snip` is a CLI proxy that filters verbose shell output before it reaches an
LLM context, cutting tokens 60–90%. It bundles a filter engine, 131 YAML
filters, command execution, SQLite token tracking, and a terminal dashboard.

Scout needs the *filtering* — not the CLI, not SQLite, not the dashboard. Scout
already runs commands inside a Docker sandbox and captures their output before
it enters the LLM context. It wants to call snip in-process: hand it captured
output plus the command line, get back filtered text and a savings report it can
persist in its own PostgreSQL audit. SQLite is redundant and the CLI/display
layers are dead weight in a server.

## Goals

- A standalone Go module exposing a clean, concurrency-safe filtering API.
- No SQLite. Savings stats are **returned** from the call, not persisted by the library.
- Pure filtering of already-captured output (no command execution by the library).
- Pluggable token counter (default `len/4`; scout can inject a real tokenizer).
- Embedded default filters with runtime add/disable/override.
- Library discipline: never prints, never writes disk, never spawns processes, never panics.

## Non-goals

- Reproducing the `snip` CLI, `gain`/`economics` dashboards, hooks, or installers.
- Executing commands. Scout's sandbox owns execution.
- Persisting stats. Scout's Postgres audit owns persistence.

## Decisions (from brainstorming)

| Decision | Choice |
|---|---|
| Execution model | **Filter-only** — pure function over captured output |
| Packaging | **Standalone module** in `snip-go/` (vendors the engine from snip) |
| Token counting | **Pluggable `Counter`**, `len/4` default |
| Filter set | **Embedded defaults + runtime overrides** |
| Module path | `github.com/jrimmer/snip-go`, package `snip` (revisit if scout expects otherwise) |

## Key finding: argument injection

6 of 131 filters use `inject` to rewrite the command *before* it runs, then
parse the leaner output (`go test` → `go test -json`; `git log` →
`--pretty=format:...`; `git diff/status/show` → `--stat`/`--porcelain`;
`pytest` → `--tb=line -q`). These are the highest-savings filters. On
already-captured output, injection cannot be applied retroactively — without the
rewrite, those 6 degrade (the pipeline expects the injected format). The other
125 are pure post-processors that work on any captured output.

This drives a small two-phase API: `Prepare` returns possibly-rewritten args for
the caller to run; `Apply` filters the resulting output. Callers that cannot
influence argv use the one-shot `Filter`, accepting that those 6 degrade to
pipeline-only.

## Architecture

Port snip's dependency-light core — `internal/filter` (types, actions, parser,
registry, loader) and `engine.ApplyPipeline` — into a new module. Strip command
execution out of the pipeline. Drop `tracking`, `economics`, `display`, `cli`,
`hook`, `initcmd`, `discover`, `tee`, `engine.Execute/Passthrough`, and the TOML
config loader (replaced by functional options).

Dependencies collapse from 6 to 1: only `gopkg.in/yaml.v3` remains. Gone:
`modernc.org/sqlite`, `charmbracelet/lipgloss`, `pelletier/go-toml`,
`mattn/go-isatty`, and their transitive set.

### Layout

```
snip-go/
  snip.go              # public API: New, Filterer, Prepare, Apply, Filter
  stats.go             # Stats, Output, Counter, default len/4 counter
  options.go           # Option funcs
  embed.go             # //go:embed filters/*.yaml
  filters/*.yaml       # 131 filters, synced verbatim from ../snip
  internal/filter/     # ported: types, actions, parser, registry, loader (globals removed)
  internal/pipeline/   # ported ApplyPipeline, exec dependency removed
  sync-filters.sh      # re-sync filters/ from ../snip and re-run filter tests
  snip_test.go         # API + golden stats tests
  internal/.../*_test.go  # ported engine/filter/action tests
```

### Removing global state

snip keeps two package-level globals that must be encapsulated for a clean,
testable, concurrency-safe library:

- `internal/filter/loader.go: var EmbeddedFS *embed.FS` — set by the main
  package. Replaced: snip-go owns its own `//go:embed` and passes the FS into
  the loader explicitly.
- `internal/filter/actions.go: var actions map[string]ActionFunc` — an
  immutable registry read-only after `init`. Safe to keep as an unexported
  package var (concurrent reads only); custom actions are out of scope (YAGNI).

## Public API (package `snip`)

```go
// New builds an immutable, concurrency-safe Filterer. Construct once at
// startup and share across goroutines.
func New(opts ...Option) (*Filterer, error)

type Option func(*config)
func WithCounter(c Counter) Option           // default: len/4
func WithExtraFilters(fsys fs.FS) Option      // load additional YAML filters
func WithDisabled(names ...string) Option     // disable specific built-ins
func WithOverride(name string, o Override) Option // tune head/tail/truncate/keep/remove
func WithMaxInputBytes(n int) Option          // ReDoS/oversize guard; 0 = unlimited (default)

type Filterer struct { /* registry + counter + config, all immutable post-New */ }

// Prepare matches a command and returns a Plan. If Matched, run Plan.Args in
// your sandbox, then pass the captured output to Apply. Plan.Args equals the
// input args unless an inject-filter rewrote them.
func (f *Filterer) Prepare(command string, args []string) Plan

type Plan struct {
    FilterName string   // "" if no filter matched
    Matched    bool
    Args       []string // possibly-rewritten args to run
}

// Apply filters captured output per a Plan, returning filtered text and stats.
func (f *Filterer) Apply(p Plan, out Output) (text string, stats Stats)

// Filter is a one-shot Prepare+Apply for callers that cannot rewrite argv.
// Skips injection: the 6 inject-filters degrade to pipeline-only.
func (f *Filterer) Filter(command string, args []string, out Output) (text string, stats Stats)

type Output struct {
    Stdout   string
    Stderr   string
    ExitCode int
}

type Stats struct {
    Filter       string        // filter name, "" if none matched
    Matched      bool
    BytesIn      int
    BytesOut     int
    TokensIn     int
    TokensOut    int
    TokensSaved  int           // max(0, TokensIn-TokensOut)
    SavingsRatio float64       // TokensSaved / TokensIn, 0..1 (0 if TokensIn==0)
    Degraded     bool          // filter errored; raw output returned
    Err          string        // non-empty iff Degraded
    Elapsed      time.Duration // filtering wall time
}

type Counter interface{ Count(s string) int }
```

### Stream selection and stats input

Stats are measured against the bytes the filter actually consumes. snip's
filters declare `streams` (stdout, stderr, or both). `Apply` builds the pipeline
input the same way snip does (`buildPipelineInput`): stdout-only, stderr-only,
or stdout+stderr concatenated. `BytesIn`/`TokensIn` measure that assembled
input; `BytesOut`/`TokensOut` measure the filtered result. Streams not consumed
by the filter are not counted and are returned to the caller unchanged via the
`Output` it already holds (the library returns only the filtered text; scout
decides how to recombine, mirroring snip's "re-emit unconsumed stderr" behavior).

## Behavior contract

- **No match** → `Matched=false`, `text = out.Stdout` (stderr is left for the
  caller to recombine, matching snip's passthrough behavior), `Filter=""`,
  `BytesIn/Out` and `TokensIn/Out` both measured against `out.Stdout`,
  `TokensSaved=0`, `SavingsRatio=0`.
- **Filter error** → graceful degradation: `Degraded=true`, `Err` set, `text` =
  raw input, stats computed against raw (so `TokensSaved=0`). Never an error
  return, never a panic.
- **Empty input** → `text=""`, all counts 0, `SavingsRatio=0`.
- `New` returns an error only for construction-time problems (malformed extra
  filters, unknown disable/override target). The hot path (`Prepare`, `Apply`,
  `Filter`) never returns an error.

## Performance

- **Zero-syscall hot path.** Removes snip's SQLite `init` (~3.4 ms), per-command
  insert, `WarmUp` goroutine, and all stderr writes. Filtering is pure CPU.
- **Lazy regex compile** via `sync.Once` per pattern is preserved: each filter's
  regexes compile on first use, then cache for the process lifetime — warms once
  in a long-lived server.
- **O(1) registry match** by base command (unchanged from snip).
- **Immutable engine** → no locks in the hot path; safe fan-out across goroutines.
- **`WithMaxInputBytes`** bounds worst-case regex cost on pathological output.
  Off by default since scout already caps sandbox output (64 KiB / 1 MiB).

## Drift management

`sync-filters.sh`:
1. Copies `../snip/filters/*.yaml` into `filters/`.
2. Copies the upstream filter/action/parser tests.
3. Runs `go test ./...` to confirm the ported engine still passes against the
   refreshed filter set.

This keeps the standalone module aligned with upstream snip without an import
dependency. Run on demand when snip's filters change.

## Testing strategy

- **Ported tests** — bring snip's `internal/filter` and pipeline tests across;
  they must pass unchanged against the ported engine (proves a faithful port).
- **Golden stats tests** — fixed inputs → asserted `Stats` (bytes, tokens,
  ratio) for representative filters (a pure one like `go-build`, an inject one
  like `go-test`, a no-match passthrough, an empty input, a forced-error
  degrade). Locks the savings math.
- **Concurrency test** — `go test -race` fanning many goroutines through one
  `Filterer` to prove immutability holds.
- **Counter injection test** — a stub `Counter` proves `TokensIn/Out` route
  through the injected implementation, not hard-coded `len/4`.

Per user testing rules: tests run per-affected-package; new API surface ships
with unit tests; full-suite runs are requested explicitly.

## Open items (confirm during planning)

- Module path / package name if scout expects something other than
  `github.com/jrimmer/snip-go` + package `snip`.
- Whether scout wants additional `Stats` fields (rewritten command string,
  per-action timing, stable filter version/hash) — extend the struct if so.
