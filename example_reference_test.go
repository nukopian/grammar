package grammar_test

// The examples in docs/REFERENCE.md, each shown there where its
// <!-- recipe: … --> marker is, for what a feature does at its edges.
// Where the guide has a recipe for something, the reference links to it
// instead. TestReferenceExamples keeps the reference in step with these,
// and TestReferenceMatchesRaku runs their grammars in Raku.

import (
	"fmt"
	"strings"

	"github.com/nukopian/grammar"
	"github.com/nukopian/scalar"
)

// A grammar's source can name what's declared earlier in it, and what's
// passed to Compile: here, the grammar Pay after is, and the word list
// units after @.
func ExampleCompile_uses() {
	pay := grammar.MustCompile(`
grammar Pay {
    token TOP    { <amount> }
    token amount { '£' \d+ }
}`)
	units := grammar.NewWordList("units").Add("hour").Add("day")
	rate := grammar.MustCompile(`
grammar Rate is Pay {
    token TOP { <amount> ' per ' @units }
}`, pay, units)
	fmt.Println(rate.Find("From £450 per day").At("~"))
	// Output:
	// £450 per day
}

// In a rule, a space matches whitespace in the text; a token spells it
// out.
func ExampleGrammar_Parse_spacesInRules() {
	g := grammar.MustCompile(`
grammar Rate {
    rule  TOP     { up to <money> per <unit> }
    token spelled { up \s+ to \s+ <money> \s+ per \s+ <unit> }
    token money   { '£' \d+ }
    token unit    { hour | day }
}`)
	for _, text := range []string{"up to £500 per day", "up  to £500 per   day", "upto £500 per day"} {
		fmt.Println(g.Parse(text).Defined(), g.Parse(text, grammar.Rule("spelled")).Defined())
	}
	// Output:
	// true true
	// true true
	// false false
}

// In a regex, an assertion that says no sends the match back to try
// again: max gives back digits until hourly says yes.
func ExampleAssertion_backtracking() {
	hourly := grammar.Assertion("hourly", func(m *scalar.SV) bool {
		return m.At("max.~").Int() <= 100
	})
	g := grammar.MustCompile(`
grammar Rate {
    regex TOP { <min=num> '-' <max=num> <?{ hourly($/) }> }
    regex num { \d+ }
}`, hourly)
	fmt.Println(g.Subparse("5-1234").At("~"))
	// Output:
	// 5-12
}

// An assertion that names the captures it reads is given only those: a
// list, for one the rule can capture more than once, and undef for one
// that hasn't matched.
func ExampleAssertion_reads() {
	pay := grammar.Assertion("pay", func(m *scalar.SV) bool {
		return len(m.At("cur").AV().Items()) > 0 || m.At("period").Defined()
	}, "cur", "period")
	g := grammar.MustCompile(`
grammar Pay {
    token TOP    { <cur>* <num> <period>? <?{ pay($/) }> }
    token cur    { '£' }
    token num    { \d+ }
    token period { ' per ' [ hour | day ] }
}`, pay)
	for _, m := range g.FindAll("Ref 20417: £450, or 60 per hour").All() {
		fmt.Println(m.At("~"))
	}
	// Output:
	// £450
	// 60 per hour
}

// A rule's phrases mean its first, or, with =>, each value on the right,
// and each of those is a phrase meaning itself.
func ExampleWordList_AddRules_values() {
	list := grammar.NewWordList("list")
	if err := list.AddRules(`
annum, year, yr, pa
hr, ph => Hour
pm => product manager, project manager
`); err != nil {
		fmt.Println(err)
		return
	}
	for _, phrase := range []string{"annum", "pa", "ph", "Hour", "pm", "product manager"} {
		fmt.Printf("%s: %q\n", phrase, list.Canonical(phrase))
	}
	// Output:
	// annum: ["annum"]
	// pa: ["annum"]
	// ph: ["Hour"]
	// Hour: ["Hour"]
	// pm: ["product manager" "project manager"]
	// product manager: ["product manager"]
}

// With LooseSpacing and JoinedSpacing, one phrase, written spaced, covers
// every way of spacing it.
func ExampleJoinedSpacing_spellings() {
	places := grammar.NewWordList("places",
		grammar.FoldCase(), grammar.LooseSpacing(), grammar.JoinedSpacing()).
		Add("On-site", "on site")
	g := grammar.MustCompile(`grammar Place { token TOP { @places } }`, places)
	found, err := grammar.ToAll[string](g.FindAll("on site, On-Site, on – site, ONSITE"))
	fmt.Printf("%q %v\n", found, err)
	// Output:
	// ["On-site" "On-site" "On-site" "On-site"] <nil>
}

// With Plurals, a phrase matches its regular plural, and means the same.
func ExamplePlurals_regular() {
	roles := grammar.NewWordList("roles", grammar.FoldCase(), grammar.Plurals()).
		Add("Care Assistant", "carer").Add("Secretary")
	g := grammar.MustCompile(`grammar Role { token TOP { @roles } }`, roles)
	found, err := grammar.ToAll[string](g.FindAll("care assistants, carers and secretaries"))
	fmt.Printf("%q %v\n", found, err)
	// Output:
	// ["Care Assistant" "Care Assistant" "Secretary"] <nil>
}

// A role's rules can call rules the role doesn't have: Pay's money calls
// amount, which Salary, the grammar that takes Pay in, defines.
func ExampleGrammar_Find_roleCallsBack() {
	g := grammar.MustCompile(`
role Pay {
    token money  { '£' <amount> }
    token period { \s* [ per | a | '/' ] \s* <unit> }
    token unit   { annum | week }
}
grammar Salary does Pay {
    token TOP    { <money> <period>? }
    token amount { \d+ [ ',' \d ** 3 ]* }
}`)
	m := g.Find("Salary: £30,000 per annum")
	fmt.Println(m.At("money.amount.~"), m.At("period.unit.~"))
	// Output:
	// 30,000 annum
}

// An extension adds variants to a proto, and replaces its parent's
// variant of the same name.
func ExampleGrammar_Find_protoExtended() {
	pay := grammar.MustCompile(`
grammar Pay {
    token TOP    { '£' $<amount>=[ \d+ ] \s* <period> }
    proto token period {*}
    token period:sym<annum> { :i [ per \s+ annum | 'p.a.' | pa ] }
    token period:sym<hour>  { :i per \s+ hour }
}`)
	payUK := grammar.MustCompile(`
grammar PayUK is Pay {
    token period:sym<week> { :i [ per \s+ week | pw ] }
    token period:sym<hour> { :i [ per \s+ hour | ph ] } # replaces Pay's
}`, pay)
	for _, text := range []string{"£40000 pa", "£600 pw", "£18 ph"} {
		fmt.Println(text, pay.Find(text).Defined(), payUK.Find(text).Defined())
	}
	// Output:
	// £40000 pa true true
	// £600 pw false true
	// £18 ph false true
}

// A capture that can match more than once is a list, so a path into it
// needs an index: CheckPath says so.
func ExampleGrammar_CheckPath_lists() {
	g := grammar.MustCompile(`
grammar Range {
    token TOP   { <money> '-' <money> }
    token money { '£' <num> }
    token num   { \d+ }
}`)
	fmt.Println(g.CheckPath("money[0].num.~"))
	fmt.Println(g.CheckPath("money.num.~"))
	// Output:
	// <nil>
	// grammar Range: path "money.num.~": money is a list of matches, as it can capture more than once: index it, as money[0]
}

// Reading through a match that failed gives undef, and leaves the match
// undef.
func ExampleGrammar_Find_noMatch() {
	g := grammar.MustCompile(`
grammar Pay {
    token TOP { '£' <num> }
    token num { \d+ }
}`)
	m := g.Find("Salary negotiable")
	fmt.Println(m.At("num.~").Or("none"))
	fmt.Println(m.Defined())
	// Output:
	// none
	// false
}

// A list gives a rule its canonical value when nothing else in the rule
// matches text of its own, and a named capture the same.
func ExampleNewWordList_madeValues() {
	levels := grammar.NewWordList("levels", grammar.FoldCase()).Add("Senior", "Snr", "Sr")
	for _, body := range []string{
		`@levels`,
		`@levels <!before ':'>`,
		`@levels \s*`,
		`$<level>=@levels \s*`,
	} {
		g := grammar.MustCompile(`grammar Level { token TOP { `+body+` } }`, levels)
		m := g.Parse("snr")
		fmt.Printf("%-23s made %-7v level.made %v\n", body, m.At("made").Or("none"), m.At("level.made").Or("none"))
	}
	// Output:
	// @levels                 made Senior  level.made none
	// @levels <!before ':'>   made Senior  level.made none
	// @levels \s*             made none    level.made none
	// $<level>=@levels \s*    made none    level.made Senior
}

// What each option changes: whether a list of one phrase, which already
// ignores case, finds a match in a text without the option and with it.
func ExampleListOption_effects() {
	ing := func(phrase string) []string { return []string{strings.TrimSuffix(phrase, "e") + "ing"} }
	for _, row := range []struct {
		name, phrase, text string
		option             grammar.ListOption
	}{
		{"LooseSpacing", "front-end", "front – end", grammar.LooseSpacing()},
		{"JoinedSpacing", "front-end", "Frontend", grammar.JoinedSpacing()},
		{"Plurals", "secretary", "Secretaries", grammar.Plurals()},
		{"Forms", "manage", "Managing", grammar.Forms(ing)},
		{"WholeWords", "lead", "leadership", grammar.WholeWords()},
		{"ExactAcronyms", "IT", "make it work", grammar.ExactAcronyms()},
	} {
		found := func(opts ...grammar.ListOption) bool {
			list := grammar.NewWordList("list", opts...).Add(row.phrase)
			g := grammar.MustCompile(`grammar List { token TOP { @list } }`, list)
			return g.Find(row.text).Defined()
		}
		fmt.Printf("%-13s %-11q in %-14q %-5v %v\n", row.name, row.phrase, row.text,
			found(grammar.FoldCase()), found(grammar.FoldCase(), row.option))
	}
	// Output:
	// LooseSpacing  "front-end" in "front – end"  false true
	// JoinedSpacing "front-end" in "Frontend"     false true
	// Plurals       "secretary" in "Secretaries"  false true
	// Forms         "manage"    in "Managing"     false true
	// WholeWords    "lead"      in "leadership"   true  false
	// ExactAcronyms "IT"        in "make it work" true  false
}

// Where parents share a parent of their own, each comes before it: Weekly
// inherits Pay's unit, but Hourly's own is found first, though Weekly is
// written first.
func ExampleGrammar_Extend_sharedParent() {
	g := grammar.MustCompile(`
grammar Pay {
    token TOP  { '£' \d+ <each> <unit> }
    token each { ' per ' }
    token unit { year }
}
grammar Weekly is Pay { token each { ' a ' | ' per ' } }
grammar Hourly is Pay { token unit { hour } }
grammar Both is Weekly is Hourly { }`)
	for _, text := range []string{"£18 a hour", "£18 per year"} {
		fmt.Println(text, g.Parse(text).Defined())
	}
	// Output:
	// £18 a hour true
	// £18 per year false
}

// What a match holds: num matched once, tag can match more than once, so
// it's a list, though it matched nothing, and unit, which didn't match,
// isn't there.
func ExampleGrammar_Parse_whatAMatchHolds() {
	g := grammar.MustCompile(`
grammar Pay {
    token TOP  { <num> <unit>? <tag>* }
    token num  { \d+ }
    token unit { ' per ' [ hour | day ] }
    token tag  { ' ' <:Lu>+ }
}`)
	m := g.Parse("45")
	fmt.Println(m.Dump())
	fmt.Println(m.At("num.~"), m.At("unit.~").Or("no unit"))
	// Output:
	// {
	//   from => 0,
	//   num => {
	//     from => 0,
	//     to => 2,
	//     "~" => 45,
	//   },
	//   tag => [],
	//   to => 2,
	//   "~" => 45,
	// }
	// 45 no unit
}

// An é typed as e and an accent matches the é in the grammar, and counts
// as one character.
func ExampleGrammar_Find_accents() {
	g := grammar.MustCompile(`grammar Place { token TOP { café } }`)
	m := g.Find("Our cafe\u0301 is open")
	fmt.Println(m.At("~").Str() == "café", m.At("from"), m.At("to"))
	// Output:
	// true 4 8
}

// A bracket that's never closed is reported with where it opened.
func ExampleGrammar_ParseErr_missingBracket() {
	g := grammar.MustCompile(`
grammar Title {
    token TOP  { <name> [ '(' ~ ')' [ <tag>+ % ', ' ] ]? }
    token name { [ \w+ ' ' ]+ }
    token tag  { \w+ }
}`)
	_, err := g.ParseErr("Senior Engineer (Remote, FTC")
	fmt.Println(err)
	// Output:
	// grammar Title: line 1, column 29: expected ', ' or ')' to close '(' from line 1, column 17, found end of text
}

// A search reports the attempt that got furthest past where it started,
// and the first of any that got equally far.
func ExampleGrammar_FindErr_furthest() {
	g := grammar.MustCompile(`
grammar Range {
    token TOP   { <money> ' - ' <money> }
    token money { '£' \d+ }
}`)
	for _, text := range []string{"£45 or £46 - TBC", "£45 or £46", "Salary: competitive"} {
		_, err := g.FindErr(text)
		fmt.Println(err)
	}
	// Output:
	// grammar Range: line 1, column 14: expected <money>, found "TBC" (trying from line 1, column 8)
	// grammar Range: line 1, column 4: expected ' - ', found " or £46" (trying from line 1, column 1)
	// grammar Range: line 1, column 1: expected <money>, found "Salary: competitive" (trying from line 1, column 1)
}

// What Compile says of some common mistakes.
func ExampleCompile_mistakes() {
	for _, body := range []string{
		`token TOP { £ \d+ - £ \d+ }`,
		`token TOP { <amount> }`,
		`token TOP { \d+ ' per ' @units }`,
		`token TOP { <list> }; token list { <list>? ',' \w+ }`,
		`token TOP { ^* \d+ }`,
	} {
		_, err := grammar.Compile("grammar Pay { " + body + " }")
		fmt.Println(err)
	}
	// Output:
	// grammar: line 1, column 27: '£' must be quoted, as '£', or escaped, as \£
	// grammar Pay: rule TOP calls <amount>, which doesn't exist
	// grammar: line 1, column 45: no word list @units: pass it to Compile
	// grammar Pay: rule list is left-recursive: list → list calls itself again before matching any text
	// grammar: line 1, column 28: ^ matches no text, so it can't be repeated, as Raku says: "Can only quantify a construct that produces a match"
}

// A rule in a character class: the letters a postcode can end with are
// all but six.
func ExampleCompile_ruleInClass() {
	g := grammar.MustCompile(`
grammar Postcode {
    token TOP    { <:Lu> ** 1..2 \d ** 1..2 ' ' \d <[A..Z] - barred> ** 2 >> }
    token barred { <[CIKMOV]> }
}`)
	for _, m := range g.FindAll("Offices at LS1 4DY and M1 2OV.").Items() {
		fmt.Println(m.At("~"))
	}
	// Output:
	// LS1 4DY
}

// A variable set in a branch that fails goes back to what it was, so set
// it in every branch.
func ExampleGrammar_Parse_variableUndone() {
	salary := grammar.MustCompile(`
grammar Salary {
    token TOP { [ '£' :my $*PER = 'year'; <n> k || '£' <n> ] <per> }
    token n   { \d+ }
    token per { ' a ' $*PER }
}`)
	pay := grammar.MustCompile(`
grammar Pay {
    token TOP { [ '£' :my $*PER = 'year'; <n> k || '£' :my $*PER = 'day'; <n> ] <per> }
    token n   { \d+ }
    token per { ' a ' $*PER }
}`)
	for _, text := range []string{"£45k a year", "£300 a year", "£300 a day"} {
		fmt.Println(text, salary.Parse(text).Defined(), pay.Parse(text).Defined())
	}
	// Output:
	// £45k a year true true
	// £300 a year false false
	// £300 a day false true
}

// A rule that's too long for its row ends it with a →, and carries on after the
// next one. A ← is on the way back of a repeat.
func ExampleDiagramWidth_marks() {
	hours := grammar.MustCompile(`
grammar Hours {
    token TOP { <[0..9]>+ ' to ' <[0..9]>+ ' hours ' [ 'a' | 'per' ] ' week' }
}`)
	fmt.Print(hours.DiagramText(grammar.DiagramWidth(44)))
	// Output:
	// TOP
	// ●───┬─[0-9]─┬──" to "──┬─[0-9]─┬─→
	//     └───←───┘          └───←───┘
	//
	//   →─" hours "──┬─"a"───┬──" week"───●
	//                └─"per"─┘
}
