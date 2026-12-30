package grammar

import (
	"slices"
	"strings"
	"testing"
)

// xmlRules are from XML's specification, https://www.w3.org/TR/xml/, as
// it writes them, with rules enough for a small element.
const xmlRules = `
/* A part of XML 1.0 */
[39]   	element	   ::=   	EmptyElemTag
			| STag content ETag 	[WFC: Element Type Match]
				[VC: Element Valid]
[3]   	S	   ::=   	(#x20 | #x9 | #xD | #xA)+

/* Names */
[4]   	NameStartChar	   ::=   	":" | [A-Z] | "_" | [a-z] | [#xC0-#xD6] | [#xD8-#xF6] | [#xF8-#x2FF] | [#x370-#x37D] | [#x37F-#x1FFF] | [#x200C-#x200D] | [#x2070-#x218F] | [#x2C00-#x2FEF] | [#x3001-#xD7FF] | [#xF900-#xFDCF] | [#xFDF0-#xFFFD] | [#x10000-#xEFFFF]
[4a]   	NameChar	   ::=   	NameStartChar | "-" | "." | [0-9] | #xB7 | [#x0300-#x036F] | [#x203F-#x2040]
[5]   	Name	   ::=   	NameStartChar (NameChar)*
[10]   	AttValue	   ::=   	'"' ([^<&"] | Reference)* '"'
			|  "'" ([^<&'] | Reference)* "'"
[2]   	Char	   ::=   	#x9 | #xA | #xD | [#x20-#xD7FF] | [#xE000-#xFFFD] | [#x10000-#x10FFFF]	/* any Unicode character, excluding the surrogate blocks, FFFE, and FFFF. */
[14]   	CharData	   ::=   	[^<&]*
[15]   	Comment	   ::=   	'<!--' ((Char - '-') | ('-' (Char - '-')))* '-->'
[40]   	STag	   ::=   	'<' Name (S Attribute)* S? '>'	[WFC: Unique Att Spec]
[41]   	Attribute	   ::=   	Name Eq AttValue
[25]   	Eq	   ::=   	S? '=' S?
[42]   	ETag	   ::=   	'</' Name S? '>'
[43]   	content	   ::=   	CharData? ((element | Reference | Comment) CharData?)*
[44]   	EmptyElemTag	   ::=   	'<' Name (S Attribute)* S? '/>'
[66]   	CharRef	   ::=   	'&#' [0-9]+ ';' | '&#x' [0-9a-fA-F]+ ';'
[67]   	Reference	   ::=   	EntityRef | CharRef
[68]   	EntityRef	   ::=   	'&' Name ';'
`

var xmlTexts = map[string]bool{
	`<a/>`:                            true,
	`<a b="c" d = 'e&amp;f'>g</a>`:    true,
	`<a><b>x</b> y <!-- z - --></a >`: true,
	"<élan\n\tx=\"&#xE9;\"></élan>":   true,
	`<a><!-- x -- y --></a>`:          false, // no -- in a comment
	`<a b="<"/>`:                      false,
	`<1a/>`:                           false,
	`<a>`:                             false,
	`<a>&;</a>`:                       false,
	`<a><!----></a>`:                  true,
	`<a b='"'/>`:                      true,
	`<a>]</a>`:                        true,
	`<a><!-- --->`:                    false,
	`<a></b>`:                         true, // the note says they must be the same
}

// namesEBNF has every kind of name and part that has to change. None is
// called sum or any, as the Raku tests give Any as the actions, which has
// methods of those names.
const namesEBNF = `
/* Header */
total ::= total "+" n | total "-" n | n /* left to right */
n ::= digit+ | from | xml.name | a-1? | a_1 | only.b
from ::= [http://www.w3.org/TR/xml/#NT-Name]
xml.name ::= Any - ("x" "ml")
a-1 ::= "it's " '"'
a_1 ::= #x9 | "tab	and $x" | #xE9 | #x301 | [#x20#x5D-]
only.b ::=
Any ::= [#x0-#x10FFFF]
`

const namesSource = `
#
# Not defined, so Raku's own: digit.
grammar Names {
    regex TOP { <total> }

    # Header
    # left to right
    # It started with itself, which a grammar can't, so it's a repeat here.
    regex total { <n> [ '+' <n> | '-' <n> ]* }
    regex n { <digit>+ | <from_> | <xml-name> | <a_1_2>? | <a_1> | <only-b> }

    # Yours to write, as it matches nothing: it's defined at http://www.w3.org/TR/xml/#NT-Name.
    # from in the EBNF.
    regex from_ { <!> }

    # Not carried over: <Any> here shouldn't match what's wholly 'x' 'ml'.
    # xml.name in the EBNF.
    regex xml-name { <Any> }

    # a-1 in the EBNF.
    regex a_1_2 { 'it\'s ' '"' }
    regex a_1 { \x[9] | "tab\x[9]and \$x" | 'é' | \x[301] | <[\x[20] \] \-]> }

    # only.b in the EBNF.
    regex only-b { '' }
    regex Any { . }
}
`

var ebnfMistakes = []string{``, `a`, `a = "b";`, `a ::= "b`, `a ::= (b`, `a ::= [z-a]`, `a ::= #x110000`, `a ::= [#xD800-#xDFFF]`, `a ::= "b" a ::= "c"`, `a ::= [^]`}

func TestFromEBNF(t *testing.T) {
	src, err := FromEBNF("Names", namesEBNF)
	if err != nil {
		t.Fatal(err)
	}
	if _, rules, _ := strings.Cut(src, "doesn't.\n"); "\n"+rules != namesSource {
		t.Errorf("got\n%s", rules)
	}
	if _, err := Compile(src); err != nil {
		t.Errorf("%v", err)
	}
	for _, ebnf := range ebnfMistakes {
		if src, err := FromEBNF("G", ebnf); err == nil {
			t.Errorf("%q is read as\n%s", ebnf, src)
		} else {
			t.Logf("%q: %v", ebnf, err)
		}
	}
	for _, name := range []string{"", "a b", "1a", "G { }"} {
		if _, err := FromEBNF(name, `a ::= "b"`); err == nil {
			t.Errorf("%q names a grammar", name)
		}
	}
	src, err = FromEBNF("G", `a ::= b "c" | "d"  b ::= a "e"  f ::= g digit`)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(src, "# Used but not defined, so yours to add: g.\n") || !strings.Contains(src, "Raku's own: digit.\n") {
		t.Errorf("what's not defined isn't listed:\n%s", src)
	}
}

func TestFromEBNFOfXML(t *testing.T) {
	src, err := FromEBNF("XML", xmlRules)
	if err != nil {
		t.Fatal(err)
	}
	g, err := Compile(src)
	if err != nil {
		t.Fatalf("%v\n%s", err, src)
	}
	for text, want := range xmlTexts {
		if got := g.Parse(text).Defined(); got != want {
			t.Errorf("%q: %v, want %v", text, got, want)
		}
	}
	for _, note := range []string{"# A part of XML 1.0\n    # WFC: Element Type Match\n    # VC: Element Valid\n    regex element", "    # Names\n    regex NameStartChar",
		"    # any Unicode character, excluding"} {
		if !strings.Contains(src, note) {
			t.Errorf("no %q in\n%s", note, src)
		}
	}
}

// What EBNF prints for a regex, FromEBNF makes a regex of that matches the
// same texts. What it prints for any grammar in the Raku cases compiles.
func TestFromEBNFUndoesEBNF(t *testing.T) {
	texts := shortTexts()
	for _, body := range ebnfBodies {
		g := ebnfGrammar(body)
		src, err := FromEBNF("H", g.EBNF())
		if err != nil {
			t.Errorf("%s: %v", body, err)
			continue
		}
		h, err := Compile(src)
		if err != nil {
			t.Errorf("%s: %v\n%s", body, err, src)
			continue
		}
		for _, text := range texts {
			if want, got := g.ParseNative(text).Defined(), h.ParseNative(text).Defined(); got != want {
				t.Errorf("%s: on %q it's %v, but %v as\n%s", body, text, want, got, src)
				break
			}
		}
	}
	for _, c := range slices.Concat(rakuCases, exhaustiveCases) {
		g, err := Compile(c.Src, c.uses()...)
		if err != nil {
			t.Error(err)
			continue
		}
		src, err := FromEBNF("H", g.EBNF())
		if err == nil {
			_, err = Compile(src)
		}
		// One can start with itself once what came first, such as a
		// variable, is a comment.
		if err != nil && !(strings.Contains(err.Error(), "left-recursive") && strings.Contains(c.Src, "$")) {
			t.Errorf("%s\nas\n%s\n%v", c.Src, src, err)
		}
	}
}

// What FromEBNF writes is Raku, so Raku runs some of it too.
func init() {
	add := func(name, ebnf string, inputs ...string) {
		src, err := FromEBNF(name, ebnf)
		if err != nil {
			panic(err)
		}
		rakuCases = append(rakuCases, rakuCase{Src: src, Inputs: inputs})
	}
	var xml []string
	for text := range xmlTexts {
		xml = append(xml, text)
	}
	slices.Sort(xml)
	add("FromXML", xmlRules, xml...)
	add("FromNames", namesEBNF[:strings.Index(namesEBNF, "from ::=")]+strings.ReplaceAll(namesEBNF[strings.Index(namesEBNF, "xml.name ::="):], "", "")+
		"\nfrom ::= [a-c]", "1+22-b", `it's "`, "\t", "tab\tand $x", "é", "]", "-", " ", "+1", "1+")
	for i, body := range ebnfBodies {
		if i%4 == 0 && !strings.Contains(body, ". ") { // as . is called any
			add("FromBody"+string(rune('A'+i/4)), ebnfGrammar(body).EBNF(), "a", "a,a", "ab", "aaa", "ab,;", "a;a,", "")
		}
	}
}

// What ends a line in Raku ends a # comment, so it mustn't be in one: what
// came after would be source.
func TestFromEBNFCommentsEndWithTheLine(t *testing.T) {
	for _, end := range []string{"\n", "\r", "\r\n", "\v", "\f", "\u0085", "\u2028", "\u2029"} {
		for _, ebnf := range []string{
			`a ::= "a" /* x` + end + `token b { z } */`,
			`a ::= "a" [VC: x` + end + `token b { z } ]`,
			`a ::= "a" | [http://x` + end + `token b { z }]`,
		} {
			src, err := FromEBNF("G", ebnf)
			if err != nil {
				t.Fatal(err)
			}
			for _, line := range strings.FieldsFunc(src, isVSpace) {
				if strings.HasPrefix(strings.TrimSpace(line), "token") {
					t.Errorf("%q becomes a rule in\n%q", ebnf, src)
				}
			}
			if _, err := Compile(src); err != nil {
				t.Errorf("%q: %v", ebnf, err)
			}
		}
	}
}

// Something defined at a link is <!>, which can't be repeated but in brackets.
func TestFromEBNFRepeatsALink(t *testing.T) {
	for _, ebnf := range []string{`a ::= "b" [http://x]?`, `a ::= "b" [http://x]*`, `a ::= a [http://x] | "b"`} {
		src, err := FromEBNF("G", ebnf)
		if err != nil {
			t.Fatal(err)
		}
		g, err := Compile(src)
		if err != nil {
			t.Errorf("%s: %v", ebnf, err)
		} else if !g.Parse("b").Defined() {
			t.Errorf("%s: no b", ebnf)
		}
	}
}
