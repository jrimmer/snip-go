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

func loadBenchmarkCase(t testing.TB, c benchmarkCase) Output {
	t.Helper()
	data, err := os.ReadFile(c.Fixture)
	if err != nil {
		t.Fatalf("read %s: %v", c.Fixture, err)
	}
	if c.Output == nil {
		return Output{Stdout: string(data)}
	}
	return c.Output(string(data))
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
