package grammar

import (
	"fmt"
	"strings"
	"testing"

	"github.com/nukopian/scalar"
)

var pay = MustCompile(`
grammar Pay {
    token TOP    { <min=money> [ <.sep> <max=money> ]? <period>? }
    token money  { '£' \s? <amount> }
    token amount { <num> [ $<k>=[:i k] ]? }
    token num    { \d ** 1..3 [ ',' \d ** 3 ]* [ '.' \d+ ]? }
    token sep    { \s* [ '-' | '–' | to ] \s* }
    token period { :i \s* [ 'p.a.' | pa | per \s+ [ annum | year | hour | day ] ] }
}`)

type payActions struct{}

func (payActions) Amount(m *scalar.SV) any {
	n := m.At("num.~").S(`,`, "", "gr").Num()
	if m.At("k").Defined() {
		n *= 1000
	}
	return n
}

func (payActions) Period(m *scalar.SV) any {
	switch p := strings.ToLower(m.At("~").Str()); {
	case strings.Contains(p, "hour"):
		return "Hourly"
	case strings.Contains(p, "day"):
		return "Daily"
	}
	return "Annual"
}

func TestActions(t *testing.T) {
	for _, c := range []struct {
		in       string
		min, max float64
		period   string
	}{
		{"£45,000 - £55,000 per annum", 45000, 55000, "Annual"},
		{"£45k to £55K", 45000, 55000, ""},
		{"£18.50 per hour", 18.5, -1, "Hourly"},
	} {
		m := pay.Subparse(c.in, Actions(payActions{}))
		if got := m.At("min.amount.made").Num(); got != c.min {
			t.Errorf("%q: min %v, want %v", c.in, got, c.min)
		}
		if got := m.At("max.amount.made").Or(-1).Num(); got != c.max {
			t.Errorf("%q: max %v, want %v", c.in, got, c.max)
		}
		if got := m.At("period.made").Str(); got != c.period {
			t.Errorf("%q: period %q, want %q", c.in, got, c.period)
		}
	}
}

func TestActionsMap(t *testing.T) {
	m := pay.Parse("£5k", Actions(map[string]func(*scalar.SV) any{
		"TOP": func(m *scalar.SV) any { return "top:" + m.At("~").Str() },
	}))
	if got := m.At("made").Str(); got != "top:£5k" {
		t.Errorf("made %q", got)
	}
}

func TestActionsWrongSignature(t *testing.T) {
	defer func() {
		if r := recover(); r == nil || !strings.Contains(r.(string), "not func(*scalar.SV) any") {
			t.Errorf("recovered %v", r)
		}
	}()
	pay.Parse("£5k", Actions(badActions{}))
}

type badActions struct{}

func (badActions) Amount(s string) string { return s }

// A grammar built in Go matches as the same grammar compiled from Raku
// syntax does.
func TestBuilderMatchesSyntax(t *testing.T) {
	built := New("Pay").
		Token("TOP", Seq(Alias("min", "money"), Opt(Seq(Silent("sep"), Alias("max", "money"))), Opt(Call("period")))).
		Token("money", Seq(Lit("£"), Opt(Space), Call("amount"))).
		Token("amount", Seq(Call("num"), Opt(Named("k", IgnoreCase(Lit("k")))))).
		Token("num", Seq(Repeat(Digit, 1, 3), Star(Seq(Lit(","), Repeat(Digit, 3, 3))), Opt(Seq(Lit("."), Plus(Digit))))).
		Token("sep", Seq(Star(Space), Alt(Lit("-"), Lit("–"), Lit("to")), Star(Space))).
		Token("period", IgnoreCase(Seq(Star(Space), Alt(Lit("p.a."), Lit("pa"),
			Seq(Lit("per"), Plus(Space), Alt(Lit("annum"), Lit("year"), Lit("hour"), Lit("day")))))))
	for _, in := range []string{"£45,000 - £55,000 per annum", "£45k to £55K", "£18.50 per hour", "nope"} {
		if d := built.Subparse(in).Diff(pay.Subparse(in)); d != "" {
			t.Errorf("%q: %s", in, d)
		}
	}
}

func TestRe(t *testing.T) {
	g := New("R").Token("TOP", Seq(Re(`[a-z]+(?=\d)`), Capture(Re(`\d+`))))
	m := g.Parse("abc123")
	if m.At("0.~").Str() != "123" {
		t.Errorf("got %v", m)
	}
	if g.Parse("abc").Defined() {
		t.Error("abc matched")
	}
	ci := New("R").Token("TOP", IgnoreCase(Re(`abc`)))
	if !ci.Parse("ABC").Defined() {
		t.Error("IgnoreCase didn't reach Re")
	}
}

// An extension's rule replaces its parent's wherever the parent calls it.
func TestExtend(t *testing.T) {
	us := MustCompile(`grammar PayUS is Pay { token money { '$' <amount> } }`, pay)
	m := us.Subparse("$60k - $70k")
	if got := m.At("max.amount.~").Str(); got != "70k" {
		t.Errorf("max %q in %v", got, m)
	}
	if us.Subparse("£60k").Defined() {
		t.Error("PayUS still matches £")
	}
	built := pay.Extend("PayEUR").Token("money", Seq(Lit("€"), Call("amount")))
	if !built.Subparse("€5k").Defined() {
		t.Error("PayEUR didn't match €")
	}
}

func TestFind(t *testing.T) {
	text := "Salary: £45,000 - £55,000 p.a. Bonus up to £5k."
	if got := pay.Find(text).At("~").Str(); got != "£45,000 - £55,000 p.a." {
		t.Errorf("Find: %q", got)
	}
	all := pay.FindAll(text)
	var got []string
	for _, m := range all.All() {
		got = append(got, m.At("~").Str()+"@"+m.At("from").Str())
	}
	if want := "£45,000 - £55,000 p.a.@8,£5k@43"; strings.Join(got, ",") != want {
		t.Errorf("FindAll: %s, want %s", strings.Join(got, ","), want)
	}
	if pay.Find("no money here").Defined() {
		t.Error("Find matched")
	}
}

func TestRuleOption(t *testing.T) {
	if got := pay.Parse("12,500", Rule("num")).At("~").Str(); got != "12,500" {
		t.Errorf("got %q", got)
	}
}

// The match is ordinary scalar data, so To turns it into a struct.
func TestTo(t *testing.T) {
	type amount struct {
		Text string `json:"~"`
		From int    `json:"from"`
	}
	type match struct {
		Money []amount `json:"money"`
	}
	got, err := scalar.To[match](pay.Parse("£1 - £2"))
	if err != nil {
		t.Fatal(err)
	}
	if len(got.Money) != 2 || got.Money[1].Text != "£2" || got.Money[1].From != 5 {
		t.Errorf("got %+v", got)
	}
}

func TestCompileErrors(t *testing.T) {
	for _, c := range []struct{ src, want string }{
		{`grammar G { token TOP { a - b } }`, `line 1, column 27: '-' must be quoted`},
		{`grammar G { token TOP { <nope> } }`, `rule TOP calls <nope>, which doesn't exist`},
		{`grammar G { method TOP { a } }`, `expected token, regex or rule`},
		{`grammar G { token TOP { a { say 1 } } }`, `code blocks aren't supported`},
		{`grammar G { token TOP { a % ',' } }`, `% needs a quantifier`},
		{`grammar G { token TOP { a }; token TOP { b } }`, `TOP is declared twice`},
		{`grammar G is H { token TOP { a } }`, `no grammar or role H: declare it earlier`},
		{`grammar G { token TOP { @nope } }`, `no word list @nope: pass it to Compile`},
		{`grammar G { token TOP { <@nope> } }`, `no pattern list @nope`},
		{`grammar G { token TOP { a } }; grammar G2 is G is G { token TOP { b } }`, `already has parent G`},
		{`role R { token x { a } }; grammar G is R { token TOP { b } }`, `R is a role: use does`},
		{`grammar R { token x { a } }; grammar G does R { token TOP { b } }`, `R is a grammar, not a role`},
		{`role R1 { token x { a } }; role R2 { token x { b } }; grammar G does R1 does R2 { token TOP { <x> } }`,
			`rule x is in both R1 and R2; define it in G to choose`},
		{"grammar G { token TOP { a } }\nstray", `expected grammar or role`},
		{`grammar G {
		    token TOP { <[a..z }
		}`, `line 3`},
	} {
		_, err := Compile(c.src)
		if err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%s: %v, want %q", c.src, err, c.want)
		}
	}
}

func TestReservedCaptureName(t *testing.T) {
	defer func() {
		if r := recover(); r == nil || !strings.Contains(r.(string), "reserved") {
			t.Errorf("recovered %v", r)
		}
	}()
	New("G").Token("TOP", Named("from", Lit("a")))
}

// A long input doesn't run out of stack, and a quantified empty match
// doesn't loop.
func TestLongAndEmpty(t *testing.T) {
	g := MustCompile(`grammar Long { token TOP { [ <.w>+ % ',' ]* % ';' }; token w { \w+ } }`)
	in := strings.Repeat("ab,cd;", 20000) + "x"
	if got := g.Parse(in).At("~").Str(); got != in {
		t.Errorf("long input: matched %d of %d", len(got), len(in))
	}
	empty := MustCompile(`grammar Empty { regex TOP { [ a? ]* b } }`)
	if !empty.Parse("aab").Defined() || !empty.Parse("b").Defined() {
		t.Error("empty-item quantifier")
	}
}

// BenchmarkFindAll hunts for pay in a posting-sized text.
func BenchmarkFindAll(b *testing.B) {
	text := strings.Repeat("We offer a competitive package and flexible working. ", 80) +
		"Salary: £45,000 - £55,000 p.a. plus a bonus of up to £5k."
	for b.Loop() {
		if pay.FindAll(text).Length() != 2 {
			b.Fatal("wrong count")
		}
	}
}

// BenchmarkFindRe searches BenchmarkFindAll's text with a grammar that
// starts with a regex terminal, so the positions to skip are found by
// regexp2 rather than from the grammar's first characters.
func BenchmarkFindRe(b *testing.B) {
	text := strings.Repeat("We offer a competitive package and flexible working. ", 80) +
		"Salary: £45,000 - £55,000 p.a. plus a bonus of up to £5k."
	g := New("PayRe").Token("TOP", Re(`£\d[\d,]*(?:k\b)?`))
	for b.Loop() {
		if g.FindAll(text).Length() != 3 {
			b.Fatal("wrong count")
		}
	}
}

// BenchmarkFindDigits goes past 4 KB of prose for a match that can start with any of
// several characters: most of it is asking, of each character, whether it's one.
func BenchmarkFindDigits(b *testing.B) {
	text := strings.Repeat("We offer a competitive package and flexible working. ", 80) + "Up to 5%."
	g := MustCompile(`grammar Share { token TOP { \d+ '%' } }`)
	for b.Loop() {
		if g.FindAll(text).Length() != 1 {
			b.Fatal("wrong count")
		}
	}
}

// BenchmarkFindNothing searches texts that can't hold a match, as they have no digit,
// which is most of what a search of prose does.
func BenchmarkFindNothing(b *testing.B) {
	g := MustCompile(`grammar Share { token TOP { \d+ '%' } }`)
	for name, text := range map[string]string{
		"line":     "We offer a competitive package and flexible working.",
		"posting":  strings.Repeat("We offer a competitive package and flexible working. ", 80),
		"nonascii": strings.Repeat("Nous offrons une rémunération à négocier, où l'équipe est. ", 80),
	} {
		b.Run(name, func(b *testing.B) {
			for b.Loop() {
				g.Find(text)
			}
		})
	}
}

// BenchmarkFindLiterals searches prose for any of 300 literals, which between them can
// start with any small letter, so that the choice is tried nearly everywhere.
func BenchmarkFindLiterals(b *testing.B) {
	g := MustCompile("grammar L { token TOP { " + manyLiterals() + " } }")
	text := strings.Repeat("We offer a competitive package and flexible working. ", 80) + "bbw27"
	for b.Loop() {
		if g.FindAll(text).Length() != 1 {
			b.Fatal("wrong count")
		}
	}
}

// BenchmarkFindMostPlaces searches texts where a match could start at most places, or at
// every space, so that what it costs to move on by a place or two shows: each is asked about
// once, which costs the most where it isn't ASCII.
func BenchmarkFindMostPlaces(b *testing.B) {
	list := NewWordList("l", FoldCase())
	for i := range 300 {
		list.Add(fmt.Sprintf("%c%c role %d", 'a'+rune(i%26), 'a'+rune(i/26%26), i))
	}
	french := strings.Repeat("Très bonne équipe, où l'été dure déjà à Orléans. ", 40)
	english := strings.Repeat("We offer a competitive package and flexible working. ", 40)
	for _, c := range []struct {
		name, text string
		g          *Grammar
	}{
		{"list", french, MustCompile(`grammar G { token TOP { @l } }`, list)},
		{"literals", english + "an apple", MustCompile(`grammar G { token TOP { 'apple' | 'offers' | 'the' | 'paid' | 'flexed' } }`)},
		{"spaces", english + "12", MustCompile(`grammar G { token TOP { \s* \d+ } }`)},
	} {
		b.Run(c.name, func(b *testing.B) {
			for b.Loop() {
				c.g.FindAllNative(c.text)
			}
		})
	}
}

// manyLiterals is a choice of 300 literals.
func manyLiterals() string {
	var words []string
	for i := range 300 {
		words = append(words, fmt.Sprintf("'%c%cw%d'", 'a'+rune(i%26), 'a'+rune(i/26%26), i))
	}
	return strings.Join(words, " | ")
}

// BenchmarkFindFirst is a search after a grammar has changed, which works out again what
// every search after it uses: for a pay grammar, and for a choice of 300 literals.
func BenchmarkFindFirst(b *testing.B) {
	for name, src := range map[string]string{
		"pay": `grammar P {
			token TOP { <amount> [ \s* '-' \s* <amount> ]? \s* <period>? }
			token amount { '£' \d+ [ ',' \d+ ]* }
			token period { 'per annum' | 'per hour' | 'pa' }
		}`,
		"literals": "grammar L { token TOP { " + manyLiterals() + " } }",
	} {
		g, other := MustCompile(src), New("Other")
		b.Run(name, func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				other.Token("TOP", Lit("x"))
				g.Find("pay is £45,000 - £55,000 per annum")
			}
		})
	}
}

// BenchmarkFindRules searches each line of a rota for several rules of
// one grammar in turn, as jdc-lab's headings stage does, so that each
// search asks for a different rule's starts from the last.
func BenchmarkFindRules(b *testing.B) {
	lines := strings.Split(strings.Repeat(`Rota: Mon-Fri 9:00 - 17:00
Weekends: Sat 10:00 - 14:00
Hours are agreed with your manager.
`, 20), "\n")
	rules := []string{"TOP", "days", "shift", "clock"}
	b.ReportAllocs()
	for b.Loop() {
		found := 0
		for _, line := range lines {
			for _, r := range rules {
				if shifts.Find(line, Rule(r)).Defined() {
					found++
				}
			}
		}
		if found != 20*2*4 {
			b.Fatalf("found %d", found)
		}
	}
}

// BenchmarkParse parses one pay string: the matcher's work on a short
// text, with no positions to skip.
func BenchmarkParse(b *testing.B) {
	b.ReportAllocs()
	for b.Loop() {
		if !pay.Subparse("£45,000 - £55,000 per annum").Defined() {
			b.Fatal("no match")
		}
	}
}

// BenchmarkFindLines is FindAll as jdc-lab's fact grammars use it: each
// line of a posting searched on its own with Outermost, most lines with
// nothing to find, through alternations, ratchet rules and a word list.
// Its cost is mostly the matcher allocating.
func BenchmarkFindLines(b *testing.B) {
	pattern := NewWordList("pattern", FoldCase(), WholeWords(), Plurals()).
		Add("full time", "full-time", "permanent full time").Add("part time", "part-time").
		Add("shifts", "shift work", "night shifts").Add("flexible hours", "flexitime")
	facts := MustCompile(`
grammar Facts {
    token TOP     { <pay> | <hours> | <pattern> }
    token pay     { <money> [ \s* [ '-' | to ] \s* <money> ]? <period>? }
    token money   { '£' \s? \d ** 1..3 [ ',' \d ** 3 ]* [ '.' \d+ ]? [ :i k ]? }
    token period  { :i \s* [ 'p.a.' | pa | per \s+ [ annum | year | hour | day ] ] }
    token hours   { \d+ [ '.' \d+ ]? \s* [ :i hours | hrs ] [ \s+ [ :i per | a ] \s+ :i week ]? }
    token pattern { @pattern }
}`, pattern)
	lines := strings.Split(strings.Repeat(`We are looking for an experienced care assistant to join our friendly team.
You will support residents with their daily needs and help them live well.
Previous experience is desirable but full training will be given.
Salary: £24,500 - £26,000 per annum
The role is full time, 37.5 hours per week, with some weekend shifts.
Benefits include a pension, free parking and 28 days' holiday.
Apply today with your CV and a short covering letter.
`, 20), "\n")
	b.ReportAllocs()
	for b.Loop() {
		found := 0
		for _, line := range lines {
			found += facts.FindAll(line, Outermost()).Length()
		}
		if found != 20*4 {
			b.Fatalf("found %d", found)
		}
	}
}

// BenchmarkFindProse searches each line of a posting, most of them prose
// with no figure in them, with a pay grammar whose currency sign is
// optional and may be followed by a space, as jdc-lab's is: a match can
// start at any space, so skipping starts saves little, though every
// match holds a digit.
func BenchmarkFindProse(b *testing.B) {
	pay := MustCompile(`
grammar Pay {
    token TOP    { <cur>? \s? <num> [ \s* '-' \s* <cur>? \s? <num> ]? <period>? }
    token cur    { '£' | '$' | '€' }
    token num    { \d+ [ ',' \d ** 3 ]* [ '.' \d+ ]? [ :i k ]? }
    token period { \s* :i [ 'p.a.' | pa | per \s+ [ annum | year | hour | day ] ] }
}`)
	lines := strings.Split(strings.Repeat(`We are looking for an experienced care assistant to join our friendly team.
You will support residents with their daily needs and help them live well.
Previous experience is desirable but full training will be given.
Salary: £24,500 - £26,000 per annum
Benefits include a pension, free parking and generous holiday.
Apply today with your CV and a short covering letter.
`, 20), "\n")
	b.ReportAllocs()
	for b.Loop() {
		found := 0
		for _, line := range lines {
			found += pay.FindAll(line, Outermost()).Length()
		}
		if found != 20 {
			b.Fatalf("found %d", found)
		}
	}
}

// BenchmarkLookbehind searches a posting-sized text with lookbehinds: a
// bounded one, which needs try only one start, and the sections grammar's
// unbounded one, a sentence's end then spaces, whose first character
// narrows where it can start. It reports the matcher's steps too.
func BenchmarkLookbehind(b *testing.B) {
	text := strings.Repeat("We offer a competitive package and flexible working. What you'll do Lead the team. ", 50) +
		"Salary: £45,000 per annum."
	for name, src := range map[string]string{
		"bounded":   `grammar B { token TOP { <?after '£'> \d+ } }`,
		"unbounded": `grammar U { regex TOP { <?after <[.!?:]> \s+> What } }`,
	} {
		g := MustCompile(src)
		b.Run(name, func(b *testing.B) {
			var steps int
			o := options{rule: "TOP"} // made once, as a search does
			for b.Loop() {
				st := g.newState([]rune(text), nil)
				for from := 0; from <= len(st.in); from++ {
					g.runState(st, from, false, &o)
				}
				steps = st.steps
			}
			b.ReportMetric(float64(steps), "steps/op")
		})
	}
}

// Every way of finding no match returns an undef that reading leaves undef,
// as in Raku, rather than autovivifying it into a hash that Defined would
// then report as a match.
func TestNoMatchStaysUndef(t *testing.T) {
	parseErr := func(m *scalar.SV, _ error) *scalar.SV { return m }
	var limited, limitedSub, limitedFind *scalar.SV
	withStepLimit(t, 1000, func() {
		limited = parseErr(blowup.ParseErr(nearMiss))
		limitedSub = parseErr(blowup.SubparseErr(nearMiss))
		limitedFind = parseErr(blowup.FindErr(nearMiss))
	})
	for name, m := range map[string]*scalar.SV{
		"Parse":               pay.Parse("negotiable"),
		"Subparse":            pay.Subparse("Pay: £45k"),
		"Find":                pay.Find("Salary negotiable"),
		"ParseErr":            parseErr(pay.ParseErr("negotiable")),
		"SubparseErr":         parseErr(pay.SubparseErr("negotiable")),
		"Parse past the end":  pay.Parse("£45k", Pos(10)),
		"ParseErr past end":   parseErr(pay.ParseErr("£45k", Pos(10))),
		"ParseErr step limit": limited,
		"SubparseErr limit":   limitedSub,
		"FindErr":             parseErr(pay.FindErr("Salary negotiable")),
		"FindErr past end":    parseErr(pay.FindErr("£45k", Pos(10))),
		"FindErr step limit":  limitedFind,
	} {
		if got := m.At("min.amount.~").Or("none").String(); got != "none" {
			t.Errorf("%s: read %q, want none", name, got)
		}
		if _, ok := m.AtOK("made"); ok {
			t.Errorf("%s: AtOK found made", name)
		}
		if m.Defined() || m.String() != "" {
			t.Errorf("%s: reading made it %q", name, m.String())
		}
		if _, err := To[struct{ Min string }](m); err != ErrNoMatch {
			t.Errorf("%s: To gave %v, want ErrNoMatch", name, err)
		}
	}
}

// Reading a match creates nothing, at any depth, as in Raku: a capture it
// hasn't got reads as undef and isn't added, so the match is as it was.
func TestReadingAMatchCreatesNothing(t *testing.T) {
	for name, m := range map[string]*scalar.SV{
		"Parse":   pay.Parse("£18.50"),
		"Find":    pay.Find("Pay: £18.50 negotiable"),
		"FindAll": pay.FindAll("£18.50 or £20").Get(1),
	} {
		before := m.Clone()
		if got := m.At("period.~").Or("none").String(); got != "none" {
			t.Errorf("%s: period read %q, want none", name, got)
		}
		m.At("min.amount.k.~")
		m.At("money[5].~")
		m.Get("max", "amount")
		m.Exists("nothing", "here")
		if _, ok := m.AtOK("period"); ok {
			t.Errorf("%s: reading added period", name)
		}
		if !m.Equal(before) {
			gj, _ := m.MarshalJSON()
			t.Errorf("%s: reading changed it to %s", name, gj)
		}
		if v, err := To[struct{ Period string }](m); err != nil || v.Period != "" {
			t.Errorf("%s: To gave %+v, %v", name, v, err)
		}
	}
}
