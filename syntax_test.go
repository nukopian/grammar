package grammar_test

// The guide in docs/HOWTO.md is to show every piece of grammar syntax in
// use. syntaxFeatures lists them, each with a pattern that finds it in a
// grammar's text, and TestEverySyntaxShown checks that each is found in a
// tour step or in a grammar in example_howto_test.go, unless it's in
// syntaxNotYet. A recipe that shows one takes it off that list, which
// only shrinks (roadmap 2026-0033 to 2026-0036).

import (
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"
)

// syntaxFeatures are the pieces of grammar syntax, as the reference's
// tables give them, each with a pattern that finds it in a grammar and a
// sample grammar it must find it in. Go's
// regexps have no lookarounds, so each pattern spells out what may sit
// either side.
var syntaxFeatures = []struct{ name, pattern, sample string }{
	// Rules and grammars
	{"token", `\btoken\s+\w`, "token TOP { a }"},
	{"regex", `\bregex\s+\w+\s*\{`, "regex x { a }"},
	{"rule", `\brule\s+\w+\s*\{`, "rule x { a }"},
	{"inheritance (is)", `\bgrammar\s+\w+\s+is\s+\w`, "grammar B is A { }"},
	{"several parents (is … is)", `\bgrammar\s+\w+\s+is\s+\w+\s+is\s+\w`, "grammar C is A is B { }"},
	{"proto", `\bproto\s+(token|rule|regex)\b`, "proto token p {*}"},
	{"proto variant (:sym<…>)", `:sym<`, "token p:sym<x> { <sym> }"},
	{"role", `\brole\s+\w+\s*\{`, "role R { }"},
	{"does", `\bdoes\s+\w`, "grammar B does R { }"},

	// Inside a rule
	{"quoted text", `'[^']*'|"[^"]*"`, "token x { 'a' }"},
	{"any character (.)", `(^|[\s\[(])\.(\s|[*+?\]])`, "token x { . }"},
	{"backslash classes (\\d \\w \\s …)", `\\[dwshvntDWSHVNT]`, "token x { \\d }"},
	{"escaped punctuation (\\- \\[)", `\\[-\[\](){}.,'"/|&!?*+^$]`, "token x { \\- }"},
	{"character class (<[…]>)", `<\[`, "token x { <[a..z]> }"},
	{"negated or combined class (<-[…]>, <[…] - […]>)", `<-\[|\]\s*[-+]\s*\[|<\+`, "token x { <-[aeiou]> }"},
	{"Unicode property (<:Lu>)", `<:`, "token x { <:Lu> }"},
	{"longest alternative (|)", `(^|[^|])\|([^|]|$)`, "token x { a | b }"},
	{"first alternative (||)", `\|\|`, "token x { a || b }"},
	{"conjunction (& &&)", `(^|[^&])&&?([^&]|$)`, "token x { a && b }"},
	{"group ([ … ])", `(^|[^<\-+\]\w])\[\s`, "token x { [ a ] }"},
	{"optional (?)", `[\])>\w'"]\?([^?]|$)`, "token x { a? }"},
	{"star (*)", `[\])>\w'"]\*([^*?:]|$)`, "token x { a* }"},
	{"plus (+)", `[\])>\w'"]\+([^?:]|$)`, "token x { a+ }"},
	{"repeat (** n..m)", `\*\*\s*\d`, "token x { a ** 2..5 }"},
	{"separator (%)", `[+*]\s*%\s`, "token x { a+ % ',' }"},
	{"separator, trailing allowed (%%)", `%%`, "token x { a+ %% ',' }"},
	{"goal (~)", `\S\s+~\s+\S`, "token x { '(' ~ ')' a }"},
	{"frugal (*? +?)", `[*+]\?`, "token x { a*? }"},
	{"possessive (+: :)", `[*+?\]]:(\s|$)`, "regex x { a+: b }"},
	{"start and end (^ $)", `(^|[^^])\^([^^]|$)|(^|[^$])\$(\s|$|[)\]}])`, "token x { ^ a $ }"},
	{"line start and end (^^ $$)", `\^\^|\$\$`, "token x { ^^ a $$ }"},
	{"word start and end (<< >>)", `<<|>>`, "token x { << a >> }"},
	{"lookahead (<?before> <!before>)", `<[?!]before\b`, "token x { a <?before b> }"},
	{"lookbehind (<?after> <!after>)", `<[?!]after\b`, "token x { <?after a> b }"},
	{"always and never (<?> <!>)", `<[?!]>`, "token x { $<n>=[ <?> ] }"},
	{"code assertion (<?{ … }>)", `<[?!]\{`, "token x { a <?{ f($/) }> }"},
	{"ignore case (:i)", `:i\b`, "token x { :i a }"},
	{"ratchet (:r :!r)", `:!?r\b`, "regex x { :r a }"},
	{"significant spaces (:s :!s)", `:!?s\b`, "token x { :s a b }"},
	{"word list (@name)", `(^|[\s\[=|])@\w`, "token x { @units }"},
	{"pattern list (<@name>)", `<@\w`, "token x { <@pats> }"},

	// Calling rules and capturing
	{"call (<name>)", `(^|[^$])<\w+>`, "token x { <y> }"},
	{"silent call (<.name>)", `<\.\w`, "token x { <.y> }"},
	{"alias (<alias=name>)", `<\w+=\w`, "token x { <a=y> }"},
	{"alias only (<alias=.name>)", `<\w+=\.\w`, "token x { <a=.y> }"},
	{"lookahead call (<?name> <!name>)", `<[?!]\w+>`, "token x { <?y> }"},
	{"positional capture (( … ))", `(^|[\s\[|])\(\s`, "token x { ( a ) }"},
	{"named capture ($<k>=)", `\$<\w+>=`, "token x { $<k>=[ a ] }"},
	{"named capture with captures ($<k>=( … ))", `\$<\w+>=\(`, "token x { $<k>=( a ) }"},
	{"backreference ($<k> $0)", `\$<\w+>([^=]|$)|\$\d`, "token x { $<q>=a $<q> }"},
}

// syntaxNotYet is the syntax no recipe shows yet.
var syntaxNotYet = []string{
	"regex", "rule", "inheritance (is)", "several parents (is … is)",
	"proto", "proto variant (:sym<…>)", "role", "does",
	"any character (.)", "escaped punctuation (\\- \\[)",
	"character class (<[…]>)", "negated or combined class (<-[…]>, <[…] - […]>)",
	"Unicode property (<:Lu>)", "first alternative (||)",
	"conjunction (& &&)", "separator (%)",
	"separator, trailing allowed (%%)", "goal (~)", "frugal (*? +?)",
	"possessive (+: :)", "start and end (^ $)", "line start and end (^^ $$)",
	"word start and end (<< >>)", "lookahead (<?before> <!before>)",
	"lookbehind (<?after> <!after>)", "always and never (<?> <!>)",
	"code assertion (<?{ … }>)", "ratchet (:r :!r)",
	"significant spaces (:s :!s)", "word list (@name)",
	"pattern list (<@name>)", "alias only (<alias=.name>)",
	"lookahead call (<?name> <!name>)", "positional capture (( … ))",
	"named capture with captures ($<k>=( … ))", "backreference ($<k> $0)",
}

// Each feature's pattern finds it in its sample, so a pattern that finds
// nothing can't make a feature look unshown, and in no other sample but
// those listed, so one that finds too much can't make one look shown.
func TestSyntaxPatterns(t *testing.T) {
	// The samples a pattern finds besides its own, where the sample really
	// does use that piece of syntax too.
	also := map[string][]string{
		"token":                            nil, // every sample but regex and rule declares a token
		"regex":                            {"possessive (+: :)", "ratchet (:r :!r)"},
		"quoted text":                      {"separator (%)", "separator, trailing allowed (%%)", "goal (~)"},
		"call (<name>)":                    {"proto variant (:sym<…>)", "lookahead call (<?name> <!name>)"},
		"star (*)":                         {"proto"},
		"plus (+)":                         {"separator (%)", "separator, trailing allowed (%%)", "possessive (+: :)"},
		"group ([ … ])":                    {"named capture ($<k>=)", "always and never (<?> <!>)"},
		"named capture ($<k>=)":            {"always and never (<?> <!>)", "named capture with captures ($<k>=( … ))", "backreference ($<k> $0)"},
		"backreference ($<k> $0)":          {"code assertion (<?{ … }>)"},
		"positional capture (( … ))":       {"named capture with captures ($<k>=( … ))"},
		"inheritance (is)":                 {"several parents (is … is)"},
		"start and end (^ $)":              {"code assertion (<?{ … }>)"},
		"lookahead call (<?name> <!name>)": nil,
	}
	for _, f := range syntaxFeatures {
		re := regexp.MustCompile(f.pattern)
		if !re.MatchString(f.sample) {
			t.Errorf("%q: %s doesn't find it in its sample %q", f.name, f.pattern, f.sample)
		}
		if f.name == "token" {
			continue
		}
		for _, other := range syntaxFeatures {
			if other.name != f.name && re.MatchString(other.sample) && !slices.Contains(also[f.name], other.name) {
				t.Errorf("%q: %s finds it in %q's sample %q too", f.name, f.pattern, other.name, other.sample)
			}
		}
	}
}

func TestEverySyntaxShown(t *testing.T) {
	grammars := append(tourGrammars(t), recipeGrammars(t)...)
	shown := map[string]bool{}
	known := map[string]bool{}
	for _, f := range syntaxFeatures {
		known[f.name] = true
		re := regexp.MustCompile(f.pattern)
		shown[f.name] = slices.ContainsFunc(grammars, re.MatchString)
	}
	waiting := map[string]bool{}
	for _, name := range syntaxNotYet {
		waiting[name] = true
		switch {
		case !known[name]:
			t.Errorf("%q is listed as not yet shown, but isn't in syntaxFeatures", name)
		case shown[name]:
			t.Errorf("%q is shown in the guide now: take it off syntaxNotYet", name)
		}
	}
	for _, f := range syntaxFeatures {
		if !shown[f.name] && !waiting[f.name] {
			t.Errorf("%q isn't shown in the guide's tour or recipes", f.name)
		}
	}
}

// tourGrammars are the grammars of the tour's steps in docs/HOWTO.md.
func tourGrammars(t *testing.T) []string {
	t.Helper()
	doc, err := os.ReadFile(tourPath)
	if err != nil {
		t.Fatal(err)
	}
	var out []string
	for _, m := range tourStep.FindAllSubmatch(doc, -1) {
		out = append(out, string(m[1]))
	}
	return out
}

// recipeGrammars are the raw strings in example_howto_test.go that
// declare a grammar or a role.
func recipeGrammars(t *testing.T) []string {
	t.Helper()
	f, err := parser.ParseFile(token.NewFileSet(), "example_howto_test.go", nil, 0)
	if err != nil {
		t.Fatal(err)
	}
	var out []string
	ast.Inspect(f, func(n ast.Node) bool {
		lit, ok := n.(*ast.BasicLit)
		if !ok || lit.Kind != token.STRING || !strings.HasPrefix(lit.Value, "`") {
			return true
		}
		s, err := strconv.Unquote(lit.Value)
		if err == nil && regexp.MustCompile(`\b(grammar|role)\s+\w+`).MatchString(s) {
			out = append(out, s)
		}
		return true
	})
	return out
}
