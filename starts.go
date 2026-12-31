package grammar

import (
	"slices"
	"strings"
	"unicode"

	"github.com/dlclark/regexp2"
	"github.com/nukopian/scalar"
)

// Find and FindAll try a grammar at each position in the text in turn. Most
// positions can't start a match: pay can only start at a £. So they work
// out, from the grammar, every character a match can start with, and skip
// the positions where none does. A regex terminal (Re) that a match can start
// with is asked where it next matches, and the positions before that are
// skipped. The working out is cautious: where it can't tell, as with a rule
// that can match nothing, it skips nothing.

// skipStarts has a search pass over places where no match can start. Tests
// turn it off to check that it changes no results.
var skipStarts = true

// starts are the characters a match can start with, or more: any, or a
// character in runes, or one some pred accepts, or a position where one of
// res matches.
type starts struct {
	any   bool
	runes map[rune]bool
	preds []func(rune) bool
	res   []*regexp2.Regexp // regex terminals' patterns, unanchored

	// ascii is what has says for each ASCII character, once tabled says
	// it's been worked out; see table.
	ascii  [2]uint64
	tabled bool

	// one is the only character a match can start with, if there is just one,
	// or 0: comparing with it is quicker than the table.
	one rune
}

// has reports whether a match can start with r, as far as the characters
// say. A regex in res can start a match where has says no: ask a scan.
func (s *starts) has(r rune) bool {
	if s.tabled && r >= 0 && r < 128 {
		return s.ascii[r>>6]&(1<<(r&63)) != 0
	}
	return s.any || s.runes[r] || slices.ContainsFunc(s.preds, func(p func(rune) bool) bool { return p(r) })
}

// table works out has for every ASCII character once, so that a search,
// which asks at every position, mostly looks it up instead of asking each
// pred. s mustn't change after.
func (s *starts) table() {
	for r := rune(0); r < 128; r++ {
		if s.has(r) {
			s.ascii[r>>6] |= 1 << (r & 63)
		}
	}
	s.tabled = true
	if !s.any && len(s.preds) == 0 && len(s.runes) == 1 {
		for r := range s.runes {
			s.one = r
		}
	}
}

// addRune adds r, and with ci its other cases.
func (s *starts) addRune(r rune, ci bool) {
	s.runes[r] = true
	if ci {
		for f := unicode.SimpleFold(r); f != r; f = unicode.SimpleFold(f) {
			s.runes[f] = true
		}
	}
}

// addPred adds a class's test, and with ci, a test of the other cases too, as
// a class under :i matches them.
func (s *starts) addPred(in func(rune) bool, ci bool) {
	if !ci {
		s.preds = append(s.preds, in)
		return
	}
	s.preds = append(s.preds, func(r rune) bool {
		if in(r) {
			return true
		}
		for f := unicode.SimpleFold(r); f != r; f = unicode.SimpleFold(f) {
			if in(f) {
				return true
			}
		}
		return false
	})
}

func (s *starts) merge(o *starts) {
	s.any = s.any || o.any
	for r := range o.runes {
		s.runes[r] = true
	}
	s.preds = append(s.preds, o.preds...)
	s.res = append(s.res, o.res...)
}

// startsEntry caches a grammar's starts for each rule searched for,
// until any grammar changes. It's never changed once stored: a rule's
// starts are added to a copy.
type startsEntry struct {
	gen   uint64
	rules map[string]ruleStartsOf

	// before is the phrase needs that the rules had until the last change, for
	// those that still have the same.
	before []*phraseNeeds
}

// phraseNeeds returns the rules' phrase needs. Rules can share them, so some may
// be there more than once: seeing to that would take longer than it saves.
func (e *startsEntry) phraseNeeds() []*phraseNeeds {
	var out []*phraseNeeds
	for _, r := range e.rules {
		if r.phrases != nil {
			out = append(out, r.phrases)
		}
	}
	return out
}

// ruleStartsOf is what a search for a rule works out from the grammar.
type ruleStartsOf struct {
	s        *starts
	empty    bool
	needs    *starts      // see needsOf; nil: none
	phrases  *phraseNeeds // see phrasesOf; nil: none
	anchored bool         // every match starts with ^; see anchorFinder
}

// startsOf returns what a match of rule can start with, and whether it can
// match nothing, in which case it can match anywhere. It's cached.
func (g *Grammar) startsOf(rule string) (*starts, bool) {
	r := g.searchFor(rule)
	return r.s, r.empty
}

// searchFor returns a rule's starts and needs, cached until any grammar
// changes.
func (g *Grammar) searchFor(rule string) ruleStartsOf {
	gen := generation.Load()
	e := g.starts.Load()
	if e == nil {
		e = &startsEntry{gen: gen}
	} else if e.gen != gen {
		e = &startsEntry{gen: gen, before: e.phraseNeeds()}
	}
	if r, ok := e.rules[rule]; ok {
		return r
	}
	had := append(e.phraseNeeds(), e.before...)
	f := &startFinder{g: g, rules: map[string]*ruleStarts{}}
	s := &starts{runes: map[rune]bool{}}
	empty := f.add(&call{name: rule}, false, s)
	s.table()
	r := ruleStartsOf{s: s, empty: empty, needs: g.needsOf(rule), phrases: g.phrasesOf(rule, had),
		anchored: (&anchorFinder{g: g, rules: map[string]bool{}}).rule(rule)}
	rules := map[string]ruleStartsOf{rule: r}
	for k, r := range e.rules {
		rules[k] = r
	}
	g.starts.Store(&startsEntry{gen, rules, e.before})
	return r
}

type startFinder struct {
	g     *Grammar
	rules map[string]*ruleStarts
}

type ruleStarts struct {
	s     *starts
	empty bool
	done  bool // false while it's being worked out
}

// add adds what n can start with to s, and reports whether n can match
// nothing, in which case what follows n can start the match too. ci is
// whether n is under :i.
func (f *startFinder) add(n Node, ci bool, s *starts) bool {
	switch n := n.(type) {
	case lit:
		if len(n.rs) == 0 {
			return true
		}
		s.addRune(n.rs[0], ci)
		return false
	case class:
		if ci && n.raku != nil && n.raku.inCI != nil {
			s.preds = append(s.preds, n.raku.inCI)
		} else {
			s.addPred(n.in, ci)
		}
		return false
	case words:
		l := n.l
		if l.joined && len(l.root.spacing) > 0 {
			// A phrase starts with spacing the text may leave out, so it
			// can start with anything.
			s.preds = append(s.preds, func(rune) bool { return true })
			return false
		}
		if l.fold || ci {
			root := l.rootFold
			acro := l.acro // an acronym starts with its capital, as written
			s.preds = append(s.preds, func(r rune) bool {
				return foldStep(root, unicode.ToLower(r)) != nil || acro && foldStep(root, r) != nil
			})
		} else {
			for r := range l.root.next {
				s.runes[r] = true
			}
		}
		return false
	case anchor, *look, *code, *myVar:
		return true // they match no text, so what follows starts the match
	case *goal:
		return f.add(n.seq(), ci, s)
	case patterns:
		empty := false
		for _, c := range n.l.nodes {
			empty = f.add(c, ci, s) || empty
		}
		return empty
	case conj:
		// Every branch starts where the first does, so its starts will do.
		return f.add(n[0], ci, s)
	case seq:
		for _, c := range n {
			if !f.add(c, ci, s) {
				return false
			}
		}
		return true
	case *alt, first:
		empty := false
		for _, c := range children(n) {
			empty = f.add(c, ci, s) || empty
		}
		return empty
	case *Quant:
		itemEmpty := f.add(n.item, ci, s)
		sepEmpty := true
		if n.sep != nil && (itemEmpty || n.sepFirst()) {
			sepEmpty = f.add(n.sep, ci, s)
		}
		return n.min == 0 || itemEmpty && (n.min <= 1 || sepEmpty)
	case *call:
		r := f.rule(n.name)
		s.merge(r.s)
		return r.empty
	case *mode:
		if n.ci != nil {
			ci = *n.ci
		}
		return f.add(n.inner, ci, s)
	case *group, *named, commit:
		return f.add(children(n)[0], ci, s)
	case re:
		// A match can start only where the pattern matches, which regexp2
		// finds with the pattern unanchored. A pattern that can match
		// empty text could start anywhere; one with \G means something
		// else unanchored.
		if n.empty || strings.Contains(n.pattern, `\G`) {
			break
		}
		opt := regexp2.None
		if ci {
			opt = regexp2.IgnoreCase
		}
		rx := regexp2.MustCompile(`(?:`+n.pattern+`)`, opt)
		rx.MatchTimeout = scalar.RegexTimeout
		s.res = append(s.res, rx)
		return false
	}
	// Anything else could start with anything.
	s.any = true
	return true
}

// rule works out a rule's starts once. A rule reached again while it's
// being worked out could start with anything, as far as this knows.
func (f *startFinder) rule(name string) *ruleStarts {
	if r, ok := f.rules[name]; ok {
		if !r.done {
			return &ruleStarts{s: &starts{any: true}, empty: true}
		}
		return r
	}
	r := &ruleStarts{s: &starts{runes: map[rune]bool{}}}
	f.rules[name] = r
	if rl := f.g.lookup(name); rl != nil {
		r.empty = f.add(rl.body, false, r.s) // :i doesn't reach into a call
	} else {
		r.s.any, r.empty = true, true
	}
	r.done = true
	return r
}

// scan says where in a text a search can start a match of a rule. For each
// regex in its starts, it remembers where the regex next matches, so a
// search asks again only once it has passed that.
type scan struct {
	s     *starts
	last  int  // no match can start after it, as the needs say; at most len(in)
	all   bool // every position up to last can start a match: skip none
	re    bool // there are regexes to ask
	in    []rune
	from  []int  // where each regex was last asked from; -1 before it's asked
	hits  []int  // where it next matches, at or after from; past the end if nowhere
	stuck []bool // it failed, as by running past RegexTimeout: don't skip for it
}

// scanner starts a scan of in for a match of rule. It's a value, so a
// search that has no regex to ask allocates nothing for it.
func (g *Grammar) scanner(rule string, in []rune) scan {
	r := g.searchFor(rule)
	s := r.s
	c := scan{s: s, last: len(in), all: !skipStarts || r.empty || s.any, re: len(s.res) > 0, in: in}
	if skipNeeds && r.needs != nil {
		c.last = lastNeeded(r.needs, in)
	}
	if skipStarts && r.anchored {
		c.last = min(c.last, 0) // only the start of the text can start a match
	}
	if n := len(s.res); n > 0 {
		c.from, c.hits, c.stuck = make([]int, n), make([]int, n), make([]bool, n)
		for i := range c.from {
			c.from[i], c.hits[i] = -1, -1 // not yet asked
		}
	}
	return c
}

// next returns the first position from at on where a match can start, as
// far as the starts say, or one past last if there is none. Positions are
// asked in order, as a search goes. A search spends much of its time
// here, going past characters that can't start a match, so it goes through
// them without a call for each, as far as the first place a regex matches.
func (c *scan) next(at int) int {
	if at > c.last || c.all {
		return at
	}
	end := c.last + 1
	if c.re {
		// The character first: a regex searches the rest of the text, and
		// may run to its timeout, so it's asked only when it has to be.
		if at < len(c.in) && c.s.has(c.in[at]) {
			return at
		}
		for i := range c.s.res {
			hit := c.nextRe(i, at)
			if hit == at {
				return at
			}
			end = min(end, hit)
		}
	}
	in := c.in[:min(end, len(c.in))]
	if one := c.s.one; one != 0 {
		for ; at < len(in); at++ {
			if in[at] == one {
				return at
			}
		}
		return end
	}
	tabled, ascii := c.s.tabled, c.s.ascii
	for ; at < len(in); at++ {
		r := in[at]
		if tabled && uint32(r) < 128 {
			if ascii[r>>6]&(1<<(r&63)) != 0 {
				return at
			}
		} else if c.s.has(r) {
			return at
		}
	}
	return end
}

// nextRe returns the first position from at on where the regex i in the
// starts matches, or one past the end of the text if it doesn't.
func (c *scan) nextRe(i, at int) int {
	if c.stuck[i] {
		return at
	}
	if at < c.from[i] || at > c.hits[i] {
		m, err := c.s.res[i].FindRunesMatchStartingAt(c.in, at)
		c.from[i] = at
		switch {
		case err != nil:
			// A search over the rest of the text can run past
			// RegexTimeout where a match at one position wouldn't, so
			// try every position, as the matcher would without it.
			c.stuck[i] = true
			return at
		case m == nil:
			c.hits[i] = len(c.in) + 1
		default:
			c.hits[i] = m.Index
		}
	}
	return c.hits[i]
}

// Every match of some rules starts with ^, as one reading a line's
// opening does: only the start of the text can start one, though its first
// characters may be almost any. So a search works out, with the starts,
// whether every match starts with ^, and tries only the start. As for
// starts, where it can't tell, it says not.
//
// ^^ isn't worked out: trying only the start of each line cost a search
// that skips most positions, such as BenchmarkFindAll, 5%, wherever the
// check was made (roadmap 2026-0032's record).

// anchorFinder works out whether every match of a node starts with ^,
// each rule's once.
type anchorFinder struct {
	g     *Grammar
	rules map[string]bool
}

// rule reports whether every match of the rule starts with ^. A rule
// reached again while it's being worked out doesn't, as far as this knows.
func (f *anchorFinder) rule(name string) bool {
	if a, ok := f.rules[name]; ok {
		return a
	}
	f.rules[name] = false
	a := false
	if rl := f.g.lookup(name); rl != nil {
		a = f.anchored(rl.body)
	}
	f.rules[name] = a
	return a
}

// matchesNoText reports whether n never matches text, so that what follows
// it starts where it does: an anchor, a lookaround or a code assertion.
func matchesNoText(n Node) bool {
	switch n.(type) {
	case anchor, *look, *code, *myVar:
		return true
	}
	return false
}

// anchored reports whether every match of n starts where ^ holds.
func (f *anchorFinder) anchored(n Node) bool {
	switch n := n.(type) {
	case anchor:
		return n == aStart
	case seq:
		// The first item that matches text decides, unless an anchor
		// before it, matching none, already has.
		for _, c := range n {
			if f.anchored(c) {
				return true
			}
			if !matchesNoText(c) {
				return false
			}
		}
	case *goal:
		return f.anchored(n.seq())
	case *alt, first, patterns:
		cs := children(n)
		return len(cs) > 0 && !slices.ContainsFunc(cs, func(c Node) bool { return !f.anchored(c) })
	case conj:
		// Every branch matches the same text, so one anchored will do.
		return slices.ContainsFunc(n, f.anchored)
	case *Quant:
		return n.min >= 1 && f.anchored(n.item)
	case *call:
		return f.rule(n.name)
	case *mode, *group, *named, commit:
		return f.anchored(children(n)[0])
	}
	return false
}
