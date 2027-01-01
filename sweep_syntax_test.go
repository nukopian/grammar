package grammar

import (
	"flag"
	"fmt"
	"os"
	"os/exec"
	"slices"
	"strings"
	"testing"
	"time"
)

// syntaxOf is a piece of what Raku takes in a rule's body, and what grammar makes of it.
type syntaxOf struct {
	tokens string // Rakudo's own names for it, separated by spaces: see TestRakuSyntaxIsAllHere
	raku   string // a body that uses it
	texts  string // to try it on, separated by |, where it isn't refused

	// For what grammar doesn't support, a row of the reference's table: how it's shown,
	// what it is, what to write instead, and, where that says the same, a body to check.
	show, is, instead, here string

	never   bool // Rakudo 2025.11 takes it, and then never matches
	refused bool // by Raku too, so there's nothing to say of it
}

// rakuSyntax is all that Raku's own grammar of a regex takes. What's under "Not
// supported" becomes the reference's table of it, with -update.
var rakuSyntax = []syntaxOf{
	// Supported, as in Raku.
	{tokens: "metachar:sym<'>", raku: `'a b'`, texts: "a b|ab"},
	{tokens: `metachar:sym<">`, raku: `"a\tb\x[41]"`, texts: "a\tbA|ab"},
	{tokens: "metachar:sym<.>", raku: `a . b`, texts: "axb|ab|a\nb"},
	{tokens: "metachar:sym<^>", raku: `^ a`, texts: "a|b"},
	{tokens: "metachar:sym<^^>", raku: `a \n ^^ b`, texts: "a\nb|ab"},
	{tokens: "metachar:sym<$>", raku: `a $`, texts: "a|ab"},
	{tokens: "metachar:sym<$$>", raku: `a $$ \n? b?`, texts: "a\nb|a|ab"},
	{tokens: "metachar:sym<lwb>", raku: `'-' << a`, texts: "-a|a"},
	{tokens: "metachar:sym<lwb>", raku: `'-' « a`, texts: "-a|a"},
	{tokens: "metachar:sym<rwb>", raku: `a >> '-'`, texts: "a-|ab"},
	{tokens: "metachar:sym<rwb>", raku: `a » '-'`, texts: "a-|ab"},
	{tokens: "metachar:sym<[ ]>", raku: `[ a | b ] c`, texts: "ac|bc|c"},
	{tokens: "metachar:sym<( )>", raku: `( a | b ) c`, texts: "ac|bc|c"},
	{tokens: "metachar:sym<~>", raku: `'(' ~ ')' a`, texts: "(a)|(a|a"},
	{tokens: "metachar:sym<var>", raku: `$<x>=[ a+ ] '-' $<x>`, texts: "aa-aa|aa-a"},
	{tokens: "metachar:sym<var>", raku: `(a+) '-' {} $0`, texts: "aa-aa|aa-a"},
	{tokens: "metachar:sym<:my> metachar:sym<rakvar>", raku: `:my $v = 'b'; a $v`, texts: "ab|av"},
	{tokens: "metachar:sym<rakvar>", raku: `a @l`, texts: "aa|aab|ab c"},
	{tokens: "metachar:sym<{ }>", raku: `a {} b`, texts: "ab|a"},
	{tokens: "metachar:sym<mod> mod_ident:sym<ignorecase>", raku: `:i ab [ :!i c ] :0i d :i(1) e :ignorecase f`, texts: "AbcdEF|abCdef"},
	{tokens: "mod_ident:sym<ratchet>", raku: `:!r [ a+ a ] :ratchet b+`, texts: "aabb|ab"},
	{tokens: "mod_ident:sym<sigspace> sigmaybe:sym<sigwhite>", raku: `:s a b :!sigspace c d`, texts: "a b cd|ab cd"},
	{tokens: "sigmaybe:sym<normspace>", raku: "a   b # a comment\n #`( another ) c", texts: "abc|a b c"},
	{tokens: "metachar:sym<assert> metachar:sym<bs> assertion:sym<name>", raku: `<u> <.w> '-' <x=u>`, texts: "1a-2|a"},
	{tokens: "assertion:sym<name>", raku: `<p('b')> <p: 'b'>`, texts: "bb|b"},
	{tokens: "assertion:sym<[>", raku: `<[a..c 1]> <-[a]> <[a..c] - [b]> <+alpha + digit> <:L> <:!L> <-:L>`, texts: "abaab11|aaaab11"},
	{tokens: "assertion:sym<?>", raku: `<?> <?before a> <?alpha> \w <?after a>`, texts: "a|b"},
	{tokens: "assertion:sym<!>", raku: `<!before b> <!u> \w <!after c> || <!>`, texts: "a|b|c|1"},
	{tokens: "assertion:sym<?{ }>", raku: `a <?{ yes($/) }>`, texts: "a|b"},
	{tokens: "assertion:sym<!{ }>", raku: `a <!{ no($/) }>`, texts: "a|b"},
	{tokens: "assertion:sym<var>", raku: `<@pl> c`, texts: "aac|1bc|c"},
	{tokens: "metachar:sym<quantifier> quantifier:sym<*>", raku: `a* b*? c`, texts: "aabbc|c"},
	{tokens: "quantifier:sym<+>", raku: `a+ b+? c+! c`, texts: "aabbcc|c"},
	{tokens: "quantifier:sym<?>", raku: `a? b?? c?: d`, texts: "abcd|d|cc"},
	{tokens: "quantifier:sym<**>", raku: `a ** 2 b ** 1..2 c ** ^3 d ** 1^..3 e ** 1..*`, texts: "aabccdde|aabde"},
	{tokens: "quantifier:sym<%>", raku: `a+ % ',' b+ %% ','`, texts: "a,ab,b,|a,b,b|aab"},
	{tokens: "metachar:sym<:>", raku: `[ a | ab ] : b`, texts: "abb|ab"},
	{tokens: "metachar:sym<{*}>", raku: `<y>`, texts: "ab|b"},
	{tokens: "assertion:sym<method>", raku: `<.u> <.alpha>`, texts: "1a|a"},
	{tokens: "backslash:sym<e> backslash:sym<r> backslash:sym<t>", raku: `\e \r \t \E \R \T`, texts: "\x1b\r\tabc|\x1b\r\ta\rc"},
	{tokens: "backslash:sym<h> backslash:sym<v>", raku: `\h \v \H \V`, texts: " \nab| \n b"},
	{tokens: "backslash:sym<s>", raku: `\s \S \d \D \w \W \n \N`, texts: " a1aa-\na| a1aa-aa"},
	{tokens: "backslash:sym<x>", raku: `\x41 \x[42, 43] \X41`, texts: "ABCD|ABCA"},
	{tokens: "backslash:sym<misc>", raku: `\- \[ \\`, texts: `-[\|-[`},
	{tokens: "cclass_backslash:sym<any> cclass_backslash:sym<s>", raku: `<[\- \] \\ \d]> <-[\s]> <[\S]>`, texts: `-aa|1 a|]aa`},
	{tokens: "cclass_backslash:sym<e> cclass_backslash:sym<r> cclass_backslash:sym<t> cclass_backslash:sym<n>",
		raku: `<[\e\t]> <[\r]> a <[\n]>`, texts: "\x1b\ra\n|\t\ra\n|\x1b\na\n"},
	{tokens: "cclass_backslash:sym<h> cclass_backslash:sym<v>", raku: `<[\h]> <[\v]> <-[\h]>`, texts: " \na| \n "},
	{tokens: "cclass_backslash:sym<x>", raku: `<[\x41 \x[42]..\x[43]]>`, texts: "A|B|C|D"},

	// Not supported.
	{tokens: "metachar:sym<'>", raku: `‘a’`, texts: "a|b", show: "‘x’", is: "text in other quotes: also `‚x’`, `“x”`, `„x”` and `｢x｣`",
		instead: "`'x'` or `\"x\"`; in `'x'`, a backslash is written twice, as it isn't in `｢x｣`", here: `'a'`},
	{tokens: "metachar:sym<qw>", raku: `< a ab >`, texts: "a|ab|b", show: "< x y >", is: "any of some words, the longest first",
		instead: "`[ x \\| y ]`, or a [word list](#word-lists)", here: `[ a | ab ]`},
	{tokens: "metachar:sym<from> metachar:sym<to>", raku: `a <( b )> c`, texts: "abc|b", show: "<( x )>",
		is:      "where the match is to begin and end, with the rest of the rule looked at and left out",
		instead: "a name for that part, `$<it>=[ x ]`, which you read with `At(\"it\", \"~\")`; or `<?after …>` and `<?before …>` round it", here: `a $<it>=[ b ] c`},
	{tokens: "backslash:sym<c> cclass_backslash:sym<c>", raku: `\c[EM DASH]`, texts: "—|-", show: `\c[EM DASH]`, is: "a character by its name, or its number in decimal, and `\\C[…]`, any but that one",
		instead: "the character, or its number in hexadecimal, `\\x[2014]` or `\\X[2014]`", here: `\x[2014]`},
	{tokens: "backslash:sym<o> cclass_backslash:sym<o>", raku: `\o101`, texts: "A|B", show: `\o101`, is: "a character by its number in octal, and `\\O101`, any but that one",
		instead: "its number in hexadecimal, `\\x41` or `\\X41`", here: `\x41`},
	{tokens: "backslash:sym<f> cclass_backslash:sym<f>", raku: `\f`, texts: "\f|f", show: `\f`, is: "a form feed, and `\\F`, anything else", instead: "`\\x0C` or `\\X0C`", here: `\x0C`},
	{tokens: "backslash:sym<0> cclass_backslash:sym<0>", raku: `\0`, texts: "\x00|0", show: `\0`, is: "the character whose number is 0", instead: "`\\x00`", here: `\x00`},
	{tokens: "cclass_backslash:sym<b>", raku: `<[\b]>`, texts: "\b|b", show: `<[\b]>`, is: "a backspace in a set", instead: "`<[\\x08]>`", here: `<[\x08]>`},
	{tokens: "metachar:sym<{ }>", raku: `a { 1 } b`, texts: "ab|a", show: "{ code }", is: "Raku code, run as the text is matched",
		instead: "[actions](#actions), which run once the whole text has; or `<?{ name($/) }>`, a [code assertion](#code-assertions), which calls a Go function"},
	{tokens: "metachar:sym<:my>", raku: `:our $v = 'a'; a`, texts: "a|b", show: ":our $v = …;", is: "other declarations: also `:state`, `:constant`, `:let` and `:temp`, and a `:my` of a list, or of several variables",
		instead: "`:my $v = …;` for each", here: `:my $v = 'a'; a`},
	{tokens: "mod_ident:sym<ignoremark>", raku: `:m e`, texts: "é|e|f", show: ":m", is: "ignore accents: also `:ignoremark`", instead: "each letter it could be, as `<[eé]>`", here: `<[eé]>`},
	{tokens: "mod_ident:sym<dba>", raku: `:dba('a letter') a`, texts: "a|b", show: ":dba('a letter')", never: true,
		is: "what to call this part in an error message: in Rakudo 2025.11, a rule with one never matches", instead: "a rule whose name says what it is, as an [error](#when-text-doesnt-match) gives that"},
	{tokens: "quantifier:sym<**>", raku: `a ** {2}`, texts: "aa|a", show: "x ** { code }", is: "a count that code works out", instead: "the numbers, `x ** 2..5`, with a `<?{ name($/) }>` after it if they depend on the text", here: `a ** 2`},
	{tokens: "quantifier:sym<%>", raku: `a+ % b+`, texts: "abba|ab", show: "x+ % y+", is: "a separator with a repeat or a name of its own, `x+ % $<s>=y`", instead: "brackets, `x+ % [ y+ ]`", here: `a+ % [ b+ ]`},
	{tokens: "quantifier:sym<+>", raku: `a+:? b`, texts: "ab|aab", show: "x+:?", is: "another way to write `x+?`, and `x+:!` to write `x+!`", instead: "`x+?` or `x+!`", here: `a+? b`},
	{tokens: "metachar:sym<var>", raku: `$0=[a+]`, texts: "aa|b", show: "$0=x", is: "a capture with a number chosen for it", instead: "`( x )`, or a name, `$<name>=x`", here: `(a+)`},
	{tokens: "metachar:sym<var>", raku: `@<x>=(a)`, texts: "a|b", show: "@<name>=x", is: "a capture that's a list, however many there are", instead: "`$<name>=x ** 1`, as a count gives a list", here: `$<x>=(a) ** 1`},
	{tokens: "metachar:sym<rakvar>", raku: `:my $v; $v=[a+]`, texts: "aa|b", show: "$v=x", never: true, is: "a variable set to what's matched: in Rakudo 2025.11, a rule with one never matches", instead: "a name, `$<v>=x`, which `$<v>` then matches again"},
	{tokens: "assertion:sym<name>", raku: `<before a> a`, texts: "a|b", show: "<before x>", is: "a lookaround that's captured too, as an empty text", instead: "`<?before x>`", here: `<?before a> a`},
	{tokens: "assertion:sym<name>", raku: `<x=[a]>`, texts: "a|b", show: "<name=[…]>", is: "a name for something other than a rule: also `<name=:Lu>`, `<name=@list>` and a second name, `<a=b=rule>`",
		instead: "`$<name>=<[…]>`, and `$<a>=<b=rule>`", here: `$<x>=<[a]>`},
	{tokens: "assertion:sym<name>", raku: `<blank>`, texts: " |a", show: "<blank>", is: "a horizontal space", instead: "`\\h`", here: `\h`},
	{tokens: "assertion:sym<name>", raku: `<cntrl>`, texts: "\x01|a", show: "<cntrl>", is: "a control character", instead: "`<:Cc>`", here: `<:Cc>`},
	{tokens: "assertion:sym<name>", raku: `<graph>`, texts: "a|-|+| ", show: "<graph>", is: "a letter, a digit, `_` or punctuation", instead: "`<+alnum +punct>`", here: `<+alnum +punct>`},
	{tokens: "assertion:sym<name>", raku: `<print>`, texts: "a|+| |\n", show: "<print>", is: "a character that can be seen, or a space", instead: "`<-:C>`, which leaves out a few more that can't be seen, such as a soft hyphen", here: `<-:C>`},
	{tokens: "assertion:sym<name>", raku: `<xdigit>`, texts: "a|F|g", show: "<xdigit>", is: "a hexadecimal digit", instead: "`<[0..9 a..f A..F]>`", here: `<[0..9 a..f A..F]>`},
	{tokens: "assertion:sym<name>", raku: `<ident>`, texts: "a1|1a|_|a 1", show: "<ident>", is: "a name, as programming languages have them", instead: "`<alpha>\\w*`", here: `<alpha>\w*`},
	{tokens: "assertion:sym<name>", raku: `a<wb>'-'`, texts: "a-", show: "<wb>", is: "the edge of a word, and `<!wb>`, anywhere else: also `<\\|w>` and `<!\\|w>`", instead: "`[<<\\|>>]`, and `<!before <<><!before >>>`", here: `a[<<|>>]'-'`},
	{tokens: "assertion:sym<|>", raku: `a <|w> '-'`, texts: "a-", show: "<|c>", is: "the edge of a character, which everywhere is", instead: "nothing", here: `a [ << | >> ] '-'`},
	{tokens: "assertion:sym<name>", raku: `a<ww>b`, texts: "ab|a b", show: "<ww>", is: "between two letters of a word", instead: "`<?after \\w><?before \\w>`", here: `a<?after \w><?before \w>b`},
	{tokens: "assertion:sym<name>", raku: `a<same>a`, texts: "aa|a a", show: "<same>", is: "between two characters that are the same", instead: "`(.)$0` for the two", here: `(.)$0`},
	{tokens: "assertion:sym<name>", raku: `<at(0)> a`, texts: "a", show: "<at(3)>", is: "a place, by its number", instead: "`^.**3`", here: `^a`},
	{tokens: "assertion:sym<?>", raku: `<?[a]> \w+`, texts: "a|b|ab", show: "<?[…]>", is: "a set looked for ahead, and `<![…]>`: also a property, as `<?:Lu>`", instead: "`<?before <[…]>>` and `<!before <[…]>>`", here: `<?before <[a]>> \w+`},
	{tokens: "assertion:sym<?>", raku: `<?.alpha> a`, texts: "a|b", show: "<?.name>", is: "another way to write `<?name>`: also `<!!name>`, and `<!.name>` and `<?!name>` for `<!name>`", instead: "`<?name>` or `<!name>`", here: `<?alpha> a`},
	{tokens: "assertion:sym<{ }>", raku: `<{ 'a+' }>`, texts: "aa|b", show: "<{ code }>", is: "a pattern that code makes as the text is matched", instead: "a [pattern list](#pattern-lists), if it's known before then", here: `a+`},
	{tokens: "assertion:sym<var>", raku: `:my $*v = 'a+'; <$*v>`, texts: "aa|b", show: "<$v>", is: "a pattern in a variable", instead: "a [pattern list](#pattern-lists), if it's known before then; `$v` alone is its text", here: `a+`},
	{tokens: "assertion:sym<name>", raku: `<::('u')>`, texts: "1|a", show: "<::($name)>", is: "a rule whose name is in a variable", instead: "`[ <a> \\| <b> ]`, with the rules it could be", here: `<.u>`},
	{tokens: "assertion:sym<~~>", raku: `a <~~>? b`, texts: "ab|aabb|aab", show: "<~~>", is: "the whole of this pattern again", instead: "the rule's own name, `<.name>`"},
	{tokens: `metachar:sym<">`, raku: `"a{ 1 + 1 }"`, texts: "a2|a", show: `"{ code }"`, is: "code in a string: also `\"@list[]\"` and `\"$x.method()\"`", instead: "a variable, `\"$x\"`"},

	// Refused by Raku too, which has names for them in order to say so.
	{tokens: "metachar:sym<::>", raku: `a :: b`, refused: true},
	{tokens: "metachar:sym<:::>", raku: `a ::: b`, refused: true},
	{tokens: "metachar:sym<{}>", raku: `\x{61}`, refused: true},
	{tokens: "quantifier:sym<{N,M}>", raku: `a{2,3}`, refused: true},
	{tokens: "mod_ident:sym<oops>", raku: `:nosuch a`, refused: true},
	{tokens: "backslash:sym<1>", raku: `(a) \1`, refused: true},
	{tokens: "backslash:sym<A>", raku: `\A a`, refused: true},
	{tokens: "backslash:sym<B>", raku: `a \B b`, refused: true},
	{tokens: "backslash:sym<K>", raku: `a \K b`, refused: true},
	{tokens: "backslash:sym<Q>", raku: `\Q a`, refused: true},
	{tokens: "backslash:sym<Z>", raku: `a \Z`, refused: true},
	{tokens: "backslash:sym<b>", raku: `\b a`, refused: true},
	{tokens: "backslash:sym<unrec>", raku: `\y a`, refused: true},
	{tokens: "backslash:sym<unsp>", raku: `a\ b`, refused: true},
	{tokens: "backslash:sym<z>", raku: `a \z`, refused: true},
	{tokens: "metachar:sym<'>", raku: `a-b`, refused: true},

	// Mistakes, which are errors in both.
	{raku: `a [ ] b`, refused: true},
	{raku: `a | `, refused: true},
	{raku: `[ a || ]`, refused: true},
	{raku: `( )`, refused: true},
	{raku: `$<x>=[]`, refused: true},
	{raku: `<[a-c]>`, refused: true},
	{raku: `<[c..a]>`, refused: true},
	{raku: `<[\d..a]>`, refused: true},
	{raku: `<[a..\d]>`, refused: true},
	{raku: `a ** 1 .. 2`, refused: true},
	{raku: `a ** 2..1`, refused: true},
	{raku: `a ** 5^..^6`, refused: true},
	{raku: `\w &b`, refused: true},
	{raku: `<u >`, refused: true},
	{raku: `<u a`, refused: true},
	{raku: `<x =u>`, refused: true},
	{raku: `"@a[0]"`, refused: true},
	{raku: `"&f()"`, refused: true},
	{raku: `"a{"`, refused: true},
	{raku: `@l:<w>`, refused: true},
	{raku: `:my $v = 1; $v:<w>`, refused: true},
	{raku: `a+ : b`, refused: true},
	{raku: `[ x :: y ]`, refused: true},
	{raku: `::`, refused: true},
	{raku: `a **`, refused: true},
	{raku: `a %`, refused: true},
	{raku: `a % b`, refused: true},
	{raku: `+`, refused: true},
	{raku: `* a`, refused: true},
	{raku: `<?before a`, refused: true},
	{raku: `<.u`, refused: true},
	{raku: `<[a`, refused: true},
	{raku: `[ a`, refused: true},
	{raku: `( a`, refused: true},
	{raku: `'a`, refused: true},
	{raku: `a ** 'b'`, refused: true},
	{raku: `^+`, refused: true},
	{raku: `$*`, refused: true},
	{raku: `<<+`, refused: true},
	{raku: `{}+`, refused: true},
	{raku: `<?>+`, refused: true},
}

func needsRaku(t *testing.T) {
	if _, err := exec.LookPath("raku"); err != nil {
		t.Skip("raku isn't installed")
	}
}

// rakuSyntaxNames asks Rakudo for the names its grammar gives each piece of a regex.
const rakuSyntaxNames = `
my $g = BEGIN { $*LANG.slang_grammar('Regex') };
my %seen;
for $g.^mro -> $c { try for $c.^method_table.keys -> $k {
    %seen{$k} = 1 if $k ~~ /^ [metachar|backslash|cclass_backslash|assertion|quantifier|mod_ident|sigmaybe] ':sym'/
} }
.say for %seen.keys.sort;
`

// The list has all that Raku takes: each piece that Rakudo's grammar has a name for.
func TestRakuSyntaxIsAllHere(t *testing.T) {
	needsRaku(t)
	out, err := exec.Command("raku", "-e", rakuSyntaxNames).Output()
	if err != nil {
		t.Fatal(err)
	}
	names := strings.Split(strings.TrimSpace(string(out)), "\n")
	if len(names) < 70 {
		t.Fatalf("Rakudo gives only %d names", len(names))
	}
	left := make([]string, len(rakuSyntax)) // of each piece's names, those that Rakudo doesn't have
	for i, s := range rakuSyntax {
		left[i] = " " + strings.ReplaceAll(s.tokens, "> ", ">  ") + " "
	}
	for _, name := range names {
		found := false
		for i := range left {
			if rest := strings.ReplaceAll(left[i], " "+name+" ", ""); rest != left[i] {
				left[i], found = rest, true
			}
		}
		if !found {
			t.Errorf("Raku has %s, which rakuSyntax doesn't", name)
		}
	}
	for i, rest := range left {
		if strings.TrimSpace(rest) != "" {
			t.Errorf("%s: Raku has no %s", rakuSyntax[i].raku, strings.TrimSpace(rest))
		}
	}
}

// Each piece of Raku's syntax is matched as Raku does, or is an error that says what to
// write instead, which matches what the piece does in Raku, in a token and in a rule, where a
// space in it would count.
func TestRakuSyntaxMatchesRaku(t *testing.T) {
	needsRaku(t)
	kinds := []string{"token", "rule"}
	var cases []swCase
	for _, kind := range kinds {
		for _, s := range rakuSyntax {
			in := strings.Split(s.texts, "|")
			cases = append(cases, swCase{Kind: kind, Body: s.raku, Inputs: in})
			if s.here != "" {
				cases = append(cases, swCase{Kind: kind, Body: s.here, Inputs: in})
			}
		}
	}
	res := swRaku(t, cases, 4, 30*time.Second)
	at := 0
	for n := range len(kinds) * len(rakuSyntax) {
		s := rakuSyntax[n%len(rakuSyntax)]
		c, r := cases[at], res[at]
		at++
		var same swCase
		var as swResult
		if s.here != "" {
			same, as = cases[at], res[at]
			at++
		}
		_, err := Compile("grammar G { "+swHelpers+"\n"+c.Kind+" t { "+c.Body+" }\n}", swUses()...)
		if r.hang {
			t.Errorf("%s { %s }: Raku didn't answer", c.Kind, c.Body)
			continue
		}
		matched := 0
		for _, m := range r.match {
			if m.Defined() {
				matched++
			}
		}
		switch {
		case s.refused:
			if r.err == "" {
				t.Errorf("%s { %s }: Raku takes it", c.Kind, c.Body)
			}
			if err == nil {
				t.Errorf("%s { %s }: compiled, and Raku refuses it: %s", c.Kind, c.Body, r.err)
			}
			continue
		case r.err != "":
			t.Errorf("%s { %s }: Raku refuses it: %s", c.Kind, c.Body, r.err)
			continue
		// In a rule, the spaces between the pieces match spaces, which the texts needn't have.
		case matched == 0 && !s.never && c.Kind == "token":
			t.Errorf("%s { %s }: Raku matches none of %q", c.Kind, c.Body, c.Inputs)
		}
		if s.show == "" {
			if d := swDiff(c, r); d != "" {
				t.Errorf("%s { %s }: %s", c.Kind, c.Body, d)
			}
			continue
		}
		if err == nil {
			t.Errorf("%s { %s }: compiled, and is listed as not supported", c.Kind, c.Body)
		}
		if s.here == "" {
			continue
		}
		if d := swDiff(same, as); d != "" {
			t.Errorf("%s { %s }: %s", c.Kind, s.here, d)
		}
		for i, m := range r.match {
			if as.err != "" || m.Defined() != as.match[i].Defined() {
				t.Errorf("%s { %s }, written instead of %s, isn't the same in Raku on %q", c.Kind, s.here, s.raku, c.Inputs[i])
			}
		}
	}
}

// Every character that a keyboard has, as itself and after a \, outside a set and inside
// one, at the ends of a range, and in quotes, is what Raku makes of it. The sweep's pieces
// have only a few characters, and missed that a \ before a space is a space in a set,
// which jdc-lab's grammars have, when it was made an error outside one.
func TestEveryCharacterMatchesRaku(t *testing.T) {
	needsRaku(t)
	var cases []swCase
	for _, r := range "\t\n !\"#$%&'()*+,-./0123456789:;<=>?@ABCXYZ[\\]^_`abcdefghijklmnopqrstuvwxyz{|}~£é" {
		c := string(r)
		in := []string{c, `\`, " ", "-", "b", c + "b", `\` + c, "~"}
		for _, form := range []string{
			"C b?", `\C b?`, "<[C]>", `<[\C]>`, `<[\-\C]>`, `<[\Cb]>`, "<[b C]>", "<[C..~]>", `<[\C..~]>`, `<[!..\C]>`, "<[!..C]>", "<-[C]>", `<-[\C]>`,
			"'C'", `'\C'`, `"C"`, `"\C"`, `"Cb"`,
		} {
			cases = append(cases, swCase{Kind: "token", Body: strings.ReplaceAll(form, "C", c), Inputs: in})
		}
	}
	compared := 0
	// Each of these is a row in the reference's "Differences from Raku".
	known := []string{"<-[\t]>", "<-[\n]>", "<-[ ]>", `\# b?`, `"$"`, "\\\t b?", "\\\n b?", `\  b?`, `\ b?`}
	for i, r := range swRaku(t, cases, 4, 30*time.Second) {
		_, err := Compile("grammar G { token t { " + cases[i].Body + " } }")
		if err != nil && strings.Contains(err.Error(), "isn't supported") || slices.Contains(known, cases[i].Body) {
			continue // the reference lists what isn't supported
		}
		if r.err == "" && !r.hang {
			compared++
		}
		if d := swDiff(cases[i], r); d != "" {
			t.Errorf("%q: %s", cases[i].Body, d)
		}
	}
	if compared < len(cases)/2 {
		t.Errorf("Raku took only %d of %d", compared, len(cases))
	}
}

// The reference's table of what isn't supported is what rakuSyntax says, or is made so
// with -update.
func TestReferenceOfRakuSyntax(t *testing.T) {
	const file, start, end = "docs/REFERENCE.md", "<!-- unsupported -->\n", "<!-- /unsupported -->"
	data, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	before, rest, ok := strings.Cut(string(data), start)
	was, after, ok2 := strings.Cut(rest, end)
	if !ok || !ok2 {
		t.Fatalf("%s has no place for the table", file)
	}
	var b strings.Builder
	b.WriteString("\n| In Raku | Is | Write instead |\n|---|---|---|\n")
	for _, s := range rakuSyntax {
		if s.show != "" {
			fmt.Fprintf(&b, "| `%s` | %s | %s |\n", strings.ReplaceAll(s.show, "|", `\|`), s.is, s.instead)
		}
	}
	b.WriteString("\n")
	if was == b.String() {
		return
	}
	if f := flag.Lookup("update"); f == nil || f.Value.String() != "true" {
		t.Fatalf("%s's table of Raku syntax isn't what rakuSyntax says: run go test -run TestReferenceOfRakuSyntax -update", file)
	}
	if err := os.WriteFile(file, []byte(before+start+b.String()+end+after), 0o644); err != nil {
		t.Fatal(err)
	}
}

// What the reference says a source can't have round its rules is an error, whether Raku
// takes it or not.
func TestRakuSyntaxRoundRules(t *testing.T) {
	const top = "token TOP { a }"
	for _, src := range []string{
		"grammar G { method x { 1 }; " + top + " }", "grammar G { submethod x { 1 }; " + top + " }", "grammar G { has $.x; " + top + " }",
		"grammar G { multi token x(1) { a }; " + top + " }", "grammar G { my " + top + " }", "grammar G { our " + top + " }",
		"my grammar G { " + top + " }", "unit grammar G; " + top, "class C { }", "module M { grammar G { " + top + " } }", "use v6; grammar G { " + top + " }",
		"grammar G:ver<1> { " + top + " }", "grammar G[::T] { " + top + " }", "role R[$x] { token x { a } }",
		"grammar G { token TOP is export { a } }", "grammar G { token TOP returns Str { a } }",
		"grammar G { token TOP { a }; token x(:$a) { a } }", "grammar G { token TOP { a }; token x(*@a) { a } }", "grammar G { token TOP { a }; token x(Int $a) { a } }",
		"grammar G { proto token x {*}; token x:y { a }; " + top + " }", "grammar G { proto token x {*}; token x:sym['y'] { a }; " + top + " }",
		"grammar G { my $x = 1; " + top + " }", "grammar G { constant x = 1; " + top + " }", "grammar G { sub f { 1 }; " + top + " }",
		"grammar G {\n=begin pod\n=end pod\n" + top + " }",
	} {
		if _, err := Compile(src); err == nil {
			t.Errorf("%s compiled", src)
		}
	}
}
