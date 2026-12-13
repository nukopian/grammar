// Pay parsed two ways, with Participle and with grammar: the same texts,
// the same results, and a broken text, then pay found in a posting.
package main

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/alecthomas/participle/v2"
	"github.com/alecthomas/participle/v2/lexer"
	"github.com/nukopian/grammar"
	"github.com/nukopian/scalar"
)

// Pay is what both give back.
type Pay struct {
	Min, Max float64
	Period   string
}

// Participle first cuts the text into tokens with a lexer: each token's
// name and the regex it matches, tried in order. A "k" is part of a
// number here, decided before the grammar sees it.
var payLexer = lexer.MustSimple([]lexer.SimpleRule{
	{Name: "Pound", Pattern: `£`},
	{Name: "Number", Pattern: `(?i)\d+(?:,\d{3})*(?:\.\d+)?k?`},
	{Name: "Word", Pattern: `(?i)p\.a\.|[a-z]+`},
	{Name: "Dash", Pattern: `[-–]`},
	{Name: "Whitespace", Pattern: `\s+`},
	{Name: "Other", Pattern: `.`}, // anything else, so prose can be lexed
})

// Then its grammar is Go types, each field's tag saying what it matches:
// @@ is a type of its own, @ captures a token, and ? makes it optional.
type pRange struct {
	Min    pMoney         `parser:"@@"`
	Max    *pMoney        `parser:"( ( Dash | 'to' ) @@ )?"`
	Period *pPeriod       `parser:"@( 'p.a.' | 'pa' | 'per' ( 'annum' | 'year' | 'hour' | 'day' ) )?"`
	EndPos lexer.Position // where the match ended, filled in by Participle
}

type pMoney struct {
	Amount pAmount `parser:"Pound @Number"`
}

// pPeriod joins the words of a period with a space: Participle joins
// the tokens it captures as they are, and the spaces between were elided.
type pPeriod string

func (p *pPeriod) Capture(values []string) error {
	*p = pPeriod(strings.Join(values, " "))
	return nil
}

// pAmount turns a number token, such as "55,000" or "45k", into a float.
type pAmount float64

func (a *pAmount) Capture(values []string) error {
	s := strings.ToLower(values[0])
	n, err := strconv.ParseFloat(strings.ReplaceAll(strings.TrimSuffix(s, "k"), ",", ""), 64)
	if strings.HasSuffix(s, "k") {
		n *= 1000
	}
	*a = pAmount(n)
	return err
}

var payParser = participle.MustBuild[pRange](
	participle.Lexer(payLexer),
	participle.Elide("Whitespace"),
	participle.CaseInsensitive("Word"),
)

func (r *pRange) pay() Pay {
	p := Pay{Min: float64(r.Min.Amount)}
	if r.Max != nil {
		p.Max = float64(r.Max.Amount)
	}
	if r.Period != nil {
		p.Period = string(*r.Period)
	}
	return p
}

// withParticiple parses text that's pay and nothing else.
func withParticiple(text string) (Pay, error) {
	r, err := payParser.ParseString("", text)
	if err != nil {
		return Pay{}, err
	}
	return r.pay(), nil
}

// findWithParticiple finds pay in running text. Participle parses from
// the start of what it's given, so the search is the program's own: try
// at each £, allowing text after the match, and go on from its end.
func findWithParticiple(text string) []Pay {
	var found []Pay
	for i := 0; i < len(text); {
		j := strings.Index(text[i:], "£")
		if j < 0 {
			break
		}
		i += j
		r, err := payParser.ParseString("", text[i:], participle.AllowTrailing(true))
		if err != nil {
			i += len("£")
			continue
		}
		found = append(found, r.pay())
		i += r.EndPos.Offset
	}
	return found
}

// The same with grammar: the tour's grammar and its actions.
var payGrammar = grammar.MustCompile(`
grammar Pay {
    token TOP    { <min=money> [ <.sep> <max=money> ]? <period>? }
    token money  { '£' \s? <amount> }
    token amount { <num> [ $<k>=[:i k] ]? }
    token num    { \d ** 1..3 [ ',' \d ** 3 ]* [ '.' \d+ ]? }
    token sep    { \s* [ '-' | '–' | to ] \s* }
    token period { :i \s* [ 'p.a.' | pa | per \s+ [ annum | year | hour | day ] ] }
}`)

var acts = grammar.Actions(map[string]func(*scalar.SV) any{
	"amount": func(m *scalar.SV) any {
		n := m.At("num.~").S(`,`, "", "gr").Num()
		if m.At("k").Defined() {
			n *= 1000
		}
		return n
	},
	"money":  func(m *scalar.SV) any { return m.At("amount.made") },
	"period": func(m *scalar.SV) any { return strings.TrimSpace(m.At("~").Str()) },
})

func withGrammar(text string) (Pay, error) {
	m, err := payGrammar.ParseErr(text, acts)
	if err != nil {
		return Pay{}, err
	}
	return grammar.To[Pay](m)
}

func findWithGrammar(text string) []Pay {
	found, _ := grammar.ToAll[Pay](payGrammar.FindAll(text, acts))
	return found
}

func main() {
	for _, text := range []string{"£45k – £55,000 per annum", "£18.50 per hour", "£30,000 to £35,000 PA", "£21k", "£45k – 55,000 pa"} {
		p, errP := withParticiple(text)
		g, errG := withGrammar(text)
		fmt.Printf("%q\n  Participle: %+v %v\n  grammar:    %+v %v\n", text, p, errP, g, errG)
	}

	posting := "We pay £45k – £55,000 per annum, plus a £5k bonus. Weekend shifts: £18.50 per hour."
	fmt.Printf("In the posting:\n  Participle: %+v\n  grammar:    %+v\n", findWithParticiple(posting), findWithGrammar(posting))
}
