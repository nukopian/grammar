package grammar

import (
	"fmt"
	"io"
	"strings"
	"sync"
)

// The options that a call to parse or search takes, and how a call reads them.

// Option changes how Parse, Subparse, Find and FindAll match.
type Option func(*options)

type options struct {
	rule       string
	actions    *actions
	pos        int  // where to start, in runes of the NFC text
	overlap    bool // Overlap, or Outermost
	outermost  bool // Outermost
	exhaustive bool // Exhaustive
	onNodes    bool // what's made is kept on the matches; see builder
	trace      io.Writer
	args       []val   // Args
	vars       *vars   // With
	limits     *limits // MaxSteps and MaxDepth, or nil if given neither
}

// limits are those a call was given, each nil if it wasn't; see newState. They're
// behind a pointer, as every call copies its options and few are given one.
type limits struct{ steps, depth *int }

// limit has set change the limits that a call was given.
func limit(set func(*limits)) Option {
	return func(o *options) {
		if o.limits == nil {
			o.limits = new(limits)
		}
		set(o.limits)
	}
}

// Pos starts matching n characters into the text (of its NFC form, as
// grammars match it), as Raku's :pos does: Parse and Subparse match from
// there, Parse still to the end; Find, FindAll and Split search from
// there. What's before is still there for a lookbehind or a word boundary
// to look at, and the match's positions are still the whole text's. A Pos
// past the end matches nothing; one before the start panics.
func Pos(n int) Option { return func(o *options) { o.pos = n } }

// Overlap has FindAll find a match from each position where one starts, as
// Raku's :ov (:overlap) does, rather than going on from the end of the last
// one: in "in this role you will need", a list with "in this role you will"
// and "you will need" finds both. Each is the match Find would find there,
// so at most one starts at each position. The other methods ignore it, as
// Raku's .parse, .subparse and .split take no :ov, and Find's first match
// is the same either way.
func Overlap() Option { return func(o *options) { o.overlap = true } }

// Outermost has FindAll find the matches Overlap finds, less each one
// wholly inside another, so it implies Overlap. In "in this role you will
// need", "you will need" reaches past the end of "in this role you will"
// and is kept; in "Company Profile", "profile" lies inside "company
// profile" and isn't, so it can't outweigh the phrase it's part of. An
// empty match at another's end is inside it. Raku has no such adverb; the
// other methods ignore it, as they do Overlap.
func Outermost() Option {
	return func(o *options) { o.overlap, o.outermost = true, true }
}

// Exhaustive has FindAll find every way of matching from each position where
// one starts, in the order the matcher tries them, as Raku's :ex
// (:exhaustive) does: with regex { a+ }, "aaa" gives "aaa", "aa" and "a"
// from the start, then "aa" and "a", then "a". Overlap gives only the first
// from each. Two ways of matching the same text are two matches, as in Raku,
// and may differ in their captures. A token never gives anything back, so it
// matches in one way from each position, and so does a word list.
//
// The ways can double with each character, as for regex { [ a | a ]+ }, and
// each is kept, so give it short texts, or a grammar with few ways of
// matching. Each counts towards StepLimit by its size, ten steps or more, so
// a search that finds far too many stops there.
//
// The other methods ignore it, as they do Overlap, which it includes.
// Outermost asks for the opposite, so giving both panics. An action runs once
// for each match and capture, though several matches may share a capture.
func Exhaustive() Option { return func(o *options) { o.exhaustive = true } }

// Rule starts the match at the named rule instead of TOP, as :rule does.
func Rule(name string) Option { return func(o *options) { o.rule = name } }

// Actions has a's methods turn matches into values, as :actions does. When
// a rule matches, the method named after it is called with the match, and
// what it returns is the match's made value: rule amount calls Amount, and
// pay-range and pay_range call PayRange. Methods must be
// func(*scalar.SV) any, or native, as below; rules without a method are
// left alone. A map[string]func(*scalar.SV) any, keyed by rule name, works
// too, a map of any other type panics, and nil means no actions. Methods may
// have value or pointer receivers, whether a is a value or a pointer.
//
// A native action, func(grammar.Match) any, is given a Match, which costs
// much less than scalar data, and is best with ParseNative and the other
// native calls. Its map is a map[string]func(grammar.Match) any, and a
// value's methods may be of both forms. Either form works with any call:
// given to Parse, a native action's value is made, as a scalar one's is, and
// given to ParseNative, a scalar action has scalar data built for it alone.
//
// Actions run once the whole match has succeeded, innermost first, so a
// method can read its subrules' made values. For a rule whose body is a word
// list, perhaps beside lookarounds (see WordList), made already holds the
// canonical value when its action runs, and the action may replace it. Raku runs them as each rule
// matches, even for matches it later backtracks out of; that's only
// visible to actions with side effects.
//
// The match has its own copy of a scalar hash or array an action returns, so
// an action can return one it keeps, from several goroutines at once. One
// with autovivification off already is shared, not copied, which suits a
// big table: make it read-only once, before parsing, with
// Autovivify(false).Lock(), as goroutines can't safely read one that isn't
// locked. ParseNative and the other native calls copy nothing.
//
// A scalar action can write to the match it's given, too. What it writes is in
// Parse's match, and seen by the scalar actions above it, but a native match
// doesn't have it. Return a value instead, and it's made either way.
func Actions(a any) Option {
	return func(o *options) {
		o.actions = newActions(a)
		o.onNodes = o.actions != nil && len(o.actions.natives) > 0
	}
}

// Args gives the rule the match starts at its arguments, as Raku's :args
// does: g.Parse(text, Rule("field"), Args("Salary")). Each is a string or a
// number. A rule given too few or too many panics, as a missing rule does.
func Args(args ...any) Option {
	vs := valuesOf(args)
	for _, v := range vs {
		if _, ok := v.(textVal); !ok {
			panic("grammar: Args takes strings and numbers")
		}
	}
	return func(o *options) { o.args = vs }
}

// With gives the grammar a dynamic variable for this match, as a my $*CUR
// around Raku's .parse does: g.Parse(text, With("CUR", "£")) has $*CUR be
// "£" in every rule, but where one that's matching declares its own. The
// value is a string or a number. Give With once for each variable.
func With(name string, value any) Option {
	name = strings.TrimPrefix(strings.TrimPrefix(name, "$"), "*")
	if !isWordName(name) {
		panic(fmt.Sprintf("grammar: With(%q, …) isn't a variable's name", name))
	}
	v, ok := valueOf(value).(textVal)
	if !ok {
		panic("grammar: With takes a string or a number")
	}
	return func(o *options) { o.vars = &vars{[]string{"*" + name}, []arg{v.arg}, o.vars} }
}

// MaxSteps caps the steps this call may take, in place of StepLimit, which
// says what a step is: g.ParseErr(text, MaxSteps(100_000)) gives up after about
// 5 ms on an Apple M2, where the default is half a second. Past n, the
// call panics with a *StepLimitError, or returns it if it returns an error.
// Zero or less means no limit. Several goroutines can each have their own, where
// StepLimit is one setting for the whole program.
func MaxSteps(n int) Option { return limit(func(l *limits) { l.steps = &n }) }

// MaxDepth caps how deeply this call may recurse, in place of DepthLimit, as
// MaxSteps does for its steps. Past n, the call panics with a *DepthLimitError, or
// returns it. Zero or less means no limit, and then a long enough text
// can run out of stack, which ends the program: see DepthLimit before raising it.
func MaxDepth(n int) Option { return limit(func(l *limits) { l.depth = &n }) }

// Trace writes a trace of the parse to w, in the style of Raku's
// Grammar::Tracer: each rule's name as it's entered, indented by depth,
// then "* MATCH" and the text it matched, or "* FAIL", at its caller's
// depth.
//
//	TOP
//	|  amount
//	|  * MATCH "£30,000"
//	|  period
//	|  * FAIL
//	* FAIL
//
// It traces what the grammar does, so a rule tried by more than one
// branch of an alternation, or by each variant of a proto, is traced each
// time. As in Grammar::Tracer, a rule is traced once each time it's
// called: backtracking into a rule that has matched prints nothing more
// for it, though the rules it calls as it tries again are traced, beside
// it; and built-in rules, such as <ws> and <alpha>, aren't traced unless
// the grammar defines its own. Find, FindAll and Split trace each
// position they try, which leaves out those where no match can start.
// Tracing changes no result. A match stopped by StepLimit or DepthLimit
// leaves the rule it was in open at the end of the trace, and while
// tracing, the error names the innermost traced rule and where its match
// started, as ParseErr's names the innermost rule; ParseErr's can be
// <ws>, which isn't traced.
// What w returns is ignored, so an error writing the trace doesn't stop
// the parse.
func Trace(w io.Writer) Option { return func(o *options) { o.trace = w } }

// prepare applies opts, and panics if Check finds a problem, as a bad regex
// panics in scalar. Check's result is kept until a grammar changes.
func (g *Grammar) prepare(opts []Option) options {
	o := options{rule: "TOP"}
	if len(opts) > 0 {
		o = chosen(opts)
	}
	if o.pos < 0 {
		panic(fmt.Sprintf("grammar %s: Pos(%d) is before the start of the text", g.name, o.pos))
	}
	if gen := generation.Load(); g.checked.Load() != gen {
		if err := g.Check(); err != nil {
			panic(err.Error())
		}
		g.asks.Store(g.asksNatively())
		g.checked.Store(gen)
	}
	if o.actions != nil && (o.exhaustive || g.asks.Load()) {
		// A native assertion can read what an action made, and Exhaustive's
		// matches can share captures, whose actions run once.
		o.onNodes = true
	}
	if o.exhaustive && o.outermost {
		panic(fmt.Sprintf("grammar %s: Exhaustive finds every way of matching, and Outermost leaves out matches inside others: give one or the other", g.name))
	}
	r := g.lookup(o.rule)
	if r == nil {
		panic(fmt.Sprintf("grammar %s: no rule %s", g.name, o.rule))
	}
	if r.params != nil || o.args != nil {
		if wrong := r.wrongArgs(len(o.args)); wrong != "" {
			panic(fmt.Sprintf("grammar %s: this starts at %s: give them with Args", g.name, wrong))
		}
	}
	return o
}

// chosen is the options opts choose. Each is given a pointer, so what it
// points to is on the heap: it's kept from call to call, rather than made
// for each, as a program searching line by line makes many.
func chosen(opts []Option) options {
	p := optionSets.Get().(*options)
	*p = options{rule: "TOP"}
	for _, opt := range opts {
		opt(p)
	}
	o := *p
	*p = options{} // keep nothing alive
	optionSets.Put(p)
	return o
}

var optionSets = sync.Pool{New: func() any { return new(options) }}
