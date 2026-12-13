// Your first program with grammar: it finds every sum of money in a line
// from a job posting, and prints each one, with the number in it.
package main

import (
	"fmt"

	"github.com/nukopian/grammar"
)

// pay is the grammar, written between backquotes: Go takes everything
// between them as it stands, backslashes included, so the grammar reads
// exactly as it would in Raku.
const pay = `
grammar Pay {
    token TOP { '£' <num> }
    token num { \d+ }
}`

func main() {
	g := grammar.MustCompile(pay)

	posting := "We pay £45k – £55,000 per annum, plus a £5k bonus. Weekend shifts: £18.50 per hour."
	for _, m := range g.FindAll(posting).All() {
		fmt.Println(m.At("~"), m.At("num.~"))
	}
}
