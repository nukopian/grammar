package grammar

import (
	"fmt"
	"math/rand/v2"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/nukopian/scalar"
)

// phraseLists are word lists with each option that changes how a phrase
// can be written in the text, for the tests below.
func phraseLists() []Use {
	cues := NewWordList("cues", FoldCase(), WholeWords(), MapOnly())
	if err := cues.AddRules("apply now, to find out more, get in touch => applying\nwe'd love to hear from you => applying"); err != nil {
		panic(err)
	}
	return []Use{
		cues,
		NewWordList("loose", FoldCase(), LooseSpacing()).Add("full time").Add("part-time"),
		NewWordList("joined", JoinedSpacing()).Add("front end").Add("on site"),
		NewWordList("plural", FoldCase(), Plurals(), WholeWords()).Add("care assistant").Add("company").Add("box"),
		NewWordList("acro", FoldCase(), WholeWords(), Plurals(), ExactAcronyms()).Add("IT").Add("NHS trust"),
		NewWordList("exact").Add("Lead").Add("lead nurse"),
		NewWordList("accents", FoldCase()).Add("café").Add("cafe bar").Add("naïve"),
		NewWordList("dash", JoinedSpacing()).Add("x–ray"),
		MustPatternList("pats", `:i << click ' ' apply >>`, `:i [ send | email ] ' ' your ' ' cv`),
	}
}

// What a grammar's phrase needs are, as sorted strings, a phrase in any
// case marked with "i:"; nil, none.
func TestPhrases(t *testing.T) {
	cases := []struct {
		src  string
		want []string
	}{
		{`grammar G { token TOP { 'apply' } }`, []string{"apply"}},
		{`grammar G { token TOP { :i 'Apply' } }`, []string{"i:apply"}},
		{`grammar G { token TOP { :i 'K' } }`, []string{"i:k"}},
		{`grammar G { token TOP { :i 'ſ' } }`, nil}, // the long s, "s" under :i
		{`grammar G { token TOP { '£' \d+ } }`, nil},
		{`grammar G { token TOP { 'to' \s+ 'apply' } }`, []string{"apply"}},
		{`grammar G { token TOP { 'apply' | 'email' } }`, []string{"apply", "email"}},
		{`grammar G { token TOP { 'apply' | \d } }`, nil},
		{`grammar G { token TOP { 'apply'? } }`, nil},
		{`grammar G { token TOP { [ 'ab' ]+ } }`, []string{"ab"}},
		{`grammar G { token TOP { <a> }; token a { :i 'Xy' } }`, []string{"i:xy"}},
		{`grammar G { token TOP { 'leads' | 'lead' | :i 'LEADER' } }`, []string{"i:leader", "lead"}},
		{`grammar G { token TOP { @cues } }`, []string{"i:apply", "i:find", "i:touch", "i:we'd"}},
		{`grammar G { token TOP { @loose } }`, []string{"i:full", "i:part"}},
		{`grammar G { token TOP { @joined } }`, []string{"front", "site"}},
		{`grammar G { token TOP { @plural } }`, []string{"i:assistant", "i:box", "i:companies", "i:company"}},
		{`grammar G { token TOP { @acro } }`, []string{"i:it", "i:trust"}},
		{`grammar G { token TOP { @exact } }`, []string{"Lead", "nurse"}},
		{`grammar G { token TOP { :i @exact } }`, []string{"i:lead", "i:nurse"}},
		{`grammar G { token TOP { @accents } }`, []string{"i:cafe"}},
		{`grammar G { token TOP { @dash } }`, []string{"ray"}},
		{`grammar G { token TOP { <@pats> } }`, []string{"i:click", "i:your"}},
		{`grammar G { token TOP { 'ab' && 'abc' } }`, []string{"abc"}},
	}
	for _, c := range cases {
		src := c.src
		g, err := Compile(src, phraseLists()...)
		if err != nil {
			t.Fatalf("%s: %v", src, err)
		}
		got := phraseStrings(g.searchFor("TOP").phrases)
		want := slices.Clone(c.want)
		slices.Sort(want)
		if !slices.Equal(got, want) {
			t.Errorf("%s: phrases %q, want %q", src, got, want)
		}
	}
}

// phraseStrings returns p's phrases, sorted, those in any case marked
// "i:", or nil for none.
func phraseStrings(p *phraseNeeds) []string {
	if p == nil {
		return nil
	}
	var out []string
	for _, ns := range p.byFirst {
		for _, n := range ns {
			if n.fold {
				out = append(out, "i:"+n.s)
			} else {
				out = append(out, n.s)
			}
		}
	}
	slices.Sort(out)
	return out
}

// withoutPhrases runs f with skipPhrases off, restoring it even on a panic.
func withoutPhrases(f func()) {
	defer func() { skipPhrases = true }()
	skipPhrases = false
	f()
}

// withoutTables runs f with phraseTables off, restoring it even on a panic.
func withoutTables(f func()) {
	defer func() { phraseTables = true }()
	phraseTables = false
	f()
}

// Rejecting by phrase needs changes no search: each grammar over each
// list above, searched in texts holding its phrases, written each way the
// list allows, and texts holding none.
func TestPhrasesChangeNothing(t *testing.T) {
	srcs := []string{
		`grammar G { token TOP { @cues } }`,
		`grammar G { token TOP { @loose } }`,
		`grammar G { token TOP { @joined } }`,
		`grammar G { token TOP { @plural } }`,
		`grammar G { token TOP { @acro } }`,
		`grammar G { token TOP { @exact } }`,
		`grammar G { token TOP { :i @exact } }`,
		`grammar G { token TOP { @accents } }`,
		`grammar G { token TOP { @dash } }`,
		`grammar G { token TOP { <@pats> } }`,
		`grammar G { token TOP { @cues | <@pats> } }`,
		`grammar G { token TOP { :i 'k' \d } }`,
		`grammar G { token TOP { :i 'ſ' \d } }`,
		`grammar G { token TOP { :i 'apply' \s+ [ 'now' | 'today' ] } }`,
		`grammar G { token TOP { [ 'front' | 'back' ] '-'? 'end' } }`,
	}
	texts := []string{
		"", "Apply now", "APPLY NOW!", "please apply  now", "To find out more, get in touch.",
		"We'd love to hear from you", "we’d love to hear from you", "full time", "Full-Time", "full _ time",
		"part time", "parttime", "frontend developer", "front end", "front-end", "on site", "onsite",
		"Care Assistants", "care assistant", "two companies", "a company", "boxes", "IT and it", "ITs",
		"an NHS Trust", "nhs trust", "Lead", "lead nurse", "LEAD", "Café", "CAFÉ", "cafe bar", "café",
		"naïve", "naive", "x-ray", "xray", "x–ray", "click apply", "Click Apply", "email your CV",
		"send your cv", "K9", "k9", "K9", "kelvin 9", "ſ9", "s9", "nothing to see here", "the role offers a pension",
	}
	for _, in := range slices.Clone(texts) {
		texts = append(texts, "xx "+in+" ;"+in, strings.ToUpper(in), strings.ToLower(in))
	}
	rejected := 0
	for _, src := range srcs {
		g, err := Compile(src, phraseLists()...)
		if err != nil {
			t.Fatalf("%s: %v", src, err)
		}
		p := g.searchFor("TOP").phrases
		for _, text := range texts {
			with := searches(g, text, false)
			var without []*scalar.SV
			withoutPhrases(func() { without = searches(g, text, false) })
			for i, name := range searchNames[:len(with)] {
				if d := with[i].Diff(without[i]); d != "" {
					t.Errorf("%s.%s(%q): %s", src, name, text, d)
				}
			}
			if p == nil {
				continue
			}
			rejects := p.rejects(text)
			withoutTables(func() {
				if each := p.rejects(text); each != rejects {
					t.Errorf("%s: rejects %q: %t with the table, %t without", src, text, rejects, each)
				}
			})
			if rejects {
				rejected++
			}
		}
	}
	if rejected < 500 {
		t.Fatalf("only %d texts rejected by their phrase needs: too few to show anything", rejected)
	}
}

// The table for all of a set's phrases at once says what looking for each does,
// over phrases that overlap, that start or end another or are in one, and whose
// case matters or doesn't, of few enough letters that a text nearly holds many.
func TestPhraseTableAtRandom(t *testing.T) {
	rnd := rand.New(rand.NewPCG(67, 1))
	word := func(letters string, least, most int) string {
		b := make([]byte, least+rnd.IntN(most-least+1))
		for i := range b {
			b[i] = letters[rnd.IntN(len(letters))]
		}
		return string(b)
	}
	said := map[string]int{}
	for n := range 6000 {
		var set phraseSet
		for range rnd.IntN(9) {
			p := phrase{s: word("abAB '", 1, 5), fold: n%3 != 0 && (n%3 == 1 || rnd.IntN(2) == 0)}
			if p.fold {
				p.s = strings.ToLower(p.s)
			}
			set = append(set, p)
		}
		p := &phraseNeeds{table: newPhraseTable(set)}
		for _, q := range set {
			b := lowerASCII(q.s[0])
			p.byFirst[b] = append(p.byFirst[b], q)
		}
		for range 30 {
			text := word("abAB 'xyX", 0, 12)
			if rnd.IntN(8) == 0 {
				at := rnd.IntN(len(text) + 1)
				text = text[:at] + "é" + text[at:]
			}
			want := p.rejectsEach(text)
			if got := p.rejects(text); got != want {
				t.Fatalf("%v rejects %q: %t, want %t", set, text, got, want)
			}
			said[fmt.Sprint(want, p.table.checked)]++
		}
	}
	for _, k := range []string{"true true", "true false", "false true", "false false"} {
		if said[k] < 5000 {
			t.Errorf("rejected, and checked: %s only %d times", k, said[k])
		}
	}
}

// A set just small enough for a table has one, and one letter more leaves
// nothing to check for: looking for each phrase by itself would take longer
// than the search.
func TestPhraseTableTooLarge(t *testing.T) {
	long := strings.Repeat("abcdefghijklmnopqrstuvwxyz", maxTable/26/28+1)
	most := maxTable/(26+firstClass) - 1 // a row for each letter, and the empty one
	g := New("G").Token("TOP", Lit(long[:most]))
	p := g.phrasesOf("TOP", nil)
	if p == nil {
		t.Fatalf("%d letters: want phrase needs", most)
	}
	if n := len(p.table.next); n > maxTable || n < maxTable-28 {
		t.Errorf("the table has %d entries, where %d are the most", n, maxTable)
	}
	if p.rejects("x"+long) || !p.rejects(long[1:most]) {
		t.Error("the largest table doesn't say what the text holds")
	}
	g = New("G").Token("TOP", Lit(long[:most+1]))
	if p := g.phrasesOf("TOP", nil); p != nil {
		t.Errorf("%d letters: want no phrase needs", most+1)
	}
	if !g.Find("x" + long).Defined() {
		t.Error("no match where there's no table")
	}
	// Where a match needs one of two sets, it's the one that fits.
	g = New("G").Token("TOP", Seq(Lit(long[:most+1]), Lit("ab")))
	if got := phraseStrings(g.phrasesOf("TOP", nil)); !slices.Equal(got, []string{"ab"}) {
		t.Errorf("%d phrases, want only the one that fits in a table", len(got))
	}
}

// tableSize is what the table then has.
func TestTableSize(t *testing.T) {
	rnd := rand.New(rand.NewPCG(69, 1))
	for range 3000 {
		set := randomPhrases(rnd, "abcABC '", 12, 1, 6)
		if got, want := tableSize(set), len(newPhraseTable(set).next); got != want {
			t.Fatalf("%v: tableSize is %d, and the table has %d", set, got, want)
		}
	}
}

// randomPhrases is up to most phrases of from short to long of the letters, some in any
// case, some not, or all the same.
func randomPhrases(rnd *rand.Rand, letters string, most, short, long int) phraseSet {
	set, kind := phraseSet{}, rnd.IntN(3)
	for range rnd.IntN(most + 1) {
		b := make([]byte, short+rnd.IntN(long-short+1))
		for i := range b {
			b[i] = letters[rnd.IntN(len(letters))]
		}
		p := phrase{string(b), kind == 1 || kind == 2 && rnd.IntN(2) == 0}
		if p.fold {
			p.s = strings.ToLower(p.s)
		}
		set = append(set, p)
	}
	return set
}

// minimal keeps the phrases that hold no other, as comparing each with every
// other finds, for few phrases and many, and gives the same whatever order
// they're in.
func TestMinimalAtRandom(t *testing.T) {
	rnd := rand.New(rand.NewPCG(69, 2))
	dropped, many := 0, 0
	for n := range 3000 {
		most, short, long, letters := 12, 1, 5, "abAB"
		if n%10 == 0 {
			most, short, long, letters = 400, 3, 9, "abcdefgABCDEFG "
		}
		set := randomPhrases(rnd, letters, most, short, long)
		want := map[phrase]bool{}
		for _, p := range set {
			if !slices.ContainsFunc(set, func(q phrase) bool { return q != p && implies(p, q) && !(implies(q, p) && !q.fold) }) {
				want[p] = true
			}
		}
		got := minimal(slices.Clone(set))
		for _, p := range got {
			if !want[p] {
				t.Fatalf("%v: keeps %v", set, p)
			}
		}
		if len(got) != len(want) {
			t.Fatalf("%v: keeps %v, want %v", set, got, want)
		}
		rnd.Shuffle(len(set), func(i, j int) { set[i], set[j] = set[j], set[i] })
		if again := minimal(slices.Clone(set)); !slices.Equal(again, got) {
			t.Fatalf("%v, in another order: %v, want %v", set, again, got)
		}
		dropped += len(set) - len(got)
		if len(got) > 60 {
			many++
		}
	}
	if dropped < 1000 || many < 100 {
		t.Errorf("%d phrases dropped, %d sets of many: too few to show anything", dropped, many)
	}
}

// Rules that need the same phrases share a table, and it's kept when something
// else changes, but not when what they need does.
func TestPhraseTablesShared(t *testing.T) {
	titles := NewWordList("titles", FoldCase()).Add("nurse").Add("driver")
	towns := NewWordList("towns", FoldCase()).Add("leeds").Add("york")
	g := MustCompile(`grammar G { token TOP { @titles }; token a { \d @titles }; token b { @towns } }`, titles, towns)
	table := func(rule string) *phraseTable { return g.searchFor(rule).phrases.table }
	top, b := table("TOP"), table("b")
	if table("a") != top {
		t.Error("two rules that need the same phrases have a table each")
	}
	if b == top {
		t.Error("two rules that need different phrases share a table")
	}
	towns.Add("hull")
	if table("TOP") != top || table("a") != top {
		t.Error("a change to another list has the table made again")
	}
	b = table("b")
	New("Other").Token("TOP", Lit("x"))
	if table("TOP") != top || table("b") != b {
		t.Error("another grammar has the tables made again")
	}
	if !g.Find("in Hull", Rule("b")).Defined() || g.Find("in Bath", Rule("b")).Defined() {
		t.Error("a changed list is answered from its old table")
	}
	titles.Add("cook")
	if !g.Find("a cook").Defined() || !g.Find("1cook", Rule("a")).Defined() {
		t.Error("a changed list is answered from its old table")
	}
}

// Every ASCII character counts as itself, and a letter as itself in the other
// case under fold and only there: the made up phrases above have few letters.
func TestPhraseTableEveryCharacter(t *testing.T) {
	for b := range 128 {
		for _, fold := range []bool{true, false} {
			s := string(rune(b))
			if fold {
				s = strings.ToLower(s)
			}
			table := newPhraseTable(phraseSet{{"-" + s + "-", fold}})
			for c := range 128 {
				got := string(rune(c))
				want := got == s || fold && strings.ToLower(got) == s
				if table.mayHold("-"+got+"-") != want {
					t.Errorf("%q, fold %t, in %q: want %t", s, fold, got, want)
				}
			}
		}
	}
}

// A list of 1,000 words that share little has a table: without one, the search is
// as slow as if nothing were checked for, and nothing else would say so.
func TestPhraseTableForManyWords(t *testing.T) {
	rnd := rand.New(rand.NewPCG(68, 1))
	l := NewWordList("words", FoldCase())
	for range 1000 {
		word := make([]byte, 5+rnd.IntN(8))
		for i := range word {
			word[i] = byte('a' + rnd.IntN(26))
		}
		l.Add(string(word))
	}
	p := MustCompile("grammar G { token TOP { @words } }", l).phrasesOf("TOP", nil)
	if p == nil {
		t.Fatal("1,000 words have no table")
	}
	if size := len(p.table.next); size < 150_000 {
		t.Errorf("the table has %d entries: too few to show that a large one is made", size)
	}
}

// BenchmarkFindPhrases searches lines of prose for a word list of phrases
// and a pattern list, as jdc-lab's sieve asks each line about its cues,
// most lines holding none.
//
// repeated has six lines, over and over, so the processor learns which way each
// branch goes, and a check with many of them looks quicker than it is. varied has
// 2,000, each different, as real ones are.
func BenchmarkFindPhrases(b *testing.B) {
	g := MustCompile(`grammar Cue { token TOP { @cues | <@pats> } }`, phraseLists()...)
	six := strings.Split(`We are looking for an experienced care assistant to join our friendly team.
You will support residents with their daily needs and help them live well.
Previous experience is desirable but full training will be given.
Salary: £24,500 - £26,000 per annum
Benefits include a pension, free parking and generous holiday.
Apply now with your CV and a short covering letter.`, "\n")
	var words []string
	for _, line := range six[:5] {
		words = append(words, strings.Fields(strings.ReplaceAll(line, "£", ""))...)
	}
	rnd := rand.New(rand.NewPCG(67, 2))
	varied := make([]string, 2000)
	for i := range varied {
		line := make([]string, 12)
		for j := range line {
			line[j] = words[rnd.IntN(len(words))]
		}
		varied[i] = strings.Join(line, " ")
		if i%6 == 0 {
			varied[i] += " " + six[5]
		}
	}
	for _, bb := range []struct {
		name  string
		lines []string
	}{{"repeated", slices.Repeat(six, 20)}, {"varied", varied}} {
		b.Run(bb.name, func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				found := 0
				for _, line := range bb.lines {
					if g.Find(line).Defined() {
						found++
					}
				}
				if want := (len(bb.lines) + 5) / 6; found != want {
					b.Fatalf("found %d, want %d", found, want)
				}
			}
			b.ReportMetric(float64(b.Elapsed().Nanoseconds())/float64(b.N*len(bb.lines)), "ns/line")
		})
	}
}

// A list with many phrases, each needing a word of its own, needs too large a
// table, and is given up on soon: comparing each phrase with every other first
// took v0.5.6's development build 5.4s for 20,000 phrases, where v0.5.5's first
// search took 38µs (found at the wash-up).
func TestPhrasesGiveUpEarly(t *testing.T) {
	if testing.Short() {
		t.Skip("builds a list of 50,000 phrases")
	}
	l := NewWordList("titles", FoldCase())
	for i := range 50000 {
		l.Add(fmt.Sprintf("job%dtitle%d", i, i*7))
	}
	g := MustCompile("grammar G { token TOP { @titles } }", l)
	start := time.Now()
	if p := g.phrasesOf("TOP", nil); p != nil {
		t.Errorf("phrasesOf has %d phrases, want nil: too many for a table", len(p.set))
	}
	if d := time.Since(start); d > 10*time.Second {
		t.Errorf("phrasesOf took %v for 50,000 phrases", d)
	}
}
