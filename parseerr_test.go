package grammar

import (
	"errors"
	"fmt"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/nukopian/scalar"
)

// BenchmarkParseErr is ParseErr on a text that matches, one that fails near
// its end, and one that reaches StepLimit, set low here.
func BenchmarkParseErr(b *testing.B) {
	run := func(name string, g *Grammar, text string, fails bool) {
		b.Run(name, func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				if _, err := g.ParseErr(text); (err != nil) != fails {
					b.Fatal(err)
				}
			}
		})
	}
	run("match", pay, "£45,000 - £55,000 per annum", false)
	run("fail", pay, "£45,000 - 55,000 per annum", true)
	defer func(s int) { StepLimit = s }(StepLimit)
	StepLimit = 10_000
	run("limit", MustCompile(`grammar B { regex TOP { [ \w+ \s? ]+ '!' } }`), "we are looking for an experienced engineer", true)
}

// limitKind is the kinds of limit in result, as TestTrackLateChangesNothing shows one,
// for each of its lines, or nothing if any line isn't of a limit.
func limitKind(result string) (kinds string) {
	for line := range strings.Lines(result) {
		kind, _, ok := strings.Cut(line, ", in ")
		if !ok || !strings.HasPrefix(kind, "*grammar.StepLimitError") && !strings.HasPrefix(kind, "*grammar.DepthLimitError") {
			return ""
		}
		kinds += kind + "\n"
	}
	return kinds
}

// Tracking failures only once there is one changes no result: not a match,
// what an action made, an error or a trace. Checked for ParseErr and
// SubparseErr over every Raku case's own texts and a sample of the others',
// and the package's test grammars, with limits few reach and ones many do.
//
// One difference is allowed. Tracking tries branches Parse can see won't
// match, so it takes more steps, and could reach a limit on a text Parse
// matches. ParseErr gives Parse's match there now.
//
// A limit can be reached at another place for the same reason. ParseErr gives the one
// where Parse reached it.
//
// For the same reason, tracking can call an action for a branch that Parse
// never tries. ParseErr calls as many as Parse does.
func TestTrackLateChangesNothing(t *testing.T) {
	defer func(s, d int) { trackLate, StepLimit, DepthLimit = true, s, d }(StepLimit, DepthLimit)
	grammars := []*Grammar{pay, payErr, shapes, MustCompile(`grammar B { regex TOP { [ \w+ \s? ]+ '!' } }`)}
	texts := []string{"", "£", "£45,000 - £55,000 per annum", "£45k - 55,000 pa", "aa bb cc", strings.Repeat("9", 60)}
	own := make([][]string, len(grammars)) // each grammar's own texts
	for i := range own {
		own[i] = slices.Clone(texts)
	}
	for _, c := range rakuCases {
		g, err := Compile(c.Src, c.uses()...)
		if err != nil {
			t.Fatal(err)
		}
		grammars = append(grammars, g)
		if own = append(own, slices.Clone(c.Inputs)); g.Name() == "Code10" {
			own[len(own)-1] = append(own[len(own)-1], "3d") // which only tracking calls num's action for
		}
		texts = append(texts, c.Inputs...)
	}
	for i := range own { // a different sample for each
		for j := i % 97; j < len(texts); j += 97 {
			own[i] = append(own[i], texts[j])
		}
	}

	acts := func(calls *int) Option {
		made := func(m *scalar.SV) any { *calls++; return "made " + m.At("~").Str() }
		return Actions(map[string]func(*scalar.SV) any{"TOP": made, "amount": made, "a": made, "num": made})
	}
	// result is what ParseErr or SubparseErr gives, plain, and with actions
	// and a trace.
	result := func(g *Grammar, text string, sub bool) (plain, traced string) {
		parse := g.ParseErr
		if sub {
			parse = g.SubparseErr
		}
		show := func(m *scalar.SV, err error, calls int) string {
			var pe *ParseError
			if errors.As(err, &pe) {
				return fmt.Sprintf("%T %+v %v", err, *pe, err)
			}
			if err != nil {
				return fmt.Sprintf("%T %+v", err, err)
			}
			return fmt.Sprint("match ", m.Dump(), calls, " action calls")
		}
		m, err := parse(text)
		plain = show(m, err, 0)
		calls := 0
		m, err = parse(text, acts(&calls))
		plain += "\n" + show(m, err, calls)
		var trace strings.Builder
		m, err = parse(text, Trace(&trace))
		return plain, show(m, err, 0) + "\n" + trace.String()
	}
	parsed := func(g *Grammar, text string, sub bool) string {
		parse := g.Parse
		if sub {
			parse = g.Subparse
		}
		return fmt.Sprint("match ", parse(text).Dump(), 0, " action calls\n")
	}
	calls := func(g *Grammar, text string, sub bool) string {
		parse, n := g.Parse, 0
		if sub {
			parse = g.Subparse
		}
		parse(text, acts(&n))
		return fmt.Sprint("}", n, " action calls")
	}
	lastCalls := regexp.MustCompile(`\}\d+ action calls$`)
	kinds := map[string]int{}
	for _, limits := range [][2]int{{20_000, DepthLimit}, {12, 0}, {20_000, 12}} {
		StepLimit, DepthLimit = limits[0], limits[1]
		for i, g := range grammars {
			for _, text := range own[i] {
				for _, sub := range []bool{false, true} {
					trackLate = true
					late, lateTrace := result(g, text, sub)
					trackLate = false
					always, alwaysTrace := result(g, text, sub)
					where := fmt.Sprintf("limits %v, %s on %q, sub %v", limits, g.Name(), text, sub)
					if late != always && limitKind(late) != "" && limitKind(late) == limitKind(always) {
						kinds["the limit reached elsewhere"]++
						continue
					}
					if lateTrace != alwaysTrace {
						t.Fatalf("%s, traced:\n late: %s\n always: %s", where, lateTrace, alwaysTrace)
					}
					if n := lastCalls.FindString(late); late != always && n != "" &&
						lastCalls.ReplaceAllString(late, "") == lastCalls.ReplaceAllString(always, "") {
						if want := calls(g, text, sub); n != want {
							t.Fatalf("%s: %s, but Parse has %s", where, n, want)
						}
						kinds["fewer action calls"]++
					} else if late != always {
						limited := strings.HasPrefix(always, "*grammar.StepLimitError") || strings.HasPrefix(always, "*grammar.DepthLimitError")
						if !limited || !strings.HasPrefix(late, parsed(g, text, sub)) {
							t.Fatalf("%s:\n late: %s\n always: %s", where, late, always)
						}
						kinds["matches past the old limit"]++
					}
					for _, kind := range []string{"*grammar.ParseError", "*grammar.StepLimitError", "*grammar.DepthLimitError", "action calls"} {
						if strings.Contains(late, kind) {
							kinds[kind]++
						}
					}
				}
			}
		}
	}
	if len(kinds) != 7 {
		t.Errorf("not every kind of result was compared: %v", kinds)
	}
	t.Log(kinds)
}

// An assertion that changes its mind can make the second try match where
// the first didn't. ParseErr gives that match, not an error that explains
// nothing.
func TestParseErrChangedMind(t *testing.T) {
	calls := 0
	g := MustCompile(`grammar G { token TOP { a <?{ second($/) }> } }`,
		Assertion("second", func(*scalar.SV) bool { calls++; return calls == 2 }))
	if m, err := g.ParseErr("a"); err != nil || m.At("~").Str() != "a" || calls != 2 {
		t.Errorf("%s, %v after %d calls", m.Dump(), err, calls)
	}
}

// A limit reached inside an action, by another grammar, is returned, as one
// reached in matching is, and the action isn't run again.
func TestParseErrLimitInAction(t *testing.T) {
	defer func(s int) { StepLimit = s }(StepLimit)
	StepLimit = 50
	inner := MustCompile(`grammar Inner { regex TOP { [ \w+ \s? ]+ '!' } }`)
	calls := 0
	_, err := MustCompile(`grammar Outer { token TOP { a } }`).ParseErr("a", Actions(map[string]func(*scalar.SV) any{
		"TOP": func(*scalar.SV) any { calls++; return inner.Parse("we are looking for an engineer") },
	}))
	var limit *StepLimitError
	if !errors.As(err, &limit) || limit.Grammar != "Inner" || calls != 1 {
		t.Errorf("%v after %d calls", err, calls)
	}
}
