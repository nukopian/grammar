package grammar

import (
	"fmt"
	"math/rand/v2"
	"strings"
	"testing"
)

// What a wash-up found in EBNF and FromEBNF (2026-12-29).

// A set of digits alone, at a rule's end, would be read as the number a
// specification gives the next rule, and vanish.
func TestEBNFSetIsNoLabel(t *testing.T) {
	for _, set := range []string{"<[12]>", "<[1]>", "<[1 a]>", "<[0..9]>", "<[1..2]>", "<[1 3 5]>", "<[7 _]>",
		"<[1é]>", "<[1 ß x]>", "<[١٢]>", "<[١ a]>", "<[² 1]>", "<[1 \\x[301] ]>"} {
		g := MustCompile("grammar G { regex TOP { <c> <d> }; regex c { y " + set + " }; regex d { z } }")
		src, err := FromEBNF("G", g.EBNF())
		if err != nil {
			t.Fatal(err)
		}
		back := MustCompile(src)
		for _, text := range []string{"yz", "y1z", "y3z", "yaz", "y_z", "yéz", "yßz", "yxz", "y١z", "y²z"} {
			if got, want := back.Parse(text).Defined(), g.Parse(text).Defined(); got != want {
				t.Errorf("%s on %q: %v, not %v, from\n%s", set, text, got, want, g.EBNF())
			}
		}
	}
}

// A list of nothing but spaces still has its separators.
func TestEBNFKeepsSeparators(t *testing.T) {
	for _, body := range []string{"a <.ws>+ % ',' b", "a <.ws>* %% ',' b", "a <.ws> ** 2..3 % [ ',' | ';' ] b"} {
		if got := MustCompile("grammar G { token TOP { " + body + " } }").EBNF(); !strings.Contains(got, `","`) {
			t.Errorf("%s loses its separator:\n%s", body, got)
		}
	}
}

// Each comment is kept once, whatever's in it, and however the text's
// accents are written.
func TestFromEBNFKeepsCommentsOnce(t *testing.T) {
	for _, ebnf := range []string{
		"/* one a ::= \"a\" */ a ::= \"a\"",
		"/* one */ a ::= \"e\u0301\" b /* two */\n/* three */\nb ::= \"b\"",
	} {
		src, err := FromEBNF("G", ebnf)
		if err != nil {
			t.Fatal(err)
		}
		for _, word := range []string{"one", "two", "three"} {
			if got, want := strings.Count(src, "# "+word), strings.Count(ebnf, word); got != want {
				t.Errorf("%q has %s %d times, not %d, in\n%s", ebnf, word, got, want, src)
			}
		}
	}
}

// A range's end stays where it is, though the character there would change
// in the grammar's source, which is read in NFC.
func TestFromEBNFRangeEnds(t *testing.T) {
	for _, c := range []struct{ ebnf, in, out string }{
		{"a ::= [A-#x212A]", "é", "\u2C00"}, {"a ::= [#x212B-#x2C6F]", "\u2C00", "é"}, {"a ::= [^A-#x212A]", "\u2C00", "é"},
	} {
		src, err := FromEBNF("G", c.ebnf)
		if err != nil {
			t.Fatal(err)
		}
		if g := MustCompile(src); !g.Parse(c.in).Defined() || g.Parse(c.out).Defined() {
			t.Errorf("%s becomes\n%s", c.ebnf, src)
		}
	}
}

// A count of none, with %%, matches its separator alone, as in Raku, and a
// lookbehind knows it.
func TestLookbehindSeparatorOfNone(t *testing.T) {
	if !MustCompile("grammar G { regex TOP { <?after x a ** 0 %% ',' > b } }").Find("x,b").Defined() {
		t.Error("a lookbehind misses a separator with no items")
	}
}

func init() {
	rakuCases = append(rakuCases, rakuCase{Src: "grammar NoneTrailing { regex TOP { a ** 0 %% ',' b? } }", Inputs: []string{"", ",", ",b", "b", "a"}})
}

// A grammar written as EBNF, and made a grammar again, matches the same
// texts, over made-up grammars. Where a comment has a repeat's count, which
// EBNF can't say, it may match more.
func TestEBNFThereAndBack(t *testing.T) {
	rnd := rand.New(rand.NewPCG(3, 4))
	pick := func(from ...string) string { return from[rnd.IntN(len(from))] }
	var node func(depth int) string
	node = func(depth int) string {
		if depth == 0 {
			return pick("a", "b", `"'"`, `'"'`, "'a'", "<[ab]>", "<-[a]>", "<[12]>", "<[1..3]>", "<b>", "<c>", "','", `<[\]\-^]>`, "<[#]>", `\x[41]`, "''", "'/*'", "'*/'", `<[/*]>`, `"'\""`)
		}
		in := "[ " + node(depth-1) + " ]"
		switch rnd.IntN(5) {
		case 0:
			return "[ " + node(depth-1) + " | " + node(depth-1) + " ]"
		case 1:
			return "( " + node(depth-1) + " ) " + node(depth-1)
		case 2:
			return in + pick("?", "*", "+") + pick("%", "%%") + " [ " + node(0) + " ]"
		}
		return in + pick("?", "*", "+", " ** 0..2", " ** 2")
	}
	compared, matched := 0, 0
	for range 200 {
		src := fmt.Sprintf("grammar G { regex TOP { %s }; regex b { %s }; regex c { %s } }", node(rnd.IntN(4)),
			strings.NewReplacer("<b>", "b", "<c>", "c").Replace(node(1)), strings.ReplaceAll(node(1), "<c>", "c"))
		g, err := Compile(src)
		if err != nil {
			t.Fatalf("%s: %v", src, err)
		}
		printed := g.EBNF()
		again, err := FromEBNF("G", printed)
		if err != nil {
			t.Fatalf("%s: %v in\n%s", src, err, printed)
		}
		back, err := Compile(again)
		if err != nil {
			t.Fatalf("%s: %v in\n%s", src, err, again)
		}
		for _, text := range []string{"", "a", "b", "aa", "ab", "ba", "a,a", ",", "1", "b1", "a2", "3", "'", `"`, "A", "-", "^", "]", "#", "/*", "*/", "/", "a'", "b,", "c", "abb", `'"`} {
			got, want := back.Parse(text).Defined(), g.Parse(text).Defined()
			if got != want && !(got && strings.Contains(printed, "/* **")) {
				t.Fatalf("%s on %q: %v there, %v back, from\n%s\n%s", src, text, want, got, printed, again)
			}
			if compared++; want {
				matched++
			}
		}
	}
	if matched < 200 {
		t.Errorf("only %d of %d matched", matched, compared)
	}
}
