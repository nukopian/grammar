package grammar_test

import (
	"os"
	"strings"
	"testing"

	"github.com/nukopian/grammar"
)

// The guide's picture is what DiagramSVG draws of its pay grammar.
func TestGuidePicture(t *testing.T) {
	const file = "docs/pay.svg"
	pay := grammar.MustCompile(`
grammar Pay {
    rule  TOP    { <min=money> [ '-' <max=money> ]? <period>? }
    token money  { '£' <num> k? <!before \d> }
    token num    { \d ** 1..3 [ ',' \d ** 3 ]* }
    token period { @periods }
}`, grammar.NewWordList("periods", grammar.FoldCase()).
		Add("per year", "per annum", "p.a.", "a year").
		Add("per hour", "an hour", "hourly"))
	want := pay.DiagramSVG()
	if updating() {
		if err := os.WriteFile(file, []byte(want), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	got, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	if strings.ReplaceAll(string(got), "\r\n", "\n") != want {
		t.Errorf("%s isn't what DiagramSVG draws: run this with -update", file)
	}
}
