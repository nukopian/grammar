package grammar_test

// The rows of "Differences from Raku" in docs/REFERENCE.md, each shown in
// both languages: rakuDifferences has what Raku prints and what grammar
// does, and TestDifferencesFromRaku runs both, so a row that stops being
// true, on either side, fails. rakuCases, in raku_test.go, can't hold
// these, as its cases must match.

import (
	"fmt"
	"os/exec"
	"regexp"
	"strings"
	"sync"
	"testing"

	"github.com/nukopian/grammar"
	"github.com/nukopian/scalar"
)

type rakuDifference struct {
	row string // how the row starts, in bold
	// raku is a Raku program, and rakuPrints what it prints; or notRun says
	// why Raku isn't run.
	raku, rakuPrints string
	notRun           string
	// grammar does the same in Go, and prints is what it returns.
	grammar func() string
	prints  string
}

// compiled says whether src compiles, or its error.
func compiled(src string) string {
	if _, err := grammar.Compile(src); err != nil {
		return err.Error()
	}
	return "compiles"
}

// matches says whether src matches each text, as Raku prints it.
func matches(src string, texts ...string) string {
	g := grammar.MustCompile(src)
	var out []string
	for _, text := range texts {
		out = append(out, map[bool]string{true: "True", false: "False"}[g.Parse(text).Defined()])
	}
	return strings.Join(out, " ")
}

const (
	undonePer = ` token n { \d+ }; token per { ' a ' $*PER }`
	undoneG   = `token TOP { [ '£' :my $*PER = 'year'; <n> k || '£' <n> ] <per> };` + undonePer
	undoneH   = `token TOP { [ '£' :my $*PER = 'year'; <n> k || '£' :my $*PER = 'day'; <n> ] <per> };` + undonePer
	undoneI   = `token TOP { [ a :my $*C = 'x'; z || a ] "[$*C]" }`
)

var rakuDifferences = []rakuDifference{
	{
		row:        "An `&` needs a space after it only before a letter.",
		raku:       `grammar G { token TOP { \w &'a' } }; say G.parse('a').defined`,
		rakuPrints: "False",
		grammar:    func() string { return matches(`grammar G { token TOP { \w &'a' } }`, "a") },
		prints:     "True",
	},
	{
		row:        "A grammar that calls a rule it doesn't have is an error,",
		raku:       `grammar G { token TOP { a || <later> } }; say ~G.parse('a')`,
		rakuPrints: "a",
		grammar:    func() string { return compiled(`grammar G { token TOP { a || <later> } }`) },
		prints:     `grammar G: rule TOP calls <later>, which doesn't exist`,
	},
	{
		row: "`<p:sym<x>>` is an error.",
		raku: `grammar G { token TOP { <p:sym<x>> }; proto token p {*}; token p:sym<x> { x }; token p:sym<y> { y } }
say ~G.parse('y')`,
		rakuPrints: "y",
		grammar: func() string {
			return compiled(`grammar G { token TOP { <p:sym<x>> }; proto token p {*}; token p:sym<x> { x }; token p:sym<y> { y } }`)
		},
		prints: `grammar: line 1, column 34: <p:sym<x>> calls the proto, not the variant, in Raku: write <p>, or call the variant's rules by names of their own`,
	},
	{
		row:        "A pattern list's bad pattern is an error when the list is made.",
		raku:       `my @p = 'ok', '[ a'; grammar G { token TOP { a || <@p> } }; say ~G.parse('a')`,
		rakuPrints: "a",
		grammar: func() string {
			_, err := grammar.NewPatternList("p", "ok", "[ a")
			return fmt.Sprint(err)
		},
		prints: `pattern list p: pattern "[ a": grammar: line 1, column 4: expected ]`,
	},
	{
		row:        "What counts as a letter or a space is what Unicode says,",
		raku:       `my $c = "\x[180E]"; print so $c ~~ /^\h$/, ' ', so $c ~~ /^<blank>$/`,
		rakuPrints: "True False",
		grammar: func() string {
			return matches(`grammar G { token TOP { \h } }`, "\u180e") + " " + matches(`grammar G { token TOP { \s } }`, "\u180e")
		},
		prints: "False False",
	},
	{
		row:        "An unknown Unicode property is an error.",
		raku:       `grammar G { token TOP { <:Bogus> } }; say G.parse('a').defined`,
		rakuPrints: "False",
		grammar:    func() string { return compiled(`grammar G { token TOP { <:Bogus> } }`) },
		prints:     `grammar: line 1, column 32: there's no Unicode property Bogus, as in <:Bogus>: use a category (Lu, Letter), a script (Latin) or a binary property (White_Space, Alpha)`,
	},
	{
		row:    "`Caps` puts captures at the same place in name order.",
		notRun: "its order changes from one run to the next, so there's no one answer to compare",
		grammar: func() string {
			g := grammar.MustCompile(`grammar G { token TOP { <b=a> }; token a { a } }`)
			var names []string
			for name := range grammar.Caps(g.Parse("a")) {
				names = append(names, name)
			}
			return strings.Join(names, " ")
		},
		prints: "a b",
	},
	{
		row:        "A branch that Raku loses sight of is still tried,",
		raku:       `grammar G { token TOP { [ [ x || y ] a | bc ] } }; say ~(G.parse('ya') // 'no match')`,
		rakuPrints: "no match",
		grammar: func() string {
			return grammar.MustCompile(`grammar G { token TOP { [ [ x || y ] a | bc ] } }`).Parse("ya").At("~").Str()
		},
		prints: "ya",
	},
	{
		row:        "A literal counts only towards a prefix it's in.",
		raku:       `grammar G { token TOP { [ a <x> | a [ b \d | {} ] <y> ] }; token x { '' }; token y { '' } }; say G.subparse('abx')<x>:exists`,
		rakuPrints: "False",
		grammar: func() string {
			g := grammar.MustCompile(`grammar G { token TOP { [ a <x> | a [ b \d | {} ] <y> ] }; token x { '' }; token y { '' } }`)
			return fmt.Sprint(g.Subparse("abx").Exists("x"))
		},
		prints: "true",
	},
	{
		row:        "A word list is part of a branch's prefix,",
		raku:       `my @short = 'ab'; my @long = 'abcd'; grammar G { token TOP { [ @short | @long ] } }; say ~G.subparse('abcd')`,
		rakuPrints: "ab",
		grammar: func() string {
			short, long := grammar.NewWordList("short").Add("ab"), grammar.NewWordList("long").Add("abcd")
			return grammar.MustCompile(`grammar G { token TOP { [ @short | @long ] } }`, short, long).Subparse("abcd").At("~").Str()
		},
		prints: "abcd",
	},
	{
		row: "An alternation straight after `~` picks by longest prefix too,",
		raku: `grammar G { token TOP { '(' ~ ')' [ a | ab ] } }; grammar H { token TOP { a+ % [ a | aa ] } };
			grammar I { token TOP { a+ % [ aa | a ] } }; say ((try G.parse('(ab)')).so, H.parse('aaaa').so, I.parse('aaaa').so).join(' ')`,
		rakuPrints: "False False True",
		grammar: func() string {
			return strings.Join([]string{matches(`grammar G { token TOP { '(' ~ ')' [ a | ab ] } }`, "(ab)"),
				matches(`grammar H { token TOP { a+ % [ a | aa ] } }`, "aaaa"),
				matches(`grammar I { token TOP { a+ % [ aa | a ] } }`, "aaaa")}, " ")
		},
		prints: "True True True",
	},
	{
		row: "A `\\|` in a `token` or a `rule` keeps its branch, with or without brackets of its own.",
		raku: `grammar G { token TOP { [ b || ab | a ] b } }; grammar H { token TOP { [ \w+? && ab | a ] b } };
			grammar I { token TOP { [ ab | a && \w+? ] b } }; grammar J { token TOP { [ b || [ ab | a ] ] b } };
			grammar K { token TOP { [ \w+? && [ ab | a ] ] b } }; grammar L { token TOP { [ b || [ :!r [ ab | a ] ] ] b } };
			grammar M { token TOP { [ ab | a || b ] b } }; grammar N { token TOP { [ b || a+? | d ] b } };
			say (G, H, I, J, K, L, M).map({ so .parse('ab') }).join(' '), ' ', so N.parse('aab')`,
		rakuPrints: "True True True False False True False True",
		grammar: func() string {
			var out []string
			for _, body := range []string{`[ b || ab | a ] b`, `[ \w+? && ab | a ] b`, `[ ab | a && \w+? ] b`, `[ b || [ ab | a ] ] b`,
				`[ \w+? && [ ab | a ] ] b`, `[ b || [ :!r [ ab | a ] ] ] b`, `[ ab | a || b ] b`} {
				out = append(out, matches("grammar G { token TOP { "+body+" } }", "ab"))
			}
			return strings.Join(append(out, matches(`grammar G { token TOP { [ b || a+? | d ] b } }`, "aab")), " ")
		},
		prints: "False False False False False True False False",
	},
	{
		row: "A quantifier in a `rule` or a `token` never gives anything back.",
		raku: `grammar G { rule TOP { [ <word> ]+ manager }; token word { \w+ } }; grammar H { token TOP { [ a ]+ %% b a } };
			grammar I { rule TOP { [ <!before manager> <word> ]+ manager }; token word { \w+ } };
			grammar J { rule TOP { [ a | "" ] a} };
			say (G.parse('senior sales manager'), H.parse('aba'), I.parse('senior sales manager'), J.parse('a')).map(*.so)`,
		rakuPrints: "(True True True True)",
		grammar: func() string {
			parses := func(src, text string) bool { return grammar.MustCompile(src).Parse(text).Defined() }
			return fmt.Sprint(parses(`grammar G { rule TOP { [ <word> ]+ manager }; token word { \w+ } }`, "senior sales manager"),
				parses(`grammar H { token TOP { [ a ]+ %% b a } }`, "aba"),
				parses(`grammar I { rule TOP { [ <!before manager> <word> ]+ manager }; token word { \w+ } }`, "senior sales manager"),
				parses(`grammar J { rule TOP { [ a | "" ] a} }`, "a"))
		},
		prints: "false false true false",
	},
	{
		row:        "A frugal list that may be empty matches its first item,",
		raku:       "say (<a a,a ,a>.map({ so $_ ~~ /^ a*? % ',' $/ }), <a a,a ,a>.map({ so $_ ~~ /^ [ a+? % ',' ]?? $/ }))",
		rakuPrints: "((False False True) (True True False))",
		grammar: func() string {
			var out []bool
			for _, body := range []string{"a*? % ','", "[ a+? % ',' ]??"} {
				g := grammar.MustCompile("grammar G { regex TOP { " + body + " } }")
				for _, text := range []string{"a", "a,a", ",a"} {
					out = append(out, g.Parse(text).Defined())
				}
			}
			return fmt.Sprint(out)
		},
		prints: "[true true false true true false]",
	},
	{
		row: "Actions run after the whole match succeeds,",
		raku: `my $n = 0; class A { method num($/) { $n++ } }
grammar G { token TOP { <num> x || <num> y }; token num { \d+ } }
G.parse('12y', :actions(A)); say $n`,
		rakuPrints: "2",
		grammar: func() string {
			n := 0
			g := grammar.MustCompile(`grammar G { token TOP { <num> x || <num> y }; token num { \d+ } }`)
			g.Parse("12y", grammar.Actions(map[string]func(*scalar.SV) any{
				"num": func(*scalar.SV) any { n++; return nil },
			}))
			return fmt.Sprint(n)
		},
		prints: "1",
	},
	{
		row:        "A code assertion calls a Go function by name,",
		raku:       `grammar G { token TOP { \d+ <?{ $/ < 80 }> } }; say ~G.parse('40')`,
		rakuPrints: "40",
		grammar:    func() string { return compiled(`grammar G { token TOP { \d+ <?{ $/ < 80 }> } }`) },
		prints:     `grammar: line 1, column 33: a code assertion here can only call a Go function with the match, as <?{ name($/) }>, or with values after it, as <?{ name($/, $max) }>, the function passed to Compile as grammar.Assertion("name", fn)`,
	},
	{
		row:        "A call with too few arguments, or too many, is an error,",
		raku:       `grammar G { token TOP { a || <b('x')> }; token b { b } }; say ~G.parse('a')`,
		rakuPrints: "a",
		grammar:    func() string { return compiled(`grammar G { token TOP { a || <b('x')> }; token b { b } }`) },
		prints:     `grammar G: rule TOP calls <b> with 1 argument, but it takes none`,
	},
	{
		row:        "A capture passed on before it's ready is an error.",
		raku:       `grammar G { token TOP { <q> \w <c($<q>)> }; token q { \W }; token c($q) { $q } }; say so G.parse('"a"')`,
		rakuPrints: "False",
		grammar: func() string {
			return compiled(`grammar G { token TOP { <q> \w <c($<q>)> }; token q { \W }; token c($q) { $q } }`)
		},
		prints: `grammar: line 1, column 43: in TOP: $<q> isn't ready to use here, as in Raku: put {} between its capture and here`,
	},
	{
		row: "What a `{}` saw is forgotten when the match goes back past it.",
		raku: `grammar G { token TOP { [ <q> {} x || a ] {} "$<q>" }; token q { \w } }; my $m = G.parse("aa"); say so($m), " ", $m<q>.defined;
grammar H { regex TOP { <q>+ {} "$<q>" }; token q { \w } }; say so(H.parse("aba b"));
grammar I { token TOP { [ <q> x || a ] {} "[$<q>]" }; token q { \w } }; say so(I.parse("a[]"))`,
		rakuPrints: "True False\nFalse\nTrue",
		grammar: func() string {
			return matches(`grammar G { token TOP { [ <q> {} x || a ] {} "$<q>" }; token q { \w } }`, "aa") + "\n" +
				matches(`grammar H { regex TOP { <q>+ {} "$<q>" }; token q { \w } }`, "aba b") + "\n" +
				matches(`grammar I { token TOP { [ <q> x || a ] {} "[$<q>]" }; token q { \w } }`, "a[]")
		},
		prints: "False\nTrue\nTrue",
	},
	{
		row:        "A capture made more than once in a lookaround can't be used in it,",
		raku:       `grammar G { token TOP { <?before <q>+ {} '-' "$<q>" > .* }; token q { \w } }; say ~G.parse("ab-a b")`,
		rakuPrints: "ab-a b",
		grammar: func() string {
			return compiled(`grammar G { token TOP { <?before <q>+ {} '-' "$<q>" > .* }; token q { \w } }`)
		},
		prints: "grammar: line 1, column 59: in TOP: $<q> is captured more than once, in a lookaround or outside it too, so it can't be used there: " +
			"capture it once, as $<all>=[ … ] does, with a name that's used nowhere else",
	},
	{
		row: "A `regex` that takes arguments, or declares variables, can be backtracked into.",
		raku: `grammar G { regex TOP { <a('x')> xy }; regex a($c) { \w+ $c } }
grammar H { regex TOP { <a> xy }; regex a { :my $c = 'x'; \w+ $c } }
grammar I { regex TOP { <a> xy }; regex a { :my $*C = 'x'; \w+ <b> }; token b { $*C } }
say (try ~G.parse('axxxy')) // 'dies', ' ', so(H.parse('axxxy')), ' ', so(I.parse('axxxy'))`,
		rakuPrints: "dies False False",
		grammar: func() string {
			g := grammar.MustCompile(`grammar G { regex TOP { <a('x')> xy }; regex a($c) { \w+ $c } }`)
			h := grammar.MustCompile(`grammar H { regex TOP { <a> xy }; regex a { :my $c = 'x'; \w+ $c } }`)
			i := grammar.MustCompile(`grammar I { regex TOP { <a> xy }; regex a { :my $*C = 'x'; \w+ <b> }; token b { $*C } }`)
			return fmt.Sprint(g.Parse("axxxy").At("~"), " ", h.Parse("axxxy").Defined(), " ", i.Parse("axxxy").Defined())
		},
		prints: "axxxy true true",
	},
	{
		row: "A variable set on a path the match gave up goes back to what it was.",
		// G and H are the reference's, under Variables: H sets it in every
		// branch, so the two agree. I matches here and not in Raku.
		raku: "grammar G { " + undoneG + " }; grammar H { " + undoneH + " }; grammar I { " + undoneI + ` }
say so(G.parse('£45k a year')), ' ', so(G.parse('£300 a year')), ' ', so(H.parse('£300 a year')), ' ', so(H.parse('£300 a day')), ' ', so(I.parse('a[]'))`,
		rakuPrints: "True True False True False",
		grammar: func() string {
			g, h, i := grammar.MustCompile("grammar G { "+undoneG+" }"), grammar.MustCompile("grammar H { "+undoneH+" }"), grammar.MustCompile("grammar I { "+undoneI+" }")
			return fmt.Sprint(g.Parse("£45k a year").Defined(), " ", g.Parse("£300 a year").Defined(), " ", h.Parse("£300 a year").Defined(), " ",
				h.Parse("£300 a day").Defined(), " ", i.Parse("a[]").Defined())
		},
		prints: "true false false true true",
	},
	{
		row: "A variable, a word list, a rule or a lookahead in a lookbehind is read forwards.",
		raku: `grammar G { token TOP { <a('ab')> }; token a($c) { ab <?after $c> c } }
grammar H { token TOP { <a('ba')> }; token a($c) { ab <?after $c> c } }
my @ab = 'ab', 'xy'; my @ba = 'ba', 'yx';
grammar L { token TOP { ab <?after @ab> c } }; grammar M { token TOP { ab <?after @ba> c } }
grammar R { token TOP { ab <?after <x> > c }; token x { ab } }; grammar S { token TOP { ab <?after <x> > c }; token x { ba } }
grammar A { token TOP { ab <?after ab <?before c> > c } }; grammar B { token TOP { ab <?after ab <?before b> > c } }
say (G, H, L, M, R, S, A, B).map({ so .parse('abc') }).join(' ')`,
		rakuPrints: "False True False True False True False True",
		grammar: func() string {
			const a = ` }; token a($c) { ab <?after $c> c } }`
			ab, ba := grammar.NewWordList("ab").Add("ab").Add("xy"), grammar.NewWordList("ba").Add("ba").Add("yx")
			var out []string
			for _, src := range []string{
				`token TOP { <a('ab')>` + a, `token TOP { <a('ba')>` + a,
				`token TOP { ab <?after @ab> c } }`, `token TOP { ab <?after @ba> c } }`,
				`token TOP { ab <?after <x> > c }; token x { ab } }`, `token TOP { ab <?after <x> > c }; token x { ba } }`,
				`token TOP { ab <?after ab <?before c> > c } }`, `token TOP { ab <?after ab <?before b> > c } }`,
			} {
				out = append(out, fmt.Sprint(grammar.MustCompile("grammar G { "+src, ab, ba).Parse("abc").Defined()))
			}
			return strings.Join(out, " ")
		},
		prints: "true false true false true false true false",
	},
	{
		row:        "A `$` in double quotes that starts no variable is text,",
		raku:       `say (try EVAL 'my token t { "a$" }; 1').defined, ' ', so 'a$' ~~ /^ "a\$" $/`,
		rakuPrints: "False True",
		grammar: func() string {
			return matches(`grammar G { token TOP { "a$" } }`, "a$") + " " + matches(`grammar G { token TOP { "a\$" } }`, "a$")
		},
		prints: "True True",
	},
	{
		row: "A lookaround with a name in front is still a lookaround,",
		// $<z>=<!before b> isn't run there, as it never ends.
		raku: `grammar G { token TOP { $<z>=<?u> a }; token u { a } }; grammar H { token TOP { $<z>=[ <?u> ] a }; token u { a } };
			grammar I { token TOP { $<z>=<?before a> a } }; say so(G.parse('a')), ' ', so(H.parse('a')), ' ', I.parse('a').hash.keys.sort.join(',')`,
		rakuPrints: "False True before,z",
		grammar: func() string {
			keys := grammar.MustCompile(`grammar G { token TOP { $<z>=<?before a> a } }`).Parse("a")
			return matches(`grammar G { token TOP { $<z>=<?u> a }; token u { a } }`, "a") + " " +
				matches(`grammar G { token TOP { $<z>=[ <?u> ] a }; token u { a } }`, "a") + " " +
				matches(`grammar G { token TOP { $<z>=<!before b> a } }`, "a") + " " +
				fmt.Sprint(keys.At("z").Defined(), keys.At("before").Defined())
		},
		prints: "True True True true false",
	},
	{
		row:        "A `$` is the end of the text whatever comes after it.",
		raku:       `say so("a" ~~ /^ a[$]b? $/), ' ', so("a" ~~ /^ a[$] b? $/), ' ', so("a" ~~ /^ a[$|x]b? $/), ' ', so("a" ~~ /^ a[$ |x] b? $/)`,
		rakuPrints: "False True False True",
		grammar: func() string {
			var out []string
			for _, body := range []string{`a[$]b?`, `a[$] b?`, `a[$|x]b?`, `a[$ |x] b?`} {
				out = append(out, matches("grammar G { token TOP { "+body+" } }", "a"))
			}
			return strings.Join(out, " ")
		},
		prints: "True True True True",
	},
	{
		row:        "`<-[]>` is any character,",
		raku:       `say so("a" ~~ /^ <-[]> $/), ' ', so("a" ~~ /^ <[]> $/)`,
		rakuPrints: "False False",
		grammar: func() string {
			return matches("grammar G { token TOP { <-[]> } }", "a") + " " + matches("grammar G { token TOP { <[]> } }", "a")
		},
		prints: "True False",
	},
	{
		row: "A pattern list ignores case where the grammar says to.",
		raku: `my @p = 'a+'; my @q = 'b+'; my @r = ':!i c+';
			say (so("A" ~~ /:i ^ <@p> $/), so("A" ~~ /^ <@p> $/), so("B" ~~ /^ <@q> $/), so("B" ~~ /:i ^ <@q> $/), so("C" ~~ /:i ^ <@r> $/)).join(' ')`,
		rakuPrints: "True True False False False",
		grammar: func() string {
			p := grammar.MustPatternList("p", "a+")
			r := grammar.MustPatternList("r", ":!i c+")
			both := grammar.MustCompile(`grammar G { token TOP { [ :i <@p> ] }; token exact { <@p> } }`, p)
			return fmt.Sprint(both.Parse("A").Defined(), " ", both.Parse("A", grammar.Rule("exact")).Defined(), " ",
				grammar.MustCompile(`grammar G { token TOP { :i <@r> } }`, r).Parse("C").Defined())
		},
		prints: "true false false",
	},
	{
		row:        "A `regex` can go back into every pattern list in it.",
		raku:       `my @p = 'a+', '1b'; say so("aaa1b" ~~ /^ <@p> <@p> 1b $/), ' ', so("aaa1b" ~~ /^ [ a+ | 1b ] [ a+ | 1b ] 1b $/)`,
		rakuPrints: "False True",
		grammar: func() string {
			p := grammar.MustPatternList("p", "a+", "1b")
			return fmt.Sprint(grammar.MustCompile(`grammar G { regex TOP { <@p> <@p> 1b } }`, p).Parse("aaa1b").Defined())
		},
		prints: "true",
	},
	{
		row: "A few things are taken here that Raku won't compile,",
		raku: `use MONKEY-SEE-NO-EVAL; say ('(a)>>', '<?before (a)>a', '(a) ** 0 b', '[ b? % [ (a) ] ]', "[ #\x60(x) a ]").map({ (try EVAL "my token t \{ $_ \}; 1").defined }).join(' '),
			' ', so("a" ~~ /^ (a) >> $/), ' ', so("a" ~~ /^ <?before (a) > a $/)`,
		rakuPrints: "False False False False False True True",
		grammar: func() string {
			return matches(`grammar G { token TOP { (a)>> } }`, "a") + " " + matches(`grammar G { token TOP { <?before (a)>a } }`, "a") + " " +
				matches(`grammar G { token TOP { (a) ** 0 b } }`, "b") + " " + matches(`grammar G { token TOP { [ b? % [ (a) ] ] } }`, "b") + " " +
				matches("grammar G { token TOP { [ #`(x) a ] } }", "a")
		},
		prints: "True True True True True",
	},
	{
		row: "A `\\` before a space is always an error,",
		raku: `use MONKEY-SEE-NO-EVAL; say so("ab" ~~ /^ a \ b $/), ' ', (try EVAL '/a\ b/').defined, ' ', (try EVAL 'token { \# }').defined, ' ',
			so("a#" ~~ /^ a\# $/), ' ', so("a" ~~ /^ a<[\ ]>? $/)`,
		rakuPrints: "True False False True True",
		grammar: func() string {
			_, spaced := grammar.Compile(`grammar G { token TOP { a \ b } }`)
			_, straight := grammar.Compile(`grammar G { token TOP { a\ b } }`)
			return fmt.Sprint(spaced == nil, " ", straight == nil, " ") + matches(`grammar G { token TOP { \# } }`, "#") + " " +
				matches(`grammar G { token TOP { a\# } }`, "a#") + " " + matches(`grammar G { token TOP { a<[\ ]>? } }`, "a")
		},
		prints: "false false True True True",
	},
	{
		row:    "A repeat of something that matches no text stops repeating,",
		notRun: "it loops for ever",
		grammar: func() string {
			return grammar.MustCompile(`grammar G { token TOP { <?before a>* a } }`).Parse("a").At("~").Str()
		},
		prints: "a",
	},
	{
		row:        "Text is read as UTF-8, a rune at a time.",
		raku:       `say (try Buf.new(0x61, 0xFF).decode('utf-8')) // "can't decode it"`,
		rakuPrints: "can't decode it",
		grammar: func() string {
			return grammar.MustCompile(`grammar G { token TOP { .* } }`).Parse("a\xff").At("~").Str()
		},
		prints: "a\ufffd",
	},
	{
		row:        "`\\r\\n` is two characters,",
		raku:       `say so("a\r\nb" ~~ /a . b/), ' ', ("a\r\nb" ~~ /b/).from`,
		rakuPrints: "True 2",
		grammar: func() string {
			g := grammar.MustCompile(`grammar G { token TOP { a . b }; token b { b } }`)
			return fmt.Sprint(g.Find("a\r\nb").Defined(), " ", g.Find("a\r\nb", grammar.Rule("b")).At("from"))
		},
		prints: "false 3",
	},
	{
		row: "A capture can't be called `from`, `to` or `made`,",
		raku: `grammar G { token TOP { <from> ' to ' <to> }; token from { \d+ }; token to { \d+ } }
my $m = G.parse('9 to 5'); say ~$m<from>, ' ', ~$m<to>`,
		rakuPrints: "9 5",
		grammar: func() string {
			return compiled(`grammar G { token TOP { <from> ' to ' <end> }; token from { \d+ }; token end { \d+ } }`)
		},
		prints: `grammar: line 1, column 46: in TOP: "from" is reserved for the match itself, so it can't name a capture`,
	},
	{
		row: "Positions count runes, not graphemes,",
		raku: `grammar G { token TOP { . } }; say G.subparse("q\x[303]").to, ' of ', "q\x[303]".chars;
grammar S { token TOP { <[\x[958]]> } }; say ("\x[915]", "\x[93c]", "\x[958]").map({ S.parse($_).so }).join(" ")`,
		rakuPrints: "1 of 1\nFalse False True",
		grammar: func() string {
			any := grammar.MustCompile(`grammar G { token TOP { . } }`)
			all := grammar.MustCompile(`grammar H { token TOP { .* } }`)
			return fmt.Sprint(any.Subparse("q\u0303").At("to"), " of ", all.Parse("q\u0303").At("to")) + "\n" +
				matches(`grammar S { token TOP { <[\x[958]]> } }`, "\u0915", "\u093c", "\u0958")
		},
		prints: "1 of 2\nTrue True False",
	},
	{
		row:        "A literal under `:i` folds case a character at a time,",
		raku:       `grammar G { token TOP { :i 'ẙ' } }; say G.parse("Y\x[30A]").defined`,
		rakuPrints: "True",
		grammar: func() string {
			return fmt.Sprint(grammar.MustCompile(`grammar G { token TOP { :i 'ẙ' } }`).Parse("Y\u030a").Defined())
		},
		prints: "false",
	},
	{
		row:        "`Subparse` returns undef when nothing matches,",
		raku:       `grammar G { token TOP { a } }; my $m = G.subparse('b'); say $m.defined, ' ', ?$m`,
		rakuPrints: "True False",
		grammar: func() string {
			m := grammar.MustCompile(`grammar G { token TOP { a } }`).Subparse("b")
			return fmt.Sprint(m.Defined(), " ", m.Bool())
		},
		prints: "false false",
	},
	{
		row:    "`Trace` shows what `grammar` tries, not what Raku's `Grammar::Tracer` would.",
		notRun: "Grammar::Tracer is a module of its own, not part of Rakudo",
		grammar: func() string {
			var b strings.Builder
			grammar.MustCompile(`grammar G { token TOP { <h> | <hours> }; token h { hour }; token hours { hours } }`).
				Parse("hours", grammar.Trace(&b))
			return b.String()
		},
		prints: `TOP
|  hours
|  * MATCH "hours"
* MATCH "hours"`,
	},
	{
		row: "A `:` after a bracket always keeps what the bracket matched,",
		raku: `say ('[ a+ ]: ab', '[ a a? ]: ab', '[ [ a | aa ] ]: ab', '[ a | aa ]: ab', 'a+: ab', '( a+ ): ab', '[ a+ ] ab', '[ a+: ] ab').map(-> $r {
    use MONKEY-SEE-NO-EVAL; ("aab" ~~ EVAL "/^ $r/").so }).join(" ")`,
		rakuPrints: "True True True False False False True False",
		grammar: func() string {
			var matched []string
			for _, p := range []string{`[ a+ ]: ab`, `[ a a? ]: ab`, `[ [ a | aa ] ]: ab`, `[ a | aa ]: ab`, `a+: ab`, `( a+ ): ab`, `[ a+ ] ab`, `[ a+: ] ab`} {
				g := grammar.MustCompile(`grammar G { regex TOP { ` + p + ` } }`)
				matched = append(matched, map[bool]string{true: "True", false: "False"}[g.Parse("aab").Defined()])
			}
			return strings.Join(matched, " ")
		},
		prints: "False False False False False False True False",
	},
	{
		// The first four are the table under Looking behind, in order.
		row: "A lookbehind finds any way its pattern can end there,",
		raku: `grammar G { token TOP { aaab <?after a+ ab> c } }; grammar H { token TOP { ab <?after a? ab> c } }
grammar I { token TOP { aa <?after a a+> c } }; grammar J { token TOP { xab <?after x [ b || ab ]> c } }
grammar K { token TOP { aaab <?after <w> ab> c }; token w { a+ } }
say (G, 'aaabc', H, 'abc', I, 'aac', J, 'xabc', K, 'aaabc').map(-> $g, $t { so $g.parse($t) }).join(' ')`,
		rakuPrints: "True True False False True",
		grammar: func() string {
			return strings.Join([]string{matches(`grammar G { token TOP { aaab <?after a+ ab> c } }`, "aaabc"),
				matches(`grammar H { token TOP { ab <?after a? ab> c } }`, "abc"),
				matches(`grammar I { token TOP { aa <?after a a+> c } }`, "aac"),
				matches(`grammar J { token TOP { xab <?after x [ b || ab ]> c } }`, "xabc"),
				matches(`grammar K { token TOP { aaab <?after <w> ab> c }; token w { a+ } }`, "aaabc")}, " ")
		},
		prints: "True True True True False",
	},
	{
		row: "A frugal count keeps to its maximum,",
		raku: `grammar G { regex TOP { <d> **? 0..3 b }; regex d { a?? } }
grammar H { regex TOP { [ a+ ] **? 2 } }
say <aaab aaaab aaaaaab>.map({ G.parse($_).so }).join(" "), " ", H.parse("aa").so`,
		rakuPrints: "True True True False",
		grammar: func() string {
			return matches(`grammar G { regex TOP { <d> **? 0..3 b }; regex d { a?? } }`, "aaab", "aaaab", "aaaaaab") + " " +
				matches(`grammar H { regex TOP { [ a+ ] **? 2 } }`, "aa")
		},
		prints: "True False False True",
	},
	{
		row: "A negated escape can be added to a character class,",
		raku: `say <b ! B>.map({ so $_ ~~ /^ <[b] + [\W]> $/ }).join(" ");
say <b ! B>.map({ so $_ ~~ /^ <[b \W]> $/ }).join(" "); say <B C>.map({ so $_ ~~ /^ <[B] + [\X41]> $/ }).join(" ")`,
		rakuPrints: "False False False\nTrue True False\nTrue False",
		grammar: func() string {
			return matches(`grammar G { token TOP { <[b] + [\W]> } }`, "b", "!", "B") + "\n" +
				matches(`grammar G { token TOP { <[b \W]> } }`, "b", "!", "B") + "\n" +
				matches(`grammar G { token TOP { <[B] + [\X41]> } }`, "B", "C")
		},
		prints: "True True False\nTrue True False\nTrue True",
	},
	{
		row:        "A set under `:i` has its own characters in it,",
		raku:       `say (so("ß" ~~ /^ :i <[ß]> $/), so("ŉ" ~~ /^ :i <[ŉ]> $/), so("ﬁ" ~~ /^ :i <[ﬁ]> $/), so("ß" ~~ /^ :i ß $/)).join(" ")`,
		rakuPrints: "False False False True",
		grammar: func() string {
			return strings.Join([]string{matches(`grammar G { token TOP { :i <[ß]> } }`, "ß"), matches(`grammar G { token TOP { :i <[ŉ]> } }`, "ŉ"),
				matches(`grammar G { token TOP { :i <[ﬁ]> } }`, "ﬁ"), matches(`grammar G { token TOP { :i ß } }`, "ß")}, " ")
		},
		prints: "True True True True",
	},
	{
		row: "A name in front of a list doesn't change which spaces count in a `rule`.",
		raku: `my $rules = ' token day { <[A..Z]><[a..z]>+ }; token hours { \d+ "-" \d+ }; token u { \d } }';
use MONKEY-SEE-NO-EVAL;
for "<day>+ % ',' <hours>", "\$<days>=<day>+ % ',' <hours>", "<days=day>+ % ',' <hours>", "[ \$<days>=<day>+ % ',' ] <hours>", "\$<days>=<day>+% ',' <hours>" -> $top {
	my $g = EVAL "grammar \{ rule TOP \{ $top };$rules";
	say <<"Mon, Tue 9-5" "Mon, Tue9-5">>.map({ so $g.parse($_) }).join(" ");
}
say (rx:s/^ <[0..9]>+ % "," 3 $/, rx:s/^ $<z>=<[0..9]>+ % "," 3 $/).map({ so "1,2 3" ~~ $_ }).join(" ")`,
		rakuPrints: "True False\nFalse True\nTrue False\nTrue False\nFalse True\nTrue False",
		grammar: func() string {
			const rules = ` }; token day { <[A..Z]><[a..z]>+ }; token hours { \d+ "-" \d+ } }`
			var out []string
			for _, top := range []string{`<day>+ % ',' <hours>`, `$<days>=<day>+ % ',' <hours>`, `<days=day>+ % ',' <hours>`, `[ $<days>=<day>+ % ',' ] <hours>`, `$<days>=<day>+% ',' <hours>`} {
				out = append(out, matches(`grammar G { rule TOP { `+top+rules, "Mon, Tue 9-5", "Mon, Tue9-5"))
			}
			return strings.Join(append(out, matches(`grammar G { rule TOP { <[0..9]>+ % "," 3 } }`, "1,2 3")+" "+
				matches(`grammar G { rule TOP { $<z>=<[0..9]>+ % "," 3 } }`, "1,2 3")), "\n")
		},
		prints: "True False\nTrue False\nTrue False\nTrue False\nFalse True\nTrue True",
	},
	{
		row: "A check inside `( … )` sees the group as it is now,",
		raku: `sub even($m) { +$m %% 2 }; grammar G { regex TOP { ( \d+ <?{ even($/) }> ) } }
say "1234".match(/<m=.G::TOP>/, :ex).map({ ~$_<m> }).join(" ")`,
		rakuPrints: "1234 12 1 234 23 2 34 3 4",
		grammar: func() string {
			even := grammar.Assertion("even", func(m *scalar.SV) bool { return m.At("~").Int()%2 == 0 })
			g := grammar.MustCompile(`grammar G { regex TOP { ( \d+ <?{ even($/) }> ) } }`, even)
			var found []string
			for _, m := range g.FindAll("1234", grammar.Exhaustive()).All() {
				found = append(found, m.At("~").Str())
			}
			return strings.Join(found, " ")
		},
		prints: "1234 12 234 2 34 4",
	},
}

var differenceRow = regexp.MustCompile(`(?m)^\| \*\*(.*)$`)

func TestDifferencesFromRaku(t *testing.T) {
	_, section, ok := strings.Cut(readReference(t), "\n## Differences from Raku\n")
	if !ok {
		t.Fatal("the reference has no Differences from Raku")
	}
	section, _, _ = strings.Cut(section, "\n### ")
	rows := differenceRow.FindAllStringSubmatch(section, -1)
	shown := map[string]int{}
	for _, row := range rows {
		n := 0
		for _, d := range rakuDifferences {
			if strings.HasPrefix(row[1], d.row) {
				shown[d.row]++
				n++
			}
		}
		if n != 1 {
			t.Errorf("%d cases in rakuDifferences, not 1, for the row %.80q", n, row[1])
		}
	}
	for _, d := range rakuDifferences {
		if shown[d.row] != 1 {
			t.Errorf("%d rows in the reference, not 1, start %q", shown[d.row], d.row)
		}
		if got := strings.TrimSpace(d.grammar()); got != d.prints {
			t.Errorf("%s: grammar gives\n%s\nnot\n%s", d.row, got, d.prints)
		}
		switch {
		case (d.raku == "") == (d.notRun == ""):
			t.Errorf("%s: needs either a Raku program or why there isn't one", d.row)
		case d.raku != "" && strings.EqualFold(d.rakuPrints, d.prints):
			t.Errorf("%s: Raku and grammar both give %s, so it's no difference", d.row, d.prints)
		}
	}
	if _, err := exec.LookPath("raku"); err != nil {
		t.Log("Raku not compared: raku isn't installed")
		return
	}
	got := make([]string, len(rakuDifferences))
	var wg sync.WaitGroup
	for i, d := range rakuDifferences {
		if d.raku == "" {
			continue
		}
		wg.Go(func() {
			out, err := exec.Command("raku", "-e", d.raku).Output() // not its warnings
			if got[i] = strings.TrimSpace(string(out)); err != nil {
				got[i] += fmt.Sprintf(" (%v)", err)
			}
		})
	}
	wg.Wait()
	for i, d := range rakuDifferences {
		if d.raku != "" && got[i] != d.rakuPrints {
			t.Errorf("%s: Raku prints\n%s\nnot\n%s", d.row, got[i], d.rakuPrints)
		}
	}
}
