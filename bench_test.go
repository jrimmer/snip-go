package snip

import (
	"os"
	"strings"
	"testing"
)

type benchmarkCase struct {
	Name    string
	Command string
	Args    []string
	Fixture string
	Output  func(string) Output
}

type twoPhaseBenchmarkCase struct {
	Name           string
	Command        string
	Args           []string
	RawFixture     string
	InjectedStdout string
	InjectedStderr string
}

func stdoutOutput(s string) Output { return Output{Stdout: s} }
func stderrOutput(s string) Output { return Output{Stderr: s} }
func bothOutput(s string) Output   { return Output{Stdout: s} }

var benchmarkCases = []benchmarkCase{
	{Name: "git diff", Command: "git", Args: []string{"diff"}, Fixture: "tests/fixtures/git_diff_raw.txt", Output: stdoutOutput},
	{Name: "git log", Command: "git", Args: []string{"log"}, Fixture: "tests/fixtures/git_log_raw.txt", Output: stdoutOutput},
	{Name: "git status", Command: "git", Args: []string{"status"}, Fixture: "tests/fixtures/git_status_raw.txt", Output: stdoutOutput},
	{Name: "go test", Command: "go", Args: []string{"test", "./..."}, Fixture: "tests/fixtures/go_test_raw.txt", Output: stdoutOutput},
	{Name: "cargo test", Command: "cargo", Args: []string{"test"}, Fixture: "tests/fixtures/cargo_test_raw.txt", Output: stdoutOutput},
	{Name: "bundle install", Command: "bundle", Args: []string{"install"}, Fixture: "tests/fixtures/bundle_install_raw.txt", Output: stdoutOutput},
	{Name: "ls -lR", Command: "ls", Args: []string{"-lR"}, Fixture: "tests/fixtures/ls_long_recursive_raw.txt", Output: stdoutOutput},
	{Name: "rails migrate", Command: "rails", Args: []string{"db:migrate"}, Fixture: "tests/fixtures/rails_migrate_raw.txt", Output: stdoutOutput},
	{Name: "rails routes", Command: "rails", Args: []string{"routes"}, Fixture: "tests/fixtures/rails_routes_raw.txt", Output: stdoutOutput},
	{Name: "rspec", Command: "rspec", Args: nil, Fixture: "tests/fixtures/rspec_raw.txt", Output: stdoutOutput},
}

var twoPhaseBenchmarkCases = []twoPhaseBenchmarkCase{
	{
		Name:       "git log",
		Command:    "git",
		Args:       []string{"log"},
		RawFixture: "tests/fixtures/git_log_raw.txt",
		InjectedStdout: "8cb198e chore(master): release 0.22.0 (#201) (2 hours ago) <github-actions>\n" +
			"393fa5b feat: add rtk wc command (#175) (3 hours ago) <John Doe>\n" +
			"c29644b chore(master): release 0.21.1 (#179) (5 hours ago) <github-actions>\n" +
			"d196c2d fix: gh run view drops flags (#159) (6 hours ago) <Jane Smith>\n" +
			"aa0b462 chore(master): release 0.21.0 (#178) (7 hours ago) <github-actions>\n" +
			"510c491 feat(docker): add docker compose (#110) (8 hours ago) <Pierre Martin>\n" +
			"c83a834 docs: add brew install note (#177) (10 hours ago) <Rui Chen>\n" +
			"577e082 chore(master): release 0.20.1 (#167) (1 day ago) <github-actions>\n" +
			"0b34772 fix: install to ~/.local/bin (#155) (1 day ago) <DevOps Bot>\n" +
			"78c9e94 chore(master): release 0.20.0 (#152) (2 days ago) <github-actions>\n",
	},
	{
		Name:       "git status",
		Command:    "git",
		Args:       []string{"status"},
		RawFixture: "tests/fixtures/git_status_raw.txt",
		InjectedStdout: "A  internal/filter/kubectl.go\n" +
			"A  internal/filter/kubectl_test.go\n" +
			"M  internal/filter/registry.go\n" +
			" M CHANGELOG.md\n" +
			" M README.md\n" +
			" M internal/cli/cli.go\n" +
			" M internal/engine/pipeline.go\n" +
			" M internal/filter/actions.go\n" +
			" M internal/filter/loader.go\n" +
			" M internal/tracking/tracker.go\n" +
			"?? filters/kubectl-get-pods.yaml\n" +
			"?? filters/kubectl-logs.yaml\n" +
			"?? filters/kubectl-describe.yaml\n" +
			"?? internal/filter/npm.go\n" +
			"?? internal/filter/npm_test.go\n" +
			"?? tests/fixtures/kubectl_pods_raw.txt\n" +
			"?? tests/fixtures/kubectl_logs_raw.txt\n" +
			"?? tests/fixtures/npm_install_raw.txt\n" +
			"?? docs/kubectl-filters.md\n" +
			"?? docs/npm-filters.md\n",
	},
}

func loadBenchmarkCase(t testing.TB, c benchmarkCase) Output {
	t.Helper()
	data := readBenchmarkFixture(t, c.Fixture)
	if c.Output == nil {
		return Output{Stdout: data}
	}
	return c.Output(data)
}

func readBenchmarkFixture(t testing.TB, path string) string {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read %s: %v", path, err)
	}
	return string(data)
}

func TestTokenSavings(t *testing.T) {
	f, err := New()
	if err != nil {
		t.Fatalf("New: %v", err)
	}

	t.Log("| case | tokens in | tokens out | saved | matched | degraded |")
	t.Log("|---|--:|--:|--:|:--:|:--:|")
	for _, c := range benchmarkCases {
		out := loadBenchmarkCase(t, c)
		_, st := f.Filter(c.Command, c.Args, out)
		if !st.Matched {
			t.Fatalf("%s did not match a filter", c.Name)
		}
		t.Logf("| %s | %d | %d | %.1f%% | %v | %v |", c.Name, st.TokensIn, st.TokensOut, st.SavingsRatio*100, st.Matched, st.Degraded)
	}
}

func TestTwoPhaseTokenSavings(t *testing.T) {
	f, err := New()
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	counter := lenCounter{}

	t.Log("| case | raw tokens in | prepared tokens out | saved | prepared args |")
	t.Log("|---|--:|--:|--:|---|")
	for _, c := range twoPhaseBenchmarkCases {
		raw := readBenchmarkFixture(t, c.RawFixture)
		p := f.Prepare(c.Command, c.Args)
		if !p.Matched || !p.Injected() {
			t.Fatalf("%s did not match an inject filter: %+v", c.Name, p)
		}
		text, st := f.Apply(p, Output{Stdout: c.InjectedStdout, Stderr: c.InjectedStderr})
		if st.Degraded {
			t.Fatalf("%s degraded: %+v", c.Name, st)
		}
		rawTokens := counter.Count(raw)
		outTokens := counter.Count(text)
		saved := 0.0
		if rawTokens > 0 {
			saved = float64(rawTokens-outTokens) / float64(rawTokens) * 100
		}
		t.Logf("| %s | %d | %d | %.1f%% | `%s` |", c.Name, rawTokens, outTokens, saved, strings.Join(p.Args, " "))
	}
}

func BenchmarkFilter(b *testing.B) {
	f, err := New()
	if err != nil {
		b.Fatalf("New: %v", err)
	}
	for _, c := range benchmarkCases {
		out := loadBenchmarkCase(b, c)
		name := strings.ReplaceAll(c.Name, " ", "_")
		b.Run(name, func(b *testing.B) {
			var st Stats
			for i := 0; i < b.N; i++ {
				_, st = f.Filter(c.Command, c.Args, out)
			}
			if !st.Matched {
				b.Fatalf("%s did not match a filter", c.Name)
			}
			b.ReportMetric(float64(st.TokensIn), "tokens_in")
			b.ReportMetric(float64(st.TokensOut), "tokens_out")
			b.ReportMetric(st.SavingsRatio*100, "pct_saved")
			b.ReportMetric(float64(st.BytesIn), "bytes_in")
			b.ReportMetric(float64(st.BytesOut), "bytes_out")
		})
	}
}

func BenchmarkTwoPhaseFilter(b *testing.B) {
	f, err := New()
	if err != nil {
		b.Fatalf("New: %v", err)
	}
	counter := lenCounter{}
	for _, c := range twoPhaseBenchmarkCases {
		raw := readBenchmarkFixture(b, c.RawFixture)
		rawTokens := counter.Count(raw)
		p := f.Prepare(c.Command, c.Args)
		out := Output{Stdout: c.InjectedStdout, Stderr: c.InjectedStderr}
		name := strings.ReplaceAll(c.Name, " ", "_")
		b.Run(name, func(b *testing.B) {
			var text string
			var st Stats
			for i := 0; i < b.N; i++ {
				text, st = f.Apply(p, out)
			}
			if st.Degraded {
				b.Fatalf("%s degraded: %+v", c.Name, st)
			}
			outTokens := counter.Count(text)
			saved := 0.0
			if rawTokens > 0 {
				saved = float64(rawTokens-outTokens) / float64(rawTokens) * 100
			}
			b.ReportMetric(float64(rawTokens), "raw_tokens_in")
			b.ReportMetric(float64(outTokens), "tokens_out")
			b.ReportMetric(saved, "pct_saved")
			b.ReportMetric(float64(st.BytesIn), "prepared_bytes_in")
			b.ReportMetric(float64(st.BytesOut), "bytes_out")
		})
	}
}
