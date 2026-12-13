package grammar_test

// A recipe in docs/HOWTO.md shown whole, as pkg.go.dev shows it, as it
// needs a type of its own: actions as methods. A whole-file example has
// one example and no tests, so this file holds nothing else.

import (
	"fmt"

	"github.com/nukopian/grammar"
	"github.com/nukopian/scalar"
)

// RangeActions turns a pay range into numbers. Each method is an action,
// named after the rule it's for, and what it returns is that rule's made
// value.
type RangeActions struct{}

// Amount is called for each <amount>: "55,000" is 55000, and "45k" is
// 45000.
func (RangeActions) Amount(m *scalar.SV) any {
	n := m.At("num.~").S(`,`, "", "gr").Num()
	if m.At("k").Defined() {
		n *= 1000
	}
	return n
}

// Money is called for each <money>, after Amount, as actions run from the
// innermost rule out, so it can read the amount's made value.
func (RangeActions) Money(m *scalar.SV) any {
	return m.At("amount.made")
}

func ExampleActions_methods() {
	pay := grammar.MustCompile(`
grammar Pay {
    token TOP    { <min=money> [ \s* '–' \s* <max=money> ]? }
    token money  { '£' <amount> }
    token amount { <num> [ $<k>=[:i k] ]? }
    token num    { \d ** 1..3 [ ',' \d ** 3 ]* }
}`)
	m := pay.Find("Salary: £45k – £55,000, plus a bonus.", grammar.Actions(RangeActions{}))
	fmt.Println(m.At("min.made"), m.At("max.made"))
	// Output:
	// 45000 55000
}
