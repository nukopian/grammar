package grammar_test

// The recipes in docs/HOWTO.md, each shown there where its
// <!-- recipe: … --> marker is: TestHowtoRecipes keeps the guide in step
// with them, and go test runs each and checks what it prints.

import (
	"errors"
	"fmt"
	"os"
	"regexp"
	"strconv"
	"strings"
	"sync/atomic"
	"unicode"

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

// | takes the longest alternative, wherever it is in the list; || takes
// the first that matches, as a regex's | does.
func ExampleGrammar_FindAll_longestOrFirst() {
	longest := grammar.MustCompile(`
grammar Longest {
    token TOP { :i [ remote | 'remote first' | hybrid | 'on-site' ] }
}`)
	first := grammar.MustCompile(`
grammar First {
    token TOP { :i [ remote || 'remote first' || hybrid || 'on-site' ] }
}`)
	posting := "Remote first, with a hybrid option for on-site days."
	for _, g := range []*grammar.Grammar{longest, first} {
		var found []string
		for _, m := range g.FindAll(posting).All() {
			found = append(found, m.At("~").Str())
		}
		fmt.Printf("%s: %q\n", g.Name(), found)
	}
	// Output:
	// Longest: ["Remote first" "hybrid" "on-site"]
	// First: ["Remote" "hybrid" "on-site"]
}

// In a rule, a space ends what | compares, so phrases that start with the
// same word tie, and the first written is tried first. Quoted, each is
// compared whole.
func ExampleGrammar_Find_phrasesInARule() {
	words := grammar.MustCompile(`
grammar Words {
    rule TOP { :i [ sales assistant | sales assistant manager ] }
}`)
	quoted := grammar.MustCompile(`
grammar Quoted {
    rule TOP { :i [ 'sales assistant' | 'sales assistant manager' ] }
}`)
	posting := "Sales Assistant Manager, Leeds"
	for _, g := range []*grammar.Grammar{words, quoted} {
		fmt.Printf("%s: %q\n", g.Name(), g.Find(posting).At("~").Str())
	}
	// Output:
	// Words: "Sales Assistant "
	// Quoted: "Sales Assistant Manager"
}

// A character class matches one character from a set; a Unicode property
// matches one of a kind, such as any currency symbol.
func ExampleGrammar_FindAll_characterClasses() {
	g := grammar.MustCompile(`
grammar DayRate {
    token TOP { <:Sc> \s? \d+ [ '.' \d ** 2 ]? }
}`)
	var found []string
	for _, m := range g.FindAll("Day rate: £450, €500 or $520.50, depending on the client.").All() {
		found = append(found, m.At("~").Str())
	}
	fmt.Printf("%q\n", found)
	// Output:
	// ["£450" "€500" "$520.50"]
}

// x+ % sep matches one or more x with sep between them, so a list's
// commas and "and"s need no special case for the first item or the last.
func ExampleGrammar_Find_separatedList() {
	g := grammar.MustCompile(`
grammar Skills {
    token TOP   { 'Skills:' \s* <skill>+ % [ \s* [ ',' | and ] \s* ] }
    token skill { <:L>+ <[+#]>* }
}`)
	m := g.Find("Senior SWE. Skills: Go, Raku, C++, C# and SQL. Nice to have: Rust.")
	var skills []string
	for _, skill := range m.At("skill").AV().All() {
		skills = append(skills, skill.At("~").Str())
	}
	fmt.Printf("%q\n", skills)
	// Output:
	// ["Go" "Raku" "C++" "C#" "SQL"]
}

// << and >> match where a word starts and ends, so Java isn't found in
// JavaScript; ^^ matches at the start of each line.
func ExampleGrammar_FindAll_wordsAndLines() {
	java := grammar.MustCompile(`grammar Java { token TOP { << Java >> } }`)
	fmt.Println(java.FindAll("Java and JavaScript, not Javanese; Java.").Length())

	heading := grammar.MustCompile(`
grammar Heading {
    token TOP     { ^^ \h* <heading> ':' }
    token heading { <:Lu> <-[:\n]>* }
}`)
	description := "About us: we hire.\nRequirements: Go, SQL.\nNice to have: Raku: any.\n  Benefits: lots."
	var headings []string
	for _, m := range heading.FindAll(description).All() {
		headings = append(headings, m.At("heading.~").Str())
	}
	fmt.Printf("%q\n", headings)
	// Output:
	// 2
	// ["About us" "Requirements" "Nice to have" "Benefits"]
}

// <!before …> fails when what follows matches, without matching it, so a
// figure followed by "bonus" isn't pay; <?after …> succeeds only when
// what comes just before matches.
func ExampleGrammar_FindAll_lookarounds() {
	pay := grammar.MustCompile(`
grammar Pay {
    token TOP { '£' \d+ <[kK]>? <!before \s* bonus> }
}`)
	upTo := grammar.MustCompile(`
grammar UpTo {
    token TOP { <?after :i 'up to ' > '£' \d+ k? }
}`)
	for _, c := range []struct {
		g    *grammar.Grammar
		text string
	}{
		{pay, "£45k basic, plus a £5k bonus, and £2k relocation."},
		{upTo, "From £40k, up to £60k for the right person. Up to £5k bonus."},
	} {
		var found []string
		for _, m := range c.g.FindAll(c.text).All() {
			found = append(found, m.At("~").Str())
		}
		fmt.Printf("%s: %q\n", c.g.Name(), found)
	}
	// Output:
	// Pay: ["£45k" "£2k"]
	// UpTo: ["£60k" "£5k"]
}

// '(' ~ ')' x matches x between brackets, the pair written together so it
// reads as one.
func ExampleGrammar_FindAll_brackets() {
	g := grammar.MustCompile(`
grammar Arrangement {
    token TOP  { '(' ~ ')' <mode> }
    token mode { :i [ remote | hybrid | 'on-site' ] }
}`)
	var modes []string
	for _, m := range g.FindAll("Senior SWE (Hybrid) - London (on-site) (full-time)").All() {
		modes = append(modes, m.At("mode.~").Str())
	}
	fmt.Printf("%q\n", modes)
	// Output:
	// ["Hybrid" "on-site"]
}

// ( … ) captures by position, as 0, 1, 2 and on, and $<end>=( … ) by name,
// each with captures of its own inside.
func ExampleGrammar_FindAll_hours() {
	g := grammar.MustCompile(`
grammar Hours {
    token TOP { (\d+) [ ':' (\d\d) ]? \s* (<[ap]>m) \s* [ '-' | '–' | to ] \s*
                $<end>=( (\d+) [ ':' (\d\d) ]? \s* (<[ap]>m) ) }
}`)
	// clock reads a time from its three captures, the minutes left out
	// when they're "00", which reads as undef when it's missing.
	clock := func(t *scalar.SV) string {
		return t.At("0.~").Str() + ":" + t.At("1.~").Or("00").Str() + t.At("2.~").Str()
	}
	for _, m := range g.FindAll("Hours: 9am - 5:30pm, Fridays 8:30am to 4pm.").All() {
		fmt.Println(clock(m), "to", clock(m.At("end")))
	}
	// Output:
	// 9:00am to 5:30pm
	// 8:30am to 4:00pm
}

// $<q> matches again exactly what the capture q matched, so a title
// opened with one kind of quote must close with the same.
func ExampleGrammar_FindAll_backreference() {
	g := grammar.MustCompile(`
grammar Quoted {
    token TOP { $<q>=<['"]> $<title>=[ <-['"]>+ ] $<q> }
}`)
	var titles []string
	for _, m := range g.FindAll(`Role: "Data Engineer", or 'Analyst" (quotes that don't pair).`).All() {
		titles = append(titles, m.At("title.~").Str())
	}
	fmt.Printf("%q\n", titles)
	// Output:
	// ["Data Engineer"]
}

// <min=amount> captures the rule as min, and as amount too, as Raku does;
// <min=.amount> captures it as min only, so the match holds what you
// named and nothing else.
func ExampleGrammar_Parse_aliases() {
	both := grammar.MustCompile(`
grammar Both {
    token TOP    { <min=amount> \s* '-' \s* <max=amount> }
    token amount { \d+ }
}`)
	only := grammar.MustCompile(`
grammar Only {
    token TOP    { <min=.amount> \s* '-' \s* <max=.amount> }
    token amount { \d+ }
}`)
	for _, g := range []*grammar.Grammar{both, only} {
		m := g.Parse("30 - 40")
		fmt.Println(g.Name(), m.At("min.~"), m.At("max.~"), m.At("amount").Defined())
	}
	// Output:
	// Both 30 40 true
	// Only 30 40 false
}

// A token never gives back what one of its parts matched; a regex does,
// so \w+ can give back "ing" for 'ing' to match. :r, or a possessive
// \w+:, stops a regex giving back, where you know it needn't.
func ExampleGrammar_FindAll_backtracking() {
	text := "Engineering and testing"
	for _, src := range []string{
		`grammar Token   { token TOP { \w+ 'ing' } }`,
		`grammar Regex   { regex TOP { \w+ 'ing' } }`,
		`grammar Ratchet { regex TOP { :r \w+ 'ing' } }`,
		`grammar Keep    { regex TOP { \w+: 'ing' } }`,
	} {
		g := grammar.MustCompile(src)
		var found []string
		for _, m := range g.FindAll(text).All() {
			found = append(found, m.At("~").Str())
		}
		fmt.Printf("%s: %q\n", g.Name(), found)
	}
	// Output:
	// Token: []
	// Regex: ["Engineering" "testing"]
	// Ratchet: []
	// Keep: []
}

// In a rule, a space between two parts matches any spaces in the text, as
// :s does in a token: spaces in the grammar mean spaces in the text.
func ExampleGrammar_FindAll_significantSpaces() {
	text := "£40k per   annum, £30k perannum, £35k PER ANNUM"
	for _, src := range []string{
		`grammar Rule  { rule TOP { per annum } }`,
		`grammar Token { token TOP { :i :s per annum } }`,
	} {
		g := grammar.MustCompile(src)
		var found []string
		for _, m := range g.FindAll(text).All() {
			found = append(found, m.At("~").Str())
		}
		fmt.Printf("%s: %q\n", g.Name(), found)
	}
	// Output:
	// Rule: ["per   annum"]
	// Token: ["per   annum" "PER ANNUM"]
}

// x ** 1..2 matches x once or twice; ^ and $ match only at the start and
// end of the text, so the same rule both finds a postcode in a sentence
// and checks that a form's field is one, and nothing else.
func ExampleGrammar_FindAll_postcodes() {
	find := grammar.MustCompile(`
grammar Postcode {
    token TOP { <[A..Z]> ** 1..2 \d <[A..Z\d]>? \s \d <[A..Z]> ** 2 }
}`)
	var found []string
	for _, m := range find.FindAll("Offices: EC1A 1BB (Old Street) and SW1A 2AA.").All() {
		found = append(found, m.At("~").Str())
	}
	fmt.Printf("%q\n", found)

	field := grammar.MustCompile(`
grammar Field is Postcode {
    token TOP { ^ <postcode> $ }
    token postcode { <[A..Z]> ** 1..2 \d <[A..Z\d]>? \s \d <[A..Z]> ** 2 }
}`, find)
	for _, input := range []string{"EC1A 1BB", "EC1A 1BB (Old Street)"} {
		fmt.Printf("%q %v\n", input, field.Find(input).Defined())
	}
	// Output:
	// ["EC1A 1BB" "SW1A 2AA"]
	// "EC1A 1BB" true
	// "EC1A 1BB (Old Street)" false
}

// x+ %% ',' is x+ % ',' with a separator allowed at the end too, as a
// list typed by hand often has.
func ExampleGrammar_Parse_trailingSeparator() {
	strict := grammar.MustCompile(`grammar Strict { token TOP { <tag>+ % [ ',' \s* ] }; token tag { \w+ } }`)
	loose := grammar.MustCompile(`grammar Loose { token TOP { <tag>+ %% [ ',' \s* ] }; token tag { \w+ } }`)
	for _, g := range []*grammar.Grammar{strict, loose} {
		m := g.Parse("go, raku, sql,") // Parse matches the whole text, or nothing
		var tags []string
		for _, tag := range m.At("tag").AV().All() {
			tags = append(tags, tag.At("~").Str())
		}
		fmt.Printf("%s: %v %q\n", g.Name(), m.Defined(), tags)
	}
	// Output:
	// Strict: false []
	// Loose: true ["go" "raku" "sql"]
}

// A ! after a repeat lets it give back what it took, if what follows needs it, even
// in a token.
func ExampleGrammar_Parse_givingBack() {
	for _, src := range []string{
		`grammar Keeps { token TOP { <title> }; token title { [ \w+ ' ' ]* $<role>=[ \w+ ] ' '? manager } }`,
		`grammar Gives { token TOP { <title> }; token title { [ \w+ ' ' ]*! $<role>=[ \w+ ] ' '? manager } }`,
	} {
		g := grammar.MustCompile(src)
		m := g.Parse("senior regional sales manager")
		fmt.Printf("%s: %v %q\n", g.Name(), m.Defined(), m.At("title.role.~").Str())
	}
	// Output:
	// Keeps: false ""
	// Gives: true "sales"
}

// .* matches as much as it can, and gives back only what it must; .*?
// matches as little as it can, so it stops at the first </b>, not the
// last.
func ExampleGrammar_FindAll_frugal() {
	text := "<b>Salary</b>: £40k. <b>Hours</b>: 37.5"
	for _, src := range []string{
		`grammar Greedy { regex TOP { '<b>' .* '</b>' } }`,
		`grammar Frugal { regex TOP { '<b>' .*? '</b>' } }`,
	} {
		g := grammar.MustCompile(src)
		var found []string
		for _, m := range g.FindAll(text).All() {
			found = append(found, m.At("~").Str())
		}
		fmt.Printf("%s: %q\n", g.Name(), found)
	}
	// Output:
	// Greedy: ["<b>Salary</b>: £40k. <b>Hours</b>"]
	// Frugal: ["<b>Salary</b>" "<b>Hours</b>"]
}

// x && y matches only text that x and y both match, all of it, so each
// condition is written on its own: here, capitals and digits, with at
// least one digit and at least one capital.
func ExampleGrammar_FindAll_conjunction() {
	g := grammar.MustCompile(`
grammar Reference {
    regex TOP { << [ <[A..Z0..9]>+ && .*? \d .* && .*? <[A..Z]> .* ] >> }
}`)
	var found []string
	for _, m := range g.FindAll("Quote ref JR104523 when you apply, ASAP, before 2027.").All() {
		found = append(found, m.At("~").Str())
	}
	fmt.Printf("%q\n", found)
	// Output:
	// ["JR104523"]
}

// <?> always matches, matching no text, so $<per>=[ <?> ] after || is a
// capture that's always there, empty when the text gave none.
func ExampleGrammar_FindAll_emptyCapture() {
	g := grammar.MustCompile(`
grammar Rate {
    token TOP { '£' $<amount>=[ \d+ ] [ \s* $<per>=[ :i per \s+ [ hour | day ] ] || $<per>=[ <?> ] ] }
}`)
	for _, m := range g.FindAll("£18 per hour, £150 a shift, £400 per day").All() {
		fmt.Printf("%s %q\n", m.At("amount.~"), m.At("per.~").Str())
	}
	// Output:
	// 18 "per hour"
	// 150 ""
	// 400 "per day"
}

// A word list matches the longest of its phrases that the text holds, and
// its rule's made value is the phrase's canonical value, so the many ways
// a posting says where you'll work come back as three.
func ExampleNewWordList_workplace() {
	where := grammar.NewWordList("where", grammar.FoldCase()).
		Add("Remote", "fully remote", "work from home", "WFH").
		Add("Hybrid", "flexible working").
		AddAs("On-site", "office-based", "in the office")
	g := grammar.MustCompile(`
grammar Workplace {
    token TOP   { <where> }
    token where { << @where >> }
}`, where)
	var found []string
	for _, m := range g.FindAll("Fully remote or WFH; hybrid also fine. Office-based roles: none. On-site? No.").All() {
		found = append(found, m.At("where.made").Str())
	}
	fmt.Printf("%q\n", found)
	// Output:
	// ["Remote" "Remote" "Hybrid" "On-site"]
}

// With Forms, a list matches the other forms of its phrases that a function
// gives, so "visiting clients" is found, and means "visit clients", though
// only the latter was added. The function is given the whole phrase, and
// here changes its first word, the verb.
func ExampleForms_duties() {
	forms := func(phrase string) []string {
		verb, rest, _ := strings.Cut(phrase, " ")
		return []string{
			verb + "s " + rest, // "visits clients"
			strings.TrimSuffix(verb, "e") + "ing " + rest, // "visiting clients", "managing staff"
		}
	}
	duties := grammar.NewWordList("duties", grammar.FoldCase(), grammar.WholeWords(), grammar.Forms(forms)).
		Add("visit clients", "visit").
		Add("manage staff", "manage a team")
	g := grammar.MustCompile(`grammar Duties { token TOP { @duties } }`, duties)
	text := "You'll be visiting clients at home and managing a team. The role manages staff in Leeds, and visits Hull."
	found, err := grammar.ToAll[string](g.FindAll(text))
	fmt.Printf("%q %v\n", found, err)
	// Output:
	// ["visit clients" "manage staff" "manage staff" "visit clients"] <nil>
}

// <@name> matches the longest match of any of a pattern list's patterns,
// so patterns kept outside the grammar, in a file or a table, can join
// it.
func ExampleMustPatternList_hours() {
	hours := grammar.MustPatternList("hours",
		`\d+ [ '.' \d+ ]? \s* :i [ hours? | hrs ]`,
		`:i [ full | part ] \- time`,
	)
	g := grammar.MustCompile(`grammar Hours { token TOP { <@hours> } }`, hours)
	var found []string
	for _, m := range g.FindAll("37.5 hours a week, full-time; 4 hrs on call. Part-time considered.").All() {
		found = append(found, m.At("~").Str())
	}
	fmt.Printf("%q\n", found)
	// Output:
	// ["37.5 hours" "full-time" "4 hrs" "Part-time"]
}

// <?{ name($/) }> calls a Go function in the middle of the parse, with
// the match so far, and goes on only if it says yes: here, only if a
// range runs upwards. A range that doesn't is left as two figures.
func ExampleAssertion_orderedRange() {
	num := func(m *scalar.SV) float64 { return m.At("~").S(`,`, "", "gr").Num() }
	ordered := grammar.Assertion("ordered", func(m *scalar.SV) bool {
		return num(m.At("min")) <= num(m.At("max"))
	}, "min", "max")
	g := grammar.MustCompile(`
grammar Band {
    token TOP { '£' <min=num> [ \s* '–' \s* '£' <max=num> <?{ ordered($/) }> ]? }
    token num { \d ** 1..3 [ ',' \d ** 3 ]* }
}`, ordered)
	var found []string
	for _, m := range g.FindAll("Band 5: £28,407 – £34,581. Band 6 (a typo): £43,742 – £35,392.").All() {
		found = append(found, m.At("~").Str())
	}
	fmt.Printf("%q\n", found)
	// Output:
	// ["£28,407 – £34,581" "£43,742" "£35,392"]
}

// Values reduces a match to plain data: each capture to its made value,
// if it has one, or else to its captures, or else to its text. To fills a
// struct from the same, and says ErrNoMatch when there was no match.
func ExampleTo_title() {
	g := grammar.MustCompile(`
grammar Title {
    token TOP         { <seniority>? \s* <role> [ \s* '(' ~ ')' [ [ <arrangement> | <contract> ]+ % [ ',' \s* ] ] ]? }
    token seniority   { :i [ senior | junior | lead | principal ] }
    token role        { <:Lu> \w* [ \s+ <:Lu> \w* ]* }
    token arrangement { :i [ remote | hybrid | 'on-site' ] }
    token contract    { :i [ contract | permanent | 'fixed-term' ] }
}`)
	m := g.Parse("Senior Data Engineer (Contract, Remote)")
	fmt.Println(grammar.Values(m).Dump())

	type Title struct {
		Seniority, Role       string
		Arrangement, Contract []string // inside a repeat, so lists
	}
	for _, text := range []string{"Senior Data Engineer (Contract, Remote)", "Data Engineer", "data engineer wanted!"} {
		t, err := grammar.To[Title](g.Parse(text))
		fmt.Printf("%+v %v %v\n", t, err, errors.Is(err, grammar.ErrNoMatch))
	}
	// Output:
	// {
	//   arrangement => [
	//     "Remote",
	//   ],
	//   contract => [
	//     "Contract",
	//   ],
	//   role => "Data Engineer",
	//   seniority => "Senior",
	// }
	// {Seniority:Senior Role:Data Engineer Arrangement:[Remote] Contract:[Contract]} <nil> false
	// {Seniority: Role:Data Engineer Arrangement:[] Contract:[]} <nil> false
	// {Seniority: Role: Arrangement:[] Contract:[]} grammar: no match true
}

// The tour's pay grammar read as plain Go values: ParseNative gives a
// Match, and each action is given one. What an action returns is the
// match's Made, just as it returned it.
func ExampleGrammar_ParseNative_pay() {
	pay := grammar.MustCompile(`
grammar Pay {
    token TOP    { <min=money> [ <.sep> <max=money> ]? <period>? }
    token money  { '£' \s? <amount> }
    token amount { <num> [ $<k>=[:i k] ]? }
    token num    { \d ** 1..3 [ ',' \d ** 3 ]* [ '.' \d+ ]? }
    token sep    { \s* [ '-' | '–' | to ] \s* }
    token period { :i \s* [ 'p.a.' | pa | per \s+ [ annum | year | hour | day ] ] }
}`)
	acts := grammar.Actions(map[string]func(grammar.Match) any{
		"amount": func(m grammar.Match) any {
			n, _ := strconv.ParseFloat(strings.ReplaceAll(m.Get("num").Text(), ",", ""), 64)
			if m.Get("k").Defined() {
				n *= 1000 // "45k" is 45000
			}
			return n
		},
		"money": func(m grammar.Match) any { return m.Get("amount").Made() },
	})

	for _, text := range []string{"£45k – £55,000 per annum", "£18.50 per hour", "negotiable"} {
		m := pay.ParseNative(text, acts)
		if !m.Defined() {
			fmt.Printf("%q isn't pay\n", text)
			continue
		}
		least, _ := m.Get("min").Made().(float64)
		most, ok := m.Get("max").Made().(float64)
		fmt.Println(least, most, ok, strings.TrimSpace(m.Get("period").Text()))
	}
	// Output:
	// 45000 55000 true per annum
	// 18.5 0 false per hour
	// "negotiable" isn't pay
}

// Everything a Match gives: its text and place, its captures by name, by
// list and in order, and the match as scalar data, when that's wanted.
func ExampleMatch_reading() {
	g := grammar.MustCompile(`
grammar Skills {
    token TOP   { Skills ':' \s* <skill>+ % [ ',' \s* ] }
    token skill { <name> [ \s* '(' <years> ' years)' ]? }
    token name  { <:L> <[\w+#]>* }
    token years { \d+ }
}`)
	text := "Python shop. Skills: Go (3 years), C++, SQL (5 years). Apply now."
	m := g.FindNative(text)
	fmt.Println(m, m.From(), m.To()) // a match prints as its text

	for _, skill := range m.All("skill") {
		fmt.Printf("%s: %q\n", skill.Get("name"), skill.Get("years").Text())
	}
	for name, c := range m.Get("skill").Caps() { // Get gives the first skill
		fmt.Println(name + "=" + c.String())
	}
	fmt.Println(m.Scalar().At("skill[2].years.~"))
	asText, _ := m.Get("skill").MarshalText() // as JSON has it
	fmt.Println(string(asText))

	skill := grammar.Rule("skill")
	fmt.Println(len(g.FindAllNative("Go, C++ (2 years)", skill)), g.SubparseNative("Go (3 years) and more", skill))
	// Output:
	// Skills: Go (3 years), C++, SQL (5 years) 13 53
	// Go: "3"
	// C++: ""
	// SQL: "5"
	// name=Go
	// years=3
	// 5
	// Go (3 years)
	// 2 Go (3 years)
}

// A native match read by path, as Parse's is, with a default for what may be
// missing, and a pointer for a struct that has to tell missing from empty.
func ExampleMatch_At_paths() {
	pay := grammar.MustCompile(`
grammar Pay {
    token TOP    { <range> [ ' per ' <unit> ]? }
    token range  { <min=amount> [ ' - ' <max=amount> ]? }
    token amount { '£' \d+ [ ',' \d ** 3 ]* }
    token unit   { hour | day | year }
}`)
	type Range struct {
		Min string  `json:"min"`
		Max *string `json:"max"` // nil if there's no max
	}
	for _, text := range []string{"£45,000 - £55,000 per year", "£600"} {
		m := pay.ParseNative(text)
		fmt.Println(m.At("range.min.~"), m.At("range.max.~").Or("no max"), m.Get("unit").TextOr("no unit"))

		r, err := grammar.ToNative[Range](m.Get("range"))
		fmt.Println(r.Min, r.Max != nil, err)
	}
	// Output:
	// £45,000 £55,000 year
	// £45,000 true <nil>
	// £600 no max no unit
	// £600 false <nil>
}

// A native match's chunks: the money in a posting's line in bold, and the
// rest of the text as it was. A piece of text between captures is a Match
// too, so it's read as they are, and knows its place.
func ExampleMatch_Chunks() {
	g := grammar.MustCompile(`
grammar Line {
    token TOP   { [ <money> || . ]+ }
    token money { '£' \d+ [ ',' \d ** 3 ]* }
}`)
	m := g.ParseNative("Pays £45,000 to £55,000, plus £500 for a referral.")
	var bold strings.Builder
	for name, c := range m.Chunks() {
		if name == "~" { // the text between captures
			bold.WriteString(c.Text())
			continue
		}
		bold.WriteString("**" + c.Text() + "**")
	}
	fmt.Println(bold.String())
	// Output:
	// Pays **£45,000** to **£55,000**, plus **£500** for a referral.
}

// Checks given a Match: pay needs a currency or a period, and hours are
// at most the limit passed for each, which comes as text.
func ExampleAssertion_native() {
	pay := grammar.Assertion("pay", func(m grammar.Match) bool {
		return m.Get("cur").Defined() || m.Get("per").Defined()
	})
	atMost := grammar.Assertion("atMost", func(m grammar.Match, args ...string) bool {
		n, _ := strconv.Atoi(m.Get("num").Text())
		limit, _ := strconv.Atoi(args[0])
		return n <= limit
	})
	g := grammar.MustCompile(`
grammar Facts {
    token TOP   { <pay> | <hours> }
    token pay   { <!after \d> <cur>? <num> <per>? <?{ pay($/) }> }
    token hours { <!after \d> <num> ' hours a ' [ day <?{ atMost($/, 24) }> | week <?{ atMost($/, 168) }> ] }
    token cur   { '£' }
    token num   { \d+ }
    token per   { ' per ' [ hour | day ] }
}`, pay, atMost)
	for _, m := range g.FindAllNative("Ref 20417: £450, or 60 per hour. 8 hours a day, not 48 hours a day.") {
		fmt.Println(m)
	}
	// Output:
	// £450
	// 60 per hour
	// 8 hours a day
}

// The same kind of check in a grammar built in Go, where each is a node.
func ExampleAssert_native() {
	ordered := func(m grammar.Match) bool { return len(m.Get("min").Text()) <= len(m.Get("max").Text()) }
	same := func(m grammar.Match) bool { return m.Get("min").Text() == m.Get("max").Text() }
	longer := func(m grammar.Match, args ...string) bool {
		n, _ := strconv.Atoi(args[0])
		return len(m.Get("max").Text()) > n
	}
	g := grammar.New("Range").
		Token("TOP", grammar.Seq(
			grammar.Alias("min", "num"), grammar.Lit("-"), grammar.Alias("max", "num"),
			grammar.Assert("ordered", ordered),
			grammar.AssertNot("same", same),
			grammar.AssertWith("longer", longer, 1),
			grammar.AssertNotWith("longer", longer, 6))).
		Token("num", grammar.Plus(grammar.Digit))
	for _, text := range []string{"30000-40000", "40-40", "300-40", "1-5", "30000-4000000"} {
		fmt.Println(text, g.ParseNative(text).Defined())
	}
	// Output:
	// 30000-40000 true
	// 40-40 false
	// 300-40 false
	// 1-5 false
	// 30000-4000000 false
}

// The native calls that say why there's no match, with the errors ParseErr
// and FindErr give, and Split's pieces as strings.
func ExampleGrammar_ParseErrNative_why() {
	pay := grammar.MustCompile(`
grammar Pay {
    token TOP    { <amount> ' per ' <unit> }
    token amount { '£' \d+ [ ',' \d ** 3 ]* }
    token unit   { hour | day | year }
}`)
	for _, text := range []string{"£45,000 per year", "£450 per shift"} {
		m, err := pay.ParseErrNative(text)
		if err != nil {
			fmt.Println(err)
			continue
		}
		fmt.Println(m.Get("amount"), "a", m.Get("unit"))
	}

	line := "Nights £21 per hour, days £18 per hour."
	all, err := pay.FindAllErrNative(line)
	fmt.Println(len(all), err)
	_, err = pay.FindErrNative("Nights £21 or more")
	fmt.Println(err)
	_, err = pay.SubparseErrNative(line) // Subparse must match from the start
	fmt.Println(err)

	fmt.Printf("%q\n", pay.SplitNative(line))
	// Output:
	// £45,000 a year
	// grammar Pay: line 1, column 10: expected <unit>, found "shift"
	// 2 <nil>
	// grammar Pay: line 1, column 11: expected ',' or ' per ', found " or more" (trying from line 1, column 8)
	// grammar Pay: line 1, column 1: expected <amount>, found "Nights £21 per hour,"
	// ["Nights " "£21 per hour" ", days " "£18 per hour" "."]
}

// A grammar declared native: every call gives plain Go values, with nothing in
// its name to say so.
func ExampleGrammar_Native_declared() {
	hours := grammar.MustCompile(`
grammar Hours {
    token TOP   { <n> ' hours' [ ' per ' <per> ]? }
    token n     { \d+ [ '.' \d+ ]? }
    token per   { day | week }
}`).Native()

	type Hours struct {
		N   float64 `json:"n"`
		Per string  `json:"per"`
	}
	text := "Days are 37.5 hours per week, and nights 12 hours."
	m := hours.Find(text) // a Match
	fmt.Println(m.Get("n"), m.At("per.~").Or("no period"))

	all, err := grammar.ToAll[Hours](hours.FindAll(text))
	fmt.Println(all, err)
	one, err := grammar.To[Hours](hours.Parse("8 hours per day"))
	fmt.Println(one, err)

	_, err = hours.ParseErr("8 hours per shift")
	fmt.Println(err)
	// Output:
	// 37.5 week
	// [{37.5 week} {12 }] <nil>
	// {8 day} <nil>
	// grammar Hours: line 1, column 13: expected <per>, found "shift"
}

// The same grammar either way: a call can say which match it gives, whichever
// kind of grammar it's called on.
func ExampleGrammar_ParseScalar_either() {
	ordinary := grammar.MustCompile(`
grammar Skill {
    token TOP   { <name> ' (' <years> ')' }
    token name  { <:L>+ }
    token years { \d+ }
}`)
	native := ordinary.Native()

	text := "Go (3), SQL (5)"
	fmt.Println(ordinary.Subparse(text).At("name.~"), native.Subparse(text).Get("name"))
	fmt.Println(native.SubparseScalar(text).At("name.~"), ordinary.SubparseNative(text).Get("name"))

	for _, m := range native.FindAllScalar(text).All() { // scalar data, from a native grammar
		fmt.Println(m.At("name.~"), m.At("years.~").Int()+1)
	}
	fmt.Println(native.FindScalar(text).At("years.~"), native.ParseScalar(text).Defined())
	fmt.Println(native.Split(text)[1], native.SplitScalar(text).Get(1)) // a string, and a scalar

	// The calls that say why give the same reason either way.
	_, why := native.FindErr("Go")
	_, whyScalar := native.FindErrScalar("Go")
	fmt.Println(why, whyScalar.Error() == why.Error())
	_, why = native.SubparseErr("Go")
	_, whyScalar = native.SubparseErrScalar("Go")
	fmt.Println(why, whyScalar.Error() == why.Error())
	_, whyScalar = native.ParseErrScalar("Go")
	fmt.Println(whyScalar)
	none, err := native.FindAllErr("Go")
	noneScalar, errScalar := native.FindAllErrScalar("Go")
	fmt.Println(len(none), err != nil, noneScalar.Length(), errScalar != nil)
	// Output:
	// Go Go
	// Go Go
	// Go 4
	// SQL 6
	// 3 false
	// Go (3) Go (3)
	// grammar Skill: line 1, column 3: expected ' (', found end of text (trying from line 1, column 1) true
	// grammar Skill: line 1, column 3: expected ' (', found end of text true
	// grammar Skill: line 1, column 3: expected ' (', found end of text
	// 0 true 0 true
}

// ToAll is To for every match FindAll found. A capture by position, such
// as ( … )'s 0, fills the field whose json tag names it.
func ExampleToAll_bands() {
	g := grammar.MustCompile(`
grammar Band {
    token TOP { :i band \s* (\d) [ $<half>=[ <[ab]> ] ]? }
}`)
	type Band struct {
		Number int `json:"0"`
		Half   string
	}
	bands, err := grammar.ToAll[Band](g.FindAll("Roles at Band 5, Band 6 and band 8a."))
	fmt.Printf("%+v %v\n", bands, err)
	// Output:
	// [{Number:5 Half:} {Number:6 Half:} {Number:8 Half:a}] <nil>
}

// A match is a hash, which keeps each name's matches in order, but not
// the order of different names. Caps gives the captures in the order the
// text has them, and Chunks the text between them too, so the chunks
// rebuild the text.
func ExampleCaps_title() {
	g := grammar.MustCompile(`
grammar Title {
    token TOP         { <seniority>? \s* <role> [ \s* '(' ~ ')' [ [ <arrangement> | <contract> ]+ % [ ',' \s* ] ] ]? }
    token seniority   { :i [ senior | junior | lead | principal ] }
    token role        { <:Lu> \w* [ \s+ <:Lu> \w* ]* }
    token arrangement { :i [ remote | hybrid | 'on-site' ] }
    token contract    { :i [ contract | permanent | 'fixed-term' ] }
}`)
	m := g.Parse("Senior Data Engineer (Contract, Remote)")
	var caps []string
	for name, c := range grammar.Caps(m) {
		caps = append(caps, fmt.Sprintf("%s=%q", name, c.At("~").Str()))
	}
	fmt.Println(strings.Join(caps, " "))

	var marked strings.Builder
	for name, c := range grammar.Chunks(m) {
		if name == "~" { // the text between captures
			marked.WriteString(c.Str())
			continue
		}
		fmt.Fprintf(&marked, "<%s>%s</%s>", name, c.At("~").Str(), name)
	}
	fmt.Println(marked.String())
	// Output:
	// seniority="Senior" role="Data Engineer" contract="Contract" arrangement="Remote"
	// <seniority>Senior</seniority> <role>Data Engineer</role> (<contract>Contract</contract>, <arrangement>Remote</arrangement>)
}

// At reads a match by a path of names, with a number for one match of a
// list; Or gives a value in place of one that's missing. Subparse
// matches from the start of the text, without having to reach the end.
func ExampleGrammar_Subparse_reading() {
	g := grammar.MustCompile(`
grammar Skills {
    token TOP   { 'Skills:' \s* <skill>+ % [ \s* [ ',' | and ] \s* ] }
    token skill { <:L>+ <[+#]>* }
}`)
	text := "Skills: Go, Raku and SQL. Nice to have: Rust."
	m := g.Subparse(text)
	fmt.Println(m.At("~"))
	fmt.Println(m.At("skill.0.~"), m.At("skill.2.~"), m.At("skill.5.~").Or("(no sixth)"))
	fmt.Println(g.Parse(text).Defined()) // Parse must match the whole text
	// Output:
	// Skills: Go, Raku and SQL
	// Go SQL (no sixth)
	// false
}

// A list can't be added to while a search is using it. So a program that
// learns new synonyms as it runs builds a new list and a new grammar, and
// swaps the grammar in for the old one in a single step.
func ExampleNewWordList_changing() {
	var current atomic.Pointer[grammar.Grammar]

	// refresh takes in the rules as the synonym store has them now.
	refresh := func(rules string) error {
		roles := grammar.NewWordList("roles", grammar.FoldCase())
		if err := roles.AddRules(rules); err != nil {
			return err
		}
		g, err := grammar.Compile(`
grammar Advert {
    token TOP  { << <role> >> }
    token role { @roles }
}`, roles)
		if err != nil {
			return err
		}
		current.Store(g)
		return nil
	}
	// role is what any number of goroutines can call, at any time.
	role := func(text string) string {
		return current.Load().Find(text).At("role.made").Str()
	}

	const advert = "We need an ETL developer in Leeds."
	for _, rules := range []string{
		"Data Engineer, Data Developer",
		"Data Engineer, Data Developer, ETL Developer",
		"Data Engineer =>",
	} {
		if err := refresh(rules); err != nil {
			fmt.Println(err)
		}
		fmt.Printf("%q\n", role(advert))
	}
	// Output:
	// ""
	// "Data Engineer"
	// grammar: synonym rule "Data Engineer =>" has nothing after =>
	// "Data Engineer"
}

// WordLists makes a word list of each set of synonym rules, in the format
// Elasticsearch and Solr use, so the lists can live wherever your
// synonyms are kept rather than in code.
func ExampleWordLists_rates() {
	// as they might come from a synonym store, one set of rules per list
	stored := map[string]string{
		"units":     "Year, annum, pa, p.a.\nWeek, wk, pw\nHour, hr, ph",
		"seniority": "Senior, Snr, Sr\nJunior, Jnr, Jr",
	}
	uses, err := grammar.WordLists(stored, grammar.FoldCase())
	if err != nil {
		fmt.Println(err)
		return
	}
	g, err := grammar.Compile(`
grammar Rate {
    token TOP  { '£' $<amount>=[ \d+ ] \s* [ per | a | '/' ]? \s* <unit> }
    token unit { @units }
}`, uses...)
	if err != nil {
		fmt.Println(err)
		return
	}
	for _, text := range []string{"£450 per WK", "£18/hr", "£40000 p.a."} {
		m := g.Parse(text)
		fmt.Println(m.At("amount.~"), m.At("unit.made"))
	}
	// Output:
	// 450 Week
	// 18 Hour
	// 40000 Year
}

// A list of job titles, with the options postings need: Plurals for
// "Developers", LooseSpacing for "Front-End" and JoinedSpacing for
// "frontend", ExactAcronyms so "it" isn't "IT", and WholeWords so "Java"
// isn't the start of "JavaScript".
func ExampleNewWordList_titles() {
	titles := grammar.NewWordList("titles",
		grammar.FoldCase(), grammar.Plurals(), grammar.LooseSpacing(),
		grammar.JoinedSpacing(), grammar.ExactAcronyms(), grammar.WholeWords())
	if err := titles.AddRules(`
Front End Developer, Front End Engineer, UI Developer
IT Support, Helpdesk Analyst
Java Developer, Java Engineer, Java
`); err != nil {
		fmt.Println(err)
		return
	}
	g := grammar.MustCompile(`grammar Titles { token TOP { @titles } }`, titles)

	text := "Hiring Front-End Developers and a frontend engineer. " +
		"Not a JavaScript Developer, and it support is someone else's job: " +
		"ask our IT Support team, or a Java developer."
	found, err := grammar.ToAll[string](g.FindAll(text))
	fmt.Printf("%q %v\n", found, err)
	// Output:
	// ["Front End Developer" "Front End Developer" "IT Support" "Java Developer"] <nil>
}

// A word list can say what it holds, so a test can check a list that
// comes from a file or a synonym store before a grammar relies on it.
func ExampleWordList_Ambiguous_checks() {
	roles := grammar.NewWordList("roles", grammar.FoldCase())
	if err := roles.AddRules(`
# one rule a line, as a synonym store keeps them
Product Manager, Product Owner
Project Manager, Delivery Manager
PM => Product Manager, Project Manager
`); err != nil {
		fmt.Println(err)
		return
	}
	fmt.Println(roles.Name(), roles.Len())
	fmt.Printf("%q\n", roles.Phrases())
	fmt.Printf("%q\n", roles.Canonicals())
	fmt.Printf("%q\n", roles.Canonical("delivery manager"))
	fmt.Println(roles.Ambiguous())
	// Output:
	// roles 5
	// ["delivery manager" "pm" "product manager" "product owner" "project manager"]
	// ["Product Manager" "Project Manager"]
	// ["Project Manager"]
	// map[pm:[Product Manager Project Manager]]
}

// A proto is a family of rules, one for each way a posting puts the
// same thing; <hours> matches whichever variant fits, and each
// variant can have its own action.
func ExampleGrammar_FindAll_workingHours() {
	g := grammar.MustCompile(`
grammar Hours {
    token TOP { <hours> }
    proto token hours {*}
    token hours:sym<weekly> { <n> \s* [ hours | hrs ] \s+ [ per \s+ week | a \s+ week | pw ] }
    token hours:sym<daily>  { <start=time> \s* [ '-' | '–' | to ] \s* <end=time> }
    token hours:sym<shifts> { <n> '-'? \s* hour \s+ <sym> }
    token n    { \d+ [ '.' \d+ ]? }
    token time { \d ** 1..2 [ ':' \d\d ]? [ am | pm ] }
}`)
	acts := grammar.Actions(map[string]func(*scalar.SV) any{
		"hours:sym<weekly>": func(m *scalar.SV) any { return "weekly: " + m.At("n.~").Str() },
		"hours:sym<daily>": func(m *scalar.SV) any {
			return "daily: " + m.At("start.~").Str() + " to " + m.At("end.~").Str()
		},
		"hours:sym<shifts>": func(m *scalar.SV) any { return "shifts: " + m.At("n.~").Str() + " hours" },
	})
	text := "37.5 hours per week, 9am – 5:30pm, or 12-hour shifts."
	for _, m := range g.FindAll(text, acts).All() {
		fmt.Printf("%-18s %q\n", m.At("hours.made"), m.At("~"))
	}
	// Output:
	// weekly: 37.5       "37.5 hours per week"
	// daily: 9am to 5:30pm "9am – 5:30pm"
	// shifts: 12 hours   "12-hour shifts"
}

// Split cuts a text at a grammar's matches, keeping each match's text
// in place between the pieces, so a grammar of headings cuts a
// description into sections.
func ExampleGrammar_Split_sections() {
	headings := grammar.MustCompile(`
grammar Headings {
    token TOP     { <?after [ ^ | '.' \s+ ]> <heading> ':' }
    token heading { :i [ 'What you will do' | 'About you' | 'How to apply' ] }
}`)
	text := "We're hiring. What you will do: lead a team. About you: you like Go. How to apply: email us."
	pieces := headings.Split(text).StrSlice()
	fmt.Printf("%q\n", pieces[0]) // before the first heading
	for i := 1; i+1 < len(pieces); i += 2 {
		fmt.Printf("%-17s %q\n", pieces[i], strings.TrimSpace(pieces[i+1]))
	}
	// Output:
	// "We're hiring. "
	// What you will do: "lead a team."
	// About you:        "you like Go."
	// How to apply:     "email us."
}

// A section is a heading and what follows it, up to the next heading:
// <!heading> stops the body where another heading starts.
func ExampleGrammar_FindAll_sections() {
	g := grammar.MustCompile(`
grammar Sections {
    token TOP     { <heading> \s* $<body>=[ [ <!heading> . ]+ ] }
    token heading { :i [ 'What you will do' | 'About you' | 'How to apply' ] ':' }
}`)
	text := "We're hiring. What you will do: lead a team. About you: you like Go. How to apply: email us."
	for _, m := range g.FindAll(text).All() {
		fmt.Printf("%-17s %q\n", m.At("heading.~"), strings.TrimSpace(m.At("body.~").Str()))
	}
	// Output:
	// What you will do: "lead a team."
	// About you:        "you like Go."
	// How to apply:     "email us."
}

// A role is a library of rules that grammars take in with does; a
// grammar inherits from one or more others with is, and overrides a
// rule by defining its own. Compile each once, and pass it to the
// grammars that use it.
func ExampleGrammar_FindAll_sharedRules() {
	money := grammar.MustCompile(`
role Money {
    token money  { '£' \s? <amount> }
    token amount { <num> $<k>=[:i k]? }
    token num    { \d+ [ ',' \d ** 3 ]* [ '.' \d+ ]? }
}`)
	salary := grammar.MustCompile(`
grammar Salary does Money {
    token TOP   { <range> }
    token range { <min=money> \s* [ '-' | '–' | to ] \s* <max=money> }
}`, money)
	bonus := grammar.MustCompile(`
grammar Bonus does Money {
    token TOP { :i bonus \s+ [ of | 'up to' ] \s+ <money> }
}`, money)
	period := grammar.MustCompile(`
grammar Period {
    token TOP    { <period> }
    token period { :i per \s+ [ annum | year | hour ] }
}`)
	pay := grammar.MustCompile(`
grammar Pay is Salary is Period {
    token TOP { <range> \s+ <period> }
}`, salary, period)

	text := "Pay: £45k - £55,000 per annum, plus a bonus of £5k."
	for _, g := range []*grammar.Grammar{salary, bonus, period, pay} {
		for _, m := range g.FindAll(text).All() {
			fmt.Printf("%-6s %q\n", g.Name(), m.At("~"))
		}
	}
	fmt.Println(pay.Find(text).At("range.max.amount.num.~"))
	// Output:
	// Salary "£45k - £55,000"
	// Bonus  "bonus of £5k"
	// Period "per annum"
	// Pay    "£45k - £55,000 per annum"
	// 55,000
}

// payGrammar is the tour's pay grammar, as several recipes use it.
const payGrammar = `
grammar Pay {
    token TOP    { <min=money> [ <.sep> <max=money> ]? <period>? }
    token money  { '£' \s? <amount> }
    token amount { <num> [ $<k>=[:i k] ]? }
    token num    { \d ** 1..3 [ ',' \d ** 3 ]* [ '.' \d+ ]? }
    token sep    { \s* [ '-' | '–' | to ] \s* }
    token period { :i \s* [ 'p.a.' | pa | per \s+ [ annum | year | hour | day ] ] }
}`

// ParseErr says where a parse got furthest, and what it expected there,
// which is usually where the grammar and the text part company.
func ExampleGrammar_ParseErr_whereItFailed() {
	pay := grammar.MustCompile(payGrammar)
	for _, text := range []string{"£45k - 55,000", "£45k - £55,00", "£45k - £55k pa, DOE"} {
		_, err := pay.ParseErr(text)
		fmt.Println(err)
	}

	// The same, as fields, for a program to act on
	_, err := pay.ParseErr("£45k - 55,000")
	var pe *grammar.ParseError
	if errors.As(err, &pe) {
		fmt.Printf("column %d, expected %q, found %q\n", pe.Column, pe.Expected, pe.Found)
	}
	// Output:
	// grammar Pay: line 1, column 8: expected <money>, found "55,000"
	// grammar Pay: line 1, column 14: expected \d, found end of text
	// grammar Pay: line 1, column 15: expected end of text, found ", DOE"
	// column 8, expected ["<money>"], found "55,000"
}

// FindErr says why a search found nothing: of its attempts at each
// position, the one that got furthest past where it started.
func ExampleGrammar_FindErr_nothingFound() {
	pay := grammar.MustCompile(payGrammar)
	text := "Salary: £ TBC. Hours: 37.5 per week"
	_, err := pay.FindErr(text)
	fmt.Println(err)
	all, err := pay.FindAllErr(text)
	fmt.Println(all.Length(), err != nil)
	_, err = pay.SubparseErr("Up to £45k") // Subparse must match from the start
	fmt.Println(err)
	// Output:
	// grammar Pay: line 1, column 11: expected <amount>, found "TBC. Hours: 37.5 per" (trying from line 1, column 9)
	// 0 true
	// grammar Pay: line 1, column 1: expected <money>, found "Up to £45k"
}

// A misspelt capture reads undef, as one that didn't match does, so a
// typo fails quietly. CheckPath says whether a path can ever be defined,
// and if not, why: a test can check every path a program reads.
func ExampleGrammar_CheckPath_typos() {
	pay := grammar.MustCompile(payGrammar)
	for _, path := range []string{"min.amount.num.~", "max.amount.k.~", "period.~", "min.amont", "per.~"} {
		fmt.Println(path, pay.CheckPath(path))
	}
	// Output:
	// min.amount.num.~ <nil>
	// max.amount.k.~ <nil>
	// period.~ <nil>
	// min.amont grammar Pay: path "min.amont": rule money has no capture "amont" (it has: amount)
	// per.~ grammar Pay: path "per.~": rule TOP has no capture "per" (it has: max, min, money, period)
}

// Trace prints each rule as it's tried, indented by depth, with what it
// matched or FAIL, as Raku's Grammar::Tracer does.
func ExampleTrace_pay() {
	pay := grammar.MustCompile(payGrammar)
	pay.Parse("£45k per annum", grammar.Trace(os.Stdout))
	// Output:
	// TOP
	// |  money
	// |  |  amount
	// |  |  |  num
	// |  |  |  * MATCH "45"
	// |  |  * MATCH "45k"
	// |  * MATCH "£45k"
	// |  sep
	// |  * FAIL
	// |  period
	// |  * MATCH " per annum"
	// * MATCH "£45k per annum"
}

// A grammar can be built in Go as well as written as text: New starts
// one, and each rule's body is made of nodes, one for each piece of the
// syntax. This is the tour's pay grammar, less its period, both ways.
func ExampleNew_pay() {
	digit := grammar.Class(unicode.IsDigit) // \d
	space := grammar.Class(unicode.IsSpace) // \s
	built := grammar.New("Pay").
		Token("TOP", grammar.Seq(
			grammar.Alias("min", "money"),
			grammar.Opt(grammar.Seq(grammar.Silent("sep"), grammar.Alias("max", "money"))))).
		Token("money", grammar.Seq(grammar.Lit("£"), grammar.Opt(space), grammar.Call("amount"))).
		Token("amount", grammar.Seq(
			grammar.Call("num"),
			grammar.Opt(grammar.Named("k", grammar.IgnoreCase(grammar.Lit("k")))))).
		Token("num", grammar.Seq(
			grammar.Repeat(digit, 1, 3),
			grammar.Star(grammar.Seq(grammar.Lit(","), grammar.Repeat(digit, 3, 3))))).
		Token("sep", grammar.Seq(
			grammar.Star(space),
			grammar.Alt(grammar.Lit("-"), grammar.Lit("–"), grammar.Lit("to")),
			grammar.Star(space)))

	written := grammar.MustCompile(`
grammar Pay {
    token TOP    { <min=money> [ <.sep> <max=money> ]? }
    token money  { '£' \s? <amount> }
    token amount { <num> [ $<k>=[:i k] ]? }
    token num    { \d ** 1..3 [ ',' \d ** 3 ]* }
    token sep    { \s* [ '-' | '–' | to ] \s* }
}`)

	text := "We pay £45k – £55,000 per annum, plus a £5K bonus."
	for _, m := range built.FindAll(text).All() {
		fmt.Println(m.At("min.~"), m.At("max.~").Or("-"))
	}
	fmt.Println("the same as the text:", built.FindAll(text).Diff(written.FindAll(text)) == "")
	// Output:
	// £45k £55,000
	// £5K -
	// the same as the text: true
}

// A grammar built in Go is checked only when it's first used, as Compile
// can't see it. Check finds its mistakes sooner: a call to a rule that
// doesn't exist, and a rule that calls itself before matching anything.
func ExampleGrammar_Check_mistakes() {
	typo := grammar.New("Pay").
		Token("TOP", grammar.Seq(grammar.Lit("£"), grammar.Call("amout"))).
		Token("amount", grammar.Plus(grammar.Class(unicode.IsDigit)))
	fmt.Println(typo.Check())

	loop := grammar.New("Skills").
		Token("TOP", grammar.Seq(grammar.Call("TOP"), grammar.Lit(","), grammar.Call("skill"))).
		Token("skill", grammar.Plus(grammar.Class(unicode.IsLetter)))
	fmt.Println(loop.Check())
	// Output:
	// grammar Pay: rule TOP calls <amout>, which doesn't exist
	// grammar Skills: rule TOP is left-recursive: TOP → TOP calls itself again before matching any text
}

// EBNF prints a grammar's rules in EBNF, the notation that specifications
// use, for someone who doesn't read Raku, or for a tool that reads EBNF.
func ExampleGrammar_EBNF_pay() {
	periods := grammar.NewWordList("periods", grammar.FoldCase()).
		Add("per year", "per annum", "p.a.", "a year").
		Add("per hour", "an hour", "hourly")
	pay := grammar.MustCompile(`
grammar Pay {
    rule  TOP    { <min=money> [ '-' <max=money> ]? <period>? }
    token money  { '£' <num> k? <!before \d> }
    token num    { \d ** 1..3 [ ',' \d ** 3 ]* }
    token period { @periods }
}`, periods)
	fmt.Print(pay.EBNF())
	// Output:
	// /* grammar Pay: which texts may match, but not which way is tried first */
	// TOP    ::= /* spaces allowed between the parts: <.ws> */ money ( "-" money )? period?
	// money  ::= "£" num "k"? /* <!before \d> */
	// period ::= "a year" | "an hour" | "hourly" | "p.a." | "per annum" | "per hour"
	//          | "per year" /* in any case */
	// num    ::= digit digit? digit? ( "," digit digit digit )*
	// digit  ::= [0-9] /* and others beyond ASCII: \d */
}

// DiagramText draws a grammar's rules as railroad diagrams, for someone who
// reads neither Raku nor EBNF. Follow the track from left to right.
func ExampleGrammar_DiagramText_pay() {
	periods := grammar.NewWordList("periods", grammar.FoldCase()).
		Add("per year", "per annum", "p.a.", "a year").
		Add("per hour", "an hour", "hourly")
	pay := grammar.MustCompile(`
grammar Pay {
    rule  TOP    { <min=money> [ '-' <max=money> ]? <period>? }
    token money  { '£' <num> k? <!before \d> }
    token num    { \d ** 1..3 [ ',' \d ** 3 ]* }
    token period { @periods }
}`, periods)
	fmt.Print(pay.DiagramText())
	// Output:
	// TOP  (spaces allowed between the parts: <.ws>)
	// ●─money──┬────────────┬──┬────────┬─●
	//          └─"-"──money─┘  └─period─┘
	//
	// money
	// ●─"£"──num──┬─────┬──┤ <!before \d> ├─●
	//             └─"k"─┘
	//
	// period  (in any case)
	// ●─┬─"a year"────┬─●
	//   ├─"an hour"───┤
	//   ├─"hourly"────┤
	//   ├─"p.a."──────┤
	//   ├─"per annum"─┤
	//   ├─"per hour"──┤
	//   └─"per year"──┘
	//
	// num
	// ●─digit──┬───────┬──┬───────┬──┬──────────────────────────────┬─●
	//          └─digit─┘  └─digit─┘  └─┬─","──digit──digit──digit─┬─┘
	//                                  └────────────←─────────────┘
	//
	// digit  (and others beyond ASCII: \d)
	// ●─[0-9]─●
}

// DiagramSVG draws the same diagrams as a picture, to put in a web page.
// DiagramWidth makes them narrower, to fit beside something else.
func ExampleGrammar_DiagramSVG_page() {
	hours := grammar.MustCompile(`
grammar Hours {
    token TOP    { <num> ' ' [ hours | hrs ] ' ' <period> }
    token num    { \d ** 1..2 }
    token period { 'per week' | 'a week' | weekly }
}`)
	page := "<h2>How hours are read</h2>\n" + hours.DiagramSVG(grammar.DiagramWidth(40))
	fmt.Println("rules drawn:", strings.Count(page, `class="railroad-name"`))
	// Output:
	// rules drawn: 4
}

// FromEBNF writes a grammar's source from rules in EBNF, to edit. The rules
// are XML's for a name and an attribute, less most of its letters.
func ExampleFromEBNF_attribute() {
	src, err := grammar.FromEBNF("Attributes", `
[41] Attribute ::= Name Eq AttValue
[5]  Name      ::= NameStart (NameStart | "-" | "." | [0-9])*
[4]  NameStart ::= ":" | [A-Z] | "_" | [a-z]
[25] Eq        ::= #x20* "=" #x20*
[10] AttValue  ::= '"' [^<&"]* '"' | "'" [^<&']* "'"  /* no references */
`)
	if err != nil {
		panic(err)
	}
	fmt.Print(src)

	g := grammar.MustCompile(src)
	fmt.Println(g.Parse(`pay = "£45k"`).At("Attribute.AttValue.~"))
	// Output:
	// # A place to start, written from EBNF by FromEBNF, for you to edit.
	// #
	// # Each rule is a regex, which tries every way of matching, as EBNF means it.
	// # Make one a token, which is quicker, if it never has to give back what it
	// # has matched, or a rule, which is a token, if spaces may come between its
	// # parts. <name> keeps what it matches, and <.name> doesn't.
	// grammar Attributes {
	//     regex TOP { <Attribute> }
	//
	//     regex Attribute { <Name> <Eq> <AttValue> }
	//     regex Name { <NameStart> [ <NameStart> | '-' | '.' | <[0..9]> ]* }
	//     regex NameStart { ':' | <[A..Z]> | '_' | <[a..z]> }
	//     regex Eq { ' '* '=' ' '* }
	//
	//     # no references
	//     regex AttValue { '"' <-[< & "]>* '"' | '\'' <-[< & ']>* '\'' }
	// }
	// "£45k"
}

// Roles, protos and extensions in Go: NewRole makes a role, Does takes
// it in, Proto declares a family of rules, and Extend makes a grammar
// that inherits another's rules and can add variants to its protos.
func ExampleNewRole_hours() {
	digit := grammar.Class(unicode.IsDigit)
	space := grammar.Class(unicode.IsSpace)
	times := grammar.NewRole("Times").
		Token("time", grammar.Seq(
			grammar.Repeat(digit, 1, 2),
			grammar.Opt(grammar.Seq(grammar.Lit(":"), grammar.Repeat(digit, 2, 2))),
			grammar.Alt(grammar.Lit("am"), grammar.Lit("pm"))))
	hours := grammar.New("Hours").Does(times).
		Token("TOP", grammar.Call("hours")).
		Proto("hours").
		Token("hours:sym<daily>", grammar.Seq(
			grammar.Alias("start", "time"),
			grammar.Star(space), grammar.Alt(grammar.Lit("–"), grammar.Lit("to")), grammar.Star(space),
			grammar.Alias("end", "time")))
	rota := hours.Extend("Rota").
		Token("hours:sym<shifts>", grammar.Seq(
			grammar.Named("n", grammar.Plus(digit)), grammar.Opt(grammar.Lit("-")), grammar.Star(space),
			grammar.Lit("hour"), grammar.Plus(space), grammar.Sym()))
	fmt.Println(times.IsRole(), hours.IsRole())

	text := "9am – 5:30pm, or 12-hour shifts."
	for _, g := range []*grammar.Grammar{hours, rota} {
		for _, m := range g.FindAll(text).All() {
			fmt.Printf("%-5s %q\n", g.Name(), m.At("~"))
		}
	}

	// The same, written as text
	wTimes := grammar.MustCompile(`
role Times {
    token time { \d ** 1..2 [ ':' \d ** 2 ]? [ am | pm ] }
}`)
	wHours := grammar.MustCompile(`
grammar Hours does Times {
    token TOP { <hours> }
    proto token hours {*}
    token hours:sym<daily> { <start=time> \s* [ '–' | to ] \s* <end=time> }
}`, wTimes)
	wRota := grammar.MustCompile(`
grammar Rota is Hours {
    token hours:sym<shifts> { $<n>=[ \d+ ] '-'? \s* hour \s+ <sym> }
}`, wHours)
	fmt.Println("the same as the text:",
		hours.FindAll(text).Diff(wHours.FindAll(text)) == "" && rota.FindAll(text).Diff(wRota.FindAll(text)) == "")
	// Output:
	// true false
	// Hours "9am – 5:30pm"
	// Rota  "9am – 5:30pm"
	// Rota  "12-hour shifts"
	// the same as the text: true
}

// Every piece of the syntax has a node in Go. This table writes each
// both ways, builds a grammar of each, and checks the two find the same
// matches in a posting's text.
func ExampleGrammar_Regex_syntaxInGo() {
	digit := grammar.Class(unicode.IsDigit) // \d
	word := grammar.Class(unicode.IsLetter) // a letter, as <:L>
	upper := grammar.Class(unicode.IsUpper) // <:Lu>
	pound := grammar.Class(func(r rune) bool { return r == '£' || unicode.IsDigit(r) })
	big := func(m *scalar.SV) bool { return m.At("~").Num() >= 100 }
	langs := grammar.NewWordList("langs")
	langs.Add("Go").Add("Raku").Add("SQL")

	rows := []struct {
		text string
		node grammar.Node
	}{
		{`'£' <?before \d>`, grammar.Seq(grammar.Lit("£"), grammar.Before(digit))},
		{`'£' <!before \d>`, grammar.Seq(grammar.Lit("£"), grammar.NotBefore(digit))},
		{`<?after '£'> \d+`, grammar.Seq(grammar.After(grammar.Lit("£")), grammar.Plus(digit))},
		{`<!after <[£\d]>> \d+`, grammar.Seq(grammar.NotAfter(pound), grammar.Plus(digit))},
		{`(\d) $0`, grammar.Seq(grammar.Capture(digit), grammar.Backref("0"))},
		{`[\d+]+ % ','`, grammar.Plus(grammar.Plus(digit)).Sep(grammar.Lit(","))},
		{`[\d+]+ %% ','`, grammar.Plus(grammar.Plus(digit)).SepTrailing(grammar.Lit(","))},
		{`'(' ~ ')' \d+`, grammar.Goal(grammar.Lit("("), grammar.Lit(")"), grammar.Plus(digit))},
		{`'£' \d+? 'k'`, grammar.Seq(grammar.Lit("£"), grammar.Plus(digit).Frugal(), grammar.Lit("k"))},
		{`\d+ '5'`, grammar.Seq(grammar.Plus(digit), grammar.Lit("5"))},
		{`[ :r \d+ ] '5'`, grammar.Seq(grammar.Ratchet(grammar.Plus(digit), true), grammar.Lit("5"))},
		{`<n=.num> 'k'`, grammar.Seq(grammar.AliasOnly("n", "num"), grammar.Lit("k"))},
		{`\d+ || <:L>+`, grammar.First(grammar.Plus(digit), grammar.Plus(word))},
		{`<:L>+ & [ <:Lu> <:L>* ]`, grammar.Conj(grammar.Plus(word), grammar.Seq(upper, grammar.Star(word)))},
		{`\d+ <?{ big($/) }>`, grammar.Seq(grammar.Plus(digit), grammar.Assert("big", big))},
		{`\d+ <!{ big($/) }>`, grammar.Seq(grammar.Plus(digit), grammar.AssertNot("big", big))},
		{`@langs`, grammar.Words(langs)},
	}
	text := "Pay £45k or £5k, (12) 455 shifts; Go, Raku and SQL, 1,2,3, £ TBC 11"
	for _, row := range rows {
		built := grammar.New("G").
			Regex("TOP", row.node).
			Token("num", grammar.Plus(digit))
		written := grammar.MustCompile(`grammar G {
    regex TOP { `+row.text+` }
    token num { \d+ }
}`, grammar.Assertion("big", big), langs)
		var found []string
		for _, m := range built.FindAll(text).All() {
			found = append(found, m.At("~").Str())
		}
		same := built.FindAll(text).Diff(written.FindAll(text)) == ""
		fmt.Printf("%-24s %-5v %q\n", row.text, same, found)
	}
	// Output:
	// '£' <?before \d>         true  ["£" "£"]
	// '£' <!before \d>         true  ["£"]
	// <?after '£'> \d+         true  ["45" "5"]
	// <!after <[£\d]>> \d+     true  ["12" "455" "1" "2" "3" "11"]
	// (\d) $0                  true  ["55" "11"]
	// [\d+]+ % ','             true  ["45" "5" "12" "455" "1,2,3" "11"]
	// [\d+]+ %% ','            true  ["45" "5" "12" "455" "1,2,3," "11"]
	// '(' ~ ')' \d+            true  ["(12)"]
	// '£' \d+? 'k'             true  ["£45k" "£5k"]
	// \d+ '5'                  true  ["45" "455"]
	// [ :r \d+ ] '5'           true  []
	// <n=.num> 'k'             true  ["45k" "5k"]
	// \d+ || <:L>+             true  ["Pay" "45" "k" "or" "5" "k" "12" "455" "shifts" "Go" "Raku" "and" "SQL" "1" "2" "3" "TBC" "11"]
	// <:L>+ & [ <:Lu> <:L>* ]  true  ["Pay" "Go" "Raku" "SQL" "TBC"]
	// \d+ <?{ big($/) }>       true  ["455"]
	// \d+ <!{ big($/) }>       true  ["45" "5" "12" "45" "5" "1" "2" "3" "11"]
	// @langs                   true  ["Go" "Raku" "SQL"]
}

// A regex rule that can try a text in too many ways runs away. MaxSteps
// caps the steps one call may take, and MaxDepth how deep it may
// recurse; past either, ParseErr returns an error that says where. StepLimit
// and DepthLimit do the same for every call that isn't given one.
func ExampleMaxSteps_runaway() {
	// Each word can be split into smaller words in many ways, and with no
	// "!" at the end, the regex tries them all.
	runaway := grammar.MustCompile(`
grammar Shout {
    regex TOP  { <word>* '!' }
    regex word { \w+ \s? }
}`)
	const ad = "we are looking for an experienced engineer"
	_, err := runaway.ParseErr(ad, grammar.MaxSteps(100_000)) // about 5 ms
	var steps *grammar.StepLimitError
	fmt.Println(errors.As(err, &steps), err)

	// The same as tokens, which don't give back, fails at once.
	calm := grammar.MustCompile(`
grammar Shout {
    token TOP  { <word>* '!' }
    token word { \w+ \s? }
}`)
	_, err = calm.ParseErr(ad)
	fmt.Println(err)

	deep := grammar.MustCompile(`grammar Dots { token TOP { '.'* } }`)
	_, err = deep.ParseErr(strings.Repeat(".", 5_000), grammar.MaxDepth(1_000))
	var depth *grammar.DepthLimitError
	fmt.Println(errors.As(err, &depth), err)

	// For every call in a program, set these as it starts, before any match.
	defer func(steps, depth int) { grammar.StepLimit, grammar.DepthLimit = steps, depth }(grammar.StepLimit, grammar.DepthLimit)
	grammar.StepLimit, grammar.DepthLimit = 50_000, 10_000
	_, err = runaway.ParseErr(ad)
	fmt.Println(err)
	// Output:
	// true grammar Shout: match too long: gave up after 100000 steps, in word from line 1, column 43 (see StepLimit)
	// grammar Shout: line 1, column 43: expected '!', found end of text
	// true grammar Dots: match too deep: gave up after 1000 levels, in TOP from line 1, column 1 (see DepthLimit)
	// grammar Shout: match too long: gave up after 50000 steps, in word from line 1, column 37 (see StepLimit)
}

// FindAll goes on from the end of each match, so matches that overlap
// are lost. Overlap finds a match from every place one starts, and
// Outermost keeps those not wholly inside another.
func ExampleOverlap_phrases() {
	cues := grammar.NewWordList("cues", grammar.FoldCase())
	cues.Add("in this role you will").Add("you will need").Add("company profile").Add("profile")
	g := grammar.MustCompile(`grammar Cues { token TOP { @cues } }`, cues)
	text := "In this role you will need Go. Company Profile: we make maps."
	for _, opts := range [][]grammar.Option{nil, {grammar.Overlap()}, {grammar.Outermost()}} {
		var found []string
		for _, m := range g.FindAll(text, opts...).All() {
			found = append(found, m.At("~").Str())
		}
		fmt.Printf("%q\n", found)
	}
	// Output:
	// ["In this role you will" "Company Profile"]
	// ["In this role you will" "you will need" "Company Profile" "Profile"]
	// ["In this role you will" "you will need" "Company Profile"]
}

// FindAll gives one match from each place. Exhaustive gives every way of
// matching there: each place a title could divide in two.
func ExampleExhaustive_splits() {
	g := grammar.MustCompile(`grammar Title { regex TOP { ^ $<department>=[ .+ ] ' ' $<job>=[ .+ ] $ } }`)
	for _, m := range g.FindAll("Sales and Marketing Manager", grammar.Exhaustive()).All() {
		fmt.Printf("%s / %s\n", m.At("department.~"), m.At("job.~"))
	}
	// Output:
	// Sales and Marketing / Manager
	// Sales and / Marketing Manager
	// Sales / and Marketing Manager
}

// Rule starts a match at another rule than TOP, and Pos starts it part
// of the way into the text.
func ExampleRule_rota() {
	g := grammar.MustCompile(`
grammar Rota {
    token TOP  { <day> \s+ <time> \s* [ '-' | '–' ] \s* <time> }
    token day  { Mon | Tue | Wed | Thu | Fri | Sat | Sun }
    token time { \d ** 1..2 ':' \d\d }
}`)
	text := "Shifts: Mon 09:00 - 17:00, Sat 10:00 - 14:00."
	var times []string
	for _, m := range g.FindAll(text, grammar.Rule("time")).All() {
		times = append(times, m.At("~").Str())
	}
	fmt.Printf("%q\n", times)
	fmt.Println(g.Find(text).At("~"))
	fmt.Println(g.Find(text, grammar.Pos(26)).At("~"))
	fmt.Println(g.Parse("17:30", grammar.Rule("time")).At("~"))
	// Output:
	// ["09:00" "17:00" "10:00" "14:00"]
	// Mon 09:00 - 17:00
	// Sat 10:00 - 14:00
	// 17:30
}

// A pattern list holds patterns that come from outside the grammar,
// written as a rule's body is, and <@name> matches the longest. Re takes
// a Perl-style regex you already have, as it is, in a grammar built in
// Go.
func ExampleRe_existing() {
	refs, err := grammar.NewPatternList("refs", `'JOB-' \d ** 4..*`, `<[A..Z]> ** 2 \d ** 6`)
	if err != nil {
		fmt.Println(err)
		return
	}
	g := grammar.MustCompile(`grammar Ref { token TOP { :i ref \W* $<ref>=<@refs> } }`, refs)
	text := "Ref: JOB-20417. Apply by Friday, quoting ref AB123456."
	for _, m := range g.FindAll(text).All() {
		fmt.Println(refs.Name(), m.At("ref.~"))
	}

	pay := grammar.New("Pay").Token("TOP", grammar.Re(`£\d[\d,]*(?:k\b)?`))
	fmt.Println(pay.Find("Salary £45k, DOE").At("~"))
	// Output:
	// refs JOB-20417
	// refs AB123456
	// £45k
}

// MapOnly maps a phrase to a value without making the value a phrase
// too, so "legal" can be what a heading means without "legal" being a
// heading.
func ExampleMapOnly_headings() {
	headings := grammar.NewWordList("headings", grammar.FoldCase(), grammar.MapOnly())
	for _, rule := range []string{
		"legal notice, the legal bit => legal",
		"about the role, the role, your role => role",
	} {
		if err := headings.AddRule(rule); err != nil {
			fmt.Println(err)
			return
		}
	}
	g := grammar.MustCompile(`
grammar Heading {
    token TOP     { ^^ <heading> ':' }
    token heading { @headings }
}`, headings)
	text := "About the role: building maps.\nLegal Secretary wanted.\nLegal notice: we are an equal opportunities employer."
	for _, m := range g.FindAll(text).All() {
		fmt.Printf("%-15q %s\n", m.At("heading.~").Str(), m.At("heading.made"))
	}
	fmt.Printf("%q\n", headings.Canonical("legal"))
	// Output:
	// "About the role" role
	// "Legal notice"  legal
	// []
}

// Raku's parse, subparse and match, as grammar's Parse, Subparse, Find
// and FindAll, on the tour's posting and pay grammar.
func ExampleGrammar_Find_raku() {
	pay := grammar.MustCompile(payGrammar)
	posting := "We pay £45k – £55,000 per annum, plus a £5k bonus. Weekend shifts: £18.50 per hour."
	fmt.Println(pay.Find(posting).At("~"))
	fmt.Println(pay.Find(posting).At("max.~"))
	var all []string
	for _, m := range pay.FindAll(posting).All() {
		all = append(all, m.At("~").Str())
	}
	fmt.Println(strings.Join(all, "; "))
	fmt.Println(pay.Parse("£30k pa").At("min.~"), pay.Subparse("£30k pa, DOE").At("~"))
	// Output:
	// £45k – £55,000 per annum
	// £55,000
	// £45k – £55,000 per annum; £5k; £18.50 per hour
	// £30k £30k pa
}

// A list of captures, as Raku's: a capture that can repeat is a list.
func ExampleGrammar_Find_rakuLists() {
	skills := grammar.MustCompile(`
grammar Skills {
    token TOP   { 'Skills:' \s* <skill>+ % [ ',' \s* ] }
    token skill { \w+ }
}`)
	m := skills.Find("Must have — Skills: Go, Raku, SQL.")
	var names []string
	for _, s := range m.At("skill").AV().All() {
		names = append(names, s.At("~").Str())
	}
	fmt.Println(strings.Join(names, ","), len(names))
	// Output:
	// Go,Raku,SQL 3
}

// Synonyms with canonical values: a hash beside an array in Raku, a word
// list in grammar.
func ExampleNewWordList_raku() {
	periods := grammar.NewWordList("periods", grammar.FoldCase(), grammar.WholeWords())
	if err := periods.AddRules("Year, per annum, pa\nHour, per hour"); err != nil {
		fmt.Println(err)
		return
	}
	g := grammar.MustCompile(`grammar Period { token TOP { @periods } }`, periods)
	posting := "We pay £45k – £55,000 per annum, plus a £5k bonus. Weekend shifts: £18.50 per hour."
	found, _ := grammar.ToAll[string](g.FindAll(posting))
	fmt.Println(strings.Join(found, ","))
	// Output:
	// Year,Hour
}

// Captures in the order the text has them, as Raku's .caps gives them.
func ExampleCaps_raku() {
	g := grammar.MustCompile(`
grammar Title {
    token TOP         { <seniority>? \s* <role> [ \s* '(' ~ ')' [ [ <arrangement> | <contract> ]+ % [ ',' \s* ] ] ]? }
    token seniority   { :i [ senior | junior | lead | principal ] }
    token role        { <:Lu> \w* [ \s+ <:Lu> \w* ]* }
    token arrangement { :i [ remote | hybrid | 'on-site' ] }
    token contract    { :i [ contract | permanent | 'fixed-term' ] }
}`)
	var caps []string
	for name, c := range grammar.Caps(g.Parse("Senior Data Engineer (Contract, Remote)")) {
		caps = append(caps, name+"="+c.At("~").Str())
	}
	fmt.Println(strings.Join(caps, " "))
	// Output:
	// seniority=Senior role=Data Engineer contract=Contract arrangement=Remote
}

// Split, keeping what it split at, as Raku's split with :v.
func ExampleGrammar_Split_raku() {
	sep := grammar.MustCompile(`grammar Sep { token TOP { \s* <[;,]> \s* } }`)
	fmt.Println(sep.Split("Go; Raku, SQL").Join("|"))
	// Output:
	// Go|; |Raku|, |SQL
}

// Overlapping matches, as Raku's :ov.
func ExampleOverlap_raku() {
	cues := grammar.NewWordList("cues", grammar.WholeWords())
	cues.Add("in this role you will").Add("you will need")
	g := grammar.MustCompile(`grammar Cue { token TOP { @cues } }`, cues)
	var found []string
	for _, m := range g.FindAll("in this role you will need", grammar.Overlap()).All() {
		found = append(found, m.At("~").Str())
	}
	fmt.Println(strings.Join(found, "|"))
	// Output:
	// in this role you will|you will need
}

// Every way of matching, as Raku's :ex.
func ExampleExhaustive_raku() {
	g := grammar.MustCompile(`grammar Digits { regex TOP { \d+ } }`)
	var found []string
	for _, m := range g.FindAll("2024", grammar.Exhaustive()).All() {
		found = append(found, m.At("~").Str())
	}
	fmt.Println(strings.Join(found, "|"))
	// Output:
	// 2024|202|20|2|024|02|0|24|2|4
}

// Starting at another rule, or further into the text, as Raku's :rule
// and :pos.
func ExampleRule_raku() {
	g := grammar.MustCompile(`
grammar Rota {
    token TOP  { <day> \s+ <time> \s* [ '-' | '–' ] \s* <time> }
    token day  { Mon | Tue | Wed | Thu | Fri | Sat | Sun }
    token time { \d ** 1..2 ':' \d\d }
}`)
	text := "Mon 09:00 - 17:00, Sat 10:00 - 14:00."
	fmt.Println(g.Parse("17:30", grammar.Rule("time")).At("~"))
	fmt.Println(g.Subparse(text, grammar.Pos(19)).At("~"))
	fmt.Println(g.Subparse(text, grammar.Pos(19)).At("time.0.from"))
	// Output:
	// 17:30
	// Sat 10:00 - 14:00
	// 23
}

// For one pattern, a regex is shorter, and does the job as well.
func ExampleGrammar_FindAll_regexRefs() {
	text := "Ref: JOB-20417. Also see JOB-20533."

	refRe := regexp.MustCompile(`JOB-\d+`)
	fmt.Printf("%q\n", refRe.FindAllString(text, -1))

	ref := grammar.MustCompile(`grammar Ref { token TOP { 'JOB-' \d+ } }`)
	var refs []string
	for _, m := range ref.FindAll(text).All() {
		refs = append(refs, m.At("~").Str())
	}
	fmt.Printf("%q\n", refs)
	// Output:
	// ["JOB-20417" "JOB-20533"]
	// ["JOB-20417" "JOB-20533"]
}

// Pay with a regex and with the tour's grammar: the same answers, from
// numbered groups or from named parts.
func ExampleGrammar_Find_regexPay() {
	payRe := regexp.MustCompile(`£\s?(\d{1,3}(?:,\d{3})*(?:\.\d+)?)([kK])?(?:\s*(?:-|–|to)\s*£\s?(\d{1,3}(?:,\d{3})*(?:\.\d+)?)([kK])?)?(?:\s*((?i:p\.a\.|pa|per\s+(?:annum|year|hour|day))))?`)
	amount := func(num, k string) float64 {
		n, _ := strconv.ParseFloat(strings.ReplaceAll(num, ",", ""), 64)
		if k != "" {
			n *= 1000
		}
		return n
	}

	pay := grammar.MustCompile(payGrammar)
	acts := grammar.Actions(map[string]func(*scalar.SV) any{
		"amount": func(m *scalar.SV) any {
			n := m.At("num.~").S(`,`, "", "gr").Num()
			if m.At("k").Defined() {
				n *= 1000
			}
			return n
		},
	})

	for _, text := range []string{"£45k – £55,000 per annum", "£18.50 per hour", "£30,000 to £35,000 pa", "from £21k"} {
		sm := payRe.FindStringSubmatch(text)
		var max float64
		if sm[3] != "" {
			max = amount(sm[3], sm[4])
		}
		fmt.Printf("regex:   %v %v %q\n", amount(sm[1], sm[2]), max, sm[5])

		m := pay.Find(text, acts)
		fmt.Printf("grammar: %v %v %q\n", m.At("min.amount.made"), m.At("max.amount.made").Or(0), strings.TrimSpace(m.At("period.~").Str()))
	}

	// A £ missing from the second figure: the regex matches what it can,
	// and Parse, which must match it all, says where it stopped.
	broken := "£45k – 55,000 pa"
	fmt.Printf("regex:   %q\n", payRe.FindString(broken))
	_, err := pay.ParseErr(broken)
	fmt.Println("grammar:", err)
	// Output:
	// regex:   45000 55000 "per annum"
	// grammar: 45000 55000 "per annum"
	// regex:   18.5 0 "per hour"
	// grammar: 18.5 0 "per hour"
	// regex:   30000 35000 "pa"
	// grammar: 30000 35000 "pa"
	// regex:   21000 0 ""
	// grammar: 21000 0 ""
	// regex:   "£45k"
	// grammar: grammar Pay: line 1, column 8: expected <money>, found "55,000 pa"
}

// A grammar's | takes the longest alternative; a regex's takes the first
// that matches, so a shorter title can hide a longer one, unless the
// regex is told to take the longest with Longest.
func ExampleGrammar_Find_regexLongest() {
	text := "Engineering Manager, London"

	titleRe := regexp.MustCompile(`Engineer|Engineering Manager`)
	fmt.Printf("regex:     %q\n", titleRe.FindString(text))

	// Longest makes the whole regex take its longest match from now on.
	titleRe.Longest()
	fmt.Printf("Longest(): %q\n", titleRe.FindString(text))

	title := grammar.MustCompile(`grammar Title { token TOP { Engineer | 'Engineering Manager' } }`)
	fmt.Printf("grammar:   %q\n", title.Find(text).At("~").Str())
	// Output:
	// regex:     "Engineer"
	// Longest(): "Engineering Manager"
	// grammar:   "Engineering Manager"
}

// A regex captures a list as one string, to split again; a grammar's
// repeated capture is a list.
func ExampleGrammar_Find_regexLists() {
	text := "Skills: Go, Raku, SQL."

	skillsRe := regexp.MustCompile(`Skills:\s*(\w+(?:,\s*\w+)*)`)
	var fromRe []string
	for _, s := range strings.Split(skillsRe.FindStringSubmatch(text)[1], ",") {
		fromRe = append(fromRe, strings.TrimSpace(s))
	}
	fmt.Printf("%q\n", fromRe)

	skills := grammar.MustCompile(`
grammar Skills {
    token TOP   { 'Skills:' \s* <skill>+ % [ ',' \s* ] }
    token skill { \w+ }
}`)
	var fromGrammar []string
	for _, s := range skills.Find(text).At("skill").AV().All() {
		fromGrammar = append(fromGrammar, s.At("~").Str())
	}
	fmt.Printf("%q\n", fromGrammar)
	// Output:
	// ["Go" "Raku" "SQL"]
	// ["Go" "Raku" "SQL"]
}

// Synonyms with a regex need a map beside it, kept in step by hand; a
// word list holds both.
func ExampleNewWordList_regexSynonyms() {
	text := "Pay: £45k per annum, or £18.50 per hour; £350 pw."

	canonical := map[string]string{"per annum": "Year", "pa": "Year", "per hour": "Hour", "pw": "Week"}
	periodRe := regexp.MustCompile(`(?i)\b(?:per annum|pa|per hour|pw)\b`)
	var fromRe []string
	for _, p := range periodRe.FindAllString(text, -1) {
		fromRe = append(fromRe, canonical[strings.ToLower(p)])
	}
	fmt.Printf("%q\n", fromRe)

	periods := grammar.NewWordList("periods", grammar.FoldCase(), grammar.WholeWords())
	if err := periods.AddRules("Year, per annum, pa\nHour, per hour\nWeek, pw"); err != nil {
		fmt.Println(err)
		return
	}
	period := grammar.MustCompile(`grammar Period { token TOP { @periods } }`, periods)
	fromGrammar, err := grammar.ToAll[string](period.FindAll(text))
	fmt.Printf("%q %v\n", fromGrammar, err)
	// Output:
	// ["Year" "Hour" "Week"]
	// ["Year" "Hour" "Week"] <nil>
}

// A regex's FindAll never overlaps, so finding phrases that start inside
// one another takes a loop of your own; a grammar has Overlap.
func ExampleOverlap_regex() {
	text := "in this role you will need"

	phraseRe := regexp.MustCompile(`^(?:in this role you will|you will need)\b`)
	var fromRe []string
	for i := range text {
		if i > 0 && text[i-1] != ' ' {
			continue // a phrase starts a word
		}
		if p := phraseRe.FindString(text[i:]); p != "" {
			fromRe = append(fromRe, p)
		}
	}
	fmt.Printf("%q\n", fromRe)

	cues := grammar.NewWordList("cues", grammar.WholeWords())
	cues.Add("in this role you will").Add("you will need")
	cue := grammar.MustCompile(`grammar Cue { token TOP { @cues } }`, cues)
	var fromGrammar []string
	for _, m := range cue.FindAll(text, grammar.Overlap()).All() {
		fromGrammar = append(fromGrammar, m.At("~").Str())
	}
	fmt.Printf("%q\n", fromGrammar)
	// Output:
	// ["in this role you will" "you will need"]
	// ["in this role you will" "you will need"]
}

// The workflow grammar is for: synonym lists, such as you'd pull from a
// synonym store, a grammar that says where each kind of word goes, and
// grammar.To to hand back typed Go. Every spelling of a title, a seniority
// or a working arrangement comes out as its canonical value.
func ExampleTo_titleParts() {
	seniority := grammar.NewWordList("seniority", grammar.FoldCase())
	titles := grammar.NewWordList("titles", grammar.FoldCase(), grammar.LooseSpacing())
	arrangements := grammar.NewWordList("arrangements", grammar.FoldCase(), grammar.LooseSpacing())
	for l, rules := range map[*grammar.WordList]string{
		seniority:    "Senior, Snr, Sr\nLead\nJunior, Jnr, Jr",
		titles:       "Software Engineer, Software Developer, SWE, Developer\nProduct Manager, PM",
		arrangements: "Remote, WFH, home based\nHybrid\nOnsite, on-site, office based",
	} {
		if err := l.AddRules(rules); err != nil {
			fmt.Println(err)
			return
		}
	}

	g := grammar.MustCompile(`
grammar Title {
    token TOP         { [ <seniority> \s+ ]? <title> [ \s* <.dash> \s* <team> ]? [ \s* '(' <arrangement> ')' ]? }
    token seniority   { @seniority }
    token title       { @titles }
    token arrangement { @arrangements }
    token dash        { '-' | '–' | '|' }
    token team        { \w+ [ ' ' \w+ ]* }
}`, seniority, titles, arrangements)

	// Capture names fill the fields of the same names, ignoring case: each
	// word list's rule gives its canonical value, and team its text.
	type Title struct {
		Seniority, Title, Team, Arrangement string
	}
	for _, text := range []string{
		"Snr SWE – Payments (WFH)",
		"product manager | Growth (office based)",
		"Lead Software Developer",
	} {
		t, err := grammar.To[Title](g.Parse(text))
		fmt.Printf("%+v %v\n", t, err)
	}
	// Output:
	// {Seniority:Senior Title:Software Engineer Team:Payments Arrangement:Remote} <nil>
	// {Seniority: Title:Product Manager Team:Growth Arrangement:Onsite} <nil>
	// {Seniority:Lead Title:Software Engineer Team: Arrangement:} <nil>
}

// A rule that takes arguments: field matches any labelled field, given its
// label, what comes between the two if it isn't a colon, and a unit to
// leave out of the value, if there is one.
func ExampleCompile_parameters() {
	g := grammar.MustCompile(`
grammar Posting {
    token TOP { <salary=.field('Salary')> \n <hours=.field('Hours', ' =', 'hours')> }
    token field($label, $sep = ':', $unit?) {
        $label $sep \h* $<value>=[ \N+? ] [ \h* $unit ]? $$
    }
}`)
	m := g.Parse("Salary: £45k\nHours = 37.5 hours")
	fmt.Printf("%q\n", m.At("salary.value.~").Str())
	fmt.Printf("%q\n", m.At("hours.value.~").Str())
	// Output:
	// "£45k"
	// "37.5"
}

// A list nested by its indentation: each level passes on its own, and two
// spaces more, so an item belongs to the one it's indented under.
func ExampleCompile_indentation() {
	g := grammar.MustCompile(`
grammar Skills {
    token TOP { <item('')>+ }
    token item($indent) { $indent '- ' $<name>=[ \N+ ] \n <item("$indent  ")>* }
}`)
	m := g.Parse(`- Languages
  - Go
  - Raku
- Databases
  - SQL
    - Postgres
`)
	var show func(items []*scalar.SV, depth int)
	show = func(items []*scalar.SV, depth int) {
		for _, item := range items {
			fmt.Printf("%d %s\n", depth, item.At("name.~"))
			show(item.At("item").AV().Items(), depth+1)
		}
	}
	show(m.At("item").AV().Items(), 1)
	// Output:
	// 1 Languages
	// 2 Go
	// 2 Raku
	// 1 Databases
	// 2 SQL
	// 3 Postgres
}

// A capture passed to a rule, which needs an empty block, {}, between the
// two, in Raku as here.
func ExampleCompile_passedCapture() {
	const quoted = `
grammar Quoted {
    token TOP { <open> $<title>=[ \w+ ] {} <close($<open>)> }
    token open { '"' | '*' }
    token close($mark) { $mark }
}`
	g := grammar.MustCompile(quoted)
	fmt.Println(g.Find(`Role: "Analyst*, *Engineer*`).At("title.~"))
	_, err := grammar.Compile(strings.Replace(quoted, "{}", "", 1))
	fmt.Println(err)
	// Output:
	// Engineer
	// grammar: line 3, column 60: in TOP: $<open> isn't ready to use here, as in Raku: put {} between its capture and here
}

// One grammar for every currency: the rule a search starts at takes the
// currency, and Args gives it.
func ExampleArgs() {
	pay := grammar.MustCompile(`
grammar Pay {
    token TOP($currency) { $currency <amount> }
    token amount { \d+ k? }
}`)
	text := "£45k in London, €50k in Dublin or US$60k in Austin"
	for _, currency := range []string{"£", "€", "US$"} {
		fmt.Println(currency, pay.Find(text, grammar.Args(currency)).At("amount.~"))
	}
	// Output:
	// £ 45k
	// € 50k
	// US$ 60k
}

// A check given values as well as the match: each call of number sets its
// own limit, and atMost is told it.
func ExampleAssertion_values() {
	atMost := grammar.Assertion("atMost", func(m *scalar.SV, args ...*scalar.SV) bool {
		return scalar.NumCmp(m.At("~"), args[0]) <= 0
	})
	g := grammar.MustCompile(`
grammar Shifts {
    token TOP { <hours=.number(24)> ' hours, ' <days=.number: 7> ' days' }
    token number($max) { \d+ <?{ atMost($/, $max) }> }
}`, atMost)
	for _, text := range []string{"12 hours, 4 days", "48 hours, 4 days", "8 hours, 9 days"} {
		fmt.Printf("%-16s %v\n", text, g.Parse(text).Defined())
	}
	// Output:
	// 12 hours, 4 days true
	// 48 hours, 4 days false
	// 8 hours, 9 days  false
}

// The same in Go: Params says what a rule takes, as Raku writes it, Var is
// one of them, and CallWith passes it.
func ExampleParams() {
	atMost := func(m *scalar.SV, args ...*scalar.SV) bool {
		return scalar.NumCmp(m.At("0.~"), args[0]) <= 0
	}
	g := grammar.New("Week").
		Token("TOP", grammar.Seq(
			grammar.CallWith("field", "Hours", 40), grammar.Lit(", "),
			grammar.SilentWith("field", "Days", 7, 3))).
		Token("field", grammar.Params(grammar.Seq(
			grammar.Var("label"), grammar.Lit(": "), grammar.Capture(grammar.Plus(grammar.Digit)),
			grammar.AssertWith("atMost", atMost, grammar.Var("max")),
			grammar.AssertNotWith("atMost", atMost, grammar.Var("over")),
		), "$label, $max, $over = 0"))
	for _, text := range []string{"Hours: 37, Days: 5", "Hours: 37, Days: 3", "Hours: 50, Days: 5"} {
		fmt.Printf("%s: %q\n", text, g.Parse(text).At("field.0.~").Str())
	}
	// Output:
	// Hours: 37, Days: 5: "37"
	// Hours: 37, Days: 3: ""
	// Hours: 50, Days: 5: ""
}

// A variable of the rule's own, which says once what comes between the
// parts of a line.
func ExampleCompile_variable() {
	g := grammar.MustCompile(`
grammar Line {
    token TOP { :my $sep = ' | '; <title> $sep <place> $sep <pay> }
    token title { [ \w+ ]+ % ' ' }
    token place { \w+ }
    token pay   { '£' \d+ k }
}`)
	m := g.Parse("Staff Nurse | Leeds | £31k")
	fmt.Println(m.At("title.~"), "in", m.At("place.~"), "for", m.At("pay.~"))
	// Output:
	// Staff Nurse in Leeds for £31k
}

// A dynamic variable, which the rules TOP calls can use: once the first
// currency is known, a second one must be the same, or be left out.
func ExampleCompile_dynamicVariable() {
	g := grammar.MustCompile(`
grammar Range {
    token TOP { <currency> {} :my $*CURRENCY = $<currency>; <min=.amount> ' to ' <max=.pay> }
    token currency { '£' | '€' }
    token pay { $*CURRENCY? <amount> }
    token amount { \d+ k? }
}`)
	for _, text := range []string{"£30k to £40k", "€30k to 40k", "£30k to €40k"} {
		fmt.Println(text, g.Parse(text).Defined())
	}
	// Output:
	// £30k to £40k true
	// €30k to 40k true
	// £30k to €40k false
}

// A dynamic variable from Go: With gives every rule the currency, the
// variants of a proto included. Without it, the first rule to use the
// variable is an error.
func ExampleWith() {
	g := grammar.MustCompile(`
grammar Pay {
    token TOP { <pay> }
    proto token pay {*}
    token pay:sym<salary> { <amount> k }
    token pay:sym<rate> { <amount> ' an hour' }
    token amount { $*CURRENCY \d+ }
}`)
	text := "£45k in London, €30 an hour in Dublin"
	for _, currency := range []string{"£", "€"} {
		fmt.Println(g.Find(text, grammar.With("CURRENCY", currency)).At("~"))
	}
	_, err := g.FindErr(text)
	var missing *grammar.VariableError
	if errors.As(err, &missing) {
		fmt.Println(missing.Name, missing.Rule)
		fmt.Println(missing.Error())
	}
	// Output:
	// £45k
	// €30 an hour
	// $*CURRENCY amount
	// grammar Pay: $*CURRENCY isn't there, in amount from line 1, column 1: declare it with :my in a rule that calls the one using it, or give it with With
}

// The same in Go: My declares a variable, and Var uses it, in this rule, or
// if it's dynamic, with a *, in those it calls.
func ExampleMy() {
	g := grammar.New("Range").
		Token("TOP", grammar.Seq(
			grammar.My("sep", " to "),
			grammar.Call("currency"), grammar.My("*CURRENCY", grammar.Backref("currency")),
			grammar.AliasOnly("min", "amount"), grammar.Var("sep"), grammar.AliasOnly("max", "pay"))).
		Token("currency", grammar.Alt(grammar.Lit("£"), grammar.Lit("€"))).
		Token("pay", grammar.Seq(grammar.Opt(grammar.Var("*CURRENCY")), grammar.Call("amount"))).
		Token("amount", grammar.Seq(grammar.Plus(grammar.Digit), grammar.Opt(grammar.Lit("k"))))
	for _, text := range []string{"£30k to £40k", "£30k to €40k"} {
		fmt.Println(text, g.Parse(text).Defined())
	}
	// Output:
	// £30k to £40k true
	// £30k to €40k false
}
