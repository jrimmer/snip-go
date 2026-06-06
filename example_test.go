package snip_test

import (
	"fmt"

	snip "github.com/jrimmer/snip-go"
)

func ExampleFilterer_Filter() {
	f, err := snip.New()
	if err != nil {
		panic(err)
	}
	out := snip.Output{Stdout: "ok\nok\nok\n", ExitCode: 0}
	text, stats := f.Filter("go", []string{"build", "./..."}, out)
	fmt.Printf("matched=%v saved=%v\n", stats.Matched, stats.TokensSaved >= 0)
	_ = text
	// Output: matched=true saved=true
}
