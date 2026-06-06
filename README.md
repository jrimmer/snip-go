# snip-go

Embeddable, SQLite-free fork of [snip](https://github.com/edouard-claude/snip)'s
filter engine. Filters already-captured command output and returns token-savings
stats — for in-process use (e.g. an agent sandbox) instead of as a CLI.

## Install

```bash
go get github.com/jrimmer/snip-go
```

## Use

```go
f, _ := snip.New() // build once at startup; safe for concurrent use

// Two-phase — lets the 6 inject-filters (git log/diff/status/show, pytest,
// go test) reach full savings by rewriting argv before the command runs:
plan := f.Prepare("go", []string{"test", "./..."}) // plan.Args may add -json
out  := runInSandbox(plan.Args)                     // you run it
text, stats := f.Apply(plan, out)

// One-shot — for callers that cannot rewrite argv (covers 125/131 filters):
text, stats := f.Filter("git", []string{"diff"}, snip.Output{Stdout: raw})
```

`Stats` carries `Matched`, `Streams`, byte/token in/out, `TokensSaved`,
`SavingsRatio`, raw stdout/stderr byte totals, and a `Degraded`/`Err` pair.
Persist it in your own audit; the library persists nothing.

## Options

- `WithCounter(c)` — inject a real tokenizer (default: bytes/4).
- `WithExtraFilters(fsys)` — add/override filters from an `fs.FS`.
- `WithDisabled(names...)` — drop built-in filters.
- `WithOverride(name, Override{...})` — tune a filter's head/tail/truncate/keep/remove.
- `WithMaxInputBytes(n)` — cost backstop; oversize input degrades to raw.

## Filters

The 131 YAML filters are vendored from upstream snip under `filters/`. Re-sync
with `./sync-filters.sh [path-to-snip]` (default `../snip`), which also re-runs
the ported engine tests.

## License

MIT (inherits snip's license; filters and engine are ported from snip).
