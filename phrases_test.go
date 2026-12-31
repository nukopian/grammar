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

// A set too large for a table is looked for a phrase at a time.
func TestPhraseTableTooLarge(t *testing.T) {
	long := strings.Repeat("abcdefghijklmnopqrstuvwxyz", 200)
	g := New("G").Token("TOP", Lit(long))
	p := g.phrasesOf("TOP")
	if p == nil || p.table != nil {
		t.Fatalf("%d letters: want phrase needs, and no table", len(long))
	}
	if p.rejects("x"+long) || !p.rejects(long[1:]) {
		t.Error("a phrase too long for a table isn't looked for as it was")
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

// A list of 200 words that share little has a table: without one, the search
// is as slow as it was before there were any, and nothing else would say so.
func TestPhraseTableForManyWords(t *testing.T) {
	rnd := rand.New(rand.NewPCG(68, 1))
	l := NewWordList("words", FoldCase())
	for range 200 {
		word := make([]byte, 5+rnd.IntN(8))
		for i := range word {
			word[i] = byte('a' + rnd.IntN(26))
		}
		l.Add(string(word))
	}
	p := MustCompile("grammar G { token TOP { @words } }", l).phrasesOf("TOP")
	if p == nil || p.table == nil {
		t.Fatal("200 words have no table")
	}
	if size := len(p.table.next); size < 30_000 {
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

// A list with many phrases, each needing a word of its own, has more than
// maxPhrases needs, and is given up on as soon as it's seen to: comparing
// each phrase with every other first took v0.5.6's development build 5.4s
// for 20,000 phrases, where v0.5.5's first search took 38µs (found at the
// wash-up). Compared with every one kept, up to maxPhrases, it takes well
// under a second, even with the race detector.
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
	if p := g.phrasesOf("TOP"); p != nil {
		t.Errorf("phrasesOf = %v, want nil: more than %d needs", phraseStrings(p), maxPhrases)
	}
	if d := time.Since(start); d > 10*time.Second {
		t.Errorf("phrasesOf took %v for 50,000 phrases", d)
	}
}
