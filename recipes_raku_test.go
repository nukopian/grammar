package grammar_test

// TestRecipesMatchRaku runs the grammars of each recipe in
// the recipe files in Raku, on the texts the recipe searches, and
// checks that grammar finds the same matches, captures and positions
// included. The grammars come from the recipe's own source, so the two
// can't drift; recipeTexts gives each recipe's texts, and anything Raku
// needs besides. A recipe with a grammar must have an entry, saying why
// when it's skipped.

import (
	"fmt"
	"go/ast"
	"go/doc"
	"go/parser"
	"go/token"
	"os"
	"os/exec"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"testing"

	"github.com/nukopian/grammar"
	"github.com/nukopian/scalar"
)

type recipeRaku struct {
	texts []string
	// lists and patterns are word lists and pattern lists, as Raku arrays;
	// lists are exact, as Raku's are.
	lists, patterns map[string][]string
	// raku is Raku code to run first, such as a sub for a code assertion,
	// and checks are the same in Go.
	raku   string
	checks []grammar.Use
	skip   string // why the recipe isn't compared, if it isn't
}

var recipeTexts = map[string]recipeRaku{
	"ExampleTo_pay":                     {texts: []string{posting}},
	"ExampleGrammar_ParseNative_pay":    {texts: []string{"£45k – £55,000 per annum", "£18.50 per hour", "negotiable"}},
	"ExampleMatch_At_paths":             {texts: []string{"£45,000 - £55,000 per year", "£600"}},
	"ExampleMatch_Chunks":               {texts: []string{"Pays £45,000 to £55,000, plus £500 for a referral."}},
	"ExampleToNative_structs":           {texts: []string{"£45k – £55,000 per year, 37 hours", "Days £150 per day, nights £21.50 per hour, 12 hours.", "negotiable"}},
	"ExampleGrammar_Native_declared":    {texts: []string{"Days are 37.5 hours per week, and nights 12 hours.", "8 hours per day", "8 hours per shift"}},
	"ExampleGrammar_ParseScalar_either": {texts: []string{"Go (3), SQL (5)", "Go"}},
	"ExampleGrammar_ParseErrNative_why": {texts: []string{"£45,000 per year", "£450 per shift", "Nights £21 per hour, days £18 per hour.", "Nights £21 or more"}},
	"ExampleAssertion_native": {
		texts: []string{"Ref 20417: £450, or 60 per hour. 8 hours a day, not 48 hours a day."},
		raku:  `sub pay($/) { $<cur>.defined || $<per>.defined }; sub atMost($/, $max) { +$<num> <= $max }`,
		checks: []grammar.Use{
			grammar.Assertion("pay", func(m grammar.Match) bool {
				return m.Get("cur").Defined() || m.Get("per").Defined()
			}),
			grammar.Assertion("atMost", func(m grammar.Match, args ...string) bool {
				n, _ := strconv.Atoi(m.Get("num").Text())
				limit, _ := strconv.Atoi(args[0])
				return n <= limit
			}),
		},
	},
	"ExampleMatch_reading": {texts: []string{
		"Python shop. Skills: Go (3 years), C++, SQL (5 years). Apply now.", "Go, C++ (2 years)", "Go (3 years) and more",
	}},
	"ExampleGrammar_FindAll_longestOrFirst":   {texts: []string{"Remote first, with a hybrid option for on-site days."}},
	"ExampleGrammar_Find_phrasesInARule":      {texts: []string{"Sales Assistant Manager, Leeds"}},
	"ExampleGrammar_FindAll_characterClasses": {texts: []string{"Day rate: £450, €500 or $520.50, depending on the client."}},
	"ExampleGrammar_Find_separatedList":       {texts: []string{"Senior SWE. Skills: Go, Raku, C++, C# and SQL. Nice to have: Rust."}},
	"ExampleGrammar_FindAll_wordsAndLines": {texts: []string{
		"Java and JavaScript, not Javanese; Java.",
		"About us: we hire.\nRequirements: Go, SQL.\nNice to have: Raku: any.\n  Benefits: lots.",
	}},
	"ExampleGrammar_FindAll_lookarounds": {texts: []string{
		"£45k basic, plus a £5k bonus, and £2k relocation.",
		"From £40k, up to £60k for the right person. Up to £5k bonus.",
	}},
	"ExampleGrammar_FindAll_brackets":          {texts: []string{"Senior SWE (Hybrid) - London (on-site) (full-time)"}},
	"ExampleGrammar_FindAll_hours":             {texts: []string{"Hours: 9am - 5:30pm, Fridays 8:30am to 4pm."}},
	"ExampleGrammar_FindAll_backreference":     {texts: []string{`Role: "Data Engineer", or 'Analyst" (quotes that don't pair).`}},
	"ExampleGrammar_Parse_aliases":             {texts: []string{"30 - 40"}},
	"ExampleGrammar_FindAll_backtracking":      {texts: []string{"Engineering and testing"}},
	"ExampleGrammar_FindAll_significantSpaces": {texts: []string{"£40k per   annum, £30k perannum, £35k PER ANNUM"}},
	"ExampleGrammar_FindAll_postcodes": {texts: []string{
		"Offices: EC1A 1BB (Old Street) and SW1A 2AA.", "EC1A 1BB", "EC1A 1BB (Old Street)",
	}},
	"ExampleGrammar_Parse_trailingSeparator": {texts: []string{"go, raku, sql,"}},
	"ExampleGrammar_Parse_givingBack":        {texts: []string{"senior regional sales manager"}},
	"ExampleGrammar_FindAll_frugal":          {texts: []string{"<b>Salary</b>: £40k. <b>Hours</b>: 37.5"}},
	"ExampleGrammar_FindAll_conjunction":     {texts: []string{"Quote ref JR104523 when you apply, ASAP, before 2027."}},
	"ExampleGrammar_FindAll_emptyCapture":    {texts: []string{"£18 per hour, £150 a shift, £400 per day"}},
	"ExampleActions_methods":                 {texts: []string{"Salary: £45k – £55,000, plus a bonus."}},
	"ExampleTo_title": {texts: []string{
		"Senior Data Engineer (Contract, Remote)", "Data Engineer", "data engineer wanted!",
	}},
	"ExampleToAll_bands":                  {texts: []string{"Roles at Band 5, Band 6 and band 8a."}},
	"ExampleCaps_title":                   {texts: []string{"Senior Data Engineer (Contract, Remote)"}},
	"ExampleGrammar_Subparse_reading":     {texts: []string{"Skills: Go, Raku and SQL. Nice to have: Rust."}},
	"ExampleWordLists_rates":              {skip: "its word lists fold case and make canonical values, which Raku's arrays don't"},
	"ExampleNewWordList_titles":           {skip: "its word list's options, such as Plurals and JoinedSpacing, go beyond Raku"},
	"ExampleGrammar_FindAll_workingHours": {texts: []string{"37.5 hours per week, 9am – 5:30pm, or 12-hour shifts."}},
	"ExampleGrammar_Split_sections": {texts: []string{
		"We're hiring. What you will do: lead a team. About you: you like Go. How to apply: email us.",
	}},
	"ExampleGrammar_FindAll_sections": {texts: []string{
		"We're hiring. What you will do: lead a team. About you: you like Go. How to apply: email us.",
	}},
	"ExampleGrammar_FindAll_sharedRules": {texts: []string{"Pay: £45k - £55,000 per annum, plus a bonus of £5k."}},
	"ExampleGrammar_Regex_syntaxInGo":    {skip: "its grammars are made from the rows of its table, which TestSyntaxInGoMatchesRaku runs in Raku"},
	"ExampleNewRole_hours":               {texts: []string{"9am – 5:30pm, or 12-hour shifts."}},
	"ExampleNew_pay":                     {texts: []string{"We pay £45k – £55,000 per annum, plus a £5K bonus."}},
	"ExampleMaxSteps_runaway":            {skip: "its grammars are built to run past grammar's limits, which Raku hasn't got"},
	"ExampleOverlap_phrases": {texts: []string{"In this role you will need Go. Company Profile: we make maps."},
		lists: map[string][]string{"cues": {"In this role you will", "you will need", "Company Profile", "Profile"}}},
	"ExampleRule_rota": {texts: []string{"Shifts: Mon 09:00 - 17:00, Sat 10:00 - 14:00."}},
	"ExampleRe_existing": {texts: []string{"Ref: JOB-20417. Apply by Friday, quoting ref AB123456."},
		patterns: map[string][]string{"refs": {`'JOB-' \d ** 4..*`, `<[A..Z]> ** 2 \d ** 6`}}},
	"ExampleMapOnly_headings":          {skip: "its word list folds case and maps headings to values, which Raku's arrays don't"},
	"ExampleGrammar_Find_rakuLists":    {skip: "its own Raku program, beside it in the guide, runs in Raku by TestRakuParallels"},
	"ExampleNewWordList_raku":          {skip: "its own Raku program, beside it in the guide, runs in Raku by TestRakuParallels"},
	"ExampleCaps_raku":                 {skip: "its own Raku program, beside it in the guide, runs in Raku by TestRakuParallels"},
	"ExampleGrammar_Split_raku":        {skip: "its own Raku program, beside it in the guide, runs in Raku by TestRakuParallels"},
	"ExampleOverlap_raku":              {skip: "its own Raku program, beside it in the guide, runs in Raku by TestRakuParallels"},
	"ExampleExhaustive_raku":           {skip: "its own Raku program, beside it in the guide, runs in Raku by TestRakuParallels"},
	"ExampleGrammar_DiagramText_pay":   {skip: "it draws a grammar, which Raku has nothing like, and parses nothing"},
	"ExampleGrammar_DiagramSVG_page":   {skip: "it draws a grammar, which Raku has nothing like, and parses nothing"},
	"ExampleGrammar_EBNF_pay":          {skip: "it prints a grammar, which Raku has nothing like, and parses nothing"},
	"ExampleExhaustive_splits":         {texts: []string{"Sales and Marketing Manager"}},
	"ExampleRule_raku":                 {skip: "its own Raku program, beside it in the guide, runs in Raku by TestRakuParallels"},
	"ExampleGrammar_FindAll_regexRefs": {texts: []string{"Ref: JOB-20417. Also see JOB-20533."}},
	"ExampleGrammar_Find_regexLongest": {texts: []string{"Engineering Manager, London"}},
	"ExampleGrammar_Find_regexLists":   {texts: []string{"Skills: Go, Raku, SQL."}},
	"ExampleNewWordList_regexSynonyms": {skip: "its word list folds case and makes canonical values, which Raku's arrays don't"},
	"ExampleOverlap_regex": {texts: []string{"in this role you will need"},
		lists: map[string][]string{"cues": {"in this role you will", "you will need"}}},
	"ExampleTo_titleParts":        {skip: "its word lists fold case, loosen spacing and make canonical values, which Raku's arrays don't"},
	"ExampleNewWordList_changing": {skip: "its word list folds case and makes canonical values, which Raku's arrays don't"},
	"ExampleNewWordList_workplace": {skip: "its word list folds case and maps phrases to canonical values, " +
		"which Raku's arrays don't; TestMatchesRaku checks word lists that Raku can"},
	"ExampleForms_duties": {skip: "its word list makes other forms of its phrases, which Raku's arrays don't"},
	"ExampleMustPatternList_hours": {
		texts: []string{"37.5 hours a week, full-time; 4 hrs on call. Part-time considered."},
		patterns: map[string][]string{"hours": {
			`\d+ [ '.' \d+ ]? \s* :i [ hours? | hrs ]`,
			`:i [ full | part ] \- time`,
		}},
	},
	"ExampleAssertion_orderedRange": {
		texts: []string{"Band 5: £28,407 – £34,581. Band 6 (a typo): £43,742 – £35,392."},
		raku:  `sub ordered($/) { +$<min>.Str.subst(',', '', :g) <= +$<max>.Str.subst(',', '', :g) }`,
		checks: []grammar.Use{grammar.Assertion("ordered", func(m *scalar.SV) bool {
			num := func(m *scalar.SV) float64 { return m.At("~").S(`,`, "", "gr").Num() }
			return num(m.At("min")) <= num(m.At("max"))
		}, "min", "max")},
	},
	"ExampleCompile_parameters":      {texts: []string{"Salary: £45k\nHours = 37.5 hours", "Salary: £45k\nHours: 37.5"}},
	"ExampleCompile_indentation":     {texts: []string{"- Languages\n  - Go\n  - Raku\n- Databases\n  - SQL\n    - Postgres\n"}},
	"ExampleCompile_passedCapture":   {texts: []string{`Role: "Analyst*, *Engineer*`}},
	"ExampleCompile_variable":        {texts: []string{"Staff Nurse | Leeds | £31k"}},
	"ExampleCompile_dynamicVariable": {texts: []string{"£30k to £40k", "€30k to 40k", "£30k to €40k"}},
	"ExampleWith":                    {skip: "nothing in it declares its variable, which only With gives; TestWithMatchesRaku runs it"},
	"ExampleArgs":                    {skip: "its TOP takes an argument, which only Args gives; TestArgsMatchRaku runs it"},
	"ExampleAssertion_values": {
		texts: []string{"12 hours, 4 days", "48 hours, 4 days", "8 hours, 9 days"},
		raku:  `sub atMost($/, $max) { $/ <= $max }`,
		checks: []grammar.Use{grammar.Assertion("atMost", func(m *scalar.SV, args ...*scalar.SV) bool {
			return scalar.NumCmp(m.At("~"), args[0]) <= 0
		})},
	},
}

// What Args gives a rule is what Raku's :args does.
func TestArgsMatchRaku(t *testing.T) {
	const src = `grammar Pay { token TOP($currency, $k = 'k') { $currency <amount> $k }; token amount { \d+ } }`
	g := grammar.MustCompile(src)
	var got []string
	for _, c := range []struct {
		text string
		args []any
	}{{"£45k", []any{"£"}}, {"£45k", []any{"€"}}, {"US$60K", []any{"US$", "K"}}, {"245k", []any{2}}} {
		got = append(got, fmt.Sprint(g.Parse(c.text, grammar.Args(c.args...)).Defined()))
	}
	if s := strings.Join(got, " "); s != "true false true true" {
		t.Errorf("grammar gives %s", s)
	}
	if _, err := exec.LookPath("raku"); err != nil {
		t.Skip("raku isn't installed")
	}
	out, err := exec.Command("raku", "-e", src+`
say (G("£45k", "£"), G("£45k", "€"), G('US$60K', 'US$', "K"), G("245k", 2)).join(" ").lc;
sub G($t, *@a) { so Pay.parse($t, :args(@a)) }`).CombinedOutput()
	if s := strings.TrimSpace(string(out)); err != nil || s != strings.Join(got, " ") {
		t.Errorf("Raku gives %s (%v)", s, err)
	}
}

// What With gives a grammar is what a my $*CUR around Raku's .parse does.
func TestWithMatchesRaku(t *testing.T) {
	const src = `grammar Pay { token TOP { <pay> <own>? }; proto token pay {*}; token pay:sym<k> { <n> k }; token pay:sym<h> { <n> h }; ` +
		`token n { $*CUR \d+ }; token own { :my $*CUR = '€'; ' ' <n> } }`
	g := grammar.MustCompile(src)
	var got []string
	for _, c := range []struct {
		text string
		cur  any
	}{{"£45k", "£"}, {"£45k", "€"}, {"US$60h €5", "US$"}, {"US$60h US$5", "US$"}, {"245k", 2}, {"45k", ""}, {"45k", nil}} {
		got = append(got, fmt.Sprint(g.Parse(c.text, grammar.With("CUR", c.cur)).Defined()))
	}
	// One that isn't there can be passed on or assigned, if it isn't used. It's
	// here, not in rakuCases, as other tests match those on other texts.
	const unused = `grammar Unused { token TOP { a [ b $*nope || <c($*nope)> :my $x = $*nope; c ] }; token c($c) { c } }`
	for _, text := range []string{"acc", "ac"} {
		got = append(got, fmt.Sprint(grammar.MustCompile(unused).Parse(text).Defined()))
	}
	if s := strings.Join(got, " "); s != "true false true false true true false true false" {
		t.Errorf("grammar gives %s", s)
	}
	if _, err := exec.LookPath("raku"); err != nil {
		t.Skip("raku isn't installed")
	}
	out, err := exec.Command("raku", "-e", src+"\n"+unused+`
say (G("£45k", "£"), G("£45k", "€"), G('US$60h €5', 'US$'), G('US$60h US$5', 'US$'), G("245k", 2), G("45k", ""), G("45k", Any),
    so(Unused.parse('acc')), so(Unused.parse('ac'))).join(" ").lc;
sub G($t, $c) { my $*CUR = $c; so Pay.parse($t) }`).CombinedOutput()
	if s := strings.TrimSpace(string(out)); err != nil || s != strings.Join(got, " ") {
		t.Errorf("Raku gives %s (%v)", s, err)
	}
}

func TestRecipesMatchRaku(t *testing.T) {
	examplesMatchRaku(t, recipeFiles, "recipeTexts", recipeTexts)
}

// examplesMatchRaku compares the grammars of the examples in files with
// Raku's, on the texts that texts, the table called table, gives.
func examplesMatchRaku(t *testing.T, files []string, table string, texts map[string]recipeRaku) {
	t.Helper()
	grammars := recipeGrammarsByExample(t, files)
	type search struct {
		example, name string
		g             *grammar.Grammar
		text          string
	}
	var searches []search
	var raku []rakuSearch
	for example, srcs := range grammars {
		entry, ok := texts[example]
		switch {
		case !ok:
			t.Errorf("%s has a grammar, but no entry in %s: give the texts it searches, or why it's skipped", example, table)
			continue
		case entry.skip != "":
			t.Logf("%s not compared with Raku: %s", example, entry.skip)
			continue
		}
		uses := append([]grammar.Use{}, entry.checks...)
		for name, phrases := range entry.lists {
			l := grammar.NewWordList(name)
			for _, p := range phrases {
				l.Add(p)
			}
			uses = append(uses, l)
		}
		for name, ps := range entry.patterns {
			uses = append(uses, grammar.MustPatternList(name, ps...))
		}
		lists := map[string][]string{}
		for name, ps := range entry.lists {
			lists[name] = ps
		}
		for name, ps := range entry.patterns {
			lists[name] = ps
		}
		all := strings.Join(srcs, "\n")
		for _, src := range srcs {
			g, err := grammar.Compile(src, uses...)
			if err != nil {
				t.Errorf("%s: %v", example, err)
				continue
			}
			uses = append(uses, g) // a later grammar may extend it
			if g.IsRole() {
				continue // a role is only rules for grammars to take in
			}
			for _, text := range entry.texts {
				searches = append(searches, search{example, g.Name(), g, text})
				raku = append(raku, rakuSearch{Src: all, Name: g.Name(), Text: text, Lists: lists, Raku: entry.raku})
			}
		}
	}
	for example := range texts {
		if _, ok := grammars[example]; !ok {
			t.Errorf("%s has %s, which isn't an example with a grammar", table, example)
		}
	}
	if _, err := exec.LookPath("raku"); err != nil {
		t.Log("Raku not compared: raku isn't installed")
		return
	}
	want := rakuFindAll(t, raku)
	for i, s := range searches {
		got := s.g.FindAll(s.text)
		for _, m := range got.All() {
			stripMade(m) // Raku's lists make no canonical values
		}
		if d := got.Diff(want.Get(i)); d != "" {
			gj, _ := got.MarshalJSON()
			wj, _ := want.Get(i).MarshalJSON()
			t.Errorf("%s, grammar %s, on %q, matches differently in Raku: %s\n got: %s\nwant: %s", s.example, s.name, s.text, d, gj, wj)
		}
	}
}

// recipeGrammarsByExample is the grammars in each Example function in
// files, in the order they're written: its raw strings
// that declare one, or a role.
func recipeGrammarsByExample(t *testing.T, files []string) map[string][]string {
	t.Helper()
	declares := regexp.MustCompile(`(?m)^\s*(grammar|role)\s+\w+`)
	out := map[string][]string{}
	var decls []ast.Decl
	for _, file := range files {
		f, err := parser.ParseFile(token.NewFileSet(), file, nil, 0)
		if err != nil {
			t.Fatal(err)
		}
		decls = append(decls, f.Decls...)
	}
	for _, d := range decls {
		fn, ok := d.(*ast.FuncDecl)
		if !ok || !strings.HasPrefix(fn.Name.Name, "Example") {
			continue
		}
		ast.Inspect(fn, func(n ast.Node) bool {
			lit, ok := n.(*ast.BasicLit)
			if !ok || lit.Kind != token.STRING || !strings.HasPrefix(lit.Value, "`") {
				return true
			}
			if s, err := strconv.Unquote(lit.Value); err == nil && declares.MatchString(s) {
				out[fn.Name.Name] = append(out[fn.Name.Name], s)
			}
			return true
		})
	}
	return out
}

// stripMade deletes made values throughout a match.
func stripMade(m *scalar.SV) {
	switch m.Kind() {
	case scalar.HashRef:
		m.Delete("made")
		for _, v := range m.HV().All() {
			stripMade(v)
		}
	case scalar.ArrayRef:
		for _, v := range m.AV().All() {
			stripMade(v)
		}
	}
}

// TestSyntaxInGoMatchesRaku runs each row of the table in
// ExampleGrammar_Regex_syntaxInGo in Raku, written as the recipe writes
// it, on the recipe's text, and compares the matches with grammar's.
func TestSyntaxInGoMatchesRaku(t *testing.T) {
	f, err := parser.ParseFile(token.NewFileSet(), "example_howto_test.go", nil, 0)
	if err != nil {
		t.Fatal(err)
	}
	var rows []string
	var text string
	for _, d := range f.Decls {
		fn, ok := d.(*ast.FuncDecl)
		if !ok || fn.Name.Name != "ExampleGrammar_Regex_syntaxInGo" {
			continue
		}
		ast.Inspect(fn, func(n ast.Node) bool {
			switch n := n.(type) {
			case *ast.CompositeLit: // a row: {`syntax`, node}
				if len(n.Elts) == 2 {
					if lit, ok := n.Elts[0].(*ast.BasicLit); ok && strings.HasPrefix(lit.Value, "`") {
						rows = append(rows, lit.Value[1:len(lit.Value)-1])
					}
				}
			case *ast.AssignStmt: // text := "…"
				if id, ok := n.Lhs[0].(*ast.Ident); ok && id.Name == "text" {
					text, _ = strconv.Unquote(n.Rhs[0].(*ast.BasicLit).Value)
				}
			}
			return true
		})
	}
	if len(rows) < 10 || text == "" {
		t.Fatalf("found %d rows and text %q in ExampleGrammar_Regex_syntaxInGo", len(rows), text)
	}
	big := func(m *scalar.SV) bool { return m.At("~").Num() >= 100 }
	langs := grammar.NewWordList("langs")
	langs.Add("Go").Add("Raku").Add("SQL")
	var searches []rakuSearch
	var got []*scalar.AV
	for _, row := range rows {
		src := "grammar G {\n    regex TOP { " + row + " }\n    token num { \\d+ }\n}"
		g, err := grammar.Compile(src, grammar.Assertion("big", big), langs)
		if err != nil {
			t.Fatalf("%s: %v", row, err)
		}
		found := g.FindAll(text)
		for _, m := range found.All() {
			stripMade(m) // Raku's lists make no canonical values
		}
		got = append(got, found)
		searches = append(searches, rakuSearch{
			Src: src, Text: text,
			Lists: map[string][]string{"langs": {"Go", "Raku", "SQL"}},
			Raku:  "sub big($m) { +$m.Str >= 100 }",
		})
	}
	if _, err := exec.LookPath("raku"); err != nil {
		t.Log("Raku not compared: raku isn't installed")
		return
	}
	want := rakuFindAll(t, searches)
	for i, row := range rows {
		if d := got[i].Diff(want.Get(i)); d != "" {
			t.Errorf("%s matches differently in Raku: %s", row, d)
		}
	}
}

// TestPayGrammarIsTheTours checks that payGrammar, which the recipes for
// when a grammar won't match use, is the grammar the tour ends with, as
// the guide says, and so is run in Raku by TestTourMatchesRaku.
func TestPayGrammarIsTheTours(t *testing.T) {
	doc, err := os.ReadFile(tourPath)
	if err != nil {
		t.Fatal(err)
	}
	var steps []string
	for _, m := range tourStep.FindAllStringSubmatch(string(doc), -1) {
		steps = append(steps, m[1])
	}
	if len(steps) == 0 {
		t.Fatal("no tour steps in the guide")
	}
	if last := strings.TrimSpace(steps[len(steps)-1]); last != strings.TrimSpace(payGrammar) {
		t.Errorf("payGrammar isn't the tour's last grammar:\n%s\nthe tour's:\n%s", payGrammar, last)
	}
}

// rakuParallel is a Raku program in docs/HOWTO.md, after the marker
// <!-- raku: ExampleX -->, that must print what the Go recipe ExampleX
// prints. The one marked prelude comes first in each of them.
var rakuParallel = regexp.MustCompile("(?s)<!-- raku: (\\w+) -->\n```raku\n(.*?)```\n")

// TestRakuParallels runs each Raku program in the guide's layer on Raku
// in Rakudo, and checks it prints what its Go recipe prints. Each recipe
// whose name ends _raku… needs one.
func TestRakuParallels(t *testing.T) {
	guide, err := os.ReadFile(tourPath)
	if err != nil {
		t.Fatal(err)
	}
	outputs := map[string]string{}
	for _, file := range recipeFiles {
		f, err := parser.ParseFile(token.NewFileSet(), file, nil, parser.ParseComments)
		if err != nil {
			t.Fatal(err)
		}
		for _, ex := range doc.Examples(f) {
			name := "Example" + ex.Name // a lone file's examples keep their suffix in Name
			outputs[name] = ex.Output
			suffix := name[strings.LastIndex(name, "_")+1:]
			if strings.HasPrefix(suffix, "raku") && !strings.Contains(string(guide), "<!-- raku: "+name+" -->") {
				t.Errorf("%s has no Raku program in the guide: add <!-- raku: %s --> before a ```raku block", name, name)
			}
		}
	}
	var prelude string
	type program struct{ name, src string }
	var programs []program
	for _, m := range rakuParallel.FindAllStringSubmatch(string(guide), -1) {
		if m[1] == "prelude" {
			prelude = m[2]
			continue
		}
		if _, ok := outputs[m[1]]; !ok {
			t.Errorf("a Raku program is marked %s, which isn't a recipe", m[1])
			continue
		}
		programs = append(programs, program{m[1], m[2]})
	}
	if len(programs) == 0 {
		t.Fatal("no Raku programs in the guide")
	}
	// The prelude is the posting and the pay grammar the Go recipes use.
	if !strings.Contains(prelude, `"`+posting+`"`) || !strings.Contains(prelude, strings.TrimSpace(payGrammar)) {
		t.Errorf("the Raku prelude isn't the tour's posting and payGrammar:\n%s", prelude)
	}
	if _, err := exec.LookPath("raku"); err != nil {
		t.Log("Raku not compared: raku isn't installed")
		return
	}
	got := make([]string, len(programs))
	errs := make([]error, len(programs))
	var wg sync.WaitGroup
	for i, p := range programs {
		wg.Add(1)
		go func() {
			defer wg.Done()
			var stderr strings.Builder
			cmd := exec.Command("raku", "-e", prelude+p.src)
			cmd.Stderr = &stderr
			out, err := cmd.Output()
			if err != nil {
				err = fmt.Errorf("%v: %s", err, stderr.String())
			}
			got[i], errs[i] = string(out), err
		}()
	}
	wg.Wait()
	for i, p := range programs {
		if errs[i] != nil {
			t.Errorf("%s's Raku: %v", p.name, errs[i])
			continue
		}
		if g, w := strings.TrimSpace(got[i]), strings.TrimSpace(outputs[p.name]); g != w {
			t.Errorf("%s's Raku prints\n%s\nwhere its Go recipe prints\n%s", p.name, g, w)
		}
	}
}
