package grammar

import (
	"slices"
	"unicode"
)

// charSet is a set of characters, or a superset of one: any, or a character in
// runes, or one that some pred accepts. What makes grammar quicker asks it at place
// after place in a text whether a match could start there, or have what it needs.
// It knows nothing of grammars.
type charSet struct {
	any   bool
	runes map[rune]bool
	preds []func(rune) bool

	// ascii has a bit for each character below tabled that has accepts. tabled is
	// 128 once table has worked them out, and 0 before. There's a set for each rule
	// and each branch, so a bool for each character would take more memory.
	ascii  [2]uint64
	tabled uint32

	// one is the only character in the set, if there is just one, as comparing
	// with it is quicker than the table; none, if there are none; or 0. table
	// works it out.
	one rune
}

// none is a charSet's one when no character is in it.
const none = -1

func newCharSet() *charSet { return &charSet{runes: map[rune]bool{}} }

// asciiBit is each ASCII character's bit in a charSet's ascii. Looked up, not worked out,
// it leaves has just small enough for Go to inline.
var asciiBit = func() (bits [128]uint64) {
	for r := range bits {
		bits[r] = 1 << (r % 64)
	}
	return bits
}()

// has reports whether r is in the set.
func (s *charSet) has(r rune) bool {
	if uint32(r) < s.tabled {
		return s.ascii[r>>6]&asciiBit[r] != 0
	}
	return s.hasOther(r)
}

// hasOther is has without the table. It's apart so that has is small enough for Go to
// inline.
//
//go:noinline
func (s *charSet) hasOther(r rune) bool {
	return s.any || s.runes[r] || slices.ContainsFunc(s.preds, func(p func(rune) bool) bool { return p(r) })
}

// table works out has for every ASCII character once, so that a search,
// which asks at every position, mostly looks it up instead of asking each
// pred. s mustn't change after.
func (s *charSet) table() {
	for r := rune(0); r < 128; r++ {
		if s.has(r) {
			s.ascii[r>>6] |= asciiBit[r]
		}
	}
	s.tabled = 128
	if !s.any && len(s.preds) == 0 && len(s.runes) <= 1 {
		s.one = none
		for r := range s.runes {
			s.one = r
		}
	}
}

// addRune adds r, and with ci its other cases.
func (s *charSet) addRune(r rune, ci bool) {
	s.runes[r] = true
	if ci {
		for f := unicode.SimpleFold(r); f != r; f = unicode.SimpleFold(f) {
			s.runes[f] = true
		}
	}
}

// addPred adds a class's test, and with ci, a test of the other cases too, as
// a class under :i matches them.
func (s *charSet) addPred(in func(rune) bool, ci bool) {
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

// merge adds what's in o.
func (s *charSet) merge(o *charSet) {
	s.any = s.any || o.any
	for r := range o.runes {
		s.runes[r] = true
	}
	s.preds = append(s.preds, o.preds...)
}
