package grammar

import (
	"maps"
	"unicode/utf8"
)

// A search is Find, FindAll and the rest going through a text. It asks once, and keeps
// for the next search, what starts.go, needs.go and phrases.go work out from the
// grammar: which texts can't hold a match, and which places in the others can't start
// one. This is where those are put to use.

// ruleStartsOf is what a search for a rule works out from the grammar. It's never
// changed once it's made. A grammar keeps one for each rule searched for (see
// Grammar.starts), until any grammar changes; what a rule had before a change stays until
// it's searched for again, as its phrase needs may be the same still, or another rule's.
type ruleStartsOf struct {
	gen      uint64 // the generation it was worked out at
	s        *starts
	empty    bool
	needs    *charSet     // see needsOf; nil: none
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
func (g *Grammar) searchFor(rule string) *ruleStartsOf {
	gen := generation.Load()
	var all map[string]any
	if kept := g.starts.Load(); kept != nil {
		all = *kept
	}
	last, _ := all[rule].(*ruleStartsOf)
	if last != nil && last.gen == gen {
		return last
	}
	had := func(yield func(*phraseNeeds) bool) {
		if last != nil && last.phrases != nil && !yield(last.phrases) {
			return // the likeliest, so it's first
		}
		for _, r := range all {
			if p := r.(*ruleStartsOf).phrases; p != nil && !yield(p) {
				return
			}
		}
	}
	f := &startFinder{g: g, rules: map[string]*ruleStarts{}}
	s := newStarts()
	empty := f.add(&call{name: rule}, false, s)
	s.table()
	r := &ruleStartsOf{gen: gen, s: s, empty: empty, needs: g.needsOf(rule), phrases: g.phrasesOf(rule, had),
		anchored: (&anchorFinder{g: g, rules: map[string]bool{}}).rule(rule)}
	rules := make(map[string]any, len(all)+1)
	maps.Copy(rules, all)
	rules[rule] = r
	g.starts.Store(&rules)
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
		if one == none {
			return end // only a regex can start a match
		}
		for ; at < len(in); at++ {
			if in[at] == one {
				return at
			}
		}
		return end
	}
	// This is has, by hand: most of a search is spent here, and the table in a
	// local is quicker than asking has for each character.
	s := &c.s.charSet
	tabled, ascii := s.tabled, s.ascii
	for i, r := range in[min(at, len(in)):] {
		if uint32(r) < tabled {
			if ascii[r>>6]&(1<<(r&63)) != 0 {
				return at + i
			}
		} else if s.hasOther(r) {
			return at + i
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

// read returns text in NFC, as runes, for a search for rule, or false if it
// can't hold a match, by the rule's needs. That's worked out before the
// runes are made, as most lines searched are prose with nothing to find, and
// making them costs more than the search would. It reads from the end, as
// lastNeeded does, so that where the text holds a needed character, the two
// stop at the same place.
//
// ASCII text is read as it is, as NFC leaves it alone. NFC can compose a
// needed character from others, so other text is put in NFC first, which
// for nearly all text only checks that it's there already. Text that holds
// a needed character is checked for the phrase needs too, if there are any,
// if it's ASCII (see phrases.go).
func (g *Grammar) read(rule, text string) ([]rune, bool) {
	if !skipNeeds {
		return []rune(nfc(text)), true
	}
	r := g.searchFor(rule)
	if needs := r.needs; needs != nil {
		found, ascii := false, true
		for i := len(text) - 1; i >= 0 && !found && ascii; i-- {
			b := text[i]
			if b >= 128 {
				ascii = false
				break
			}
			found = needs.has(rune(b))
		}
		if !ascii {
			text = nfc(text)
			for i := len(text); i > 0 && !found; {
				c, size := utf8.DecodeLastRuneInString(text[:i])
				i -= size
				found = needs.has(c)
			}
		}
		if !found {
			return nil, false
		}
		if !ascii {
			return []rune(text), true
		}
	}
	if skipPhrases && r.phrases != nil && r.phrases.rejects(text) {
		return nil, false
	}
	return []rune(nfc(text)), true
}
