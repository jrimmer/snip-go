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

The engine and filters were ported from upstream snip at commit
[`d3f95cf`](https://github.com/jrimmer/snip/commit/d3f95cf).

## Testing and benchmarks

```bash
go test ./...
go test -run 'Test(TokenSavings|TwoPhaseTokenSavings)' -v
# human-readable one-shot and two-phase savings tables

go test -bench 'Benchmark(Filter|TwoPhaseFilter)' -benchmem -run '^$'
# ns/op + tokens_in/tokens_out/pct_saved per case
```

`bench_test.go` measures filtered-vs-unfiltered token counts over the bundled
fixtures from upstream snip, using the default token estimate `ceil(len/4)`. It
reports both one-shot `Filter` savings and two-phase `Prepare`/`Apply` savings
for representative inject filters. The benchmarks report `tokens_in`,
`tokens_out`, `pct_saved`, `bytes_in`, and `bytes_out` as custom metrics
alongside throughput; two-phase cases additionally report `raw_tokens_in` and
`prepared_bytes_in`.

Representative results on an Apple M3 (`go test -run TestTokenSavings -v`):

| case | tokens in | tokens out | saved |
|---|--:|--:|--:|
| git diff | 1195 | 222 | **81.4%** |
| git log | 1306 | 1294 | 0.9% |
| git status | 272 | 287 | 0.0% |
| go test | 1629 | 5 | **99.7%** |
| cargo test | 832 | 7 | **99.2%** |
| bundle install | 196 | 11 | **94.4%** |
| ls -lR | 482 | 237 | **50.8%** |
| rails migrate | 165 | 9 | **94.5%** |
| rails routes | 1119 | 12 | **98.9%** |
| rspec | 187 | 89 | **52.4%** |

These numbers are intentionally fixture-based and machine-independent except for
throughput. The low `git log` / `git status` one-shot savings are expected: those
are inject filters whose biggest gains require `Prepare` to rewrite argv before
the command runs (`git log --pretty=...`, `git status --porcelain`). On already
captured non-injected output, `Filter` can only run the pipeline over the verbose
shape it receives.

Two-phase results compare raw verbose fixture tokens against filtered output from
representative post-injection output shapes:

| case | raw tokens in | prepared tokens out | saved | prepared args |
|---|--:|--:|--:|---|
| git log | 1306 | 186 | **85.8%** | `log --pretty=format:%h %s (%ar) <%an> --no-merges -n 10` |
| git status | 272 | 154 | **43.4%** | `status --porcelain` |

Use `Prepare` whenever the caller controls command execution; it is the only way
for inject filters to capture their intended savings. Use one-shot `Filter` as a
fallback for already-captured output.

Throughput from `go test -bench 'Benchmark(Filter|TwoPhaseFilter)' -benchmem` on
the same machine ranges from ~13–61 µs/op for most one-shot fixtures, ~67 µs/op
for `rails routes`, and ~140 µs/op for the recursive `ls` fixture. The two-phase
representative cases run in ~4–9 µs/op because the prepared outputs are already
compact. Numbers vary by machine;
regenerate with the commands above.

## License

MIT (inherits snip's license; filters and engine are ported from snip).
