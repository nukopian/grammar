package grammar

import (
	"encoding/json"
	"errors"
	"fmt"
	"os/exec"
	"slices"
	"strings"
	"testing"

	"github.com/nukopian/scalar"
)

// exhaustiveCases are grammars whose every way of matching is compared with
// Raku's :ex, beside every Raku case. Each has a name of its own, as Raku
// declares them all in one program.
var exhaustiveCases = []rakuCase{
	{Src: `grammar EGreedy { regex TOP { a+ } }`, Inputs: []string{"aaa", "baab", "", "b"}},
	{Src: `grammar EToken { token TOP { a+ } }`, Inputs: []string{"aaa"}},
	{Src: `grammar EFrugal { regex TOP { a+? } }`, Inputs: []string{"aaa"}},
	{Src: `grammar EEmpty { regex TOP { a* } }`, Inputs: []string{"aa", "", "b"}},
	{Src: `grammar EAlt { regex TOP { a | ab | abc } }`, Inputs: []string{"abc", "xabab"}},
	{Src: `grammar EAltToken { token TOP { a | ab | abc } }`, Inputs: []string{"abc"}},
	{Src: `grammar EFirst { regex TOP { a || ab || abc } }`, Inputs: []string{"abc"}},
	{Src: `grammar ESame { regex TOP { [ a | a ] } }`, Inputs: []string{"a", "aa"}},
	{Src: `grammar ESameFirst { regex TOP { [ a || a ] } }`, Inputs: []string{"a"}},
	{Src: `grammar EMixed { regex TOP { [ a | a b? ] b? } }`, Inputs: []string{"ab", "abb"}},
	{Src: `grammar EGroups { regex TOP { (a+) (a*) } }`, Inputs: []string{"aa", "aaa"}},
	{Src: `grammar EMany { regex TOP { (a+?)+ } }`, Inputs: []string{"aaa"}},
	{Src: `grammar EConj { regex TOP { a+ & \w+ } }`, Inputs: []string{"aaa"}},
	{Src: `grammar EBehind { regex TOP { <?after a> \w+ } }`, Inputs: []string{"aab"}},
	{Src: `grammar EAhead { regex TOP { \w+ <?before b> } }`, Inputs: []string{"aabb"}},
	{Src: `grammar EAnchors { regex TOP { ^ \w+ } }`, Inputs: []string{"aab"}},
	{Src: `grammar EEnd { regex TOP { [ a | a ]+ $ } }`, Inputs: []string{"aaa"}},
	{Src: `grammar ESep { regex TOP { \d+ % ',' } }`, Inputs: []string{"1,2,3", "12,3"}},
	{Src: `grammar ESepTrail { regex TOP { [ \d ]+ %% ',' } }`, Inputs: []string{"1,2,3"}},
	{Src: `grammar ECount { regex TOP { \d ** 2..4 } }`, Inputs: []string{"12345"}},
	{Src: `grammar EBack { regex TOP { (\w+) $0 } }`, Inputs: []string{"aaaa", "abab"}},
	{Src: `grammar EGoal { regex TOP { '(' ~ ')' \w+ } }`, Inputs: []string{"(ab)", "(a)"}},
	{Src: `grammar ECommit { regex TOP { a+: b? } }`, Inputs: []string{"aab"}},
	{Src: `grammar ECall { regex TOP { <w> <w>? }; regex w { \w+ } }`, Inputs: []string{"abc"}},
	{Src: `grammar ECallToken { regex TOP { <w> b? }; token w { a+ } }`, Inputs: []string{"aab"}},
	{Src: `grammar EAlias { regex TOP { <first=w> '-' <rest=w> }; regex w { \w+ } }`, Inputs: []string{"ab-cd"}},
	{Src: `grammar EProto { regex TOP { <p> }; proto regex p {*}; regex p:sym<a> { a+ }; regex p:sym<b> { ab } }`, Inputs: []string{"aab", "ab"}},
	{Src: `grammar ERange { regex TOP { <num> [ ' to ' <num> ]? }; regex num { \d+ [ ',' \d+ ]? } }`, Inputs: []string{"45,000 to 55"}},
	{Src: `grammar EMy { regex TOP { :my $x = 'a'; [ a { } | a :my $y = 'b'; $y ] \w? } }`, Inputs: []string{"abc"}},
	{Src: `grammar EDynamic { regex TOP { :my $*C = 'a'; <c>+ }; regex c { $*C } }`, Inputs: []string{"aaa"}},
	{Src: `grammar EParam { regex TOP { <c('a')> <c('b')>* }; token c($x) { $x+ } }`, Inputs: []string{"aabb"}},
	{Src: `grammar ECase { regex TOP { :i ab* } }`, Inputs: []string{"aBb"}},
	{Src: `grammar ERule { regex TOP { :s <w> <w> }; regex w { \w+ } }`, Inputs: []string{"ab cd"}},
	{Src: `grammar ELists { regex TOP { <[a..z]>+ [ ' ' <[a..z]>+ ]* } }`, Inputs: []string{"ab c d"}},
}

// exhaustiveDiffers are the rakuCases that aren't compared with Raku's :ex,
// each with why. A case that comes to agree must leave the list.
var exhaustiveDiffers = map[string]string{
	"WithBack":    paramsLost,
	"WithBackIn":  paramsLost,
	"WithCheck":   paramsLost,
	"MyBack":      varsLost,
	"MyCheck":     varsLost,
	"Proto6e":     varsLost,
	"Code5":       "Rakudo's :ex loses a group's $/ after its first match: see Differences from Raku",
	"Sig6":        sepSpace,
	"Sig7":        sepSpace,
	"Sig9":        sepSpace,
	"RefSpaceSep": sepSpace,
}

const (
	paramsLost = "Rakudo dies when it backtracks into a regex with parameters: see Differences from Raku"
	varsLost   = "Rakudo loses a regex's variables when it backtracks into it: see Differences from Raku"
	sepSpace   = "a rule's repeat with a separator leaves the spaces after it, which Raku takes, by FindAll too: the next commit mends it"
)

// everyWay is every way of matching text that FindAll finds with
// Exhaustive, as scalar data.
func everyWay(g *Grammar, text string, opts ...Option) *scalar.SV {
	return scalar.Value(g.FindAll(text, append(opts, Exhaustive())...))
}

// Exhaustive finds what Raku's :ex does, in the same order, for the cases
// above and every one of rakuCases. It needs raku, and is skipped without.
func TestExhaustiveMatchesRaku(t *testing.T) {
	if _, err := exec.LookPath("raku"); err != nil {
		t.Skip("raku isn't installed")
	}
	cases := slices.Concat(exhaustiveCases, rakuCases)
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
    my $re = EVAL '/<m=.' ~ $g.^name ~ '::TOP>/';
    @out.push: [ $case<inputs>.map: -> $in {
        try { [ $in.match($re, :ex).map({ conv($_<m>) }) ] } // "died: $!"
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
	compared, matches := 0, int64(0)
	differed := map[string]bool{}
	for i, c := range cases {
		g, err := Compile(c.Src, c.uses()...)
		if err != nil {
			t.Errorf("case %d: %v", i, err)
			continue
		}
		for j, input := range c.Inputs {
			got, w := everyWay(g, input), want.Get(i, j)
			for _, m := range got.AV().All() {
				stripMade(m)
			}
			if exhaustiveDiffers[g.Name()] != "" {
				differed[g.Name()] = differed[g.Name()] || got.Diff(w) != ""
				continue
			}
			if w.Kind() != scalar.ArrayRef {
				t.Errorf("%s on %q: Raku %s", c.Src, input, w.Str())
				continue
			}
			compared++
			matches += int64(w.AV().Length())
			if d := got.Diff(w); d != "" {
				t.Errorf("%s on %q: %s\n got: %s\nwant: %s", c.Src, input, d, spans(got), spans(w))
			}
		}
	}
	for name := range exhaustiveDiffers {
		if !differed[name] {
			t.Errorf("%s agrees with Raku, or isn't a case, so it should leave exhaustiveDiffers", name)
		}
	}
	t.Logf("%d texts compared, %d matches", compared, matches)
	if compared < 800 || matches < 1200 {
		t.Error("too few compared")
	}
}

// spans is each match's place and text, for a test's error.
func spans(all *scalar.SV) string {
	var b strings.Builder
	for _, m := range all.AV().All() {
		fmt.Fprintf(&b, "%s-%s %q; ", m.At("from").Str(), m.At("to").Str(), m.At("~").Str())
	}
	return b.String()
}

// texts of a posting's kind, for grammars beside the Raku cases'.
var exhaustiveTexts = []string{"Salary: £45k – £55,000 per annum", "", "££", "aab ab", "ab-cd 12,345"}

// Neither the matcher's fast paths, nor skipping starts, nor rejecting by
// needs changes what Exhaustive finds, and its first match from each
// position is Overlap's.
func TestExhaustiveChangeNothing(t *testing.T) {
	grammars := []*Grammar{pay, payErr, shapes}
	var texts []string
	for _, c := range slices.Concat(exhaustiveCases, rakuCases) {
		g, err := Compile(c.Src, c.uses()...)
		if err != nil {
			t.Fatal(err)
		}
		grammars = append(grammars, g)
		texts = append(texts, c.Inputs...)
	}
	if testing.Short() {
		texts = texts[:80]
	}
	texts = append(texts, exhaustiveTexts...)
	several := 0
	for _, g := range grammars {
		for _, text := range texts {
			var want *scalar.SV
			if limited(func() { want = everyWay(g, text) }) {
				continue
			}
			for name, without := range map[string]func(func()){
				"the fast paths": withoutFastPaths, "needs": withoutNeeds,
				"starts": func(f func()) { defer func() { skipStarts = true }(); skipStarts = false; f() },
			} {
				var got *scalar.SV
				without(func() { got = everyWay(g, text) })
				if d := got.Diff(want); d != "" {
					t.Errorf("%s on %q: without %s: %s", g.Name(), text, name, d)
				}
			}
			firsts, last := scalar.Array(), int64(-1)
			for _, m := range want.AV().All() {
				if from := m.At("from").Int(); from != last {
					last = from
					firsts.Push(m)
				} else {
					several++
				}
			}
			if d := firsts.Diff(g.FindAll(text, Overlap())); d != "" {
				t.Errorf("%s on %q: the first from each position isn't Overlap's: %s", g.Name(), text, d)
			}
		}
	}
	if several < 1000 {
		t.Errorf("only %d matches after a position's first", several)
	}
}

// limited reports whether f stopped at StepLimit.
func limited(f func()) (stopped bool) {
	defer func() {
		if r := recover(); r != nil {
			if _, ok := r.(*StepLimitError); !ok {
				panic(r)
			}
			stopped = true
		}
	}()
	f()
	return false
}

// Only FindAll and its like take Exhaustive; with Overlap it's the same, and
// Outermost isn't allowed with it.
func TestExhaustiveOptions(t *testing.T) {
	g := MustCompile(`grammar A { regex TOP { a+ } }`)
	const want = "aaa@0,aa@0,a@0,aa@1,a@1,a@2"
	if got := overlapping(g.FindAll("aaa", Exhaustive())); got != want {
		t.Errorf("FindAll: %s", got)
	}
	if got := overlapping(g.FindAll("aaa", Exhaustive(), Overlap())); got != want {
		t.Errorf("with Overlap: %s", got)
	}
	if got := overlapping(g.FindAll("aaa", Exhaustive(), Pos(1))); got != "aa@1,a@1,a@2" {
		t.Errorf("from Pos: %s", got)
	}
	if all, err := g.FindAllErr("aaa", Exhaustive()); err != nil || overlapping(all) != want {
		t.Errorf("FindAllErr: %s, %v", overlapping(all), err)
	}
	if _, err := g.FindAllErr("b", Exhaustive()); err == nil {
		t.Error("FindAllErr gives no error when nothing matches")
	}
	var native []string
	for _, m := range g.FindAllNative("aaa", Exhaustive()) {
		native = append(native, fmt.Sprintf("%s@%d", m.Text(), m.From()))
	}
	if got := strings.Join(native, ","); got != want {
		t.Errorf("FindAllNative: %s", got)
	}
	for name, d := range map[string]string{
		"Parse":    g.Parse("aaa", Exhaustive()).Diff(g.Parse("aaa")),
		"Subparse": g.Subparse("aaa", Exhaustive()).Diff(g.Subparse("aaa")),
		"Find":     g.Find("aaa", Exhaustive()).Diff(g.Find("aaa")),
		"Split":    g.Split("baab", Exhaustive()).Diff(g.Split("baab")),
	} {
		if d != "" {
			t.Errorf("%s: %s", name, d)
		}
	}
	// A Re is matched by regexp2, which gives one match from each place.
	if got := overlapping(New("R").Regex("TOP", Re("a+")).FindAll("aaa", Exhaustive())); got != "aaa@0,aa@1,a@2" {
		t.Errorf("a Re: %s", got)
	}
	// The state is used again: nothing of the last search is left on it.
	if got := overlapping(g.FindAll("aaa")); got != "aaa@0" {
		t.Errorf("FindAll afterwards: %s", got)
	}
	for _, text := range []string{"aaa", "b"} {
		func() {
			defer func() {
				if r := recover(); !strings.Contains(fmt.Sprint(r), "one or the other") {
					t.Errorf("with Outermost on %q: panic %v", text, r)
				}
			}()
			g.FindAll(text, Exhaustive(), Outermost())
		}()
	}
}

// Matches that share a capture run its action once, scalar or native, and
// each has a copy of its own.
func TestExhaustiveActions(t *testing.T) {
	seen := func(m *scalar.SV) bool { return m.At("w.~").Str() != "" }
	for _, src := range []string{
		`grammar S { regex TOP { <w> \d* }; token w { \w } }`,
		`grammar S { regex TOP { <w> <?{ seen($/) }> \d* }; token w { \w } }`,
	} {
		g := MustCompile(src, Assertion("seen", seen))
		runs := 0
		all := g.FindAll("a12", Exhaustive(), Actions(map[string]func(*scalar.SV) any{
			"w": func(m *scalar.SV) any { runs++; return map[string]any{"text": m.At("~")} },
		}))
		if got, want := overlapping(all), "a12@0,a1@0,a@0,12@1,1@1,2@2"; got != want {
			t.Errorf("%s: %s, want %s", src, got, want)
		}
		if runs != 3 {
			t.Errorf("%s: %d actions run, want 3, one for each place <w> matched", src, runs)
		}
		all.Get(0).At("w.made").HV().Set("text", "changed")
		all.Get(0).At("w").HV().Set("~", "changed")
		if w := all.Get(1).At("w"); w.At("~").Str() != "a" || w.At("made.text").Str() != "a" {
			t.Errorf("%s: changing one match changed another: %s", src, w.Dump())
		}
		nativeRuns := 0
		native := g.FindAllNative("a12", Exhaustive(), Actions(map[string]func(Match) any{
			"w": func(m Match) any { nativeRuns++; return m.Text() + "!" },
		}))
		if len(native) != 6 || nativeRuns != 3 || native[1].Get("w").Made() != "a!" {
			t.Errorf("%s: %d native matches, %d actions run", src, len(native), nativeRuns)
		}
	}
}

// A search with far too many matches stops at StepLimit, before they take
// much memory, and FindAllErr says where.
func TestExhaustiveLimit(t *testing.T) {
	for _, c := range []struct {
		src, text string
		line      int
		offset    int
	}{
		{`grammar R { regex TOP { [ a | a ]+ } }`, "b\n" + strings.Repeat("a", 60), 2, 2},
		{`grammar R { regex TOP { .* } }`, strings.Repeat("a", 6000), 1, 0},
	} {
		g := MustCompile(c.src)
		if !limited(func() { g.FindAllNative(c.text, Exhaustive()) }) {
			t.Errorf("%s: FindAllNative didn't stop", c.src)
		}
		_, err := g.FindAllErr(c.text[:min(len(c.text), 200)], Exhaustive())
		var e *StepLimitError
		if c.line == 1 {
			if err != nil {
				t.Errorf("%s: a short text stopped: %v", c.src, err)
			}
			continue
		}
		if !errors.As(err, &e) || e.Rule != "TOP" || e.Line != c.line || e.Offset != c.offset {
			t.Errorf("%s: %v", c.src, err)
		}
	}
	// What's kept is counted: 1,000 matches of one character, ten each.
	defer func(old int) { StepLimit = old }(StepLimit)
	StepLimit = 9_000
	g := MustCompile(`grammar N { token TOP { a } }`)
	text := strings.Repeat("a", 1000)
	if limited(func() { g.FindAllNative(text, Overlap()) }) {
		t.Error("Overlap stopped")
	}
	if !limited(func() { g.FindAllNative(text, Exhaustive()) }) {
		t.Error("Exhaustive didn't count what it kept")
	}
}

// Tracing changes nothing that Exhaustive finds.
func TestExhaustiveTrace(t *testing.T) {
	g := MustCompile(`grammar T { regex TOP { <w> b? }; regex w { a+ } }`)
	var b strings.Builder
	if d := g.FindAll("aab", Exhaustive(), Trace(&b)).Diff(g.FindAll("aab", Exhaustive())); d != "" {
		t.Error(d)
	}
	if want := "TOP\n|  w\n|  * MATCH \"aa\"\n* MATCH \"aab\"\nTOP\n|  w\n|  * MATCH \"a\"\n* MATCH \"ab\"\n"; b.String() != want {
		t.Errorf("traced\n%s", b.String())
	}
}
