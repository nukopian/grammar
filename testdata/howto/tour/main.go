// The program each step of the tour runs: it finds every match of the
// grammar in a line from a job posting, and shows what each one holds.
package main

import (
	"fmt"
	"slices"

	"github.com/nukopian/grammar"
	"github.com/nukopian/scalar"
)

// pay is the grammar. For each step of the tour, put the step's grammar
// here, between the backquotes, and run the program again.
const pay = `
grammar Pay {
    token TOP { \d+ }
}`

func main() {
	run(pay)
}

const posting = "We pay £45k – £55,000 per annum, plus a £5k bonus. Weekend shifts: £18.50 per hour."

// run finds every match of the grammar in the posting, and shows each.
func run(src string) {
	g := grammar.MustCompile(src)
	for _, m := range g.FindAll(posting).All() {
		show(m, "")
	}
}

// show prints the text a match matched, then each capture inside it,
// by name, indented beneath it.
func show(m *scalar.SV, indent string) {
	fmt.Printf("%q\n", m.At("~").Str())
	var names []string
	for name := range m.HV().All() {
		if name != "~" && name != "from" && name != "to" {
			names = append(names, name)
		}
	}
	slices.Sort(names)
	for _, name := range names {
		capture := m.HV().Get(name)
		if capture.Kind() == scalar.ArrayRef { // captured more than once
			for _, each := range capture.AV().All() {
				fmt.Printf("%s  %s: ", indent, name)
				show(each, indent+"  ")
			}
			continue
		}
		fmt.Printf("%s  %s: ", indent, name)
		show(capture, indent+"  ")
	}
}
