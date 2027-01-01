package grammar

import (
	"errors"
	"fmt"
	"os"
	"slices"
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/nukopian/scalar"
)

// TestChangelogUnreleased: CHANGELOG.md's Unreleased section holds
// either exactly "Nothing yet." or entries, never both and never nothing.
// A release leaves "Nothing yet." under a new Unreleased heading, and the
// first change after it replaces that line (docs/MAINTAINING.md, step 2).
func TestChangelogUnreleased(t *testing.T) {
	data, err := os.ReadFile("CHANGELOG.md")
	if err != nil {
		t.Fatal(err)
	}
	if err := checkUnreleased(string(data)); err != nil {
		t.Error(err)
	}
}

// checkUnreleased says what's wrong with a changelog's Unreleased section.
func checkUnreleased(changelog string) error {
	_, rest, ok := strings.Cut(changelog, "\n## Unreleased\n")
	if !ok {
		return errors.New("CHANGELOG.md has no ## Unreleased heading")
	}
	section, _, _ := strings.Cut(rest, "\n## ")
	section = strings.TrimSpace(section)
	nothing := strings.Contains(section, "Nothing yet.")
	entries := strings.HasPrefix(section, "- ") || strings.Contains(section, "\n- ")
	switch {
	case section == "":
		return errors.New(`Unreleased is empty: a release leaves "Nothing yet." under it`)
	case nothing && entries:
		return errors.New(`Unreleased has entries and "Nothing yet.": the first entry replaces that line`)
	case nothing && section != "Nothing yet.":
		return fmt.Errorf("Unreleased holds %q: it's either \"Nothing yet.\" or entries", section)
	case !nothing && !entries:
		return fmt.Errorf("Unreleased holds %q, which isn't entries", section)
	}
	return nil
}

// TestCheckUnreleased: the check passes what a release and a first change
// leave, and catches each way of getting them wrong.
func TestCheckUnreleased(t *testing.T) {
	const head = "# Changes\n\nintro\n\n## Unreleased\n\n"
	const tail = "\n\n## v0.6.0 (2026-10-26)\n\n- a change\n"
	for name, c := range map[string]struct {
		section string
		ok      bool
	}{
		"after a release":         {"Nothing yet.", true},
		"after a first change":    {"- Fixed: something.", true},
		"several changes":         {"- One.\n- Two,\n  wrapped.", true},
		"forgotten at a release":  {"", false},
		"not replaced by a first": {"Nothing yet.\n\n- Fixed: something.", false},
		"something else":          {"Coming soon.", false},
	} {
		err := checkUnreleased(head + c.section + tail)
		if (err == nil) != c.ok {
			t.Errorf("%s: %v", name, err)
		}
	}
	if err := checkUnreleased("# Changes\n\n## v0.6.0\n"); err == nil {
		t.Error("no Unreleased heading: should fail")
	}
}

// TestChangelogUpgrading: each release since v0.6.1, and Unreleased once it
// has entries, ends with what a program that uses grammar has to do.
func TestChangelogUpgrading(t *testing.T) {
	data, err := os.ReadFile("CHANGELOG.md")
	if err != nil {
		t.Fatal(err)
	}
	if err := checkUpgrading(string(data), "v0.6.1"); err != nil {
		t.Error(err)
	}
}

// upgradingKinds are what a line under Upgrading can open with.
var upgradingKinds = []string{"- **Won't compile:** ", "- **Behaves differently:** ", "- **Slower:** "}

// checkUpgrading says what's wrong with the Upgrading parts of a changelog's
// releases, down to the one named last, which needn't have one.
func checkUpgrading(changelog, last string) error {
	for _, release := range strings.Split(changelog, "\n## ")[1:] {
		name, body, _ := strings.Cut(release, "\n")
		if strings.HasPrefix(name, last+" ") {
			return nil
		}
		if strings.TrimSpace(body) == "Nothing yet." {
			continue
		}
		_, part, ok := strings.Cut(body, "\n### Upgrading\n")
		if !ok {
			return fmt.Errorf(`%s has no ### Upgrading: say what a program has to do, or "Nothing to do."`, name)
		}
		if part = strings.TrimSpace(part); part == "Nothing to do." {
			continue
		}
		if !strings.HasPrefix(part, "- ") {
			return fmt.Errorf("%s: Upgrading is neither lines nor \"Nothing to do.\"", name)
		}
		for line := range strings.Lines(part) {
			line = strings.TrimRight(line, "\n")
			opens := func(kind string) bool { return strings.HasPrefix(line, kind) }
			if !strings.HasPrefix(line, "  ") && !slices.ContainsFunc(upgradingKinds, opens) {
				return fmt.Errorf("%s: Upgrading has %q, which doesn't open with one of %q", name, line, upgradingKinds)
			}
		}
	}
	return fmt.Errorf("CHANGELOG.md has no %s", last)
}

// TestCheckUpgrading: the check passes each right way of writing the part,
// and catches each wrong one.
func TestCheckUpgrading(t *testing.T) {
	for name, c := range map[string]struct {
		unreleased string
		ok         bool
	}{
		"nothing yet":     {"Nothing yet.", true},
		"nothing to do":   {"- One.\n\n### Upgrading\n\nNothing to do.", true},
		"each kind":       {"- One.\n\n### Upgrading\n\n- **Won't compile:** a,\n  wrapped.\n- **Behaves differently:** b.\n- **Slower:** c.", true},
		"no part":         {"- One.", false},
		"an empty part":   {"- One.\n\n### Upgrading\n", false},
		"another kind":    {"- One.\n\n### Upgrading\n\n- **Breaking:** a.", false},
		"no kind":         {"- One.\n\n### Upgrading\n\n- a.", false},
		"prose, no lines": {"- One.\n\n### Upgrading\n\nChange a.", false},
	} {
		err := checkUpgrading("# Changes\n\n## Unreleased\n\n"+c.unreleased+"\n\n## v0.6.1 (2026-10-26)\n\n- old\n", "v0.6.1")
		if (err == nil) != c.ok {
			t.Errorf("%s: %v", name, err)
		}
	}
	if checkUpgrading("# Changes\n\n## Unreleased\n\nNothing yet.\n", "v0.6.1") == nil {
		t.Error("the last release needn't be there")
	}
}

// TestUpgradingAdvice: what Upgrading says to write does what it says. The
// old forms, and what they did, were run on every release from v0.6.1 when
// the lines were written.
func TestUpgradingAdvice(t *testing.T) {
	const x, s = "token x { \\w }", "token s { \\w+ }"
	for _, c := range []struct {
		rules, text string
		matches     bool
	}{
		{`token TOP { [ \w? ]? }`, "a", true},
		{`token TOP { a+ a }`, "aa", false},
		{`token TOP { [ [ a || ab ]: ]?? c }`, "abc", false},
		{`token TOP { a ~ 'bc' d }`, "adbc", true},
		{`token TOP { <[a \- z]>+ }`, "a-z", true},
		{`token TOP { <some>+? c }; regex some { a || ab }`, "abc", true},
		{`token TOP { [ <some>: ]+? c }; regex some { a || ab }`, "abc", false}, // as in v0.16.0
		{`token TOP { <some>+? c }; token some { a || ab }`, "abc", false},      // as in v0.16.0
		{`token TOP { [ a?! aa ]* aa }`, "aa", false},
		{`token TOP { [ a? aa ]* aa }`, "aa", true}, // as in v0.16.0
		{`token TOP { [ a?? ]* % ',' b }`, ",b", true},
		{`rule TOP { :my $v = 'per'; [$v]:<some> }; token some { a }`, "pera", true},
		{`rule TOP { :my $v = 'per'; [$v]:<some> }; token some { a }`, "per a", false}, // as in v0.16.0
		{`token TOP { a [ b | <?> ] }`, "a", true},
		{`token TOP { "\{a\} \@a[0]" }`, "{a} @a[0]", true},
		{`token TOP { a' 'b ** 1..2 }`, "a bb", true},
		{"rule TOP { <s>+% ',' }; " + s, "Go, Raku ", false},
		{"rule TOP { <s>+% ',' }; " + s, "Go, Raku", true},
		{"token TOP { [ a+ %% ',' ]? }", ",", false},
		{"token TOP { [ a+ %% ',' ]? }", "a,a,", true},
		{"regex TOP { <x>* <last=x> '-' $<last> }; " + x, "ab-b", true},
		{"regex TOP { <x>* <last=x> '-' $<last> }; " + x, "ab-ab", false},
		{"rule TOP { [ 'sales assistant' | 'sales assistant manager' ] }", "sales assistant manager", true},
		{"rule TOP { [ sales assistant manager | sales assistant ] }", "sales assistant manager", true},
		{`token TOP { "\$k" }`, "$k", true},
		{`token TOP { '$k' }`, "$k", true},
		{`token TOP { "\\d" }`, `\d`, true},
		{`token TOP { '\d' }`, `\d`, true},
		{`token TOP { a \n [ $$ | $ ] }`, "a\n", true},
		{`token TOP { '£' \d <?after '£' \d+> \d+ }`, "£123", true},
		{`token TOP { '£' \d <?after '£' \d+ <!before \d> > \d+ }`, "£123", false},
		{`token TOP { \w+ <!after \w+ \d> }`, "ab12", false},
		{`token TOP { \w+ <!after \w+: \d> }`, "ab12", true},
		{`token TOP { '£' \d+ <?after '£' \d+ <!before \d> > }`, "£123", true},
		{`token TOP { \w+ <!after :r \w+ \d> }`, "ab12", true}, // as in v0.12.0
		{`token TOP { [ $<q>=<['"]> $<q> ] ** 0..3 b | c }`, "b", true},
		{`token TOP { [ :!r a+ ] a }`, "aa", true},
		{`token TOP { <some> a }; token some { :!r a+ }`, "aa", false}, // as in v0.14.0
		{`token TOP { [ a+? & \w+? ] b }`, "aab", true},
		{`token TOP { [ <few> & \w+? ] b }; token few { a+? }`, "aab", false}, // as in v0.14.0
		{`token TOP { [ :!r a+ ] a || aab }`, "aab", false},
		{`token TOP { <some> a || aab }; token some { :!r a+ }`, "aab", true}, // as in v0.14.0
		{`token TOP { [ b || a+? ] c }`, "aac", true},
		{`token TOP { [ b || <few> ] c }; token few { a+? }`, "aac", false}, // as in v0.14.0
		{`token TOP { [ \w+? ] ** 2 % ',' }`, "ab,c", false},
		{`token TOP { [ :!r [ \w+? ] ** 2 % ',' ] }`, "ab,c", true}, // as in v0.14.0
		{`token TOP { a ** 3 % [ \w \w?? ] }`, "abaaxya", false},
		{`token TOP { [ :!r [ a ** 3 % [ \w \w?? ] ] ] }`, "abaaxya", true}, // as in v0.14.0
		{`token TOP { [ [ \w+? ] ** 2 % ',' || ab ',' cd ] }`, "ab,cd", true},
		{`token TOP { $<x>=[ (a) ] (b) $1 }`, "abb", true},
		{`token TOP { $<x>=(a) (b) $0 }`, "abb", true}, // as in v0.14.0
		{`token TOP { \w || [ $<x>=a $<x> ] ** 0..3 b }`, "b", true},
		{`token TOP { $<z>=<q=x>+ % ',' $<z> }; ` + x, "a,aa", true},
		{`token TOP { $<z>=[ <q=x>+ % ',' ] $<z> }; ` + x, "a,aa,a", true}, // as in v0.15.0
		{`rule TOP { $<z>=[<q=x>] $<z> }; ` + x, "a a", true},              // as in v0.15.0
		{`rule TOP { $<z>=[ <q=x> ] $<z> }; ` + x, "a a", false},
		{`token TOP { $<z>=[ <q=x>+ ] {} '-' <is($<z>)> }; token is($s) { $s }; ` + x, "ab-ab", true}, // as in v0.15.0
		{`token TOP { $<z>=<x>+ %% ',' '-' $<z> }; ` + x, "a,b,-a,b,", true},
		{`token TOP { [$<z>=<x>]+ %% ',' '-' $<z> }; ` + x, "a,b,-b", true}, // as in v0.15.0
		{`rule TOP { [$<z>=<x>]+ %% ',' }; ` + x, "a , a", false},           // as in v0.15.0
		{`rule TOP { [ $<z>=<x> ]+ %% ',' }; ` + x, "a , a", true},
		{`token TOP { $<z>=(a)+ %% ',' (b) $1 }`, "a,a,bb", true},
		{`token TOP { [$<z>=(a)]+ %% ',' (b) $0 }`, "a,a,bb", true}, // as in v0.15.0
		{`token TOP { $<z>=<q=x>? '-' $<z> }; ` + x, "-", false},
		{`token TOP { $<z>=[ <q=x>? ] '-' $<z> }; ` + x, "-", true}, // as in v0.15.0
	} {
		if got := MustCompile("grammar G { " + c.rules + " }").Parse(c.text).Defined(); got != c.matches {
			t.Errorf("%s on %q: %v", c.rules, c.text, got)
		}
	}
	for _, c := range []struct {
		rules, text, path string
		kind              scalar.Kind
	}{
		{"token TOP { <a>? }; token a { a }", "a", "a", scalar.HashRef},
		{"token TOP { <a>? b }; token a { a+ }", "b", "a", scalar.Undef},
		{"token TOP { $<q>=a $<k>=[ $<q>+ ] }", "aaa", "k", scalar.HashRef},
		{"token TOP { $<x>=[ ( $<lo>=a ) ] }", "a", "x.lo", scalar.Undef},
		{"token TOP { $<x>=[ ( $<lo>=a ) ] }", "a", "0.lo", scalar.HashRef},
		{"token TOP { $<x>=( $<lo>=a ) }", "a", "x.lo", scalar.HashRef}, // as in v0.14.0
		{"token TOP { $<x>=[ <p> ] }; token p { $<lo>=a }", "a", "x.lo", scalar.Undef},
		{"token TOP { $<x>=[ <p> ] }; token p { $<lo>=a }", "a", "p.lo", scalar.HashRef},
		{"token TOP { $<x>=<p> }; token p { $<lo>=a }", "a", "x.lo", scalar.HashRef}, // as in v0.14.0
		{"token TOP { $<z>=<q=p> }; token p { $<lo>=a }", "a", "z.lo", scalar.HashRef},
		{"token TOP { $<z>=[ <q=p> ] }; token p { $<lo>=a }", "a", "z.lo", scalar.Undef}, // as in v0.15.0
		{"token TOP { $<z>=<q=p>+ }; token p { a }", "aa", "z", scalar.ArrayRef},
		{"token TOP { $<z>=[ <q=p>+ ] }; token p { a }", "aa", "z", scalar.HashRef}, // as in v0.15.0
		{"token TOP { $<z>=<q=p>? }; token p { a }", "", "z", scalar.Undef},
		{"token TOP { $<z>=[ <q=p>? ] }; token p { a }", "", "z", scalar.HashRef}, // as in v0.15.0
		{"token TOP { $<z>=<p>+ %% ',' }; token p { a }", "a,a", "z", scalar.HashRef},
		{"token TOP { [ $<z>=<p> ]+ %% ',' }; token p { a }", "a,a", "z", scalar.ArrayRef}, // as in v0.15.0
		{"rule TOP { $<z>=<p> + }; token p { a }", "a a", "z", scalar.HashRef},
		{"rule TOP { [ $<z>=<p> ]+ }; token p { a }", "a a", "z", scalar.ArrayRef}, // as in v0.15.0
		{"rule TOP { $<z>=<p> ? a }; token p { yr }", "a", "z", scalar.HashRef},
		{"rule TOP { [ $<z>=<p> ]? a }; token p { yr }", "a", "z", scalar.Undef}, // as in v0.15.0
		{"token TOP { <p=p>+ }; token p { a }", "a", "p[1]", scalar.HashRef},     // as in v0.15.0
		{"token TOP { $<z>=( a )+ %% ',' }", "a,a", "z", scalar.HashRef},
		{"token TOP { $<z>=( a )+ %% ',' }", "a,a", "0", scalar.ArrayRef},
		{"token TOP { [ $<z>=( a ) ]+ %% ',' }", "a,a", "z", scalar.ArrayRef}, // as in v0.15.0
		{"token TOP { <p=p> }; token p { a }", "a", "p", scalar.HashRef},
		{"token TOP { $<p>=<q=p> }; token p { a }", "a", "p", scalar.HashRef},
	} {
		if got := MustCompile("grammar G { " + c.rules + " }").Parse(c.text).At(c.path).Kind(); got != c.kind {
			t.Errorf("%s on %q: %s is %v", c.rules, c.text, c.path, got)
		}
	}
	if _, err := Compile("grammar G { token TOP { $<z>=<q=x>+ {} <is($<z>)> }; token is($s) { $s }; " + x + " }"); err == nil {
		t.Error("a list of z can be passed")
	}
	if _, err := Compile("grammar G { token TOP { $<z>=(a)+ %% ',' (b) {} <is($0)> }; token is($s) { $s } }"); err == nil {
		t.Error("a list of $0 can be passed")
	}
	periods := NewWordList("periods").Add("year", "yr")
	for body, want := range map[string]string{"$<x>=[ <p> ]": "yr", "$<x>=<p>": "year", "$<x>=[ <.p> ]": "yr", "$<x>=<.p>": "year",
		"$<x>=<q=p>": "year", "$<x>=<q=.p>": "year", "$<x>=[ <q=p> ]": "yr"} {
		m := MustCompile("grammar G { token TOP { "+body+" }; token p { @periods } }", periods).Parse("yr")
		if got, err := To[struct {
			X string `scalar:"x"`
		}](m); err != nil || got.X != want {
			t.Errorf("%s fills %q, %v, not %q", body, got.X, err, want)
		}
	}
	for body, want := range map[string]string{"$<x>=<p> ? a": "yr ", "[ $<x>=<p> ]? a": "year"} { // the second as in v0.15.0
		m := MustCompile("grammar G { rule TOP { "+body+" }; token p { @periods } }", periods).Parse("yr a")
		if got, err := To[struct {
			X string `scalar:"x"`
		}](m); err != nil || got.X != want {
			t.Errorf("%s fills %q, %v, not %q", body, got.X, err, want)
		}
	}
	l := NewWordList("w", ExactAcronyms(), FoldCase(), JoinedSpacing())
	l.Add("on call")
	if !MustCompile("grammar G { token TOP { @w } }", l).Parse("oncall").Defined() {
		t.Error("JoinedSpacing doesn't bring back oncall")
	}
	kept := To[string, *scalar.SV]
	keptAll := ToAll[string, *scalar.AV]
	for i, c := range []struct {
		after   Node
		text    string
		matches bool
	}{
		{Re(`per|per annum`), "per annum", true},
		{Ratchet(Re(`per|per annum`), true), "per annum", false}, // as in v0.12.0
		{Seq(Re(`[^.]*`), Digit, Space), "ab 1 ", true},
		{Seq(Lit("£"), Re(`(?>(?:\w+ ?)+)`), Lit("!")), "£5-" + strings.Repeat("a", 40) + "!", false}, // soon
		{Re(`[^.]*\d\s`), "ab 1 ", true},
	} {
		if got := New("G").Token("TOP", After(c.after)).Subparse(c.text, Pos(utf8.RuneCountInString(c.text))).Defined(); got != c.matches {
			t.Errorf("lookbehind %d after %q: %t, want %t", i, c.text, got, c.matches)
		}
	}
	unit := NewWordList("unit").Add("per").Add("per annum")
	for src, matches := range map[string]bool{`@unit ' annum'`: true, `@unit: ' annum'`: false, `:r @unit ' annum'`: false} { // the second as in v0.12.0
		if got := MustCompile("grammar G { token TOP { <?after "+src+"> } }", unit).Subparse("per annum", Pos(9)).Defined(); got != matches {
			t.Errorf("after %s: %t, want %t", src, got, matches)
		}
	}
	// Given to a function, it needs nothing: this is here to compile.
	given := func(f func(*scalar.SV) (string, error)) error { _, err := f(nil); return err }
	if err := given(To[string]); err != ErrNoMatch {
		t.Errorf("To given to a function: %v", err)
	}
	if _, err := To[string]((*scalar.SV)(nil)); err != ErrNoMatch || kept == nil || keptAll == nil {
		t.Errorf("To of no match: %v", err)
	}
	m := MustCompile("grammar G { token TOP { a+ } }").ParseNative("aa", Actions(map[string]func(Match) any{"TOP": func(m Match) any { return "made " + m.Text() }}))
	if m.Made() != "made aa" || m.At("made").Str() != "made aa" || m.Text() != "aa" || m.From() != 0 || m.To() != 2 {
		t.Errorf("a native match's own methods don't give what Get(\"made\") and the like were for: %v", m.Made())
	}
}
