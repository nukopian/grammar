package grammar

import (
	"encoding/json"
	"fmt"
	"math/rand"
	"os/exec"
	"slices"
	"strings"
	"testing"

	"github.com/nukopian/scalar"
)

// rakuCase is a grammar in Raku syntax, with inputs to parse.
type rakuCase struct {
	Src    string              `json:"src"`
	Sub    bool                `json:"sub"` // subparse rather than parse
	Inputs []string            `json:"inputs"`
	Lists  map[string][]string `json:"lists,omitempty"` // word lists, as Raku arrays
	// Pattern lists, for <@name>: Raku arrays of regexes.
	Patterns map[string][]string `json:"patterns,omitempty"`
	// Raku is Raku code run before the grammar is declared: a sub for each
	// of its code assertions, and $*ACTS set to its actions, if it has any.
	// Checks and Acts are the same in Go, and Reads names the captures each
	// check reads, if it names them.
	Raku   string                                          `json:"raku,omitempty"`
	Checks map[string]func(*scalar.SV) bool                `json:"-"`
	Reads  map[string][]string                             `json:"-"`
	With   map[string]func(*scalar.SV, ...*scalar.SV) bool `json:"-"` // checks given values too
	Acts   map[string]func(*scalar.SV) any                 `json:"-"`
}

// uses is what the case's grammar is compiled with: its lists, patterns
// and code assertions.
func (c rakuCase) uses() []Use {
	uses := caseUses(c.Lists, c.Patterns)
	for name, fn := range c.With {
		uses = append(uses, Assertion(name, fn))
	}
	for name, fn := range c.Checks {
		uses = append(uses, Assertion(name, fn, c.Reads[name]...))
	}
	return uses
}

// parse parses input as the case says, with its actions.
func (c rakuCase) parse(g *Grammar, input string) *scalar.SV {
	var opts []Option
	if c.Acts != nil {
		opts = append(opts, Actions(c.Acts))
	}
	if c.Sub {
		return g.Subparse(input, opts...)
	}
	return g.Parse(input, opts...)
}

// rakuCases are grammars in Raku syntax, each with inputs to parse. Each
// grammar has its own name, as Raku declares them all in one program.
var rakuCases = []rakuCase{
	// The pay grammar from the how-to guide's quick start.
	{Src: `grammar Pay {
	    token TOP    { <min=money> [ <.sep> <max=money> ]? <period>? }
	    token money  { '£' \s? <amount> }
	    token amount { <num> $<k>=[:i k]? }
	    token num    { \d ** 1..3 [ ',' \d ** 3 ]* [ '.' \d+ ]? }
	    token sep    { \s* [ '-' | '–' | to ] \s* }
	    token period { :i \s* [ 'p.a.' | pa | per \s+ [ annum | year | hour | day ] ] }
	}`, Sub: true, Inputs: []string{
		"£45,000 - £55,000 per annum", "£45k to £55K", "£18.50 per hour", "£1,23", "45,000", "£60,000 P.A. plus bonus",
	}},
	// Aliases, quantified captures, a named capture over a group, and a
	// positional capture inside it.
	{Src: `grammar Caps {
	    token TOP { <a=x>* $<k>=[ (b) c ]? <y>? }
	    token x { x }
	    token y { y }
	}`, Inputs: []string{"", "xxbc", "xbcy", "bc", "xxy"}},
	// >> inside a lookaround is a word boundary, not the lookaround's end
	// (found dogfooding job-meta's internal/hours, 2026-10-17).
	{Src: `grammar LookBoundary {
	    token TOP { <!before [ \s | ',' | << [:i as \s+ a ] >> ]* x> \w+ <?after \w >> > }
	}`, Sub: true, Inputs: []string{"as a max", "x y", "abc"}},
	// | takes the longest branch; || the first.
	{Src: `grammar Longest { token TOP { [ a | ab | abc ] } }`, Inputs: []string{"abc", "ab", "a", "abcd"}},
	{Src: `grammar FirstOf { token TOP { [ a || ab ] c } }`, Inputs: []string{"abc", "ac"}},
	// A branch that starts with a repeat with a maximum, of something Raku can't
	// decide ahead, is tried with none of it (wash-up 2026-0066).
	{Src: `grammar AltNone { token TOP { [ $<x>=a $<x> ] ** 0..3 b | c } }`, Inputs: []string{"b", "aab", "aaaab", "c"}},
	{Src: `grammar AltNone2 { token TOP { [ $<x>=a $<x> ] ** 0..2 % ',' d | $<w>=\w } }`, Inputs: []string{"d", "aa,aad", "x"}},
	{Src: `grammar AltNone3 { token TOP { a | $<r>=[ [ $<x>=a $<x> ] ** 0..3 %% a ] } }`, Inputs: []string{"", "a", "aa", "aaa"}},
	{Src: `grammar AltNone4 { token TOP { $<r>=[ [ $<x>=a $<x> ] ** 0..2 b ] | $<w>=\w+ } }`, Inputs: []string{"b", "aab", "bb"}},
	// And a backreference or a variable ends a branch's prefix, as a call to a
	// method does, so that what comes after it doesn't count.
	{Src: `grammar AltRef { token TOP { [ [ $<x>=x $<x> ] ** 0..2 {} . . | $<w>=a ] } }`, Sub: true, Inputs: []string{"abc", "a", "bc"}},
	{Src: `grammar AltRef2 { token TOP { [ [ $<x>=a $<x> ]? {} . . | $<w>=[ \w \w ] ] } }`, Sub: true, Inputs: []string{"aabc", "abc", "a", "bc"}},
	{Src: `grammar AltRef3 { token TOP { [ '' | [ $<a>=[<alpha>] $<a> | {} . ] ] } }`, Sub: true, Inputs: []string{"a1b"}},
	{Src: `grammar AltBox { token TOP { [ $<a>=[<alpha>] 1 {} | $<x>=\w ] } }`, Sub: true, Inputs: []string{"a1b", "ab"}},
	{Src: `grammar AltBox2 { token TOP { [ $<a>=<alpha> 1 {} | $<x>=\w ] } }`, Sub: true, Inputs: []string{"a1b", "ab"}},
	// With a separator, what follows the repeat goes on from it.
	{Src: `grammar AltSep { token TOP { [ b \w | [ \w \w <!before x> ] ** 1..2 % ',' a ] } }`, Inputs: []string{"baa", "ba"}},
	{Src: `grammar AltSep2 { token TOP { [ '' | [ {} ] ** 1..2 % 'b' a ] } }`, Sub: true, Inputs: []string{"aa1"}},
	{Src: `grammar AltVar { token TOP { :my $v = 'x'; [ [ a $v ]? {} . . | $<w>=[ \w \w ] ] } }`, Sub: true, Inputs: []string{"axab", "bc"}},
	{Src: `grammar AltVar2 { token TOP { :my $v = 'x'; [ [ $v ] ** 0..3 % ',' {} . . | $<w>=a ] } }`, Sub: true, Inputs: []string{"axab", "a", "bc"}},
	// A token doesn't backtrack; a regex does, even into a regex it calls.
	{Src: `grammar Tok { token TOP { \d* 5 } }`, Inputs: []string{"12345", "5"}},
	{Src: `grammar Rx { regex TOP { \d* 5 } }`, Inputs: []string{"12345", "5", "1234"}},
	{Src: `grammar RxTok { regex TOP { <d> 5 }; token d { \d* } }`, Inputs: []string{"12345"}},
	{Src: `grammar RxRx { regex TOP { <d> 5 }; regex d { \d* } }`, Inputs: []string{"12345"}},
	{Src: `grammar Frugal { regex TOP { (a+?) (a*) } }`, Inputs: []string{"aaa"}},
	{Src: `grammar Possessive { regex TOP { a+: a } }`, Inputs: []string{"aaa"}},
	// Separators.
	{Src: `grammar List1 { token TOP { <w>+ % ',' }; token w { \w+ } }`, Inputs: []string{"a,bb,c", "a,b,", "a"}},
	{Src: `grammar List2 { token TOP { <w>+ %% ',' }; token w { \w+ } }`, Inputs: []string{"a,bb,c", "a,b,", ""}},
	{Src: `grammar Count { token TOP { (\d) ** 2..3 % '-' } }`, Inputs: []string{"1-2", "1-2-3", "1-2-3-4", "1"}},
	{Src: `grammar SepAtom { token TOP { [ \w+ % ',' ]* % ';' } }`, Sub: true, Inputs: []string{"ab,cd;x", "a,b;c"}},
	// Character classes, anchors and lookaround.
	{Src: `grammar NamedCls { token TOP { <+alpha +[-]>+ <-alpha -[\s]> <+digit +[x]>? } }`, Inputs: []string{"ab-c1x", "a_b.", "ab ", "a-.7"}},
	{Src: `grammar Cls { token TOP { <[a..z]>+ <-[aeiou\d]> <[a..z] - [aeiou]>* \d } }`, Inputs: []string{"abcxyz9", "abc9", "ab-9"}},
	{Src: `grammar Look { token TOP { (\w+) <?before \d> \d <!before x> } }`, Inputs: []string{"ab1", "ab1x", "ab"}},
	{Src: `grammar Behind { token TOP { .*? <?after 'b'> (c) } }`, Sub: true, Inputs: []string{"abc", "acc"}},
	// A lookbehind stops at its place, though the text goes on to match more
	// (roadmap 2026-0057).
	{Src: `grammar BehindAlt { token TOP { per <?after [ per | 'per annum' ]> ' annum' } }`, Inputs: []string{"per annum"}},
	{Src: `grammar BehindNot { token TOP { per <!after [ per | 'per annum' ]> ' annum' } }`, Inputs: []string{"per annum"}},
	{Src: `grammar BehindLongest { token TOP { \w <?after [ a | ab | abc ]> (\w+) } }`, Inputs: []string{"abcd", "bcd"}},
	// The branch to take is the longest up to the place, not past it.
	{Src: `grammar BehindOrder { token TOP { ab <?after [ a [ bcd ]? | ab ]> cd } }`, Inputs: []string{"abcd"}},
	// It finds any way to end there, though a token gives nothing back.
	{Src: `grammar BehindGives { token TOP { aaab <?after a+ ab> '|' } }`, Inputs: []string{"aaab|"}},
	{Src: `grammar BehindGives2 { token TOP { ab <?after a? ab> '|' } }`, Inputs: []string{"ab|"}},
	{Src: `grammar BehindGives3 { token TOP { \w+ <?after [ a || ab ] c> '|' } }`, Inputs: []string{"abc|", "ac|", "bc|"}},
	{Src: `grammar BehindGives4 { token TOP { \w+ <?after [ a+ b? ]+ ab> '|' } }`, Inputs: []string{"aabab|", "ab|", "aab|"}},
	{Src: `grammar BehindGives5 { token TOP { \w+ <?after (a+) ab> '|' } }`, Inputs: []string{"aaab|", "ab|"}},
	{Src: `grammar BehindGives6 { rule TOP { \w+ <!after \w+ \d>'|' } }`, Inputs: []string{"ab12|", "ab|"}},
	{Src: `grammar BehindMany { token TOP { \d <?after \d+> \d <?after \d ** 2..3> \d+ } }`, Inputs: []string{"123", "1x"}},
	{Src: `grammar BehindOpt { token TOP { per <!after per s?> s } }`, Inputs: []string{"pers"}},
	{Src: `grammar BehindRule { token TOP { x \d <?after x <n>> \d+ }; token n { \d+ } }`, Inputs: []string{"x123"}},
	{Src: `grammar BehindSep { token TOP { \d <?after \d+ % ','> ',' \d } }`, Inputs: []string{"1,2"}},
	{Src: `grammar BehindWs { token TOP { ab ' ' <?after ab <ws>> \s+ c } }`, Inputs: []string{"ab   c"}},
	{Src: `grammar BehindCi { token TOP { per <?after :i [ PER | 'PER ANNUM' ]> ' annum' } }`, Inputs: []string{"per annum"}},
	{Src: `grammar BehindGroup { token TOP { \d <?after (\d+) > (\d+) } }`, Inputs: []string{"123"}},
	{Src: `grammar BehindRegex { regex TOP { \d+ <?after x \d+> \d | x \d <?after x \d+> \d+ } }`, Inputs: []string{"x123", "123"}},
	// What takes no text sees past the place.
	{Src: `grammar BehindEnd { token TOP { \w\w <?after \w\w $> c? } }`, Sub: true, Inputs: []string{"abc", "ab"}},
	{Src: `grammar BehindEdge { token TOP { \w\w <?after \w+ >> > .* } }`, Inputs: []string{"abc", "ab", "ab c"}},
	{Src: `grammar BehindLine { token TOP { \w\w <?after \w\w $$> .* } }`, Inputs: []string{"abc", "ab\nc"}},
	{Src: `grammar Words { token TOP { .* << (\w+) >> .* } }`, Inputs: []string{"  hello  "}},
	{Src: `grammar Lines { token TOP { [ ^^ (\w+) $$ \n? ]+ } }`, Inputs: []string{"ab\ncd\n", "ab cd"}},
	// Nested positional captures.
	{Src: `grammar Nest { token TOP { ( (a) (b)? )+ } }`, Inputs: []string{"abaab", "a"}},
	{Src: `grammar Branches { token TOP { [ (a) (b) | (c) ] (d) } }`, Inputs: []string{"abd", "cd"}},
	// Built-in rules.
	{Src: `grammar Builtin { token TOP { <alpha>+ <.ws> <digit>+ <ws> } }`, Inputs: []string{"ab 12", "ab12", "a_b 1 "}},
	// Adverbs are lexical.
	{Src: `grammar Ci1 { token TOP { :i abc } }`, Inputs: []string{"ABC", "aBc"}},
	{Src: `grammar Ci2 { token TOP { [:i a] b } }`, Inputs: []string{"Ab", "AB"}},
	{Src: `grammar Ci3 { token TOP { [:i a | b ] c } }`, Inputs: []string{"Bc", "AC"}},
	{Src: `grammar Ci4 { token TOP { :i <x> }; token x { a } }`, Inputs: []string{"A", "a"}},
	{Src: `grammar Ci5 { token TOP { [ a :i b | c ] } }`, Inputs: []string{"C", "aB", "Ab"}},
	{Src: `grammar Ci6 { token TOP { [ a :i b || c ] d } }`, Inputs: []string{"Cd", "CD"}},
	{Src: `grammar Ci7 { token TOP { [ a | b :i c | d ] } }`, Inputs: []string{"D", "bC", "Bc"}},
	{Src: `grammar Ci8 { token TOP { :i [ a | b ] c || d } }`, Inputs: []string{"AC", "D"}},
	// Named captures over subrules, over quantified atoms, and with scopes.
	{Src: `grammar Named1 { token TOP { $<k>=<d> }; token d { (\d) } }`, Inputs: []string{"5"}},
	{Src: `grammar Named2 { token TOP { $<k>=\d+ $<j>=( (\w) ) } }`, Inputs: []string{"12a"}},
	{Src: `grammar Named3 { token TOP { <x=.d> <d> }; token d { \d } }`, Inputs: []string{"12"}},
	// A named capture inside $<k>=[ ... ] belongs to TOP, not to k.
	{Src: `grammar Named4 { token TOP { $<k>=[ [ \d+ \s+ ]? $<u>=@units ] } }`, Lists: units, Inputs: []string{"3 yr", "wk"}},
	// $<k>= on a ( ... ), a rule, a word list or a pattern list names each
	// match, and a quantifier after it repeats the named capture; on
	// anything else, the quantifier is inside the capture, text only.
	{Src: `grammar NamedQ1 { token TOP { $<e>=( a (\d) )? (x) } }`, Inputs: []string{"a1x", "x"}},
	{Src: `grammar NamedQ2 { token TOP { $<e>=( a (\d) )* (x) } }`, Inputs: []string{"a1a2x", "x"}},
	{Src: `grammar NamedQ3 { token TOP { $<e>=( a (\d) )+ % ',' (x) } }`, Inputs: []string{"a1,a2x", "x"}},
	{Src: `grammar NamedQ4 { token TOP { $<e>=( a (\d) ) ** 2 (x) } }`, Inputs: []string{"a1a2x", "a1x"}},
	{Src: `grammar NamedQ5 { token TOP { $<e>=<d>? $<f>=<.d>* (x) }; token d { (\d) } }`, Inputs: []string{"12x", "1x", "x"}},
	{Src: `grammar NamedQ6 { token TOP { $<e>=@units* % ',' $<f>=<@pu>? (x) } }`, Lists: units,
		Patterns: map[string][]string{"pu": {"yr", "wk"}}, Inputs: []string{"yr,wkyrx", "x"}},
	{Src: `grammar NamedQ7 { token TOP { $<e>=[ a (\d) ]* $<f>=<[ab]>+ $<g>='c'? $<h>=\d+ (x) } }`, Inputs: []string{"a1a2abc12x", "b3x"}},
	// Backtracking through alternations, and switching ratchet off.
	{Src: `grammar RxAlt1 { regex TOP { [ a | ab ] c } }`, Inputs: []string{"abc", "ac"}},
	{Src: `grammar RxAlt2 { regex TOP { [ ab | a ] bc } }`, Inputs: []string{"abc", "abbc"}},
	// What's under :!r in a token can give something back to what comes after its
	// brackets, but not through a choice, a repeat, a capture or a call, which a
	// token commits to (roadmap 2026-0075).
	{Src: `grammar GiveBack { token TOP { [ :!r a+ ] a } }`, Inputs: []string{"a", "aa", "aaa", "aab"}},
	{Src: `grammar GiveBackNamed { token TOP { $<x>=[ :!r a+ ] a } }`, Inputs: []string{"aa", "aaa"}},
	{Src: `grammar GiveBackSeq { token TOP { [ :!r [ab|a] c? ] b } }`, Inputs: []string{"ab", "acb", "abb"}},
	{Src: `grammar GiveBackAlt { token TOP { [ :!r [ab|a] ] b } }`, Inputs: []string{"ab", "abb"}},
	{Src: `grammar GiveBackFirst { token TOP { [ :!r [ab||a] ] b } }`, Inputs: []string{"ab", "abb"}},
	{Src: `grammar GiveBackConj { token TOP { [ :!r a & [ab|a] ] .* } }`, Inputs: []string{"ab", "a", "b"}},
	{Src: `grammar GiveBackConj2 { token TOP { [ :!r [a|c]? & [ab|a?] ] .* } }`, Inputs: []string{"ab", "cb", ""}},
	{Src: `grammar GiveBackAnd { token TOP { [ :!r a+ && \w+ ] a } }`, Inputs: []string{"aa", "aaa"}},
	{Src: `grammar GiveBackLate { token TOP { [ x :!r a+ ] a } }`, Inputs: []string{"xaa", "xa"}},
	{Src: `grammar GiveBackCase { token TOP { [ :i :!r a+ ] a } }`, Inputs: []string{"AAa", "AAA"}},
	{Src: `grammar GiveBackDeep { token TOP { [ [ :!r a+ ] b? ] a } }`, Inputs: []string{"aa", "aba"}},
	{Src: `grammar GiveBackGoal { token TOP { '' ~ a [ :!r a+ ] } }`, Inputs: []string{"aa", "a"}},
	{Src: `grammar GiveBackCaps { token TOP { [ :!r (a)+ (b)? ] a b } }`, Inputs: []string{"aab", "aaab"}},
	{Src: `grammar GiveBackCall { token TOP { [ :!r <r> ] a } ; regex r { a+ } }`, Inputs: []string{"aa"}},
	{Src: `grammar GiveBackMy { token TOP { [ :!r :my $x = 'a'; a+ ] $x } }`, Inputs: []string{"aa", "ab"}},
	{Src: `grammar GiveBackFew { token TOP { [ a+? & \w+? ] b } }`, Inputs: []string{"aab", "ab"}},
	{Src: `grammar KeepAlt { token TOP { [ :!r ab | a ] b } }`, Inputs: []string{"ab", "abb"}},
	{Src: `grammar KeepFirst { token TOP { [ :!r ab || a ] b } }`, Inputs: []string{"ab", "abb"}},
	{Src: `grammar KeepParens { token TOP { ( :!r a+ ) a } }`, Inputs: []string{"aa"}},
	{Src: `grammar KeepRepeat { token TOP { [ :!r a+ ]? a } }`, Inputs: []string{"aa", "a"}},
	{Src: `grammar KeepSep { token TOP { [ :!r a+ ]+ % b a } }`, Inputs: []string{"aabaa"}},
	{Src: `grammar KeepCall { token TOP { [ :!r <t> ] a } ; token t { a+ } }`, Inputs: []string{"aa"}},
	{Src: `grammar KeepRatchet { token TOP { :!r [ :r a+ ] a } }`, Inputs: []string{"aa"}},
	{Src: `grammar KeepConj { token TOP { [ a & [ab|a] ] .* } }`, Inputs: []string{"ab"}},
	// $<x>=[ ( … ) ] makes both captures, and $<x>=( … ) one (roadmap 2026-0076).
	{Src: `grammar BoxParens { token TOP { $<x>=[ (a) ] (b) } }`, Inputs: []string{"ab"}},
	{Src: `grammar BoxParens2 { token TOP { $<x>=[ [ (a) ] ] (b)? } }`, Inputs: []string{"a", "ab"}},
	{Src: `grammar BoxParens3 { token TOP { (b) $<x>=[ ( $<y>=[ (a) ] c ) ] $<x>=(b) } }`, Inputs: []string{"bacb"}},
	{Src: `grammar BoxParens4 { token TOP { [ $<x>=[ (a) ] ]+ $1? } }`, Sub: true, Inputs: []string{"aa"}},
	{Src: `grammar BoxParens5 { rule TOP { $<x>=[ (a) ] $<x>=[ (b) ] $1 } }`, Inputs: []string{"a b b", "a b"}},
	{Src: `grammar BoxParens6 { token TOP { $<x>=[ (a) ]? $<y>=[ (b) ]+ | $<z>=[ (a) ] } }`, Inputs: []string{"abb", "b", "a"}},
	// $<x>=[ <p> ] is the text only, and p has its own captures.
	{Src: `grammar BoxCall { token TOP { $<x>=[ <p> ] }; token p { (a+) } }`, Inputs: []string{"aa", "b"}},
	{Src: `grammar BoxCall2 { token TOP { $<x>=[ [ <p> ] ] $<x>=[ <p> ] }; token p { (a) } }`, Inputs: []string{"aa"}},
	{Src: `grammar BoxCall3 { token TOP { [ $<x>=[ <p> ] ]+ $<x> }; token p { (a) } }`, Sub: true, Inputs: []string{"aaa"}},
	{Src: `grammar BoxCall4 { token TOP { $<x>=[ <.p> ] $<y>=[ <q=p> ] $<z>=<p> }; token p { (a) } }`, Inputs: []string{"aaa"}},
	{Src: `grammar BoxCall5 { token TOP { $<p>=[ <p> ] }; token p { (a) } }`, Inputs: []string{"a"}},
	{Src: `grammar BoxCall6 { token TOP { $<x>=[ <p('a')> ] $<y>=[ <p('b')> ]? }; token p($c) { ($c) } }`, Inputs: []string{"a", "ab"}},
	{Src: `grammar BoxCall7 { rule TOP { $<x>=[ <p> ] $<y>=[ <p>] }; token p { (a) } }`, Inputs: []string{"a a"}},
	{Src: `grammar BoxCall8 { token TOP { [ $<x>=[ <p> ] b | $<x>=[ a ] c ] }; token p { (a) } }`, Inputs: []string{"ab", "ac"}},
	{Src: `grammar BoxCall9 { regex TOP { $<x>=[ <p> ] a }; regex p { (a+) } }`, Inputs: []string{"aa", "aaa"}},
	// A name on a call that has names already has its captures too, and a name given twice counts once.
	{Src: `grammar NameCall { token TOP { $<z>=<q=p> }; token p { (a) } }`, Inputs: []string{"a", "b"}},
	{Src: `grammar NameCall2 { token TOP { $<z>=<q=.p> }; token p { (a) } }`, Inputs: []string{"a"}},
	{Src: `grammar NameCall3 { token TOP { $<z>=[ <q=p> ] $<y>=[ <r=.p> ] }; token p { (a) } }`, Inputs: []string{"aa"}},
	{Src: `grammar NameCall4 { token TOP { $<z>=<q=p>+ % b }; token p { (a) } }`, Inputs: []string{"aba", "a"}},
	{Src: `grammar NameCall5 { token TOP { $<z>=<q=.p>* }; token p { (a) } }`, Inputs: []string{"aa", ""}},
	{Src: `grammar NameCall6 { token TOP { $<z>=<q=p>? b }; token p { (a) } }`, Inputs: []string{"ab", "b"}},
	{Src: `grammar NameCall7 { token TOP { $<z>=<z=p> $<p>=<q=p> }; token p { (a) } }`, Inputs: []string{"aa"}},
	{Src: `grammar NameCall8 { token TOP { <p=p> }; token p { (a) } }`, Inputs: []string{"a"}},
	{Src: `grammar NameCall9 { token TOP { $<p>=<p> }; token p { (a) } }`, Inputs: []string{"a"}},
	{Src: `grammar NameCall10 { token TOP { $<z>=<q=p> $<z> }; token p { (\w) } }`, Inputs: []string{"aa", "ab"}},
	{Src: `grammar NameCall11 { token TOP { $<z>=<q=p('a')> | $<z>=<q=alpha> c }; token p($c) { ($c) } }`, Inputs: []string{"a", "bc", "ac"}},
	{Src: `grammar NameCall12 { regex TOP { $<z>=<q=p> a }; regex p { (a+) } }`, Inputs: []string{"aa", "aaa"}},
	{Src: `grammar NameCall13 { token TOP { $<z>=<q=p> {} <r($<z>)> }; token p { \w }; token r($t) { $t } }`, Inputs: []string{"aa", "ab"}},
	{Src: `grammar NameAll { token TOP { $<z>=<u>+ %% ',' }; token u { a } }`, Inputs: []string{"a", "a,a", "a,a,", "a a", "a a ", "a , a", "aa", "a,a,ba,a,"}},
	{Src: `grammar NameAll2 { token TOP { $<z>=<q=u>+ %% ',' b? }; token u { a } }`, Inputs: []string{"a", "a,a", "a,a,", "a a", "a a ", "a , a", "aa", "a,a,ba,a,"}},
	{Src: `grammar NameAll3 { token TOP { $<z>=<.u>* %% ',' }; token u { a } }`, Inputs: []string{"a", "a,a", "a,a,", "a a", "a a ", "a , a", "aa", "a,a,ba,a,"}},
	{Src: `grammar NameAll4 { token TOP { $<z>=(<u>)+ %% ',' (b)? }; token u { a } }`, Inputs: []string{"a", "a,a", "a,a,", "a a", "a a ", "a , a", "aa", "a,a,ba,a,"}},
	{Src: `grammar NameAll5 { token TOP { $<z>=<q=u>+ %% ',' b $<z> }; token u { a } }`, Inputs: []string{"a", "a,a", "a,a,", "a a", "a a ", "a , a", "aa", "a,a,ba,a,"}},
	{Src: `grammar NameAll6 { token TOP { [ $<z>=<u> ]+ %% ',' }; token u { a } }`, Inputs: []string{"a", "a,a", "a,a,", "a a", "a a ", "a , a", "aa", "a,a,ba,a,"}},
	{Src: `grammar NameAll7 { token TOP { (a) $<z>=$0+ %% ',' }; token u { a } }`, Inputs: []string{"a", "a,a", "a,a,", "a a", "a a ", "a , a", "aa", "a,a,ba,a,"}},
	{Src: `grammar NameAll8 { rule TOP { $<z>=<u> + }; token u { a } }`, Inputs: []string{"a", "a,a", "a,a,", "a a", "a a ", "a , a", "aa", "a,a,ba,a,"}},
	{Src: `grammar NameAll9 { rule TOP { $<z>=<q=u> + % ',' }; token u { a } }`, Inputs: []string{"a", "a,a", "a,a,", "a a", "a a ", "a , a", "aa", "a,a,ba,a,"}},
	{Src: `grammar NameAll10 { rule TOP { $<z>=(<u>) + (b)? }; token u { a } }`, Inputs: []string{"a", "a,a", "a,a,", "a a", "a a ", "a , a", "aa", "a,a,ba,a,"}},
	{Src: `grammar NameAll11 { rule TOP { $<z>=<q=u> ** 2 }; token u { a } }`, Inputs: []string{"a", "a,a", "a,a,", "a a", "a a ", "a , a", "aa", "a,a,ba,a,"}},
	{Src: `grammar NameAll12 { rule TOP { $<z>=<u>+ }; token u { a } }`, Inputs: []string{"a", "a,a", "a,a,", "a a", "a a ", "a , a", "aa", "a,a,ba,a,"}},
	{Src: `grammar NameAll13 { rule TOP { $<z>=<q=u> <u> }; token u { a } }`, Inputs: []string{"a", "a,a", "a,a,", "a a", "a a ", "a , a", "aa", "a,a,ba,a,"}},
	{Src: `grammar NameAll14 { rule TOP { $<z>=<u> ? b }; token u { a } }`, Inputs: []string{"a", "a,a", "a,a,", "a a", "a a ", "a , a", "aa", "a,a,ba,a,"}},
	{Src: `grammar KeepItem { token TOP { [ :!r a+ ] ** 2 } }`, Inputs: []string{"a", "aa", "aaa"}},
	{Src: `grammar KeepItem2 { token TOP { [ :!r a+ ] ** 2..3 b } }`, Inputs: []string{"aab", "ab"}},
	{Src: `grammar KeepItem3 { token TOP { [ :!r \w+ ] ** 2 % b } }`, Inputs: []string{"aba", "acbab"}},
	{Src: `grammar KeepItem4 { token TOP { [ :!r a+ ] ** 2 % b } }`, Inputs: []string{"aba", "aabaa", "aa"}},
	{Src: `grammar KeepItem5 { token TOP { [ [ :!r a+ ] b? ] ** 2 } }`, Inputs: []string{"aa", "aba", "abab"}},
	{Src: `grammar KeepItem6 { token TOP { [ :!r (a+) ] ** 2 } }`, Inputs: []string{"aa"}},
	{Src: `grammar KeepItem7 { token TOP { [ \w+? ] ** 2 % c } }`, Inputs: []string{"acb", "abcd", "acbc"}},
	{Src: `grammar KeepItem8 { token TOP { [ x?? \w ] ** 2 % c } }`, Inputs: []string{"acb", "xacb"}},
	{Src: `grammar KeepItem9 { token TOP { [ \w*? ] ** 2 % c } }`, Inputs: []string{"c", "abc"}},
	{Src: `grammar KeepItem10 { token TOP { [ \w+? ] ** 2 %% c } }`, Inputs: []string{"abcdc", "acb"}},
	{Src: `grammar KeepItem11 { token TOP { a ** 2..3 % [ :!r \w+ ] } }`, Inputs: []string{"abba", "aba", "abacba"}},
	{Src: `grammar KeepItem12 { token TOP { [ :!r a+ ]+? a } }`, Inputs: []string{"aa", "aaa"}},
	{Src: `grammar KeepItem13 { token TOP { [ a+? b? ] ** 2 c } }`, Inputs: []string{"abac", "aac", "aaac"}},
	{Src: `grammar KeepItem14 { token TOP { a ** 3 % [ \w \w?? ] } }`, Inputs: []string{"abaaba", "abaabba"}},
	{Src: `grammar KeepItem15 { token TOP { [ b || a+? ] ** 2 c } }`, Inputs: []string{"aac", "aaac", "bac"}},
	// A token commits to every branch of || but the last.
	{Src: `grammar BackLast { token TOP { [ b || a+? ] c } }`, Inputs: []string{"aac", "bc"}},
	{Src: `grammar BackLast2 { token TOP { [ a+? || b ] c } }`, Inputs: []string{"aac", "ac"}},
	{Src: `grammar BackLast3 { token TOP { [ b || a+? || d ] c } }`, Inputs: []string{"aac", "ac"}},
	{Src: `grammar BackLast4 { token TOP { [ b+ c || [ :!r \w+ ] ] c } }`, Inputs: []string{"bbcc", "bbdc", "bbc"}},
	{Src: `grammar BackLast5 { token TOP { [ a || [ :!r a+ ] ] a } }`, Inputs: []string{"aa", "aaa"}},
	{Src: `grammar BackLast6 { token TOP { [ b || (a+?) ] c } }`, Inputs: []string{"aac", "ac"}},
	{Src: `grammar BackLast7 { token TOP { [ [ b || a+? ] || c ] c } }`, Inputs: []string{"aac", "ac"}},
	{Src: `grammar BackLast8 { token TOP { [ c || $<x>=[ b || a+? ] ] c } }`, Inputs: []string{"aac", "bc", "cc"}},
	{Src: `grammar BackLast9 { token TOP { [ \d+ || .*? ] ';' } }`, Inputs: []string{"12;", "ab;", "12b;"}},
	{Src: `grammar BackTilde { token TOP { [ b ~ [ :!r a+ ] c ] a } }`, Inputs: []string{"bcaa", "bca"}},
	{Src: `grammar BackTilde2 { token TOP { [ b ~ c [ :!r a+ ] ] a } }`, Inputs: []string{"bac", "bacaa", "baaca"}},
	{Src: `grammar BoxParens7 { token TOP { :my $v = 'b'; $<x>=[ ($v) ] $0 } }`, Inputs: []string{"bb"}},
	{Src: `grammar NoRatchet { token TOP { [:!r \d* 5 ] } }`, Inputs: []string{"12345"}},
	// Zero-width calls, and \N.
	{Src: `grammar ZeroWidth { token TOP { <?digit> \w+ <!alpha> } }`, Sub: true, Inputs: []string{"1a2", "a12"}},
	// Rules in character classes.
	{Src: `grammar InClass1 { token TOP { <+vowel +[0..9]>+ }; token vowel { <[aeiou]> } }`, Inputs: []string{"a1e", "ab"}},
	{Src: `grammar InClass2 { token TOP { <-vowel>+ }; token vowel { <[aeiou]> } }`, Inputs: []string{"xyz", "xaz"}},
	{Src: `grammar InClass3 { token TOP { <[a..z] - vowel>+ }; token vowel { <[aeiou]> } }`, Inputs: []string{"xyz", "xaz", "XY"}},
	{Src: `grammar InClass4 { token TOP { <+vowel - [e]>+ }; token vowel { <[aeiou]> } }`, Inputs: []string{"aio", "aeo"}},
	{Src: `grammar InClass5 { token TOP { <-vowel -[x]>+ }; token vowel { <[aeiou]> } }`, Inputs: []string{"yz", "yx", "ya"}},
	{Src: `grammar InClass6 { token TOP { <-vowel +[e]>+ }; token vowel { <[aeiou]> } }`, Inputs: []string{"ye", "ya"}},
	{Src: `grammar InClass7 { token TOP { <+alpha - vowel + :Nd>+ }; token vowel { <[aeiou]> } }`, Inputs: []string{"xy1", "xa1", "x-"}},
	{Src: `grammar InClass8 { token TOP { :i <+vowel +[xyz]>+ }; token vowel { <[aeiou]> } }`, Inputs: []string{"aX", "AX", "ax"}},
	{Src: `grammar InClass9 { token TOP { <+vowel +odd>+ }; token vowel { <[aeiou]> }; token odd { <[13579]> } }`, Inputs: []string{"a1", "a2"}},
	{Src: `grammar InClass10 { token TOP { <+vowel - odd - [a]>+ }; token vowel { <[aeiou1]> }; token odd { <[13579]> } }`, Inputs: []string{"eio", "e1", "ea"}},
	// A rule that matches more than a character matches it all, or rules
	// out where it starts.
	{Src: `grammar InClass11 { token TOP { <+two> . }; token two { ab } }`, Inputs: []string{"abc", "ab"}},
	{Src: `grammar InClass12 { token TOP { <-two>+ }; token two { ab } }`, Inputs: []string{"ba", "xab"}},
	{Src: `grammar InClass13 { regex TOP { <+two +[a]> b }; token two { ab } }`, Inputs: []string{"ab", "abb"}},
	{Src: `grammar InClass14 { token TOP { <+two +[a]> b }; token two { ab } }`, Inputs: []string{"ab", "abb"}},
	{Src: `grammar InClass15 { token TOP { <+vowel>+ % ',' <-vowel>? }; token vowel { <[aeiou]> } }`, Inputs: []string{"a,e", "a,ex", "x"}},
	// A grammar's own rule by a built-in name is the one it means.
	{Src: `grammar InClass16 { token TOP { <+alpha>+ }; token alpha { x } }`, Inputs: []string{"xx", "ab"}},
	// A class with a rule in it takes the longest of its parts, whatever
	// order they're written in, and backtracks to the others in a regex.
	{Src: `grammar InClass17 { token TOP { <[a] +two> c? }; token two { ab } }`, Inputs: []string{"ab", "abc", "a", "ac"}},
	{Src: `grammar InClass18 { token TOP { <+vowel +[x..z] +two +run> <+vowel> }; token vowel { <[aeiou]> }; token two { ab }; regex run { a+ } }`, Inputs: []string{"abe", "aae", "xe", "aa"}},
	{Src: `grammar InClass19 { token TOP { <[abc] +run -[x..z]> b }; regex run { a+ } }`, Inputs: []string{"aab", "ab", "bb"}},
	{Src: `grammar InClass20 { regex TOP { <[a] +two +three> b? c }; token two { ab }; token three { abc } }`, Inputs: []string{"abc", "abcc", "ac"}},
	// Rule parameters. What's passed is text, whatever characters are in it;
	// a rule sees its own, and its caller's are back when it's done, however
	// the match backtracks.
	{Src: `grammar WithField { token TOP { <field('Salary')> \n <field('Hours', '=')> }; token field($label, $sep = ':') { $label $sep \h* $<value>=[\N+] } }`, Inputs: []string{"Salary: £45k\nHours= 37", "Salary= £45k\nHours: 37", "Salary: £45k\nHours: 37"}},
	{Src: `grammar WithText { token TOP { <a('a+')> }; token a($p) { $p } }`, Inputs: []string{"a+", "aa"}},
	{Src: `grammar WithColon { token TOP { <a: 'x', 2> <b:'y'> }; token a($c, $n) { $c $n }; token b($c) { $c } }`, Inputs: []string{"x2y", "x2"}},
	{Src: `grammar WithOptional { token TOP { <a> <a('z')> }; token a($c?) { x [ <?before z> $c ]? } }`, Inputs: []string{"xxz", "xzxz"}},
	{Src: `grammar WithNoValue { token TOP { <a> x }; token a($c?) { $c } }`, Inputs: []string{"x", "xx"}},
	{Src: `grammar WithNoValueIn { token TOP { <a> x }; token a($c?) { "a$c" } }`, Inputs: []string{"ax", "x"}},
	{Src: `grammar WithDefault { token TOP { <a('x')> <a('x', 'y')> }; token a($c, $d = $c, $e = "$c$d") { $c $d $e } }`, Inputs: []string{"xxxxxyxy", "xxxxxyxx"}},
	{Src: `grammar WithNumber { token TOP { <a(1.50)> <a(-5)> <a(24)> <a(1.0)> }; token a($c) { $c } }`, Inputs: []string{"1.5-5241", "1.50-5241"}},
	{Src: `grammar WithIn { token TOP { <a('EUR')> <b(',')> }; token a($c) { :i "x$c: " $c }; token b($s) { \w+ % $s } }`, Inputs: []string{"xeur: Eura,b", "xeur Eura"}},
	{Src: `grammar WithEscapes { token TOP { <a('x')> }; token a($c) { "\$c\@\{\-$c\.\ " } }`, Inputs: []string{"$c@{-x. ", "xx"}},
	{Src: `grammar WithQuant { token TOP { <a('ab')>+ % '-' }; token a($c) { [ $c+ ]? '!' $c ** 1..2 } }`, Inputs: []string{"abab!ab-!abab", "abab!abb"}},
	{Src: `grammar WithBack { regex TOP { <a('x')> <a('y')> }; regex a($c) { \w+ $c } }`, Inputs: []string{"axxbyy", "axxxyy"}},
	{Src: `grammar WithBackIn { regex TOP { <a('x', 'y')> $<rest>=[ .* ] z }; regex a($c, $d) { \w+ <b($d)> $c }; regex b($c) { $c+ } }`, Inputs: []string{"ayyxxz", "aayyxyxzz"}},
	{Src: `grammar WithNest { token TOP { <n('(', ')')> }; token n($o, $c) { $o [ <n($o, $c)> | <n('[', ']')> | \w ]* $c } }`, Inputs: []string{"(a(b)c)", "(a[b(c)])", "(a(b", "([)]"}},
	{Src: `grammar WithIndent { token TOP { <l('')>+ }; token l($i) { $i $<item>=[\w+] \n <l("$i  ")>* } }`, Inputs: []string{"a\n  b\n    c\n  d\ne\n", "a\n b\n"}},
	{Src: `grammar WithCapture { token TOP { <q> {} \w+ <close($<q>)> }; token q { <['"]> }; token close($c) { $c } }`, Inputs: []string{"\"ab\"", "'ab\""}},
	{Src: `grammar WithCapturePos { regex TOP { (\w+) {} '-' <a($0)> \w* "!$0" }; token a($c) { $c } }`, Inputs: []string{"ab-abc!ab", "ab-acc!ab"}},
	{Src: `grammar WithCaptureIn { token TOP { $<q>=\W {} [ \w "$<q>$<q>" ]? <?before <a($<q>)>> . }; token a($c) { $c } }`, Inputs: []string{"!a!!!", "!!", "!a!"}},
	{Src: `grammar WithRuleBlock { rule TOP { <q> {} \w <a($<q>)> }; token q { \W }; token a($c) { $c } }`, Inputs: []string{"\" b \"", "\"b\"", "\"b!"}},
	{Src: `grammar WithCaptureOptional { token TOP { <w>? {} [ <a($<w>)> | x ] }; token w { \d }; token a($c) { $c } }`, Inputs: []string{"x", "11", "1x", "12"}},
	{Src: `grammar WithKinds { token TOP { <.a('x')> <?a('y')> <!a('z')> <p=a('y')> <q=.a('z')> $<r>=<a('w')> $<s>=<a('v')>+ }; token a($c) { $c } }`, Inputs: []string{"xyzwvv", "xyzw"}},
	{Src: `grammar WithRuleKind { rule TOP { <a('up to')> \d+ }; rule a($c) { $c x } }`, Inputs: []string{"up to x 5", "up tox 5"}},
	{Src: `grammar WithGoal { token TOP { <a('(', ')')> }; token a($o, $c) { $o ~ $c \w $<k>=$c? } }`, Inputs: []string{"(a)", "(a"}},
	{Src: `grammar WithBehind { token TOP { <a('b')> }; token a($c) { ab <?after a $c> <!after "x$c"> c } }`, Inputs: []string{"abc"}},
	{Src: `grammar WithCI { token TOP { :i <a('x')> <a('y')> }; token a($c) { $c } }`, Inputs: []string{"xy", "XY"}},
	{Src: `grammar WithBase { token TOP { <a('x')> }; token a($c) { $c } }; grammar WithExtend is WithBase { token a($c, $d = $c) { $c $d } }`, Inputs: []string{"xx", "x"}},
	{Src: `grammar WithCapped { token TOP { <a('x')> }; token a($c) { (<b($c)>) (<b('y')>)+ }; token b($c) { $c } }`, Inputs: []string{"xyy", "yy"}},
	{Src: `grammar WithStringEscapes { token TOP { "a\rb\x41\x[42]\x[43,44]\e\0\a\b\f" } }`, Inputs: []string{"a\rbABCD\x1b\x00\a\b\f", "arnb"}},
	{Src: `grammar WithNoSign { token TOP { <a(-0.0)>+ }; token a($n) { "$n" } }`, Inputs: []string{"00", "-0"}},
	{Src: `grammar WithNames { token TOP { <a('ab')> }; token a($c) { $<k>=$c+ $<j>="$c!"? $<i>=$c? } }`, Inputs: []string{"abab", "ababab!", "ab"}},
	// Naming a backreference names each of its matches too.
	{Src: `grammar NamedBackref { token TOP { (x) $<k>=$0+ $<q>=y $<j>=$<q>* $<i>=$0? } }`, Inputs: []string{"xxxyyy", "xxy", "xxyx"}},
	{Src: `grammar WithCheck { regex TOP { <n(24)> }; regex n($max) { (\d+) <?{ atMost($/, $max) }> <!{ atMost($/, 9) }> \d* }; }`, Inputs: []string{"12", "245", "95", "31"},
		Raku: `sub atMost($/, $n) { $0 <= $n }`,
		With: map[string]func(*scalar.SV, ...*scalar.SV) bool{"atMost": func(m *scalar.SV, args ...*scalar.SV) bool {
			return scalar.NumCmp(m.At("0.~"), args[0]) <= 0
		}}},
	{Src: `grammar WithCheckCap { regex TOP { <lo=n> '-' <hi=n> <?{ below($/, $<lo>, $<hi>) }> \d* }; token n { \d ** 1..2 } }`, Inputs: []string{"5-12", "12-5", "5-1234"},
		Raku: `sub below($/, $a, $b) { $a < $b }`,
		With: map[string]func(*scalar.SV, ...*scalar.SV) bool{"below": func(_ *scalar.SV, args ...*scalar.SV) bool {
			return scalar.NumCmp(args[0], args[1]) < 0
		}}},
	// Variables a rule declares. It has one set of them, whatever group each
	// is declared in, and a dynamic one is seen by every rule it calls, until
	// it's done, however the match backtracks.
	{Src: `grammar MyLex { token TOP { :my $x = 'a+'; $x b "$x!" } }`, Inputs: []string{"a+ba+!", "aba!"}},
	{Src: `grammar MyFirst { token TOP { :my $*C = '£'; <a>+ % ',' }; token a { $*C \d+ | "-$*C" } }`, Inputs: []string{"£4,-£", "£4,$5"}},
	{Src: `grammar MyShadow { token TOP { :my $*X = 'a'; <x> <in> <x> }; token in { :my $*X = 'b'; <x> }; token x { $*X } }`, Inputs: []string{"aba", "abb"}},
	{Src: `grammar MyAfter { token TOP { :my $*C = 'o'; <a> <v> }; token a { :my $*C = 'x'; $*C }; token v { $*C } }`, Inputs: []string{"xo", "xx"}},
	{Src: `grammar MyIn { token TOP { [ :my $x = 'a'; $x ] ( $x :my $y = 'b'; ) <?before c :my $z = 'c'; > $x? $y? $z $x $y } }`, Inputs: []string{"aacab", "aac"}},
	{Src: `grammar MyHides { token TOP { :my $*C = 'a'; <v> <m> <v> }; token m { <v>? '-' :my $*C = 'b'; <v> }; token v { $*C } }`, Inputs: []string{"a-ba", "aa-ba"}},
	{Src: `grammar MyBranch { regex TOP { [ :my $*C = 'x'; <u> || :my $*C = 'y'; <u> ] <u> }; token u { $*C } }`, Inputs: []string{"xx", "yy", "xy"}},
	{Src: `grammar MyLoop { token TOP { [ <q=.w> {} :my $x = 'n'; $x ]+ }; token w { \d } }`, Inputs: []string{"1n2n", "1n2"}},
	{Src: `grammar MyKeeps { token TOP { [ :my $x; \d {} "$x-" :my $x = 'q'; ]+ } }`, Inputs: []string{"1-2q-", "1-2-"}},
	{Src: `grammar MyBack { regex TOP { :my $*C = 'o'; <a> <v> z }; regex a { :my $*C = 'x'; <b>+ }; token b { $*C }; token v { x? $*C } }`, Inputs: []string{"xxoz", "xoz", "xxz"}},
	{Src: `grammar MyLongest { token TOP { [ a :my $*C = 'x'; | ab :my $*C = 'y'; ] <v> }; token v { $*C } }`, Inputs: []string{"ax", "aby", "abx"}},
	{Src: `grammar MyCapture { token TOP { <q> {} :my $*Q = $<q>; <in> $*Q }; token q { \W }; token in { [ <!before $*Q> . ]+ } }`, Inputs: []string{"\"it's\"", "'it's'"}},
	{Src: `grammar MyTilde { token TOP { <q>? {} :my $a = ~$<q>; x $a <b(~$<q>)> <b(~$a)> }; token q { \d }; token b($c) { $c } }`, Inputs: []string{"x", "1x111", "1x"}},
	{Src: `grammar MyNoCapture { token TOP { <q>? {} :my $a = $<q>; x $a? '-' "[$a]" }; token q { \d } }`, Inputs: []string{"x-[]", "1x1-[1]", "1x-[]"}},
	{Src: `grammar MyNoValue { token TOP { :my $x; :my $*y; a [ $x || $*y || b ] "$x" <c> }; token c { $*y || c } }`, Inputs: []string{"abc", "ac"}},
	{Src: `grammar MyPass { token TOP { :my $*C = 'ab'; <f($*C)> "$*C!" <f("$*C?")> }; token f($c, $e = $*C) { :my $d = $c; :my $*D = "$d$e"; <g> }; token g { $*D } }`, Inputs: []string{"ababab!ab?ab", "abab"}},
	{Src: `grammar MyAgain { token TOP { :my $*C = 'a'; $*C :my $*C = "$*C-"; $*C <v> }; token v { $*C } }`, Inputs: []string{"aa-a-", "aa-a"}},
	{Src: `grammar MyParam { token TOP { <a('x')> <a> }; token a($*C = 'y') { <b> }; token b { $*C } }`, Inputs: []string{"xy", "xx"}},
	{Src: `grammar MyParamOpt { token TOP { <a> }; token a($*C?) { <b> }; token b { "[$*C]" } }`, Inputs: []string{"[]", "[a]"}},
	{Src: `grammar MyProto { token TOP { :my $*P = 'x'; <c>+ }; proto token c {*}; token c:sym<a> { a $*P }; token c:sym<b> { :my $*P = 'y'; b <d> }; token d { $*P } }`, Inputs: []string{"axby", "ay", "bx"}},
	{Src: `grammar MyProtoAfter { token TOP { :my $*P = 'x'; [ <c> <d> ]+ }; proto token c {*}; token c:sym<a> { :my $*P = 'y'; a }; token c:sym<b> { [ a | b ] <d> }; token d { $*P } }`, Inputs: []string{"axx", "bxxaxx", "ay", "ayx"}},
	{Src: `grammar MyRule { rule TOP { :my $*C = 'b'; <v> :my $*D = '+'; $*D '-':my $x = '+'; $x }; token v { $*C } }`, Inputs: []string{"b + -+", "b+-+", " b + -+", "b + - +"}},
	{Src: `grammar MyEnds { token TOP { :my $x = 'a' ; :my $y='b' ;[ $x :my $z = 'c' ] $y $z :my $w = 1 } }`, Inputs: []string{"abc", "ab"}},
	{Src: `grammar MyCI { token TOP { :i :my $*C = 'ab'; $*C <v> :my $x = 'c'; $x }; token v { $*C } }`, Inputs: []string{"ABabC", "ABABC"}},
	{Src: `grammar MyNumber { token TOP { :my $*n = 1.50; :my $m = -24; $*n $m $*n+ $<k>=$m+ } }`, Inputs: []string{"1.5-241.51.5-24-24", "1.50-24"}},
	{Src: `grammar MyLooks { token TOP { :my $*C = 'a'; <?before <v>> <v> <!before <v>> <w> }; token v { $*C }; token w { <?after $*C> b } }`, Inputs: []string{"ab", "aab"}},
	// A capture that can be made more than once is passed on with a space between each two
	// of its matches, however many there are.
	{Src: `grammar PList { token TOP { <q>+ {} '-' "$<q>" }; token q { \w } }`, Inputs: []string{"ab-a b", "ab-ab", "a-a", "ab-b"}},
	{Src: `grammar PListArg { token TOP { <q>+ {} '-' <c($<q>)> }; token q { \w }; token c($q) { "[$q]" } }`, Inputs: []string{"ab-[a b]", "ab-[ab]"}},
	{Src: `grammar PListNone { token TOP { <q>* {} "[$<q>]" }; token q { \w } }`, Inputs: []string{"[]", "a[a]", "ab[a b]", "ab[]"}},
	{Src: `grammar PListOne { token TOP { <q> ** 1 {} "$<q>" }; token q { \w } }`, Inputs: []string{"aa", "ab"}},
	{Src: `grammar PListNum { token TOP { (\d)+ % ',' {} ';' "$0" }}`, Inputs: []string{"1,2;1 2", "1,2;1,2", "1;1"}},
	{Src: `grammar PListTwice { token TOP { <q> $<q>=<q> {} "$<q>" }; token q { \w } }`, Inputs: []string{"aba b b", "aba b"}},
	{Src: `grammar PListSame { token TOP { $<q>=<q> {} "$<q>" }; token q { \w } }`, Inputs: []string{"aa", "aa a"}},
	{Src: `grammar PListLoop { token TOP { [ <q> {} '-' "$<q>" ',' ]+ }; token q { \w } }`, Inputs: []string{"a-a,b-a b,", "a-a,b-b,"}},
	{Src: `grammar PListBranch { token TOP { [ <q> <q> | 'z' ] {} "[$<q>]" }; token q { <[ab]> } }`, Inputs: []string{"z[]", "ab[a b]"}},
	{Src: `grammar PListMy { token TOP { <q>+ {} :my $v = $<q>; '-' $v }; token q { \w } }`, Inputs: []string{"ab-a b", "ab-ab"}},
	{Src: `grammar PListEmpty { token TOP { [ <q> ',' ]+ {} "[$<q>]" }; token q { \w* } }`, Inputs: []string{"a,,b,[a  b]", "a,,b,[a b]"}},
	// What was ready outside a ( … ) can be used in it, until a {} runs there.
	{Src: `grammar POut { token TOP { <q> {} ( \w+ "$<q>" ) }; token q { \W } }`, Inputs: []string{"'ab'", "'ab!"}},
	{Src: `grammar POutArg { token TOP { <q> {} ( \w+ <c($<q>)> ) }; token q { \W }; token c($q) { $q } }`, Inputs: []string{"'ab'", "'ab!"}},
	{Src: `grammar POutDeep { token TOP { <q> {} ( \w ( \w ( "$<q>" ) ) ) }; token q { \W } }`, Inputs: []string{"'ab'", "'ab!"}},
	{Src: `grammar POutList { token TOP { <q>+ {} ( '-' "$<q>" ) }; token q { \w } }`, Inputs: []string{"ab-a b", "ab-ab"}},
	{Src: `grammar POutNamed { token TOP { <q> {} $<in>=( \w+ "$<q>" ) {} "$<in>" }; token q { \W } }`, Inputs: []string{"'ab'ab'", "'ab'ab"}},
	{Src: `grammar POutThen { token TOP { <q> {} ( "$<q>" {} <r> {} "$<r>" ) }; token q { \w }; token r { \d } }`, Inputs: []string{"aa11", "aa12", "ab11"}},
	{Src: `grammar POutMany { token TOP { <q> {} ( '-' "$<q>" )+ }; token q { \w } }`, Inputs: []string{"a-a-a", "a-a-b"}},
	{Src: `grammar POutLook { token TOP { <q> {} ( <?before '-' "$<q>" > .+ ) }; token q { \w } }`, Inputs: []string{"a-a", "a-b"}},
	{Src: `grammar POutMy { token TOP { <q> {} ( :my $x = '-'; $x "$<q>" ) }; token q { \w } }`, Inputs: []string{"a-a", "a-b"}},
	{Src: `grammar POutOwn { token TOP { <q> <r> {} ( "$<r>" <q>? {} "[$<q>]" ) }; token q { \w }; token r { \W } }`, Inputs: []string{"a--[]", "a--[a]", "a--b[b]"}},
	{Src: `grammar PInLook { token TOP { <q>+ {} <?before ( '-' "$<q>" ) > .+ }; token q { \w } }`, Inputs: []string{"ab-a b", "ab-ab"}},
	{Src: `grammar MyGoal { token TOP { :my $*o = '('; :my $c = ')'; $*o ~ $c <in> }; token in { [ <!before $*o> \w | <TOP> ]+ } }`, Inputs: []string{"(a(b)c)", "(a(b)"}},
	{Src: `grammar MyBase { token TOP { :my $*C = 'a'; <v> }; token v { $*C } }; grammar MyExtend is MyBase { token v { '-' $*C } }`, Inputs: []string{"-a", "a"}},
	{Src: `grammar MyConj { regex TOP { :my $*C = 'ab'; [ \w+ && $*C :my $x = 'c'; ] $x } }`, Inputs: []string{"abc", "ab"}},
	{Src: `grammar MyFrugal { token TOP { :my $*C = 'x'; .*? $*C :my $*C = 'y'; .*? <v> .* }; token v { $*C } }`, Inputs: []string{"axxbyx", "ayx"}},
	{Src: `grammar MyCheck { regex TOP { :my $*MAX = 24; <n> }; regex n { (\d+) <?{ atMost($/, $*MAX) }> \d* } }`, Inputs: []string{"12", "245", "95"},
		Raku: `sub atMost($/, $n) { $0 <= $n }`,
		With: map[string]func(*scalar.SV, ...*scalar.SV) bool{"atMost": func(m *scalar.SV, args ...*scalar.SV) bool {
			return scalar.NumCmp(m.At("0.~"), args[0]) <= 0
		}}},
	{Src: `grammar NotNewline { token TOP { (\N+) \n (<-[\n]>+) } }`, Inputs: []string{"£1 x\nyz"}},
	// A frugal quantifier extends under ratchet through brackets, named
	// brackets and :i, but not through a capture, a call, an alternation or
	// another quantifier.
	{Src: `grammar Fr1 { token TOP { (.*?) ' - ' (.*) } }`, Inputs: []string{"Engineer - Payments - Remote"}},
	{Src: `grammar Fr2 { token TOP { [.*?] ' - ' (.*) } }`, Inputs: []string{"Engineer - Payments - Remote"}},
	{Src: `grammar Fr3 { token TOP { $<a>=[.*?] ' - ' (.*) } }`, Inputs: []string{"Engineer - Payments - Remote"}},
	{Src: `grammar Fr4 { token TOP { [ a .*? ] b } }`, Inputs: []string{"aaab"}},
	{Src: `grammar Fr5 { token TOP { <x> b }; token x { a .*? } }`, Inputs: []string{"aaab"}},
	{Src: `grammar Fr6 { token TOP { [ a .*? | z ] b } }`, Inputs: []string{"aaab"}},
	{Src: `grammar Fr7 { token TOP { [ a .*? || z ] b } }`, Inputs: []string{"aaab"}},
	{Src: `grammar Fr8 { token TOP { [ a .*? ]? b } }`, Inputs: []string{"aaab"}},
	{Src: `grammar Fr9 { token TOP { [:i a .*? ] b } }`, Inputs: []string{"Aaab"}},
	{Src: `grammar Fr10 { token TOP { [ [ a .*? ] ] b } }`, Inputs: []string{"aaab"}},
	// Word lists: literal text, the longest phrase, as one atom; :i applies,
	// and an empty list matches nothing.
	{Src: `grammar List3 { token TOP { @units } }`, Lists: units, Inputs: []string{"years", "yr", "YEAR", "year", "a.b", "axb"}},
	{Src: `grammar List9 { token TOP { $<k>=@units <.ws> $<j>=[ @units ]+ % ',' } }`, Lists: units, Inputs: []string{"yr wk,a.b", "yr"}},
	{Src: `grammar List4 { token TOP { :i @units } }`, Lists: units, Inputs: []string{"YEARS", "years"}},
	{Src: `grammar List5 { regex TOP { @units s } }`, Lists: units, Inputs: []string{"years", "wks"}},
	{Src: `grammar List6 { token TOP { <unit>+ % ',' }; token unit { @units } }`, Lists: units, Inputs: []string{"yr,wk,years", "yr,,wk"}},
	{Src: `grammar List7 { token TOP { a @empty b } }`, Lists: map[string][]string{"empty": {}}, Inputs: []string{"ab"}},
	{Src: `grammar List8 { token TOP { <title> .* }; token title { @titles } }`,
		Lists:  map[string][]string{"titles": {"software", "software engineer", "senior software engineer"}},
		Inputs: []string{"senior software engineers", "software engineer", "softwar"}},
	// A list beside lookarounds, anchors and :sigspace's <.ws>, whose made
	// value grammar takes from the list alone, matches as Raku's does.
	{Src: `grammar List10 { token TOP { <!before :i wk> @units <!before ':'> } }`, Sub: true, Lists: units,
		Inputs: []string{"yr role", "yr: x", "wk", "years"}},
	{Src: `grammar List11 { rule TOP { <?before \w> @units } }`, Lists: units, Inputs: []string{"yr ", "years  ", " yr"}},
	{Src: `grammar List12 { regex TOP { ^^ $<k>=[ @units >> ] } }`, Sub: true, Lists: units, Inputs: []string{"yr x", "years", "a.bc"}},
	// Roles: composed rules call the grammar's, the grammar's own win, and
	// an extension overrides a composed rule.
	{Src: `role Rl1 { token TOP { <x> <y> }; token y { y } }; grammar Rg1 does Rl1 { token x { x } }`, Inputs: []string{"xy"}},
	{Src: `role Rl2 { token x { r } }; grammar Rg2 does Rl2 { token TOP { <x> }; token x { g } }`, Inputs: []string{"g", "r"}},
	{Src: `role Rl3 { token money { '£' \d+ } }; grammar Rg3 does Rl3 { token TOP { <money> } }; grammar Rg4 is Rg3 { token money { '$' \d+ } }`,
		Inputs: []string{"$5", "£5"}},
	{Src: `role Rl4 { token a { a } }; role Rl5 does Rl4 { token b { b } }; grammar Rg5 does Rl5 { token TOP { <a> <b> } }`, Inputs: []string{"ab"}},
	// Sigspace: in a rule, or after :s, whitespace after a term is <.ws>;
	// at the start of a rule, group or alternative it means nothing; between
	// an atom and its quantifier it's repeated with the atom; after a
	// separator it's part of the separator.
	{Src: `grammar Sig1 { token w { \w }; rule TOP { a b } }`, Inputs: []string{"ab", "a b", "a  b", " a b", "a b "}},
	{Src: `grammar Sig2 { token w { \w }; rule TOP {a b} }`, Inputs: []string{"a b", " a b", "a b "}},
	{Src: `grammar Sig3 { token w { \w }; rule TOP { a+ b } }`, Inputs: []string{"aa b", "a a b", "aab"}},
	{Src: `grammar Sig4 { token w { \w }; rule TOP { a + b } }`, Inputs: []string{"aa b", "a a b", "aab"}},
	{Src: `grammar Sig5 { token w { \w }; rule TOP { a +b } }`, Inputs: []string{"aab", "aa b", "a ab"}},
	{Src: `grammar Sig6 { token w { \w }; rule TOP { <w>+ % "," } }`, Inputs: []string{"x,y", "x , y", "x, y", "x ,y"}},
	// A space before the % comes after the whole repeat, and one after the
	// separator is part of the separator.
	{Src: `grammar SepSpace1 { token w { x }; rule TOP { <w>+ % "," } }`, Sub: true,
		Inputs: []string{"x ", "x, x ", "x , x ", "x, ", "x ;", "x, x ; ", "x,x x,x "}},
	{Src: `grammar SepSpace2 { token w { x }; rule TOP { <w>+% "," } }`, Sub: true,
		Inputs: []string{"x ", "x, x ", "x , x ", "x, ", "x ;", "x, x ; ", "x,x x,x "}},
	{Src: `grammar SepSpace3 { token w { x }; rule TOP { <w>+ %"," } }`, Sub: true,
		Inputs: []string{"x ", "x, x ", "x , x ", "x, ", "x ;", "x, x ; ", "x,x x,x "}},
	{Src: `grammar SepSpace4 { token w { x }; rule TOP { <w>+%"," } }`, Sub: true,
		Inputs: []string{"x ", "x, x ", "x , x ", "x, ", "x ;", "x, x ; ", "x,x x,x "}},
	{Src: `grammar SepSpace5 { token w { x }; rule TOP { <w>+ %% "," } }`, Sub: true,
		Inputs: []string{"x ", "x, x ", "x , x ", "x, ", "x ;", "x, x ; ", "x,x x,x "}},
	{Src: `grammar SepSpace6 { token w { x }; rule TOP { <w>* % "," } }`, Sub: true,
		Inputs: []string{"x ", "x, x ", "x , x ", "x, ", "x ;", "x, x ; ", "x,x x,x "}},
	{Src: `grammar SepSpace7 { token w { x }; rule TOP { <w> ** 1..2 % "," } }`, Sub: true,
		Inputs: []string{"x ", "x, x ", "x , x ", "x, ", "x ;", "x, x ; ", "x,x x,x "}},
	{Src: `grammar SepSpace8 { token w { x }; rule TOP { <w>+ % "," ";" } }`, Sub: true,
		Inputs: []string{"x ", "x, x ", "x , x ", "x, ", "x ;", "x, x ; ", "x,x x,x "}},
	{Src: `grammar SepSpace9 { token w { x }; rule TOP { <w>+% "," ";" } }`, Sub: true,
		Inputs: []string{"x ", "x, x ", "x , x ", "x, ", "x ;", "x, x ; ", "x,x x,x "}},
	{Src: `grammar SepSpace10 { token w { x }; rule TOP { [ <w>+ % "," ]+ } }`, Sub: true,
		Inputs: []string{"x ", "x, x ", "x , x ", "x, ", "x ;", "x, x ; ", "x,x x,x "}},
	{Src: `grammar SepSpace11 { token w { x }; rule TOP { <w>+ % "," | z } }`, Sub: true,
		Inputs: []string{"x ", "x, x ", "x , x ", "x, ", "x ;", "x, x ; ", "x,x x,x "}},
	{Src: `grammar SepSpace12 { token w { x }; rule TOP { <w>+? % "," } }`, Sub: true,
		Inputs: []string{"x ", "x, x ", "x , x ", "x, ", "x ;", "x, x ; ", "x,x x,x "}},
	{Src: `grammar SepSpace13 { token w { x }; rule TOP { <w>+: % "," } }`, Sub: true,
		Inputs: []string{"x ", "x, x ", "x , x ", "x, ", "x ;", "x, x ; ", "x,x x,x "}},
	{Src: `grammar Sig7 { token w { \w }; rule TOP { <w>+ % [ "," ] } }`, Inputs: []string{"x,y", "x , y", "x, y"}},
	{Src: `grammar Sig8 { token w { \w }; rule TOP { <w> + % "," } }`, Inputs: []string{"x , y", "x,y", "x, y"}},
	{Src: `grammar Sig9 { token w { \w }; rule TOP { <w>+ %"," } }`, Inputs: []string{"x , y", "x,y", "x, y"}},
	{Src: `grammar Sig10 { token w { \w }; rule TOP { <w>+ %% "," } }`, Inputs: []string{"x, y,", "x, y, ", "x,y"}},
	{Src: `grammar Sig11 { token w { \w }; rule TOP { [ a | b ] c } }`, Inputs: []string{"a c", "ac", "b c", " a c"}},
	{Src: `grammar Sig12 { token w { \w }; rule TOP { [a|b] c } }`, Inputs: []string{"a c", "ac"}},
	{Src: `grammar Sig13 { token w { \w }; rule TOP { [ a ] } }`, Inputs: []string{"a", "a ", " a"}},
	{Src: `grammar Sig14 { token w { \w }; rule TOP { a | b } }`, Inputs: []string{"a ", "b ", " b", "a", "b"}},
	{Src: `grammar Sig15 { token w { \w }; rule TOP { a| b } }`, Inputs: []string{"a", "a ", "b ", "b"}},
	{Src: `grammar Sig16 { token w { \w }; rule TOP { a || b } }`, Inputs: []string{"a ", "b ", "b"}},
	{Src: `grammar Sig17 { token w { \w }; rule TOP { "x y" } }`, Inputs: []string{"x y", "x  y"}},
	{Src: `grammar Sig18 { token w { \w }; rule TOP { :i a b } }`, Inputs: []string{"A B", "AB"}},
	{Src: `grammar Sig19 { token w { \w }; token TOP { :s a b } }`, Inputs: []string{"a b", "ab", "a b "}},
	{Src: `grammar Sig20 { token w { \w }; token TOP { a :s b c } }`, Inputs: []string{"a b c", "ab c", "a bc", "ab c "}},
	{Src: `grammar Sig21 { token w { \w }; rule TOP { a :!s b c } }`, Inputs: []string{"a bc", "a b c", "ab c"}},
	{Src: `grammar Sig22 { token w { \w }; token TOP { [ :s a b ] c } }`, Inputs: []string{"a bc", "a b c", "a b  c"}},
	{Src: `grammar Sig23 { token w { \w }; rule TOP { ( a ) b } }`, Inputs: []string{"a b", "ab"}},
	{Src: `grammar Sig24 { token w { \w }; rule TOP { ( a b ) c } }`, Inputs: []string{"a b c", "a bc"}},
	{Src: `grammar Sig25 { token w { \w }; rule TOP { $<x>=[ a ] b } }`, Inputs: []string{"a b", "ab"}},
	{Src: `grammar Sig26 { token w { \w }; rule TOP { $<x>=a b } }`, Inputs: []string{"a b", "ab"}},
	{Src: `grammar Sig27 { token w { \w }; rule TOP { $<x>=a + b } }`, Inputs: []string{"a a b"}},
	{Src: `grammar Sig28 { token w { \w }; rule TOP { a # c
 b } }`, Inputs: []string{"a b", "ab"}},
	{Src: `grammar Sig29 { token w { \w }; rule TOP { a? b } }`, Inputs: []string{"b", " b", "a b", "ab"}},
	{Src: `grammar Sig30 { token w { \w }; rule TOP { 1 2 } }`, Inputs: []string{"12", "1 2"}},
	{Src: `grammar Sig31 { token w { \w }; rule TOP { a ** 2 b } }`, Inputs: []string{"aa b", "a a b"}},
	{Src: `grammar Sig32 { token w { \w }; rule TOP { <w> } }`, Inputs: []string{"x", "x ", " x"}},
	{Src: `grammar Sig33 { token w { \w }; rule TOP { <.w> <w> } }`, Inputs: []string{"x y", "xy"}},
	{Src: `grammar Sig34 { token w { \w }; rule TOP { ^ a $ } }`, Inputs: []string{"a", " a", "a "}},
	{Src: `grammar Sig35 { token w { \w }; rule TOP { a <?before b> b } }`, Inputs: []string{"ab", "a b"}},
	{Src: `grammar Sig36 { token w { \w }; rule TOP { [ a b ]+ } }`, Inputs: []string{"a b a b", "a ba b", "a b a b "}},
	{Src: `grammar Sig37 { token w { \w }; rule TOP { <w>* } }`, Inputs: []string{"x y", "xy", ""}},
	{Src: `grammar Sig38 { token w { \w }; rule TOP { <x> }; rule x { a } }`, Inputs: []string{"a", "a ", " a"}},
	{Src: `grammar Sig39 { token w { \w }; rule TOP { <x> b }; token x { a } }`, Inputs: []string{"a b", "ab"}},
	{Src: `grammar Sig40 { token w { \w }; rule TOP { "," b } }`, Inputs: []string{", b", ",b"}},
	{Src: `grammar Sig41 { token w { \w }; rule TOP { <x> <w> }; token x { a }; token ws { '_'* } }`, Inputs: []string{"a_y", "a__y", "a y"}},
	{Src: `grammar Sig42 { token w { \w }; rule TOP { [ <w> ]+ % "," } }`, Inputs: []string{"x, y", "x ,y"}},
	// A run of bare letters is one literal, except where Raku binds to a
	// single letter: before a quantifier, after $<x>=, and as a separator.
	{Src: `grammar Bare1 { token TOP { ab* c } }`, Inputs: []string{"abbbc", "ac", "ababc"}},
	{Src: `grammar Bare2 { token TOP { abc ** 2 } }`, Inputs: []string{"abcc", "abcabc"}},
	{Src: `grammar Bare3 { token TOP { abc ? d } }`, Inputs: []string{"abd", "abcd"}},
	{Src: `grammar Bare4 { token TOP { $<x>=ab c } }`, Inputs: []string{"abc"}},
	{Src: `grammar Bare5 { token TOP { x+ % ab } }`, Inputs: []string{"xaxb", "xabx"}},
	{Src: `grammar Bare6 { rule TOP { ab + c } }`, Inputs: []string{"ab b c", "abb c"}},
	{Src: `grammar Bare7 { token TOP { :i hello <.ws> world } }`, Inputs: []string{"Hello WORLD"}},
	{Src: `grammar Bare8 { token TOP { a1_b2+ } }`, Inputs: []string{"a1_b22", "a1_b2"}},
	// Quoted literals and escapes.
	{Src: `grammar Quote { token TOP { "a\tb" '\'' \- \[ } }`, Inputs: []string{"a\tb'-["}},
	// Capture order, for Caps and Chunks: an alias after its rule's name,
	// whichever sorts first; an empty capture before a longer one at the
	// same place; positional and named captures mixed; captures of a
	// repeat interleaved; and text between captures.
	{Src: `grammar Order1 { token TOP { <A=a> <z=a> }; token a { a } }`, Inputs: []string{"aa"}},
	{Src: `grammar Order2 { token TOP { $<e>=[ <?> ] <w> $<f>=[ <?> ] }; token w { \w+ } }`, Inputs: []string{"ab"}},
	{Src: `grammar Order8 { token TOP { $<z>=[ <?> ] <a> }; token a { \w+ } }`, Inputs: []string{"ab"}},
	{Src: `grammar Order3 { token TOP { (a) $<n>=[b] (c) } }`, Inputs: []string{"abc"}},
	{Src: `grammar Order4 { token TOP { ( <a> ( <a> ) ) 'z' }; token a { a } }`, Inputs: []string{"aaz"}},
	{Src: `grammar Order5 { token TOP { [ <a> | <b> ]+ % ',' }; token a { a }; token b { b } }`, Inputs: []string{"a,b,a"}},
	{Src: `grammar Order6 { token TOP { 'x' <.a> 'y' }; token a { a } }`, Inputs: []string{"xay"}},
	{Src: `grammar Always { token TOP { a <?> b [ <!> c | d ] } }`, Inputs: []string{"abd", "abc"}},
	// Goal matching: '(' ~ ')' X is '(' X ')'. A missing closer fails, and
	// can backtrack into another branch; X is one atom.
	{Src: `grammar Goal1 { token TOP { 'x' '(' ~ ')' <w> 'y'? }; token w { \w+ } }`,
		Inputs: []string{"x(ab)y", "x(ab)", "x(ab", "x(a-b)", "y(ab)"}},
	{Src: `grammar Goal2 { token TOP { [ '(' ~ ')' <w> || '(' \w+ ] }; token w { \w+ } }`, Inputs: []string{"(ab)", "(ab"}},
	{Src: `grammar Goal3 { token TOP { '[' ~ ']' \w+ ',' } }`, Inputs: []string{"[ab],", "[ab,]"}},
	{Src: `grammar Goal4 { rule TOP { '(' ~ ')' <w> }; token w { \w+ } }`, Inputs: []string{"( ab )", "(ab)", "( ab ) "}},
	{Src: `grammar Goal5 { token TOP { <w>* % ',' }; token w { '(' ~ ')' \w+ } }`, Inputs: []string{"(a),(b)", "(a),(b"}},
	{Src: `grammar Goal6 { token TOP { ( '(' ) ~ ( ')' ) ( \w+ ) } }`, Inputs: []string{"(ab)"}},
	{Src: `grammar Goal7 { token TOP { '(' ~ ')' [ <w>+ % ',' ] }; token w { \w+ } }`, Inputs: []string{"(a,b)", "(a,b"}},
	{Src: `grammar Goal8 { regex TOP { '(' ~ ')' .* } }`, Inputs: []string{"(a)b)", "(ab"}},
	// Unicode properties: general categories by short or long name, scripts,
	// binary properties, negated and combined with sets. Under :i a set
	// folds case, and a property or a named class doesn't.
	{Src: `grammar Uni1 { token TOP { <:Lu> <:Letter>+ <:Nd>* } }`, Inputs: []string{"Ab1", "Ж中٣", "ab1", "A"}},
	{Src: `grammar Uni2 { token TOP { [ <:Script<Latin>> | <:Cyrillic> ]+ } }`, Inputs: []string{"aЖé", "a中", "Ⅷ"}},
	{Src: `grammar Uni3 { token TOP { <:!Lu>+ <-:L>* } }`, Inputs: []string{"ab12", "Ab", "a-_"}},
	{Src: `grammar Uni4 { token TOP { <:L + [_]>+ <[a..z] - :Lu>? } }`, Inputs: []string{"a_Ж", "_x", "aB"}},
	{Src: `grammar Uni5 { token TOP { <:Alpha>+ <:White_Space> <:Dash> <:Uppercase_Letter> <:lu> } }`, Inputs: []string{"aⅧ –AB", "a -Ab"}},
	{Src: `grammar Uni6 { token TOP { :i <:Lu> <[A..Z]> <-[A..Z]> <:Lu + [x]> <[a..z] - :Ll> } }`,
		Inputs: []string{"Aa1XA", "aa1XA", "AA1XA", "Aa1xA", "Aa1Xa"}},
	{Src: `grammar Uni7 { token TOP { :i <+upper> <-upper> } }`, Inputs: []string{"Aa", "aa", "AA"}},
	// Conjunctions: every branch matches the same text. In a regex they
	// backtrack until they agree; in a token each takes its first match.
	// & binds tighter than |, and && than ||.
	{Src: `grammar Conj1 { token TOP { [ \w+ & <[a..c]>+ ] } }`, Inputs: []string{"abc", "abcd"}},
	{Src: `grammar Conj2 { regex TOP { [ \w+ && ab ] c } }`, Inputs: []string{"abc", "abd"}},
	{Src: `grammar Conj3 { token TOP { [ \w+ && ab ] c } }`, Inputs: []string{"abc"}},
	{Src: `grammar Conj4 { token TOP { <x=w> & <y=w> }; token w { \w+ } }`, Inputs: []string{"ab"}},
	{Src: `grammar Conj5 { token TOP { a & a | b } }`, Inputs: []string{"a", "b"}},
	{Src: `grammar Conj6 { token TOP { a && b || c } }`, Inputs: []string{"c", "a"}},
	{Src: `grammar Conj7 { token TOP { [ ab & a ] } }`, Sub: true, Inputs: []string{"ab"}},
	{Src: `grammar Conj8 { token TOP { (\w) (\w) & (..) } }`, Inputs: []string{"ab"}},
	{Src: `grammar Conj9 { token TOP { & a & . && \w } }`, Inputs: []string{"a", "b"}},
	{Src: `grammar Conj10 { regex TOP { [ <:Lu> \S* ]+ % ' ' & [ \w+ ]+ % ' ' } }`, Inputs: []string{"Senior Engineer", "Senior engineer", "Senior C++"}},
	// Multiple inheritance: rules are looked up in C3 order, as Raku's
	// classes are, so in a diamond the right-hand parent's override beats
	// the shared base, though the left-hand parent comes first.
	{Src: `grammar MiA1 { token x { a }; token y { a } }
	grammar MiB1 { token x { b }; token z { b } }
	grammar MiC1 is MiA1 is MiB1 { token TOP { <x> <y> <z> } }`, Inputs: []string{"aab", "bab"}},
	{Src: `grammar MiA2 { token x { a }; token y { a } }
	grammar MiB2 { token x { b }; token z { b } }
	grammar MiD2 is MiB2 is MiA2 { token TOP { <x> <y> <z> } }`, Inputs: []string{"bab", "aab"}},
	{Src: `grammar MiBase3 { token w { base }; token v { base }; token TOP { <w> <v> } }
	grammar MiL3 is MiBase3 { token v { l } }
	grammar MiR3 is MiBase3 { token w { r } }
	grammar MiBottom3 is MiL3 is MiR3 { }`, Inputs: []string{"rl", "basel", "basebase", "rbase"}},
	{Src: `grammar MiP4 { token TOP { <a> <b> }; token a { x }; token b { p } }
	role MiRole4 { token b { r } }
	grammar MiQ4 { token b { q } }
	grammar MiS4 is MiP4 is MiQ4 does MiRole4 { token a { y } }`, Inputs: []string{"yr", "yq", "xr", "yp"}},
	// Text is read in NFC, so a letter and a combining accent are one
	// character, as in Raku: positions count it once, . takes it whole, and
	// composed and decomposed spellings match each other, on either side.
	{Src: `grammar Nfc1 { token TOP { 'Café' \s+ <w> }; token w { \w+ } }`, Inputs: []string{"Cafe\u0301 ok", "Caf\u00e9 ok"}},
	{Src: `grammar Nfc2 { token TOP { . . $<rest>=[ \w+ ] } }`, Inputs: []string{"e\u0301xyz", "\u00e9xyz"}},
	{Src: "grammar Nfc3 { token TOP { 'Cafe\u0301' } }", Inputs: []string{"Caf\u00e9", "Cafe\u0301"}},
	{Src: `grammar Nfc4 { token TOP { <[a..z é]>+ } }`, Inputs: []string{"re\u0301sume\u0301", "r\u00e9sum\u00e9"}},
	// : after an atom: never backtrack into it, as a token wouldn't. Raku
	// reads ': b', with a space, as : then b, and :b as an adverb.
	{Src: `grammar Colon1 { regex TOP { [ a | ab ]: b } }`, Inputs: []string{"abb", "ab"}},
	{Src: `grammar Colon2 { regex TOP { \w+: b } }`, Inputs: []string{"aab"}},
	{Src: `grammar Colon3 { regex TOP { <w>: c }; regex w { a+ } }`, Inputs: []string{"aac"}},
	{Src: `grammar Colon4 { regex TOP { <w>: b }; regex w { a+ b? } }`, Inputs: []string{"aab"}},
	{Src: `grammar Colon5 { regex TOP { <w> b }; regex w { a+ b? } }`, Inputs: []string{"aab"}},
	{Src: `grammar Colon6 { regex TOP { [ a | ab ] : b } }`, Inputs: []string{"abb", "ab"}},
	{Src: `grammar Colon7 { regex TOP { (a+): $<rest>=[ a* ]: a } }`, Inputs: []string{"aaa"}},
	{Src: `grammar Colon8 { regex TOP { a :i B } }`, Inputs: []string{"ab", "aB"}},
	// proto and :sym<…>: a call to the proto tries every variant the
	// grammar can see, extensions' and roles' included, and keeps the
	// longest, committing to it, even in a regex. Its match is the
	// variant's, and <sym> matches the variant's name.
	{Src: `grammar Proto1 {
	    token TOP { <period> }
	    proto token period {*}
	    token period:sym<annum> { :i 'per annum' }
	    token period:sym<hour>  { :i 'per ' <sym> }
	    token period:sym<per>   { :i per }
	}`, Inputs: []string{"per annum", "Per Hour", "per", "per week"}},
	{Src: `grammar Proto2 {
	    token TOP { <period> }
	    proto token period {*}
	    token period:sym<annum> { :i 'per annum' }
	    token period:sym<hour>  { :i 'per hour' }
	}
	grammar Proto2UK is Proto2 { token period:sym<pw> { :i pw }; token period:sym<hour> { :i ph } }`,
		Inputs: []string{"pw", "ph", "per hour", "per annum"}},
	{Src: `grammar Proto3 { token TOP { <period> }; proto token period {*}; token period:sym<annum> { 'per annum' } }
	role Proto3Weekly { token period:sym<week> { 'per week' } }
	grammar Proto3W is Proto3 does Proto3Weekly { }`, Inputs: []string{"per week", "per annum"}},
	{Src: `grammar Proto4 { token TOP { <x> }; proto token x {*}; token x:sym<b> { ab }; token x:sym<a> { a. } }`, Inputs: []string{"ab", "ac"}},
	{Src: `grammar Proto4b { token TOP { <x> }; proto token x {*}; token x:sym<a> { a $<second>=[ . ] }; token x:sym<b> { $<first>=[ a ] b } }`, Inputs: []string{"ab", "ac"}},
	{Src: `grammar Proto6 { regex TOP { <x> b }; proto regex x {*}; regex x:sym<long> { ab }; regex x:sym<short> { a } }`, Inputs: []string{"ab", "abb"}},
	// But the variant it chose, if it's a regex, can match another way.
	{Src: `grammar Proto6b { regex TOP { <x> b <y>? }; proto token x {*}; regex x:sym<long> { \w+ }; regex x:sym<short> { a }; token y { . } }`, Inputs: []string{"ab", "abb", "abab", "a", "b"}},
	{Src: `grammar Proto6c { regex TOP { <x>+ c }; proto regex x {*}; regex x:sym<n> { <d>+ }; token x:sym<c> { c+ }; token d { \d | c } }`, Inputs: []string{"12c", "1c2cc", "ccc", "c"}},
	{Src: `grammar Proto6d { token TOP { <x> b }; proto regex x {*}; regex x:sym<a> { \w+ } }`, Inputs: []string{"ab"}},
	{Src: `grammar Proto6e { regex TOP { :my $*P = 'b'; <x> $*P }; proto regex x {*}; regex x:sym<a> { [ :my $*P = 'c'; \w ]+ } }`, Inputs: []string{"abb", "acc"}},
	{Src: `grammar Proto7 { token TOP { <op>+ }; proto token op {*}; token op:sym<+> { <sym> }; token op:sym«->» { <sym> } }`, Inputs: []string{"+->", "-+", "+-"}},
	{Src: `grammar Proto8 { token TOP { <unit>+ % ', ' }; proto token unit {*}; token unit:sym<year> { <sym> s? }; token unit:sym<week> { <sym> } }`, Inputs: []string{"years, week, year", "weeks"}},
	// <@list>: each entry a regex, the longest winning and the call
	// committing to it, even in a regex. Entries see the grammar's rules,
	// and :i, but not a rule's spaces, and their captures aren't kept.
	{Src: `grammar Pat1 { token TOP { <@r> } }`, Patterns: map[string][]string{"r": {"a", "ab", "a+"}}, Inputs: []string{"ab", "aaa", "b"}},
	{Src: `grammar Pat2 { regex TOP { <@o> b } }`, Patterns: map[string][]string{"o": {"a", "ab"}}, Inputs: []string{"ab", "abb"}},
	{Src: `grammar Pat3 { token TOP { :i <@ci> } }`, Patterns: map[string][]string{"ci": {"perannum", "'per hour'"}}, Inputs: []string{"PERANNUM", "Per Hour"}},
	{Src: `grammar Pat4 { token TOP { <@calls> }; token w { \w } }`, Patterns: map[string][]string{"calls": {"<w>x", "<alpha>+"}}, Inputs: []string{"qx", "abc"}},
	{Src: `grammar Pat5 { token TOP { <@caps> \s* (\w) } }`, Patterns: map[string][]string{"caps": {`$<n>=[\d+]k`, `(\d+)m`}}, Inputs: []string{"45k x", "7m y"}},
	{Src: `grammar Pat6 { token TOP { x <@empty>? y } }`, Patterns: map[string][]string{"empty": {}}, Inputs: []string{"xy"}},
	{Src: `grammar Pat7 { rule TOP { <@sp> } }`, Patterns: map[string][]string{"sp": {"per annum"}}, Inputs: []string{"perannum", "per annum"}},
	{Src: `grammar Pat8 { token TOP { <@r>+ % ',' } }`, Patterns: map[string][]string{"r": {`\d+`, `<[a..c]>+`, `'x y'`}}, Inputs: []string{"12,ab,x y", "12,d"}},
	// Backreferences: $<name> and $0 match the text the capture last
	// matched, exactly, even under :i, and fail if it hasn't matched.
	{Src: `grammar Back1 { token TOP { $<q>=<['"]> \w+ $<q> } }`, Inputs: []string{"'ab'", `"ab"`, `'ab"`}},
	{Src: `grammar Back2 { token TOP { (\d) \- $0 } }`, Inputs: []string{"3-3", "3-4"}},
	{Src: `grammar Back3 { token TOP { [ $<x>=[a] ]? $<x> c } }`, Inputs: []string{"c", "aac"}},
	{Src: `grammar Back4 { token TOP { [ $<x>=[\w] ]+ % \- \s $<x> } }`, Inputs: []string{"a-b a b", "a-b ab", "a-b b"}},
	{Src: `grammar Back5 { token TOP { :i $<q>=[\w+] \s $<q> } }`, Inputs: []string{"ab AB", "ab ab"}},
	{Src: `grammar Back6 { token TOP { \d+ $<s>=<[,.]> \d ** 3 \s* \- \s* \d+ $<s> \d ** 3 } }`, Inputs: []string{"45,000 - 55,000", "45,000 - 55.000"}},
	{Src: `grammar Back7 { token TOP { <a> $<a> }; token a { x } }`, Inputs: []string{"xx", "xy"}},
	{Src: `grammar Back8 { token TOP { [ $<q>=[a] b $<q> ]+ } }`, Inputs: []string{"abaaba", "abaabb"}},
	{Src: `grammar Back9 { token TOP { $<q>=[a] $<r>=$<q> } }`, Inputs: []string{"aa"}},
	{Src: `grammar Back10 { regex TOP { $<x>=[a+] $<x> } }`, Inputs: []string{"aaaa", "aaa"}},
	{Src: `grammar Back11 { token TOP { $<q>=[\w] $<q>+ } }`, Inputs: []string{"aaa", "ab"}},
	// Spaces before a capture's = are allowed; in a rule, the space after a
	// backreference is significant, as after any atom.
	{Src: `grammar Back12 { token TOP { $<x> = [ a ] b $<y>= c } }`, Inputs: []string{"abc"}},
	{Src: `grammar Back13 { rule TOP { $<q>=[a] $<q> b } }`, Inputs: []string{"a a b", "a ab", "aa b"}},
	{Src: `grammar Order7 { token TOP { <a> ' '? <b>+ (x) <c=a> $<n>=[ \d+ ] <.a>? '-' <d=.b> }; token a { a }; token b { b } }`,
		Inputs: []string{"a bbxa12a-b", "abxa1-b"}},
	// Code assertions: in a token, a check that fails fails the match; in
	// a regex, it backtracks into what came before.
	{Src: `grammar Code1 { token TOP { <min=num> '-' <max=num> <?{ ordered($/) }> }; token num { \d+ } }`,
		Sub: true, Inputs: []string{"5-12", "12-5", "5-5"},
		Raku:  `sub ordered($/) { +$<min> <= +$<max> }`,
		Reads: map[string][]string{"ordered": {"min", "max"}},
		Checks: map[string]func(*scalar.SV) bool{"ordered": func(m *scalar.SV) bool {
			return m.At("min.~").Int() <= m.At("max.~").Int()
		}}},
	{Src: `grammar Code2 { regex TOP { <min=num> '-' <max=num> <?{ hourly($/) }> }; regex num { \d+ } }`,
		Sub: true, Inputs: []string{"5-1234", "5-50", "5-"},
		Raku:  `sub hourly($/) { +$<max> <= 100 }`,
		Reads: map[string][]string{"hourly": {"max"}},
		Checks: map[string]func(*scalar.SV) bool{"hourly": func(m *scalar.SV) bool {
			return m.At("max.~").Int() <= 100
		}}},
	{Src: `grammar Code3 { token TOP { <word> <!{ stop($/) }> }; token word { \w+ } }`,
		Inputs: []string{"the", "nurse", "and"},
		Raku:   `sub stop($/) { ~$<word> eq any <the a an and> }`,
		Reads:  map[string][]string{"stop": {"word"}},
		Checks: map[string]func(*scalar.SV) bool{"stop": func(m *scalar.SV) bool {
			return slices.Contains([]string{"the", "a", "an", "and"}, m.At("word.~").Str())
		}}},
	// A captured rule's made value is there, from its action.
	{Src: `grammar Code4 { token TOP { <amount> <?{ big($/) }> }; token amount { <num> $<k>=[ k ]? }; token num { \d+ } }`,
		Inputs: []string{"45k", "450k", "99999"},
		Raku: `sub big($/) { $<amount>.made < 100_000 }
		       $*ACTS = class { method amount($/) { make +$<num> * ($<k> ?? 1000 !! 1) } };`,
		Reads: map[string][]string{"big": {"amount"}},
		Checks: map[string]func(*scalar.SV) bool{"big": func(m *scalar.SV) bool {
			return m.At("amount.made").Int() < 100_000
		}},
		Acts: map[string]func(*scalar.SV) any{"amount": func(m *scalar.SV) any {
			n := m.At("num.~").Int()
			if m.At("k").Defined() {
				n *= 1000
			}
			return n
		}}},
	// Inside ( ... ), $/ is the group's match.
	{Src: `grammar Code5 { regex TOP { ( \d+ <?{ even($/) }> ) } }`,
		Sub: true, Inputs: []string{"123", "7", "1234"},
		Raku:  `sub even($/) { +$/ %% 2 }`,
		Reads: map[string][]string{"even": {}},
		Checks: map[string]func(*scalar.SV) bool{"even": func(m *scalar.SV) bool {
			return m.At("~").Int()%2 == 0
		}}},
	// A quantified capture is an array, of the captures so far.
	{Src: `grammar Code6 { token TOP { [ <d=digit> <?{ rising($/) }> ]+ } }`,
		Sub: true, Inputs: []string{"1234", "1324", "21"},
		Raku:  `sub rising($/) { [<] $<d>.map(+*) }`,
		Reads: map[string][]string{"rising": {"d"}},
		Checks: map[string]func(*scalar.SV) bool{"rising": func(m *scalar.SV) bool {
			ds := m.At("d").AV().Items()
			for i := 1; i < len(ds); i++ {
				if ds[i-1].At("~").Int() >= ds[i].At("~").Int() {
					return false
				}
			}
			return true
		}}},
	// At a rule's start, the match so far is empty, where the rule starts.
	{Src: `grammar Code7 { token TOP { <x>+ }; token x { <?{ empty($/) }> \w } }`,
		Inputs: []string{"ab", ""},
		Raku:   `sub empty($/) { ~$/ eq '' && $/.from == $/.to }`,
		Reads:  map[string][]string{"empty": {}},
		Checks: map[string]func(*scalar.SV) bool{"empty": func(m *scalar.SV) bool {
			return m.At("~").Str() == "" && m.At("from").Int() == m.At("to").Int()
		}}},
	// An action that reads a capture that isn't there doesn't add it.
	{Src: `grammar ActReads { token TOP { <min=money> [ '-' <max=money> ]? }; token money { '£' <num> <k>? }; token num { \d+ }; token k { k } }`,
		Inputs: []string{"£1", "£1k", "£1-£2k", "£1-"},
		Raku: `$*ACTS = class {
		    method TOP($/) { make $<max><num><x>.defined };
		    method money($/) { make $<k><x>.defined || $<nope><x>.defined };
		};`,
		Acts: map[string]func(*scalar.SV) any{
			"TOP":   func(m *scalar.SV) any { return m.At("max.num.x").Defined() },
			"money": func(m *scalar.SV) any { return m.At("k.x").Defined() || m.Get("nope").HV().Get("x").Defined() },
		}},
	// In a rule, the space after an assertion matches whitespace, as after
	// any atom; a proto's variant, a conjunction's branch and a
	// backreference beside one see what Raku's do.
	{Src: `grammar Code9 { rule TOP { <n=num> <?{ small($/) }> hours }; token num { \d+ } }`,
		Inputs: []string{"40 hours", "40hours", "60 hours"},
		Raku:   `sub small($/) { +$<n> <= 50 }`,
		Reads:  map[string][]string{"small": {"n"}},
		Checks: map[string]func(*scalar.SV) bool{"small": func(m *scalar.SV) bool { return m.At("n.~").Int() <= 50 }}},
	{Src: `grammar Code10 { token TOP { <p> }; proto token p {*}; token p:sym<n> { <n=num> <?{ small($/) }> }; token p:sym<w> { \w+ }; token num { \d+ } }`,
		Inputs: []string{"40", "60"},
		Raku:   `sub small($/) { +$<n> <= 50 }`,
		Reads:  map[string][]string{"small": {"n"}},
		Checks: map[string]func(*scalar.SV) bool{"small": func(m *scalar.SV) bool { return m.At("n.~").Int() <= 50 }}},
	{Src: `grammar Code11 { regex TOP { [ \w+ <?{ odd($/) }> ] && [ a .* ] } }`,
		Sub: true, Inputs: []string{"abcd", "abc"},
		Raku:  `sub odd($/) { +$/.chars % 2 == 1 }`,
		Reads: map[string][]string{"odd": {}},
		Checks: map[string]func(*scalar.SV) bool{"odd": func(m *scalar.SV) bool {
			return len([]rune(m.At("~").Str()))%2 == 1
		}}},
	{Src: `grammar Code12 { token TOP { $<a>=[\w] <?{ same($/) }> $<a> } }`,
		Inputs: []string{"xx", "yy"},
		Raku:   `sub same($/) { ~$<a> eq 'x' }`,
		Reads:  map[string][]string{"same": {"a"}},
		Checks: map[string]func(*scalar.SV) bool{"same": func(m *scalar.SV) bool { return m.At("a.~").Str() == "x" }}},
	// Inside a lookaround, from where it is, with its own captures and
	// none of the rule's.
	{Src: `grammar Code8 { token TOP { <a=alpha> <?before <d=digit> <?{ five($/) }> > \d } }`,
		Inputs: []string{"x5", "x6"},
		Raku:   `sub five($/) { $/.from == 1 && ~$<d> eq '5' && !$<a> }`,
		Reads:  map[string][]string{"five": {"d", "a"}},
		Checks: map[string]func(*scalar.SV) bool{"five": func(m *scalar.SV) bool {
			return m.At("from").Int() == 1 && m.At("d.~").Str() == "5" && !m.At("a").Defined()
		}}},
	// # is a character inside a class, not a comment, even with spaces
	// around it: C# is a skill.
	{Src: `grammar HashInClass {
	    token TOP { <:L>+ <[+#]>+ | <[ a # b ]> }
	}`, Sub: true, Inputs: []string{"C#", "C++", "F#!", "#", "b", "x"}},
	// What the reference's "Writing a grammar" says of each piece of
	// syntax (roadmap 2026-0040).
	{Src: `grammar RefClasses {
	    token TOP { [ <d> | <h> | <v> | <notd> ]* }
	    token d { \d+ }
	    token h { \h+ }
	    token v { \v+ }
	    token notd { \D }
	}`, Inputs: []string{"12 \t\n٣é_", "a1\u00a0b"}},
	{Src: `grammar RefDot { token TOP { a . b \N+ } }`, Inputs: []string{"a\nbcd", "a\nbc\nd"}},
	{Src: `grammar RefSets { token TOP { <vowelless> <alphaDash>+ } ; token vowelless { <[a..z] - [aeiou]> } ; token alphaDash { <+alpha +[-]> } }`,
		Inputs: []string{"bé-_a", "ab", "b1"}},
	{Src: `grammar RefProps { token TOP { [ <up> | <dash> | <cur> | <cyr> | <lat> | <under> | <other> ]* }
	    token up { <:Lu> }
	    token dash { <:Pd> }
	    token cur { <:Sc> }
	    token cyr { <:Script<Cyrillic>> }
	    token lat { <:Latin> }
	    token under { <:L + [_]> }
	    token other { <:!Lu> }
	}`, Inputs: []string{"ÉЖжa–£_1", "Aa- ,"}},
	{Src: `grammar RefPropNames { token TOP { <:Uppercase_Letter> <:Letter> <:Nd> <-:Lu> <[a..z] - :Lu> } }`, Inputs: []string{"Aa1bc", "Aa1Bc"}},
	{Src: `grammar RefFoldSet { token TOP { :i <[A..Z]> } }`, Inputs: []string{"a", "A"}},
	{Src: `grammar RefFoldProp { token TOP { :i <:Lu> } }`, Inputs: []string{"a", "A"}},
	{Src: `grammar RefFoldNamed { token TOP { :i <+upper> } }`, Inputs: []string{"a", "A"}},
	{Src: `grammar RefConjBack { regex TOP { [ \w+ && ab ] c } }`, Inputs: []string{"abc", "abd"}},
	{Src: `grammar RefConjToken { token TOP { [ \w+ && ab ] c } }`, Inputs: []string{"abc"}},
	{Src: `grammar RefConjNever { token TOP { <w> & <!stop> } ; token w { \w+ } ; token stop { the >> } }`, Inputs: []string{"cat", "the"}},
	{Src: `grammar RefStopword { token TOP { <!stop> <w> } ; token w { \w+ } ; token stop { the >> } }`, Inputs: []string{"cat", "the", "then"}},
	{Src: `grammar RefBinds { token TOP { a | <[ab]> & b } }`, Inputs: []string{"a", "b"}},
	{Src: `grammar RefKeep { regex TOP { [ a | ab ]: b } }`, Inputs: []string{"ab", "abb"}},
	{Src: `grammar RefFrom2 { token TOP { x ** 2..* y ** 3 } }`, Inputs: []string{"xxxxyyy", "xyyy", "xxyy"}},
	{Src: `grammar RefSpaceStart { rule TOP { [ a | b ] c } }`, Inputs: []string{"a c", " a c", "a c ", "ac"}},
	{Src: `grammar RefSpaceEach { rule TOP { a + b } }`, Inputs: []string{"a a b", "a b", "aab"}},
	{Src: `grammar RefSpaceSep { rule TOP { <skill>+ % ',' } ; token skill { \w } }`, Inputs: []string{"x, y", "x , y", "x,y"}},
	{Src: `grammar RefSpaceSepBoth { rule TOP { <skill> + % ',' } ; token skill { \w } }`, Inputs: []string{"x, y", "x , y", "x,y"}},
	{Src: `grammar RefSpaceQuoted { rule TOP { 'a b' } }`, Inputs: []string{"a b", "a  b"}},
	{Src: `grammar RefSpaceAnchor { rule TOP { ^ a } }`, Inputs: []string{" a", "a"}},
	{Src: `grammar RefOwnSpace { rule TOP { a b } ; token ws { [ \s | '/*' .*? '*/' ]* } }`, Inputs: []string{"a /* x */ b", "ab"}},
	{Src: `grammar RefSpaceOn { token TOP { a [ :s b c ] d } }`, Inputs: []string{"ab c d", "a b cd"}},
	{Src: `grammar RefSpaceOff { rule TOP { a [ :!s b c ] d } }`, Inputs: []string{"a bc d", "a b c d"}},
	{Src: `grammar RefNamedGroup { token TOP { $<title>=[ $<level>=[ Snr ] \s+ \w+ ] } }`, Inputs: []string{"Snr Dev"}},
	{Src: `grammar RefNamedParens { token TOP { $<title>=( $<level>=[ Snr ] \s+ \w+ ) } }`, Inputs: []string{"Snr Dev"}},
	{Src: `grammar RefNamedOpt { token TOP { a $<k>=[ b ]? [ $<l>=[ c ] ]? } }`, Inputs: []string{"a", "abc"}},
	{Src: `grammar RefNamedLists { token TOP { $<k>=( a )* $<l>=<b>? $<m>=<b>**2 } ; token b { b } }`, Inputs: []string{"aabbb", "a"}},
	{Src: `grammar RefSymCase { token TOP { :i <p> } ; proto token p {*} ; token p:sym<year> { :i <sym> } }`, Inputs: []string{"year", "YEAR"}},
	{Src: `role RefRoleA { token x { a } } ; role RefRoleB { token x { b } }
	grammar RefTwoRoles does RefRoleA does RefRoleB { token TOP { <x> } ; token x { c } }`, Inputs: []string{"a", "b", "c"}},
	{Src: `grammar RefBase { token TOP { <x> } ; token x { b } } ; grammar RefL is RefBase { }
	grammar RefR is RefBase { token x { r } } ; grammar RefDiamond is RefL is RefR { }`, Inputs: []string{"b", "r"}},
	{Src: `grammar RefQuote { token TOP { $<q>=<['"]> \w+ $<q> } }`, Inputs: []string{`"a"`, `"a'`}},
	{Src: `grammar RefBuiltins { token TOP { <alpha> <digit> <alnum> <upper> <lower> <space> <punct> } }`, Inputs: []string{"_1aBc !", "a1aBc x"}},
	{Src: `grammar RefBoundary { regex TOP { .*? <!after \d> <n> .* } ; token n { \d+ <!{ big($/) }> ' hours' } }`,
		Inputs: []string{"up to 224 hours", "up to 24 hours"}, Raku: `sub big($/) { +$/ > 80 }`,
		Checks: map[string]func(*scalar.SV) bool{"big": func(m *scalar.SV) bool { return m.At("~").Int() > 80 }}},
	{Src: `grammar RefNoBoundary { regex TOP { .*? <n> .* } ; token n { \d+ <!{ big($/) }> ' hours' } }`,
		Inputs: []string{"up to 224 hours"}, Raku: `sub big($/) { +$/ > 80 }`,
		Checks: map[string]func(*scalar.SV) bool{"big": func(m *scalar.SV) bool { return m.At("~").Int() > 80 }}},

	// What the sweep of Raku's syntax found that grammar did differently before
	// v0.17.0: see docs/changes/2027-0003-every-pair-of-raku-syntax.md.
	{Src: `grammar SweepCountFrom { token TOP { a ** ^3 b ** 1^..3 c ** 1..^3 d ** 1^..^3 e ** 0x2 } }`, Inputs: []string{"aabbccddee", "bbcddee", "abbbcddee", "aaabbcddee"}},
	{Src: `grammar SweepNumberedAdverbs { token TOP { :i(0) a :0i b :1i c :i(1) d } }`, Inputs: []string{"abCD", "abcd", "Abcd", "aBcd"}},
	{Src: `grammar SweepLeadingInside { token TOP { [ | a | b ] [ || a || b ] [ & \w & a ] [ && \w && b ] [ a || | b | c ] } }`, Inputs: []string{"abaac", "babab", "aaaba", "aaab"}},
	{Src: `grammar SweepBlockSpace { rule TOP { a {} b } }`, Inputs: []string{"ab", "a b"}},
	{Src: `grammar SweepBlockSpaceSep { rule TOP { a+ % {} b } }`, Inputs: []string{"a", "ab"}},
	{Src: "grammar SweepEmbeddedComment { token TOP { a #`( not [ here ) b #`[[ nor ] here ]] c } }", Inputs: []string{"abc"}},
	{Src: `grammar SweepRangeFromHyphen { token TOP { <[\-..a]>+ } }`, Inputs: []string{"-a", "-", "A", "b"}},
	{Src: `grammar AndNoSpace { token TOP { \w &&'a' \w &&"b" \w &&( c ) \w &&[ d ] } }`, Inputs: []string{"abcd", "abcx", "bbcd"}},
	{Src: `grammar AndNoSpaceMore { token TOP { \w &&\d \w &&@ab \w &&<[b]> \w &<[c]> \w &. } }`, Inputs: []string{"1abcd", "aabcd", "1bbcd", "1aacd"}, Lists: map[string][]string{"ab": {"a", "ab"}}},
	{Src: `grammar FrugalKeepsNamed { token TOP { [ $<x>=[ a || ab ] ]+? c } }`, Inputs: []string{"abc", "ac", "aac"}},
	{Src: `grammar FrugalWithMyA { token TOP { [ :my $v = 'x'; a || ab ]+? c }; regex r { a || ab } }`, Inputs: []string{"abc", "aac", "ac", "aBc"}},
	{Src: `grammar FrugalWithMyB { token TOP { [ :my $v = 'x'; [ a || ab ] ]+? c }; regex r { a || ab } }`, Inputs: []string{"abc", "aac", "ac", "aBc"}},
	{Src: `grammar FrugalWithMyC { token TOP { [ :my $v = 'x'; a || ab ]+! c }; regex r { a || ab } }`, Inputs: []string{"abc", "aac", "ac", "aBc"}},
	{Src: `grammar FrugalWithMyD { token TOP { [ [ a || ab ] :my $v = 'x'; ]+? c }; regex r { a || ab } }`, Inputs: []string{"abc", "aac", "ac", "aBc"}},
	{Src: `grammar FrugalWithMyE { token TOP { :my $v; [ a || ab ]+? c }; regex r { a || ab } }`, Inputs: []string{"abc", "aac", "ac", "aBc"}},
	{Src: `grammar FrugalWithMyF { token TOP { [ :my $v = 'x'; <r> ]+? c }; regex r { a || ab } }`, Inputs: []string{"abc", "aac", "ac", "aBc"}},
	{Src: `grammar FrugalWithMyG { token TOP { [ :my $v = 'x'; a || ab ]?? c }; regex r { a || ab } }`, Inputs: []string{"abc", "aac", "ac", "aBc"}},
	{Src: `grammar FrugalWithMyH { token TOP { [ a || :my $v = 'x'; ab ]+? c }; regex r { a || ab } }`, Inputs: []string{"abc", "aac", "ac", "aBc"}},
	{Src: `grammar FrugalWithMyI { token TOP { [ :i a || ab ]+? c }; regex r { a || ab } }`, Inputs: []string{"abc", "aac", "ac", "aBc"}},
	{Src: `grammar FrugalWithMyJ { token TOP { [ a || :i ab ]+? c }; regex r { a || ab } }`, Inputs: []string{"abc", "aac", "ac", "aBc"}},
	{Src: `grammar FrugalWithMyK { token TOP { $<x>=[ :my $v = 'x'; a || ab ]+? c }; regex r { a || ab } }`, Inputs: []string{"abc", "aac", "ac", "aBc"}},
	{Src: `grammar FrugalWithMyL { token TOP { ( :my $v = 'x'; a || ab )+? c }; regex r { a || ab } }`, Inputs: []string{"abc", "aac", "ac", "aBc"}},
	{Src: `grammar FrugalWithMyM { token TOP { ( a || ab )+? c }; regex r { a || ab } }`, Inputs: []string{"abc", "aac", "ac", "aBc"}},
	{Src: `grammar FrugalWithMyN { token TOP { [ :my $v = 'x'; a | ab b ]+? c }; regex r { a || ab } }`, Inputs: []string{"abc", "aac", "ac", "aBc"}},
	{Src: `grammar EmptyThenSepA { token TOP { [ a?? ] ** 0..2 % ',' b }; regex d { a?? } }`, Inputs: []string{",b", "a,b", ",,b", "b", "a", "aa", "a,a", ",a,b"}},
	{Src: `grammar EmptyThenSepB { token TOP { [ a?? ]* % ',' b }; regex d { a?? } }`, Inputs: []string{",b", "a,b", ",,b", "b", "a", "aa", "a,a", ",a,b"}},
	{Src: `grammar EmptyThenSepC { token TOP { [ <d>?? ]* % a }; regex d { a?? } }`, Inputs: []string{",b", "a,b", ",,b", "b", "a", "aa", "a,a", ",a,b"}},
	{Src: `grammar EmptyThenSepD { token TOP { [ a*? % a ] ** 0..2 % ',' b }; regex d { a?? } }`, Inputs: []string{",b", "a,b", ",,b", "b", "a", "aa", "a,a", ",a,b"}},
	{Src: `grammar EmptyThenSepE { token TOP { [ a? ]* % ',' b }; regex d { a?? } }`, Inputs: []string{",b", "a,b", ",,b", "b", "a", "aa", "a,a", ",a,b"}},
	{Src: `grammar EmptyThenSepF { token TOP { [ <d> ]* % ',' b }; regex d { a?? } }`, Inputs: []string{",b", "a,b", ",,b", "b", "a", "aa", "a,a", ",a,b"}},
	{Src: `grammar EmptyThenSepG { token TOP { [ a?? ]+ % ',' }; regex d { a?? } }`, Inputs: []string{",b", "a,b", ",,b", "b", "a", "aa", "a,a", ",a,b"}},
	{Src: `grammar EmptyThenSepH { token TOP { <d>+ % ',' b }; regex d { a?? } }`, Inputs: []string{",b", "a,b", ",,b", "b", "a", "aa", "a,a", ",a,b"}},
	{Src: `grammar EmptyThenSepI { token TOP { [ a?? ] ** 0..3 % [ ',' | '' ] b }; regex d { a?? } }`, Inputs: []string{",b", "a,b", ",,b", "b", "a", "aa", "a,a", ",a,b"}},
	{Src: "grammar KeptInsideAA { token TOP { [ [ a || ab ] ]+? c }; regex r { a || ab } }", Inputs: []string{"abc", "aac", "ac", "abbc", "aabc", "a,abc", "abab"}},
	{Src: "grammar KeptInsideAB { token TOP { [ [ a | ab ] ]+! b }; regex r { a || ab } }", Inputs: []string{"abc", "aac", "ac", "abbc", "aabc", "a,abc", "abab"}},
	{Src: "grammar KeptInsideAC { token TOP { [ [ a || ab ] || b b ]+? c }; regex r { a || ab } }", Inputs: []string{"abc", "aac", "ac", "abbc", "aabc", "a,abc", "abab"}},
	{Src: "grammar KeptInsideAD { token TOP { [ b b || [ a || ab ] ]+? c }; regex r { a || ab } }", Inputs: []string{"abc", "aac", "ac", "abbc", "aabc", "a,abc", "abab"}},
	{Src: "grammar KeptInsideAE { token TOP { [ b b | [ a || ab ] ]+? c }; regex r { a || ab } }", Inputs: []string{"abc", "aac", "ac", "abbc", "aabc", "a,abc", "abab"}},
	{Src: "grammar KeptInsideAF { token TOP { [ [ [ a || ab ] ] ]+? c }; regex r { a || ab } }", Inputs: []string{"abc", "aac", "ac", "abbc", "aabc", "a,abc", "abab"}},
	{Src: "grammar KeptInsideAG { token TOP { [ | [ a || ab ] ]+? c }; regex r { a || ab } }", Inputs: []string{"abc", "aac", "ac", "abbc", "aabc", "a,abc", "abab"}},
	{Src: "grammar KeptInsideAH { token TOP { [ || [ a || ab ] ]+? c }; regex r { a || ab } }", Inputs: []string{"abc", "aac", "ac", "abbc", "aabc", "a,abc", "abab"}},
	{Src: "grammar KeptInsideAI { token TOP { [ & [ a || ab ] ]+? c }; regex r { a || ab } }", Inputs: []string{"abc", "aac", "ac", "abbc", "aabc", "a,abc", "abab"}},
	{Src: "grammar KeptInsideAJ { token TOP { [ [ :my $v = 'x'; a || ab ] ]+? c }; regex r { a || ab } }", Inputs: []string{"abc", "aac", "ac", "abbc", "aabc", "a,abc", "abab"}},
	{Src: "grammar KeptInsideAK { token TOP { [ [ a || ab ]  #`( x ) ]?? c }; regex r { a || ab } }", Inputs: []string{"abc", "aac", "ac", "abbc", "aabc", "a,abc", "abab"}},
	{Src: "grammar KeptInsideAL { token TOP { [ [ a || ab ] ] **? 1..3 c }; regex r { a || ab } }", Inputs: []string{"abc", "aac", "ac", "abbc", "aabc", "a,abc", "abab"}},
	{Src: "grammar KeptInsideAM { token TOP { [ b b || [ :!r a+ ] ]+? a c }; regex r { a || ab } }", Inputs: []string{"abc", "aac", "ac", "abbc", "aabc", "a,abc", "abab"}},
	{Src: "grammar KeptInsideAN { token TOP { [ [ :!r a+ ] || b b ]+? a c }; regex r { a || ab } }", Inputs: []string{"abc", "aac", "ac", "abbc", "aabc", "a,abc", "abab"}},
	{Src: "grammar KeptInsideAO { token TOP { [ [ :!r a || ab ] || b b ]+? c }; regex r { a || ab } }", Inputs: []string{"abc", "aac", "ac", "abbc", "aabc", "a,abc", "abab"}},
	{Src: "grammar KeptInsideAP { token TOP { [ a || ab || [ ab b ] ]+? c }; regex r { a || ab } }", Inputs: []string{"abc", "aac", "ac", "abbc", "aabc", "a,abc", "abab"}},
	{Src: "grammar KeptInsideAQ { token TOP { [ [ a || ab ] ]+? % ',' c }; regex r { a || ab } }", Inputs: []string{"abc", "aac", "ac", "abbc", "aabc", "a,abc", "abab"}},
	{Src: "grammar KeptInsideAR { token TOP { [ [ <r> ] ]+? c }; regex r { a || ab } }", Inputs: []string{"abc", "aac", "ac", "abbc", "aabc", "a,abc", "abab"}},
	{Src: "grammar KeptInsideAS { token TOP { [ :i [ a || ab ] ]+? c }; regex r { a || ab } }", Inputs: []string{"abc", "aac", "ac", "abbc", "aabc", "a,abc", "abab"}},
	{Src: "grammar KeptInsideAT { token TOP { [ <r> || b b ]+? c }; regex r { a || ab } }", Inputs: []string{"abc", "aac", "ac", "abbc", "aabc", "a,abc", "abab"}},
	{Src: "grammar KeptInsideAU { token TOP { [ b b || <r> ]+? c }; regex r { a || ab } }", Inputs: []string{"abc", "aac", "ac", "abbc", "aabc", "a,abc", "abab"}},
	{Src: "grammar KeptInsideAV { token TOP { [ b b | <r> ]+? c }; regex r { a || ab } }", Inputs: []string{"abc", "aac", "ac", "abbc", "aabc", "a,abc", "abab"}},
	{Src: "grammar KeptInsideAW { token TOP { [ [ <r> || b b ] ]+? c }; regex r { a || ab } }", Inputs: []string{"abc", "aac", "ac", "abbc", "aabc", "a,abc", "abab"}},
	{Src: "grammar KeptInsideAX { token TOP { [ b b || a || ab ]+? c }; regex r { a || ab } }", Inputs: []string{"abc", "aac", "ac", "abbc", "aabc", "a,abc", "abab"}},
	{Src: "grammar KeptInsideAY { token TOP { [ [ a || ab ] && \\w+ ]+? c }; regex r { a || ab } }", Inputs: []string{"abc", "aac", "ac", "abbc", "aabc", "a,abc", "abab"}},
	{Src: "grammar KeptInsideAZ { token TOP { [ x || :my $v = 'x'; a || ab ]+? c }; regex r { a || ab } }", Inputs: []string{"abc", "aac", "ac", "abbc", "aabc", "a,abc", "abab"}},
	{Src: "grammar KeptInsideBA { token TOP { ( [ a || ab ] )+? c }; regex r { a || ab } }", Inputs: []string{"abc", "aac", "ac", "abbc", "aabc", "a,abc", "abab"}},
	{Src: "grammar KeptInsideBB { token TOP { [ ( a || ab ) ]+? c }; regex r { a || ab } }", Inputs: []string{"abc", "aac", "ac", "abbc", "aabc", "a,abc", "abab"}},
	{Src: "grammar KeptInsideBC { token TOP { $<x>=[ [ a || ab ] ]+? c }; regex r { a || ab } }", Inputs: []string{"abc", "aac", "ac", "abbc", "aabc", "a,abc", "abab"}},
	{Src: "grammar KeptInsideBD { token TOP { [ b b || [ a || ab ] x? ]+? c }; regex r { a || ab } }", Inputs: []string{"abc", "aac", "ac", "abbc", "aabc", "a,abc", "abab"}},
	{Src: "grammar KeptInsideBE { token TOP { [ x || b b || [ a | ab ] ]+! c }; regex r { a || ab } }", Inputs: []string{"abc", "aac", "ac", "abbc", "aabc", "a,abc", "abab"}},
	{Src: `grammar KeptPastAdverbA { token TOP { [ :!s [ a || ab ] ]+? c }; regex r { a || ab } }`, Inputs: []string{"abc", "aac", "ac", "abbc", "aabc"}},
	{Src: `grammar KeptPastAdverbB { token TOP { [ :s [ a || ab ] ]+? c }; regex r { a || ab } }`, Inputs: []string{"abc", "aac", "ac", "abbc", "aabc"}},
	{Src: `grammar KeptPastAdverbC { token TOP { [:s [ a || ab ]]?? c }; regex r { a || ab } }`, Inputs: []string{"abc", "aac", "ac", "abbc", "aabc"}},
	{Src: `grammar KeptPastAdverbD { token TOP { [ :sigspace [ a || ab ] ]+? c }; regex r { a || ab } }`, Inputs: []string{"abc", "aac", "ac", "abbc", "aabc"}},
	{Src: `grammar KeptPastAdverbE { token TOP { [ :s :!s [ a || ab ] ]+! c }; regex r { a || ab } }`, Inputs: []string{"abc", "aac", "ac", "abbc", "aabc"}},
	{Src: `grammar KeptPastAdverbF { token TOP { [ | :!s [ a || ab ] ]+? c }; regex r { a || ab } }`, Inputs: []string{"abc", "aac", "ac", "abbc", "aabc"}},
	{Src: `grammar KeptPastAdverbG { token TOP { $<n>=[ :!s [ a || ab ] ]+? c }; regex r { a || ab } }`, Inputs: []string{"abc", "aac", "ac", "abbc", "aabc"}},
	{Src: `grammar KeptPastAdverbH { token TOP { [ :!s [ [ a || ab ] ] ]+? c }; regex r { a || ab } }`, Inputs: []string{"abc", "aac", "ac", "abbc", "aabc"}},
	{Src: `grammar KeptPastAdverbI { token TOP { [ [ a || ab ] :!s ]+? c }; regex r { a || ab } }`, Inputs: []string{"abc", "aac", "ac", "abbc", "aabc"}},
	{Src: `grammar KeptPastAdverbJ { token TOP { [ [ a || ab ] :i ]+? c }; regex r { a || ab } }`, Inputs: []string{"abc", "aac", "ac", "abbc", "aabc"}},
	{Src: `grammar KeptPastAdverbK { token TOP { [ :i :!s [ a || ab ] ]+? c }; regex r { a || ab } }`, Inputs: []string{"abc", "aac", "ac", "abbc", "aabc"}},
	{Src: `grammar KeptPastAdverbL { token TOP { [ :0s [ a || ab ] ]+? c }; regex r { a || ab } }`, Inputs: []string{"abc", "aac", "ac", "abbc", "aabc"}},
	{Src: `grammar KeptPastAdverbM { token TOP { [ :s(0) [ a || ab ] ]+? c }; regex r { a || ab } }`, Inputs: []string{"abc", "aac", "ac", "abbc", "aabc"}},
	{Src: `grammar KeptPastAdverbN { token TOP { [ :!s a || ab ]+? c }; regex r { a || ab } }`, Inputs: []string{"abc", "aac", "ac", "abbc", "aabc"}},
	{Src: `grammar KeptPastAdverbP { token TOP { [ :!s <r> ]+? c }; regex r { a || ab } }`, Inputs: []string{"abc", "aac", "ac", "abbc", "aabc"}},
	{Src: `grammar KeptPastAdverbQ { token TOP { [ :!s ( a || ab ) ]+? c }; regex r { a || ab } }`, Inputs: []string{"abc", "aac", "ac", "abbc", "aabc"}},
	{Src: `grammar GivesStopsAMatch { token TOP { [ a?! aa ]* aa } }`, Inputs: []string{"aa", "aaaa"}},
	{Src: `grammar SweepEscapedSpaceInSet { token TOP { up <[\-\ ]> to <[\ ..\-]> date } }`, Inputs: []string{"up-to date", "up to-date", "upxto date"}},
	{Src: `grammar SweepEscapedRangeEnds { token TOP { <[\t..\r]> <[\x00..\e]> <[a..\g]> <[\k..z \q]> } }`, Inputs: []string{"\t\x1bgk", "\r\tam", "\t\x1bhk", "\t\x1bgj"}},
	{Src: `grammar SweepGoalLetter { token TOP { a ~ bc d } }`, Inputs: []string{"acbd", "abcd", "adbc", "acb"}},
	{Src: `grammar SweepSpacedColon { rule TOP { a+ b [ c | cd ] : d } }`, Inputs: []string{"aa b cd d", "a b cd", "a b cdd"}},
	{Src: `grammar SweepGreedyGives { token TOP { a+! ab } }`, Inputs: []string{"aaab", "ab", "b"}},
	{Src: `grammar SweepGreedyGivesCount { token TOP { [ a | b ] **! 1..3 b } }`, Inputs: []string{"aab", "ab", "b"}},
	{Src: `grammar SweepGreedyGivesCall { token TOP { <r>+! ab }; regex r { a+ } }`, Inputs: []string{"aaab", "ab"}},
	{Src: `grammar SweepGreedyKeepsBrackets { token TOP { [ <r> ]+! ab }; regex r { a+ } }`, Inputs: []string{"aaab", "ab", "aab"}},
	{Src: `grammar SweepFrugalGivesCall { token TOP { <r>?? ab }; regex r { a+ } }`, Inputs: []string{"aaab", "ab"}},
	{Src: `grammar SweepFrugalGivesChoice { token TOP { [ a || ab ]?? c } }`, Inputs: []string{"abc", "ac", "c"}},
	{Src: `grammar SweepGivesKeepsCapture { token TOP { ( a+? )?! b } }`, Inputs: []string{"aab", "ab", "b"}},
	{Src: `grammar SweepPatternsGive { regex TOP { <@ab> ab } }`, Inputs: []string{"aaab", "1bab", "ab"}, Patterns: map[string][]string{"ab": {"a+", `\d b`}}},
	{Src: `grammar SweepPatternsKept { token TOP { <@ab> ab } }`, Inputs: []string{"aaab", "1bab", "ab"}, Patterns: map[string][]string{"ab": {"a+", `\d b`}}},
	{Src: `grammar SweepListInOrder { token TOP { [ x || @ab ] .* } }`, Inputs: []string{"ab", "b c", "a"}, Lists: map[string][]string{"ab": {"a", "ab", "b c"}}},
	{Src: `grammar SweepListFirstInOrder { token TOP { [ || $<l>=@ab .* ] } }`, Inputs: []string{"ab", "b c"}, Lists: map[string][]string{"ab": {"a", "ab", "b c"}}},
	{Src: `grammar SweepListLongest { token TOP { [ x || [ $<l>=@ab ] ] .* } }`, Inputs: []string{"ab", "b c"}, Lists: map[string][]string{"ab": {"a", "ab", "b c"}}},
	{Src: `grammar SweepListLongestOr { token TOP { [ x || d | $<l>=@ab ] .* } }`, Inputs: []string{"ab", "d"}, Lists: map[string][]string{"ab": {"a", "ab", "b c"}}},
	{Src: `grammar SweepListCounts { token TOP { [ <u>+ % <v> ] d <u>? %% <v> e <u>? % <v> }; token u { \d }; token v { "," } }`, Inputs: []string{"1,2d1,e1", "1de", "1d1e1", "1,2d,e"}},
}

var units = map[string][]string{"units": {"year", "yr", "years", "wk", "a.b"}}

// The grammars match as Raku's do: the same text, the same captures, the
// same shape. It needs raku, and is skipped without it.
func TestMatchesRaku(t *testing.T) {
	compareWithRaku(t, rakuCases)
}

// compareWithRaku checks that each case's grammar matches as it does in Raku.
func compareWithRaku(t *testing.T, cases []rakuCase) {
	t.Helper()
	if _, err := exec.LookPath("raku"); err != nil {
		t.Skip("raku isn't installed")
	}
	in, _ := json.Marshal(cases)
	const script = `
use MONKEY-SEE-NO-EVAL;
sub conv($m) {
    given $m {
        when Match {
            my %h = '~' => ~$m, from => $m.from, to => $m.to;
            for $m.hash.kv -> $k, $v { %h{$k} = conv($v) if $v.defined }
            for $m.list.kv -> $i, $v { %h{~$i} = conv($v) if $v.defined }
            %h
        }
        when Positional { [ $m.map(&conv) ] }
        default { Any }
    }
}
my @out;
for @(Rakudo::Internals::JSON.from-json($*IN.slurp)) -> $case {
    my $prelude = (|($case<lists> // {}).pairs, |($case<patterns> // {}).pairs).map(-> $p {
        my ($k, $v) = $p.kv;
        "my \@$k = " ~ ($v.elems ?? $v.map({ "'" ~ .subst("\\", "\\\\", :g).subst("'", "\\'", :g) ~ "'" }).join(", ") !! "()") ~ ";\n"
    }).join ~ ($case<raku> // '') ~ "\n";
    my $*ACTS = Any;
    my $g = EVAL $prelude ~ $case<src>;
    @out.push: [ $case<inputs>.map: -> $in {
        my $m = $case<sub> ?? $g.subparse($in, :actions($*ACTS)) !! $g.parse($in, :actions($*ACTS));
        $m<unread><y>; # reading creates nothing
        $m ?? conv($m) !! Any
    } ];
}
print Rakudo::Internals::JSON.to-json(@out, :!pretty);
`
	cmd := exec.Command("raku", "-e", script)
	cmd.Stdin = strings.NewReader(string(in))
	var stderr strings.Builder
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		t.Fatalf("raku: %v: %s", err, stderr.String())
	}
	want, err := scalar.FromJSON(out)
	if err != nil {
		t.Fatalf("raku's output: %v", err)
	}
	for i, c := range cases {
		g, err := Compile(c.Src, c.uses()...)
		if err != nil {
			t.Errorf("case %d: %v", i, err)
			continue
		}
		for j, input := range c.Inputs {
			got := c.parse(g, input)
			got.At("unread.y") // reading creates nothing, as in Raku
			w := want.Get(i, j)
			stripMade(got) // Raku's <@list> has no canonical values
			if d := got.Diff(w); d != "" {
				gj, _ := got.MarshalJSON()
				wj, _ := w.MarshalJSON()
				t.Errorf("%s on %q: %s\n got: %s\nwant: %s", c.Src, input, d, gj, wj)
			}
		}
	}
}

// What a token gives back, and what it commits to, is as in Raku for random
// grammars with :!r in brackets. The brackets that repeat always take some
// text, as Rakudo can go on for ever with a repeat of nothing.
func TestRandomRatchetMatchesRaku(t *testing.T) {
	r := rand.New(rand.NewSource(1))
	piece := func() string { return []string{"a", "b", "ab", `\w`, "a+", "a*", "b?", "<t>", "<r>"}[r.Intn(9)] }
	named := false
	var body func(depth int) string
	body = func(depth int) string {
		if depth == 0 {
			return piece()
		}
		a, b := body(depth-1), body(r.Intn(depth))
		many := []string{"+", "*", "?", "+?", "*?", "??", " ** 1..2", " ** 2", " ** 2..3", " ** 2 % b"}[r.Intn(10)]
		switch r.Intn(14) {
		case 0, 1:
			return a + " " + b
		case 2, 3, 4:
			return "[ :!r " + a + " ]"
		case 5:
			return "[ :!r a " + a + " ]" + many
		case 6:
			return "[ b " + a + " ]" + many
		case 7:
			return "[ " + a + " | " + b + " ]"
		case 8:
			return "[ " + a + " || " + b + " ]"
		case 9:
			return "[ " + a + " & " + b + " ]"
		case 10:
			return "[ " + a + " :!r " + b + " ]"
		case 11:
			return "[ a " + a + " ]+ % [ " + b + " ]"
		case 12:
			return "[ :r " + a + " ]"
		}
		if named {
			return "(" + a + ")"
		}
		named = true
		return "$<x>=[ " + a + " ]"
	}
	var cases []rakuCase
	matched := 0
	for len(cases) < 300 {
		named = false
		top := body(1+r.Intn(3)) + " " + piece()
		if strings.Contains(top, ":!r") {
			cases = append(cases, rakuCase{
				Src:    fmt.Sprintf("grammar Ratchet%d { token TOP { %s } ; token t { a+ } ; regex r { a+ } }", len(cases), top),
				Inputs: []string{"a", "aa", "ab", "ba", "aaa", "aab", "aba", "abb", "aaab", "aabb", "abab"},
			})
		}
	}
	for _, c := range cases {
		g := MustCompile(c.Src)
		for _, in := range c.Inputs {
			if g.Parse(in).Defined() {
				matched++
			}
		}
	}
	if all := 300 * len(cases[0].Inputs); matched < all/10 {
		t.Errorf("only %d of %d texts match, so this checks little", matched, all)
	}
	compareWithRaku(t, cases)
}

// caseUses turns a case's lists into exact word lists, as Raku's arrays
// are, and its patterns into pattern lists.
func caseUses(lists, patterns map[string][]string) []Use {
	uses := caseLists(lists)
	for name, ps := range patterns {
		uses = append(uses, MustPatternList(name, ps...))
	}
	return uses
}

// caseLists turns a case's lists into exact word lists, as Raku's arrays
// are.
func caseLists(lists map[string][]string) []Use {
	var uses []Use
	for name, phrases := range lists {
		l := NewWordList(name)
		for _, p := range phrases {
			l.Add(p)
		}
		uses = append(uses, l)
	}
	return uses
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

// The Raku cases compile here even where raku isn't installed.
func TestRakuCasesCompile(t *testing.T) {
	for i, c := range rakuCases {
		if _, err := Compile(c.Src, c.uses()...); err != nil {
			t.Errorf("case %d: %v\n%s", i, err, c.Src)
		}
	}
}
