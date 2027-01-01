package grammar

import (
	"errors"
	"fmt"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"
	"unicode"

	"github.com/nukopian/scalar"
)

// w3c is the notation of the W3C's specifications, as the grammar of it in
// https://www.w3.org/TR/xquery-31/#EBNFNotation and RR's own have it, less
// what EBNF never prints: a - b, and links.
var w3c = MustCompile(`grammar W3C {
    token TOP        { <.gap> <production>* }
    token production { <name> <.gap> '::=' <.gap> <choice> }
    token choice     { <sequence>+ % [ '|' <.gap> ] }
    token sequence   { <item>* }
    token item       { [ <name> <!before <.gap> '::='> | <string> | <code> | <set> | '(' <.gap> <choice> ')' ] $<count>=[ <[?*+]>? ] <.gap> }
    token name       { <+alpha> [ \w | '.' | '-' ]* }
    token string     { '"' $<text>=[ <-["]>* ] '"' | "'" $<text>=[ <-[']>* ] "'" }
    token code       { '#x' $<hex>=[ <[0..9A..F]>+ ] }
    token set        { '[' $<not>=[ '^'? ] <range>+ ']' }
    token range      { <first=code> [ '-' <last=code> ]? | <first=char> [ '-' <last=char> ]? }
    token char       { <-[\]\[#^\\-]> }
    token gap        { [ \s | <.comment> ]* }
    token comment    { '/*' [ <!before '*/' | '/*'> . ]* '*/' }
}`)

// readEBNF parses text as the W3C's EBNF, and checks that each name is
// defined once, and that every name used is defined.
func readEBNF(text string) (*scalar.SV, error) {
	m, err := w3c.ParseErr(text)
	if err != nil {
		return nil, err
	}
	defined := map[string]bool{}
	for _, p := range m.At("production").AV().All() {
		name := p.At("name").At("~").Str()
		if defined[name] {
			return nil, fmt.Errorf("%s is defined twice", name)
		}
		defined[name] = true
	}
	var used func(choice *scalar.SV) error
	used = func(choice *scalar.SV) error {
		for _, s := range choice.At("sequence").AV().All() {
			for _, i := range s.At("item").AV().All() {
				if n := i.At("name"); n.Defined() && !defined[n.At("~").Str()] {
					return fmt.Errorf("%s isn't defined", n.At("~").Str())
				}
				if c := i.At("choice"); c.Defined() {
					if err := used(c); err != nil {
						return err
					}
				}
			}
		}
		return nil
	}
	for _, p := range m.At("production").AV().All() {
		if err := used(p.At("choice")); err != nil {
			return nil, err
		}
	}
	return m, nil
}

// fromEBNF is a grammar that matches what m, from readEBNF, allows, trying
// every way: each production is a regex. Where a rule's comment says its
// spaces are left out, they may come between any two parts.
func fromEBNF(m *scalar.SV) *Grammar {
	g := New("FromEBNF")
	all := m.At("~").Str()
	ci := strings.Contains(all, "/* :i */") || strings.Contains(all, "any case")
	named := func(n *scalar.SV) string { return "r_" + n.At("~").Str() }
	char := func(c *scalar.SV) rune {
		if h := c.At("hex"); h.Defined() {
			n, _ := strconv.ParseInt(h.At("~").Str(), 16, 32)
			return rune(n)
		}
		return []rune(c.At("~").Str())[0]
	}
	for _, p := range m.At("production").AV().All() {
		spaces := strings.Contains(p.At("~").Str(), "/* spaces allowed")
		var choice func(c *scalar.SV) Node
		item := func(i *scalar.SV) Node {
			var n Node
			switch {
			case i.At("name").Defined():
				n = Silent(named(i.At("name")))
			case i.At("string").Defined():
				n = Lit(i.At("string").At("text").At("~").Str())
			case i.At("code").Defined():
				n = Lit(string(char(i.At("code"))))
			case i.At("choice").Defined():
				n = choice(i.At("choice"))
			default:
				var ranges [][2]rune
				for _, r := range i.At("set").At("range").AV().All() {
					from := char(r.At("first"))
					to := from
					if r.At("last").Defined() {
						to = char(r.At("last"))
					}
					ranges = append(ranges, [2]rune{from, to})
				}
				not := i.At("set").At("not").At("~").Str() != ""
				n = Class(func(c rune) bool {
					return not != slices.ContainsFunc(ranges, func(r [2]rune) bool { return r[0] <= c && c <= r[1] })
				})
			}
			if spaces {
				n = Seq(Star(Space), n, Star(Space))
			}
			switch i.At("count").At("~").Str() {
			case "?":
				return Opt(n)
			case "*":
				return Star(n)
			case "+":
				return Plus(n)
			}
			return n
		}
		choice = func(c *scalar.SV) Node {
			var branches []Node
			for _, s := range c.At("sequence").AV().All() {
				var parts []Node
				if spaces {
					parts = append(parts, Star(Space))
				}
				for _, i := range s.At("item").AV().All() {
					parts = append(parts, item(i))
				}
				branches = append(branches, Seq(parts...))
			}
			return First(branches...)
		}
		body := choice(p.At("choice"))
		if ci {
			body = IgnoreCase(body)
		}
		g.Regex(named(p.At("name")), body)
	}
	first := m.Get("production", 0)
	return g.Regex("TOP", Silent(named(first.At("name"))))
}

// ebnfOpen matches a comment that stands for some text, or for text beyond
// what the rules here allow, so that a text the grammar takes may not be
// one they do. The others stand for nothing, as a lookahead does, or say
// that less is allowed than what's written.
var ebnfOpen = regexp.MustCompile(`/\* (/|\$|&|<sym>|<@|not in the grammar|a proto|and \d+ more|:my|.*(spacing|plurals|other forms))`)

var ebnfComment = regexp.MustCompile(`(?s)/\*.*?\*/`)

// What EBNF prints for every Raku case's grammar can be read, and allows
// every text the grammar does. For a grammar of regexes alone, with nothing
// that needs a comment, it allows no others.
func TestEBNFMeansTheSame(t *testing.T) {
	covers, same, open := 0, 0, 0
	for _, c := range slices.Concat(rakuCases, exhaustiveCases) {
		g, err := Compile(c.Src, c.uses()...)
		if err != nil {
			t.Errorf("%s: %v", c.Src, err)
			continue
		}
		text := g.EBNF()
		m, err := readEBNF(text)
		if err != nil {
			t.Errorf("%s\nprints\n%s\n%v", c.Src, text, err)
			continue
		}
		header, rules, _ := strings.Cut(text, "\n")
		if !strings.HasPrefix(header, "/* grammar "+g.Name()+": ") {
			t.Errorf("%s: the first line is %q", g.Name(), header)
		}
		if ebnfOpen.MatchString(rules) {
			open++
			continue
		}
		// With no comments, and nothing kept once it's matched, it's exact.
		exact := !regexp.MustCompile(`\b(token|rule|proto)\b|:r|:\s|:$`).MatchString(c.Src) && len(c.Raku) == 0 &&
			!ebnfComment.MatchString(regexp.MustCompile(`/\* (and others|\\\w|\.|<).*\*/\n`).ReplaceAllString(rules, "\n"))
		// A class says only that it has more beyond ASCII. Most have letters,
		// digits and spaces, and few a £ or a dash.
		beyond := func(r rune) bool {
			return r > unicode.MaxASCII && strings.Contains(rules, "others beyond ASCII") &&
				(!unicode.IsSymbol(r) && !unicode.IsPunct(r) || strings.Contains(rules, "ASCII: <"))
		}
		h := fromEBNF(m)
		for _, input := range c.Inputs {
			if strings.ContainsFunc(input, beyond) {
				continue
			}
			if c.Sub {
				sub := c.parse(g, input)
				if !sub.Defined() {
					continue
				}
				input = sub.At("~").Str()
			}
			want, err := g.ParseErr(input)
			if err != nil && !errors.Is(err, ErrNoMatch) {
				continue
			}
			got, err := h.ParseErr(input)
			if err != nil && !errors.Is(err, ErrNoMatch) {
				continue // too many ways to try
			}
			switch {
			case want.Defined() && !got.Defined():
				t.Errorf("%s\nmatches %q, but not as\n%s", c.Src, input, text)
			case exact && got.Defined() && !want.Defined():
				t.Errorf("%s\ndoesn't match %q, but does as\n%s", c.Src, input, text)
			}
			if want.Defined() {
				covers++
			}
			if exact {
				same++
			}
		}
	}
	t.Logf("%d texts allowed, %d compared both ways, %d grammars whose comments stand for text", covers, same, open)
	if covers < 450 || same < 30 {
		t.Error("too few compared")
	}
}

// ebnfBodies are the bodies of regexes to compare on every one of shortTexts,
// before and after they've been EBNF. They can call x and y, in ebnfGrammar.
var ebnfBodies = []string{
	`a+ % ','`, `a* % ','`, `a+ %% ','`, `a* %% ','`, `a+ % [ ',' | ';' ]`, `a* %% [ ',' | ';' ]`, `a? % ','`,
	`[ a | b ]+ % ','`, `[ a b ]* % ','`, `a+ % [ ','? ]`, `a+ % [ ',' b ]`, `[ a+ % ',' ]+ % ';'`, `[ a* %% ',' ] ';'`,
	`a ** 3`, `a ** 2..*`, `a ** 1..3 b`, `a ** 0..2 b`, `[ a b ] ** 2`, `<x> ** 2..3 b`, `a+? b*?`, `[ a? b ]+`,
	`[ a | b ',' ] ';'`, `a [ b || ',' ]`, `a | b ',' | ';'+`, `a? %% ','`, `a? %% ',' b`, `a ** 1 %% [ ',' b ]`, `a ** 0..1`, `a **? 0..2 b?`, `[ a+ ]? b`, `[ [ a? ]+ b ]*`,
	`'(' ~ ')' a | a ~ b [ ',' | ';' ]`, `<[a]>+ <-[a]>`, `<-[a,]>+`, `<[a..b]> <[,;]>`, `<[a..z] - [b]>+`,
	`<x> <y>? <x>`, `. a .`, `<+[a] +[;]>*`, `\w+ \W`, `<-alpha>+`, `(a) $<n>=[ b | ',' ]+`,
}

func ebnfGrammar(body string) *Grammar {
	return MustCompile("grammar G { regex TOP { " + body + " }; regex x { a | b ',' }; regex y { ';'+ } }")
}

// shortTexts are every text of up to five of these four characters.
func shortTexts() []string {
	texts := []string{""}
	for from := 0; len(texts) < 1365; {
		to := len(texts)
		for _, text := range texts[from:to] {
			for _, c := range "ab,;" {
				texts = append(texts, text+string(c))
			}
		}
		from = to
	}
	return texts
}

// A regex tries every way, so what's printed for one allows the texts it
// matches and no others: here, of every text of up to five of these four
// characters.
func TestEBNFAllowsNoMore(t *testing.T) {
	texts := shortTexts()
	for _, body := range ebnfBodies {
		g := ebnfGrammar(body)
		m, err := readEBNF(g.EBNF())
		if err != nil {
			t.Fatalf("%s: %v", body, err)
		}
		h, matched := fromEBNF(m), 0
		for _, text := range texts {
			want, got := g.ParseNative(text).Defined(), h.ParseNative(text).Defined()
			if want {
				matched++
			}
			if want != got {
				t.Errorf("%s: on %q it's %v, but %v as\n%s", body, text, want, got, g.EBNF())
				break
			}
		}
		if matched == 0 && !strings.Contains(body, "~") {
			t.Errorf("%s matches none of the texts", body)
		}
	}
}

// What each part of a grammar is printed as.
func TestEBNFOfEachPart(t *testing.T) {
	long := NewWordList("long")
	for i := range 23 {
		long.Add(fmt.Sprintf("w%02d", i))
	}
	uses := []Use{long, NewWordList("units", FoldCase(), Plurals()).Add("hour").Add("day", "daily"), NewWordList("none"),
		Assertion("ok", func(*scalar.SV) bool { return true })}
	ends, err := NewPatternList("ends", `a+`, `b | c`)
	if err != nil {
		t.Fatal(err)
	}
	uses = append(uses, ends)
	for _, c := range []struct{ body, want string }{
		{`abc`, `"abc"`},
		{`'say "yes"'`, `'say "yes"'`},
		{`"it's \"so\""`, `"it's " '"so"'`},
		{`"a\tb"`, `"a" #x9 "b"`},
		{`''`, `/* '' */`},
		{`a [ b | c ] d`, `"a" ( "b" | "c" ) "d"`},
		{`a || b c`, `"a" | "b" "c"`},
		{`[ [ a ] ]`, `"a"`},
		{`(a) $<n>=[ b ]`, `"a" "b"`},
		{`<[a..z] - [e]>`, `[a-df-z]`},
		{`<-[\]^#-]>`, `[^#x23#x2D#x5D#x5E]`},
		{`<+[-] +[a..z]>`, `[a-z#x2D]`},
		{`<[é]>`, `[é]`},
		{`<[\x[20]..\x[D7FF]]>`, `[#x20-#xD7FF]`},
		{`a? b* c+ d*? e+: `, `"a"? "b"* "c"+ "d"* "e"+`},
		{`[ a? ]* [ a b ]+`, `( "a"? )* ( "a" "b" )+`},
		{`a ** 3`, `"a" "a" "a"`},
		{`a ** 2..*`, `"a" "a"+`},
		{`a ** 1..3`, `"a" "a"? "a"?`},
		{`a ** 0..2`, `"a"? "a"?`},
		{`a ** 2..30`, `"a"+ /* ** 2..30 */`},
		{`a ** 0..30`, `"a"* /* ** 0..30 */`},
		{`a+ % ','`, `"a" ( "," "a" )*`},
		{`a* %% [ ',' | ';' ]`, `( "a" ( ( "," | ";" ) "a" )* )? ( "," | ";" )?`},
		{`a ** 2..5 % ','`, `"a" ( "," "a" )* /* ** 2..5 % ',' */`},
		{`a+! b*! c?! d **! 2..5`, `"a"+ "b"* "c"? "d"+ /* **! 2..5 */`},
		{`'(' ~ ')' [ a | b ]`, `"(" ( "a" | "b" ) ")"`},
		{`\w+ & <!before 'the' >.*`, `word+ /* & [ <!before 'the'> .* ] */`},
		{`^ a $ <<b>> ^^ $$`, `/* ^ */ "a" /* $ */ /* << */ "b" /* >> */ /* ^^ */ /* $$ */`},
		{`<!before \d> <?after a | b> <!after <x> ** 2>`, `/* <!before \d> */ /* <?after 'a' | 'b'> */ /* <!after <x> ** 2> */`},
		{`<?x> <!> a`, `/* <?x> */ /* <!> */ "a"`},
		{`$<q>=[a] $<q> (b) $0`, `"a" /* $<q> */ "b" /* $0 */`},
		{`:my $v = 'a'; $v <?{ ok($/) }>`, `/* :my $v = 'a'; */ /* $v */ /* <?{ ok($/) }> */`},
		{`:i a b`, `/* :i */ "a" "b"`},
		{`[ :i a | b ] c`, `( /* :i */ "a" | /* :i */ "b" ) "c"`},
		{`:i [ :!i a ] b`, `/* :i */ ( /* :!i */ "a" ) "b"`},
		{`<x> <.x> <y=x> <y=.x>`, `x x x x`},
		{`. \d . \d`, `any digit any digit`},
		{`<x('a', 2)>`, `x /* ('a', 2) */`},
		{`@none`, `/* @none has no phrases */`},
	} {
		g, err := Compile("grammar G { regex TOP { "+c.body+" }; token x($p = 'q', $r?) { x } }", uses...)
		if err != nil {
			t.Errorf("%s: %v", c.body, err)
			continue
		}
		text := g.EBNF()
		if _, err := readEBNF(text); err != nil {
			t.Errorf("%s: %v\n%s", c.body, err, text)
		}
		line := strings.Split(text, "\n")[1]
		_, got, _ := strings.Cut(line, "::= ")
		if got != c.want {
			t.Errorf("%s prints\n%s, want\n%s", c.body, got, c.want)
		}
	}

	role := MustCompile(`role Signs { token sign { '£' | <.digit> } }`)
	g := MustCompile(`grammar G does Signs {
    rule TOP { <sign> <num>+ @units @long <@ends> <period> <spare-a>? }
    token num { <digit> <:Lu> \n . <digit-a> <punct> }
    proto token period {*}
    token period:sym<p.a.> { <sym> }
    token period:sym<£> { x }
    token digit-a { \d ** 5 }
    token spare-a { <[\n x]> }
    token left($a, $b = 2) { over }
}`, append(uses, role)...)
	want := `/* grammar G: which texts may match, but not which way is tried first */
TOP          ::= /* spaces allowed between the parts: <.ws> */ sign num+ units long ends period spare-a?
sign         ::= "£" | digit
num          ::= digit Lu newline any digit-a punct
units        ::= "daily" | "day" | "hour" /* in any case, plurals too */
long         ::= "w00" | "w01" | "w02" | "w03" | "w04" | "w05" | "w06" | "w07"
               | "w08" | "w09" | "w10" | "w11" | "w12" | "w13" | "w14" | "w15"
               | "w16" | "w17" | "w18" | "w19" /* and 3 more in @long */
ends         ::= "a"+ | "b" | "c"
period       ::= period.p-a | period.other
spare-a      ::= ( #xD #xA | [x#xA-#xD#x85#x2028#x2029] )
digit-a      ::= digit+ /* ** 5 */
period.p-a   ::= "p.a."
period.other ::= "x"
left         ::= /* ($a, $b = 2) */ "over"
digit        ::= [0-9] /* and others beyond ASCII: \d */
Lu           ::= [A-Z] /* and others beyond ASCII: <:Lu> */
newline      ::= #xD #xA | [#xA-#xD#x85#x2028#x2029] /* \n */
any          ::= [#x0-#x10FFFF] /* . */
punct        ::= [%-*,-/:;?@_{}#x21-#x23#x5B-#x5D] /* and others beyond ASCII: <punct> */
`
	if got := g.EBNF(); got != want {
		t.Errorf("got\n%s\nwant\n%s", got, want)
	}
	if got := role.EBNF(); !strings.HasPrefix(got, "/* role Signs: ") || !strings.Contains(got, `sign  ::= "£" | digit`) {
		t.Errorf("the role prints\n%s", got)
	}
}
