// The parse that docs/DESIGN.md draws: a rate of pay, with an action that
// takes the pound sign off each amount, and one that puts the two together.
package main

import (
	"fmt"

	"github.com/nukopian/grammar"
	"github.com/nukopian/scalar"
)

var pay = grammar.MustCompile(`
grammar Pay {
    token TOP    { <amount> '-' <amount> }
    token amount { '£' \d+ }
}`)

var actions = map[string]func(*scalar.SV) any{
	"amount": func(m *scalar.SV) any { return m.At("~").String()[len("£"):] },
	"TOP": func(m *scalar.SV) any {
		return m.At("amount.0.made").String() + " to " + m.At("amount.1.made").String()
	},
}

func main() {
	m := pay.Parse("£30-£40", grammar.Actions(actions))
	fmt.Println(m.At("made"))
}
