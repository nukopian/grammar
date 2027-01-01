package grammar

import (
	"fmt"
	"math/bits"
	"regexp"
	"strings"
	"sync"
	"sync/atomic"

	"github.com/dlclark/regexp2"
	"github.com/nukopian/scalar"
)

// Regexes from regexp2, as terminals.

type re struct {
	rx, rxI *regexp2.Regexp
	pattern string
	empty   bool    // can match empty text somewhere; see reCanBeEmpty
	span    *reSpan // for a lookbehind
	last    bool    // the last thing in a lookbehind; see markLast
}

// Re matches pattern, a Perl-style regex (as scalar's M takes), at the
// current position. It's one atom: whatever it matches first is final, as
// if it were a token, but in a lookbehind, as After makes, which finds any way
// it can match. As with scalar's regexes, an invalid pattern panics,
// and so does a match that runs longer than scalar.RegexTimeout.
func Re(pattern string) Node {
	pattern = nfc(pattern)
	src := `\G(?:` + pattern + `)`
	n := re{regexp2.MustCompile(src, regexp2.None), regexp2.MustCompile(src, regexp2.IgnoreCase), pattern, reCanBeEmpty(pattern), newReSpan(pattern), false}
	n.rx.MatchTimeout, n.rxI.MatchTimeout = scalar.RegexTimeout, scalar.RegexTimeout
	return n
}

// reCanBeEmpty reports whether pattern can match empty text anywhere, for
// Check's left-recursion test. Matching it against an empty string isn't
// enough: (?=x) and \b match nothing there, but match empty text before an
// x or a word. A zero-width assertion only ever rules matches out, so the
// pattern without its assertions matches everything the pattern does, and
// can match empty text if the pattern can. If the stripped pattern doesn't
// compile, as when a backreference refers to a group inside a lookaround,
// assume it can.
func reCanBeEmpty(pattern string) bool {
	rx, err := regexp2.Compile(`\A(?:`+stripAssertions(pattern)+`)`, regexp2.None)
	if err != nil {
		return true
	}
	ok, err := rx.MatchString("")
	return ok || err != nil
}

// stripAssertions removes pattern's zero-width assertions: lookarounds,
// \b, \B, \A, \z, \Z, \G, ^ and $. Inside a character class, those are
// characters, and stay.
func stripAssertions(pattern string) string {
	rs := []rune(pattern)
	var out []rune
	for i := 0; i < len(rs); i++ {
		switch r := rs[i]; {
		case r == '\\' && i+1 < len(rs):
			if !strings.ContainsRune("bBAzZG", rs[i+1]) {
				out = append(out, r, rs[i+1])
			}
			i++
		case r == '[':
			end := classEnd(rs, i)
			out = append(out, rs[i:end]...)
			i = end - 1
		case r == '^' || r == '$':
		case r == '(' && isLookaround(rs[i+1:]):
			i = groupEnd(rs, i) - 1
		default:
			out = append(out, r)
		}
	}
	return string(out)
}

// isLookaround reports whether rest, the pattern after a (, starts a
// lookaround: ?=, ?!, ?<= or ?<!. (?<name> is a named group.
func isLookaround(rest []rune) bool {
	s := string(rest[:min(len(rest), 3)])
	return strings.HasPrefix(s, "?=") || strings.HasPrefix(s, "?!") || s == "?<=" || s == "?<!"
}

// classEnd returns the index after the character class starting at
// rs[start]. A ] first in the class, or after ^, is a character.
func classEnd(rs []rune, start int) int {
	i := start + 1
	if i < len(rs) && rs[i] == '^' {
		i++
	}
	if i < len(rs) && rs[i] == ']' {
		i++
	}
	for ; i < len(rs); i++ {
		switch rs[i] {
		case '\\':
			i++
		case ']':
			return i + 1
		}
	}
	return len(rs)
}

// groupEnd returns the index after the group starting at rs[start], minding
// nested groups, escapes and classes.
func groupEnd(rs []rune, start int) int {
	depth := 0
	for i := start; i < len(rs); i++ {
		switch rs[i] {
		case '\\':
			i++
		case '[':
			i = classEnd(rs, i) - 1
		case '(':
			depth++
		case ')':
			if depth--; depth == 0 {
				return i + 1
			}
		}
	}
	return len(rs)
}

func (n re) match(st *state, pos int, c *capList, e env, k cont) bool {
	if st.behind && e.ratchet != ratchetOn {
		return n.matchBehind(st, pos, c, e, k)
	}
	end := n.end(st, pos, e.ci)
	if end < 0 {
		st.fail(pos, n, e)
		return false
	}
	return k(end, c)
}

// end is where the pattern's match at pos ends, or -1: the first it finds,
// and in a lookbehind, for a token called there, the first that ends by the
// place, if that's not the same.
func (n re) end(st *state, pos int, ci bool) int {
	if pos > st.end {
		return -1 // past the \n of a \r\n the place is in the middle of
	}
	in := st.in
	if !n.span.looks {
		in = in[:st.end] // so it stops there, in the order it prefers
	}
	end := n.first(in, pos, ci)
	if end <= st.end {
		return end
	}
	st.tick()
	if length := n.span.ofLength(st.in, pos, lengths{0, st.end - pos, ci}); length >= 0 {
		return pos + length
	}
	return -1
}

// first is where the pattern's first match in in at pos ends, or -1.
func (n re) first(in []rune, pos int, ci bool) int {
	rx := n.rx
	if ci {
		rx = n.rxI
	}
	if m := findAt(rx, in, pos); m != nil && m.Index == pos {
		return pos + m.Length
	}
	return -1
}

// matchBehind is match for a pattern written in a lookbehind, which finds any
// way to end at its place: it goes on from each end the pattern can have, not
// only the first regexp2 gives. If it's last, it can only end at the place.
func (n re) matchBehind(st *state, pos int, c *capList, e env, k cont) bool {
	if pos > st.end {
		return false
	}
	if n.last {
		st.tick()
		return n.span.matches(st, pos, st.end, e.ci) && k(st.end, c)
	}
	in := st.in
	if !n.span.looks {
		in = in[:st.end]
	}
	if n.first(in, pos, e.ci) < 0 {
		st.fail(pos, n, e)
		return false // nothing starts here, wherever it might end
	}
	before := st.vars
	var each func(least, most int) bool
	each = func(least, most int) bool {
		if least > most {
			return false
		}
		st.tick()
		length := n.span.within(st, pos, least, most, e.ci)
		if length < 0 {
			return false
		}
		if k(pos+length, c) {
			return true
		}
		st.vars = before
		return each(length+1, most) || each(least, length-1)
	}
	if each(0, st.end-pos) {
		return true
	}
	st.fail(pos, n, e)
	return false
}

func findAt(rx *regexp2.Regexp, in []rune, pos int) *regexp2.Match {
	m, err := rx.FindRunesMatchStartingAt(in, pos)
	if err != nil {
		panic("grammar: " + err.Error())
	}
	return m
}

// reSpan asks whether a pattern can match from one place to another, for a
// lookbehind: any way it can, where regexp2 gives only its first. Its regexes
// are made when they're first needed, as few patterns are in a lookbehind.
type reSpan struct {
	pattern string
	looks   bool // it has an assertion, such as \b, so it has to see all the text
	atomic  bool // it has a (?>…), which takes all that the text it's given has
	oneWay  bool // read backwards, it might not match the same; see readsBack

	whole, back reLazy
	sized       sync.Map // lengths → *regexp2.Regexp
	kept        atomic.Int32
}

func newReSpan(pattern string) *reSpan {
	return &reSpan{
		pattern: pattern,
		looks:   stripAssertions(pattern) != pattern || strings.Contains(pattern, `(?(`), // (?(x)…) looks for an x
		atomic:  strings.Contains(pattern, `(?>`),
		oneWay:  !readsBack(pattern),
	}
}

// lengths are the fewest and the most characters a match may have, with no most
// if it's negative.
type lengths struct {
	least, most int
	ci          bool
}

// maxLengths is how many regexes for lengths a pattern keeps. Those past it
// are made each time.
const maxLengths = 1 << 9

// matches reports whether the pattern can match all of the text from start to
// end.
//
// With no assertion, that's whether it can match to the end of a text cut
// there. One with an assertion has to see what comes after, so it's asked for a
// match of that length, by a regex made for it. Reading back from the end
// mostly saves that: if nothing ends there, or what does starts at start,
// that's the answer.
func (s *reSpan) matches(st *state, start, end int, ci bool) bool {
	if !s.looks {
		m := findAt(s.whole.get(`\G(?:`+s.pattern+`)\z`, ci), st.in[:end], start)
		return m != nil && m.Index == start
	}
	if !s.oneWay {
		if !s.endsAt(st, end, ci) {
			return false
		}
		if st.readBack.start == start {
			return true
		}
	}
	length := end - start
	if length >= 16 {
		// Few patterns match much, so whether this one can match as far as
		// the power of 2 below saves a regex for most lengths.
		if s.ofLength(st.in, start, lengths{1 << (bits.Len(uint(length)) - 1), -1, ci}) < 0 {
			return false
		}
	}
	return s.ofLength(st.in, start, lengths{length, length, ci}) >= 0
}

// endsAt reports whether any match of the pattern ends at end, which it has to
// be able to read backwards from; see readsBack.
func (s *reSpan) endsAt(st *state, end int, ci bool) bool {
	b := &st.readBack
	if b.span != s || b.end != end || b.ci != ci {
		*b = readBack{s, end, ci, s.startOf(st.in, end, ci)}
	}
	return b.start >= 0
}

// readBack is where startOf last found a match to start, for a lookbehind that
// asks of the same end from one start after another.
type readBack struct {
	span  *reSpan
	end   int
	ci    bool
	start int
}

// within is the length of a match at start of from least to most characters, or
// -1. There may be others. Where it can, it's given no more text than that, which
// is sooner than asking for no more, but a (?>…) would give back for it.
func (s *reSpan) within(st *state, start, least, most int, ci bool) int {
	in := st.in
	switch {
	case s.looks:
	case s.atomic:
		in = in[:st.end]
	default:
		in = in[:start+most]
	}
	length := s.ofLength(in, start, lengths{least, -1, ci})
	if length > most {
		length = s.ofLength(in, start, lengths{least, most, ci})
	}
	return length
}

// ofLength is the length of the pattern's first match at start that has one of
// those lengths, or -1.
func (s *reSpan) ofLength(in []rune, start int, l lengths) int {
	var rx *regexp2.Regexp
	if v, ok := s.sized.Load(l); ok {
		rx = v.(*regexp2.Regexp)
	} else {
		// Fewest is asked as not fewer, which reads back no further than
		// that many: (?<=\G[\s\S]{5,}) reads to the start of the text when
		// it fails.
		src := `\G(?:` + s.pattern + `)`
		switch {
		case l.least == l.most:
			src += fmt.Sprintf(`(?<=\G[\s\S]{%d})`, l.least)
		case l.most >= 0:
			src += fmt.Sprintf(`(?<=\G[\s\S]{%d,%d})`, l.least, l.most)
		case l.least > 0:
			src += fmt.Sprintf(`(?<!\G[\s\S]{0,%d})`, l.least-1)
		}
		rx = compileRe(src, l.ci)
		if s.kept.Add(1) <= maxLengths {
			s.sized.Store(l, rx)
		}
	}
	if m := findAt(rx, in, start); m != nil && m.Index == start {
		return m.Length
	}
	return -1
}

// startOf is a place that a match ending at end starts, read back from there by
// regexp2's own lookbehind, or -1. There may be others.
func (s *reSpan) startOf(in []rune, end int, ci bool) int {
	m := findAt(s.back.get(`\G(?<=(?<`+spanStart+`>`+s.pattern+`))`, ci), in, end)
	if m == nil || m.Index != end {
		return -1
	}
	return m.GroupByName(spanStart).Index
}

// spanStart is the group that says where the match startOf finds starts.
const spanStart = "grammar_start"

// readsBack reports whether pattern matches the same texts read backwards, as
// regexp2 reads a lookbehind. A group it refers back to, as \1, \k<x>, \<x> or
// \'x', isn't matched yet, nor is one that a balancing group, (?<x-y>…), takes
// off, and a group that never gives back takes from the other end. \G would be
// the match's end, not its start. What only looks like one of these is taken for
// one, which is always safe.
func readsBack(pattern string) bool {
	for _, s := range []string{`\k`, `\<`, `\'`, `\G`, `(?>`, `(?(`} {
		if strings.Contains(pattern, s) {
			return false
		}
	}
	for d := '1'; d <= '9'; d++ {
		if strings.Contains(pattern, `\`+string(d)) {
			return false
		}
	}
	return !balances.MatchString(pattern)
}

// balances finds a balancing group, (?<x-y>…), (?<-y>…) or either with quotes.
var balances = regexp.MustCompile(`\(\?[<'][^<>'=!()]*-`)

// reLazy is a regex made when it's first needed, as it is and under :i.
type reLazy struct {
	rx, rxI atomic.Pointer[regexp2.Regexp]
}

func (l *reLazy) get(src string, ci bool) *regexp2.Regexp {
	p := &l.rx
	if ci {
		p = &l.rxI
	}
	rx := p.Load()
	if rx == nil {
		rx = compileRe(src, ci)
		p.Store(rx) // another goroutine's, if it was sooner, is the same
	}
	return rx
}

func compileRe(src string, ci bool) *regexp2.Regexp {
	opts := regexp2.RegexOptions(regexp2.None)
	if ci {
		opts = regexp2.IgnoreCase
	}
	rx := regexp2.MustCompile(src, opts)
	rx.MatchTimeout = scalar.RegexTimeout
	return rx
}
