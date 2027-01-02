package grammar

import (
	"math"
	"slices"
	"unicode"
	"unicode/utf8"
)

// charSet is a set of characters, or a superset of one: any, or a character in
// runes, or one that some pred accepts. What makes grammar quicker asks it at place
// after place in a text whether a match could start there, or have what it needs.
// It knows nothing of grammars.
type charSet struct {
	any   bool
	runes map[rune]bool
	preds []func(rune) bool

	// ascii has a bit for each character below tabled that's in the set. tabled is
	// 128 once table has worked them out, and 0 before. A grammar makes a set for each
	// rule, each branch and each character of a literal, so a bool for each character
	// would take much more memory.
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

// has reports whether r is in the set.
func (s *charSet) has(r rune) bool { return s.bit(r) != 0 }

// bit isn't 0 if r is in the set. It's has for what asks at every branch or character:
// Go inlines it, and the != 0 would make it too big for that.
func (s *charSet) bit(r rune) uint64 {
	if uint32(r) < s.tabled {
		return s.ascii[r>>6] & (1 << (r & 63))
	}
	return s.other(r)
}

// other is bit without the table, apart so that bit is small.
//
//go:noinline
func (s *charSet) other(r rune) uint64 {
	if s.any || s.runes[r] || slices.ContainsFunc(s.preds, func(p func(rune) bool) bool { return p(r) }) {
		return 1
	}
	return 0
}

// A search spends most of its time in the next four, going past characters that aren't
// in a set. Each has bit written out, with the table in a local, as that's a quarter to a
// third quicker than asking bit. The set must have its table.

// next returns the first position from at on in in with a character in the set, or the
// end of in if there's none.
func (s *charSet) next(in []rune, at int) int {
	switch s.one {
	case 0:
	case none:
		return max(at, len(in))
	default:
		for ; at < len(in) && in[at] != s.one; at++ {
		}
		return at
	}
	tabled, ascii := s.tabled, s.ascii
	for i, r := range in[min(at, len(in)):] {
		if uint32(r) < tabled {
			if ascii[r>>6]&(1<<(r&63)) != 0 {
				return at + i
			}
		} else if s.other(r) != 0 {
			return at + i
		}
	}
	return max(at, len(in))
}

// last returns the last position in in with a character in the set, or -1.
func (s *charSet) last(in []rune) int {
	tabled, ascii := s.tabled, s.ascii
	for i := len(in) - 1; i >= 0; i-- {
		if r := in[i]; uint32(r) < tabled {
			if ascii[r>>6]&(1<<(r&63)) != 0 {
				return i
			}
		} else if s.other(r) != 0 {
			return i
		}
	}
	return -1
}

// inASCII reports whether text has a character in the set, looking from its end, or
// gives ok as false if it meets one that isn't ASCII first.
func (s *charSet) inASCII(text string) (found, ok bool) {
	ascii := s.ascii
	for i := len(text) - 1; i >= 0; i-- {
		b := text[i]
		if b >= utf8.RuneSelf {
			return false, false
		}
		if ascii[b>>6]&(1<<(b&63)) != 0 {
			return true, true
		}
	}
	return false, true
}

// inText reports whether text has a character in the set, looking from its end.
func (s *charSet) inText(text string) bool {
	ascii := s.ascii
	for i := len(text); i > 0; {
		if b := text[i-1]; b < utf8.RuneSelf {
			if ascii[b>>6]&(1<<(b&63)) != 0 {
				return true
			}
			i--
			continue
		}
		r, size := utf8.DecodeLastRuneInString(text[:i])
		if s.other(r) != 0 {
			return true
		}
		i -= size
	}
	return false
}

// inTable works out the set's ASCII characters, a bit for each.
func (s *charSet) inTable() (ascii [2]uint64) {
	if s.any {
		return [2]uint64{math.MaxUint64, math.MaxUint64}
	}
	for r := range s.runes {
		if uint32(r) < 128 {
			ascii[r>>6] |= 1 << (r & 63)
		}
	}
	if len(s.preds) > 0 {
		for r := range rune(128) {
			if s.other(r) != 0 {
				ascii[r>>6] |= 1 << (r & 63)
			}
		}
	}
	return ascii
}

// table works out has for every ASCII character once, so that a search,
// which asks at every position, mostly looks it up instead of asking each
// pred. s mustn't change after.
func (s *charSet) table() {
	s.ascii, s.tabled = s.inTable(), 128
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
