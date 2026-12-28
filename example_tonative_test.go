package grammar_test

// A recipe in docs/HOWTO.md shown whole, as pkg.go.dev shows it, as it
// needs a type of its own: one that reads its own text. A whole-file
// example has one example and no tests, so this file holds nothing else.

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/nukopian/grammar"
)

// Sterling is an amount in pounds, which knows how to read one.
type Sterling float64

// UnmarshalText reads "£45k" as 45000, and "£55,000" as 55000.
func (s *Sterling) UnmarshalText(text []byte) error {
	digits, thousands := strings.CutSuffix(strings.ToLower(string(text)), "k")
	n, err := strconv.ParseFloat(strings.NewReplacer("£", "", ",", "").Replace(digits), 64)
	if thousands {
		n *= 1000
	}
	*s = Sterling(n)
	return err
}

func ExampleToNative_structs() {
	type Pay struct {
		Min, Max Sterling
		Hours    int
		Per      string
	}
	g := grammar.MustCompile(`
grammar Pay {
    token TOP   { <min=money> [ \s* '–' \s* <max=money> ]? \s+ per \s+ <per> [ ', ' <hours> ' hours' ]? }
    token money { '£' <num> <k>? }
    token num   { \d ** 1..3 [ ',' \d ** 3 ]* [ '.' \d+ ]? }
    token k     { :i k }
    token per   { year | day | hour }
    token hours { \d+ }
}`)
	pay, err := grammar.ToNative[Pay](g.ParseNative("£45k – £55,000 per year, 37 hours"))
	fmt.Printf("%+v %v\n", pay, err)

	all, err := grammar.ToAllNative[Pay](g.FindAllNative("Days £150 per day, nights £21.50 per hour, 12 hours."))
	fmt.Printf("%+v %v\n", all, err)

	_, err = grammar.ToNative[Pay](g.ParseNative("negotiable"))
	fmt.Println(err)
	// Output:
	// {Min:45000 Max:55000 Hours:37 Per:year} <nil>
	// [{Min:150 Max:0 Hours:0 Per:day} {Min:21.5 Max:0 Hours:12 Per:hour}] <nil>
	// grammar: no match
}
