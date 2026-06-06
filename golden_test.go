package snip

import (
	"testing"
	"testing/fstest"
)

// goldenFilterFS returns a one-filter set: keep only lines containing "KEEP".
func goldenFilterFS() fstest.MapFS {
	return fstest.MapFS{
		"goldencmd.yaml": {Data: []byte(
			"name: goldencmd\n" +
				"match:\n  command: goldencmd\n" +
				"pipeline:\n  - action: keep_lines\n    pattern: KEEP\n",
		)},
	}
}

// Locks the savings math for a deterministic synthetic filter so refactors
// can't silently change reported numbers. Uses the default len/4 counter.
func TestGolden_StatsMath(t *testing.T) {
	f, err := New(WithExtraFilters(goldenFilterFS()))
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	in := "KEEP one\ndrop two\ndrop three\nKEEP four\n" // 39 bytes
	text, st := f.Filter("goldencmd", nil, Output{Stdout: in})
	if !st.Matched {
		t.Fatal("golden filter should match")
	}
	wantText := "KEEP one\nKEEP four\n" // 19 bytes (pipeline.Apply appends trailing \n)
	if text != wantText {
		t.Fatalf("text: want %q got %q", wantText, text)
	}
	if st.BytesIn != len(in) { // 39
		t.Fatalf("BytesIn: want %d got %d", len(in), st.BytesIn)
	}
	if st.BytesOut != len(wantText) { // 19
		t.Fatalf("BytesOut: want %d got %d", len(wantText), st.BytesOut)
	}
	// TokensIn = ceil(39/4)=10; TokensOut = ceil(19/4)=5; saved=5; ratio=0.5.
	if st.TokensIn != 10 || st.TokensOut != 5 || st.TokensSaved != 5 {
		t.Fatalf("tokens: in=%d out=%d saved=%d", st.TokensIn, st.TokensOut, st.TokensSaved)
	}
	if st.SavingsRatio != 0.5 {
		t.Fatalf("ratio: want 0.5 got %f", st.SavingsRatio)
	}
}
