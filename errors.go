package grammar

import (
	"fmt"
	"slices"
	"strconv"
	"strings"
)

// The limits on a match's work, and the errors that the calls give.

// StepLimit caps the steps one call of Parse, Subparse, Find, FindAll,
// Split, ParseErr or SubparseErr may take, so that a regex rule that
// backtracks badly can't hang the program on an unexpected text, as
// scalar.RegexTimeout does for scalar's regexes. A step is a repeat taking
// an item, an alternation, a rule call, a lookbehind trying a start, or a
// word list's search for a joined spelling trying a place. Past
// the limit, the call panics with a *StepLimitError; ParseErr, SubparseErr,
// FindErr and FindAllErr return it instead. Zero or less means no limit.
//
// It's for the whole program, so set it at startup, before matching: changing
// it while another goroutine matches is a data race. MaxSteps sets the limit
// for one call, and can be given at any time.
//
// A step takes 30 to 70ns on an Apple M2, so the default is about half a
// second. The job-posting grammars here take at most a few hundred thousand
// steps a call.
var StepLimit = 10_000_000

// DepthLimit caps how deeply one call of Parse, Subparse, Find, FindAll,
// Split, ParseErr or SubparseErr may recurse. Matching recurses as it
// goes, a level or so for each item matched, so a long enough match, such
// as a* over a few hundred thousand a's, would run out of stack, and Go
// ends the program when that happens, with no chance to recover. Past the
// limit, the call panics with a *DepthLimitError instead, as StepLimit's
// does; ParseErr, SubparseErr, FindErr and FindAllErr return it. Zero or
// less means no limit. Set it at startup, before matching, as StepLimit is,
// or give MaxDepth to one call.
//
// Each level takes at most about 1 KB of stack, measured over a range of
// grammars, so the default, 250,000 levels, stays within a quarter of Go's
// default stack limit (1 GB on 64-bit systems), and lets a* or .* match
// about 125,000 characters. A program that raises the stack limit with
// debug.SetMaxStack can raise this too.
var DepthLimit = 250_000

// DepthLimitError says a match recursed past DepthLimit, and where: the rule
// being matched, and where in the text its match started.
type DepthLimitError struct {
	Grammar string
	Limit   int

	// Rule is the rule being matched, such as amount, or amount:sym<range>
	// for a proto's variant, found as StepLimitError's is.
	Rule   string
	Offset int // characters (runes) from the start of the text
	Line   int // from 1
	Column int // from 1, in characters
}

func (e *DepthLimitError) Error() string {
	return fmt.Sprintf("grammar %s: match too deep: gave up after %d levels%s (see DepthLimit)",
		e.Grammar, e.Limit, limitWhere(e.Rule, e.Line, e.Column))
}

// StepLimitError says a match ran past StepLimit, and where: the rule being
// matched, and where in the text its match started. That's the rule to look at
// first, but the steps may have been spent anywhere since the match began.
type StepLimitError struct {
	Grammar string
	Limit   int

	// Rule is the rule being matched, such as amount, or amount:sym<range>
	// for a proto's variant. Keeping track of it costs every match a little, so
	// it's found by matching again once the limit is reached. It's empty, and the
	// place 0, only if the second match didn't reach it, as could happen if an
	// assertion's function doesn't always answer the same.
	Rule   string
	Offset int // characters (runes) from the start of the text
	Line   int // from 1
	Column int // from 1, in characters
}

func (e *StepLimitError) Error() string {
	return fmt.Sprintf("grammar %s: match too long: gave up after %d steps%s (see StepLimit)",
		e.Grammar, e.Limit, limitWhere(e.Rule, e.Line, e.Column))
}

// VariableError says a rule used a dynamic variable, such as $*CUR, that
// no rule being matched declares, and that With didn't give. As with
// StepLimitError, Parse, Subparse, Find, FindAll and Split panic with it,
// and ParseErr, SubparseErr, FindErr and FindAllErr return it. It can't be
// found when the grammar compiles, as the rules that call one that uses a
// variable may differ, and so may the options.
type VariableError struct {
	Grammar string
	Name    string // such as $*CUR

	// Rule is the rule that used it, and the rest where in the text its match
	// started, found as StepLimitError's are.
	Rule   string
	Offset int // characters (runes) from the start of the text
	Line   int // from 1
	Column int // from 1, in characters
}

func (e *VariableError) Error() string {
	return fmt.Sprintf("grammar %s: %s isn't there%s: declare it with :my in a rule that calls the one using it, or give it with With",
		e.Grammar, e.Name, limitWhere(e.Rule, e.Line, e.Column))
}

// limitWhere is where a limit error was reached, for its message, or
// nothing when that isn't known.
func limitWhere(rule string, line, column int) string {
	if rule == "" {
		return ""
	}
	return fmt.Sprintf(", in %s from line %d, column %d", rule, line, column)
}

// gaveUp is an error that a match stopped at, which says where: a limit reached, or
// a variable that isn't there.
type gaveUp interface {
	error
	where() whereabouts
}

// whereabouts is where a match gave up, in the error that says so. The rule is empty until
// it's known; see Grammar.sayWhere.
type whereabouts struct {
	rule                 *string
	offset, line, column *int
}

func (e *StepLimitError) where() whereabouts {
	return whereabouts{&e.Rule, &e.Offset, &e.Line, &e.Column}
}
func (e *DepthLimitError) where() whereabouts {
	return whereabouts{&e.Rule, &e.Offset, &e.Line, &e.Column}
}
func (e *VariableError) where() whereabouts {
	return whereabouts{&e.Rule, &e.Offset, &e.Line, &e.Column}
}

// set says that p was in rule, whose match started at pos of in.
func (p whereabouts) set(rule string, in []rune, pos int) {
	*p.rule, *p.offset = rule, pos
	*p.line, *p.column = lineCol(in, pos)
}

// limitErr turns what stopped a match, recovered from a panic, into
// an error, for the methods that return one; it panics again with anything
// else. It's nil when nothing was recovered.
func limitErr(r any) error {
	if r == nil {
		return nil
	}
	if e, ok := r.(gaveUp); ok {
		return e
	}
	panic(r)
}

// ParseError says why a parse failed: the furthest point in the text that
// any part of the grammar reached, and what it expected there. That's
// usually where the mistake is, as everything before it matched something.
// From FindErr and FindAllErr, it says the same of one attempt in a search:
// the one that got furthest past where it started.
type ParseError struct {
	Grammar string
	Offset  int // characters (runes) from the start of the text
	Line    int // from 1
	Column  int // from 1, in characters

	// Expected is what would have matched there, as the grammar writes it:
	// <money> for a rule that couldn't start there, 'text', \d, <[a..z]>,
	// @list, end of text.
	Expected []string

	// Found is the text there, to the end of its line and at most 20
	// characters; empty at the end of a line or of the text.
	Found string

	// From is where the attempt reported started, in characters, so
	// Offset less From is how far it got: Pos, or 0, for ParseErr and
	// SubparseErr; for FindErr and FindAllErr, which try every position,
	// where the attempt reported began, which the message gives too.
	From int

	atEnd                bool
	search               bool // from FindErr or FindAllErr, so the message gives From
	fromLine, fromColumn int
}

// newParseError says where a parse got furthest, and what it expected there.
func newParseError(name string, in []rune, at int, expected []string) *ParseError {
	e := &ParseError{Grammar: name, Offset: at, Expected: slices.Clone(expected), atEnd: at >= len(in)}
	e.Line, e.Column = lineCol(in, at)
	rest := in[at:]
	if i := slices.IndexFunc(rest, isVSpace); i >= 0 {
		rest = rest[:i]
	}
	e.Found = string(rest[:min(len(rest), 20)])
	return e
}

// searched marks e as a report from FindErr or FindAllErr, on the attempt
// that started at from.
func (e *ParseError) searched(in []rune, from int) *ParseError {
	e.From, e.search = from, true
	e.fromLine, e.fromColumn = lineCol(in, from)
	return e
}

func (e *ParseError) Error() string {
	// When every expectation is under :i, say so once, at the end.
	items, suffix := e.Expected, ""
	const ci = " (ignoring case)"
	if len(items) > 1 && !slices.ContainsFunc(items, func(s string) bool { return !strings.HasSuffix(s, ci) }) {
		items = slices.Clone(items)
		for i, s := range items {
			items[i] = strings.TrimSuffix(s, ci)
		}
		suffix = ci
	}
	expected := "something else"
	switch n := len(items); n {
	case 0:
	case 1:
		expected = items[0]
	default:
		expected = strings.Join(items[:n-1], ", ") + " or " + items[n-1]
	}
	expected += suffix
	found := strconv.Quote(e.Found)
	switch {
	case e.atEnd:
		found = "end of text"
	case e.Found == "":
		found = "end of line"
	}
	msg := fmt.Sprintf("grammar %s: line %d, column %d: expected %s, found %s", e.Grammar, e.Line, e.Column, expected, found)
	if e.search {
		msg += fmt.Sprintf(" (trying from line %d, column %d)", e.fromLine, e.fromColumn)
	}
	return msg
}
