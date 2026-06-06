package snip

import (
	"strings"
	"sync"
	"testing"
)

func TestFilterer_ConcurrentUse(t *testing.T) {
	f, err := New()
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	var wg sync.WaitGroup
	for i := 0; i < 64; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			p := f.Prepare("go", []string{"test", "./..."})
			_, st := f.Apply(p, Output{Stdout: strings.Repeat("ok\n", 20)})
			_ = st
		}()
	}
	wg.Wait()
}
