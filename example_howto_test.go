package grammar_test

// The recipes in docs/HOWTO.md, each shown there where its
// <!-- recipe: … --> marker is: TestHowtoRecipes keeps the guide in step
// with them, and go test runs each and checks what it prints.

import (
	"fmt"
	"strings"

	"github.com/nukopian/grammar"
	"github.com/nukopian/scalar"
)

// The tour's pay grammar, with actions that make numbers of its amounts,
// and To filling a struct from each match.
func ExampleTo_pay() {
	pay := grammar.MustCompile(`
grammar Pay {
    token TOP    { <min=money> [ <.sep> <max=money> ]? <period>? }
    token money  { '£' \s? <amount> }
    token amount { <num> [ $<k>=[:i k] ]? }
    token num    { \d ** 1..3 [ ',' \d ** 3 ]* [ '.' \d+ ]? }
    token sep    { \s* [ '-' | '–' | to ] \s* }
    token period { :i \s* [ 'p.a.' | pa | per \s+ [ annum | year | hour | day ] ] }
}`)

	// What each rule's match is worth: an action's result is the match's
	// made value, which To reads in place of its text.
	acts := grammar.Actions(map[string]func(*scalar.SV) any{
		"amount": func(m *scalar.SV) any {
			n := m.At("num.~").S(`,`, "", "gr").Num() // "55,000" is 55000
			if m.At("k").Defined() {
				n *= 1000 // and "45k" is 45000
			}
			return n
		},
		"money":  func(m *scalar.SV) any { return m.At("amount.made") },
		"period": func(m *scalar.SV) any { return strings.TrimSpace(m.At("~").Str()) },
	})

	type Pay struct {
		Min, Max float64
		Period   string
	}
	posting := "We pay £45k – £55,000 per annum, plus a £5k bonus. Weekend shifts: £18.50 per hour."
	for _, m := range pay.FindAll(posting, acts).All() {
		p, err := grammar.To[Pay](m)
		if err != nil {
			fmt.Println(err)
			continue
		}
		fmt.Printf("%-26q %+v\n", m.At("~").Str(), p)
	}
	// Output:
	// "£45k – £55,000 per annum" {Min:45000 Max:55000 Period:per annum}
	// "£5k"                      {Min:5000 Max:0 Period:}
	// "£18.50 per hour"          {Min:18.5 Max:0 Period:per hour}
}
