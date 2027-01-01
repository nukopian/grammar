package grammar

import (
	"runtime"
	"strings"
	"testing"
)

// writes are the calls that write a grammar out.
var writes = []struct {
	name string
	do   func(*Grammar)
}{
	{"EBNF", func(g *Grammar) { g.EBNF() }},
	{"DiagramText", func(g *Grammar) { g.DiagramText() }},
	{"DiagramSVG", func(g *Grammar) { g.DiagramSVG() }},
}

// wrappers are what a piece of a pattern can be put in, any number of times.
var wrappers = [][2]string{
	{"[ ", " b ]"}, {"( ", " )"}, {"( ", " b )"}, {"$<n>=[ ", " ]"}, {"$<n>=( ", " )"}, {"[ ( ", " ) ]"}, {"[ [ <?> ", " ] ]"},
	{"[ ", " ]?"}, {"[ ", " ]*"}, {"[ ", " ]+"}, {"[ ", " ]+:"}, {"[ ", " ]??"}, {"[ ", " ]*?"}, {"[ ", " ]+?"}, {"[ ", " ]+!"},
	{"[ ", " ] ** 2"}, {"[ ", " ] **? 1..3"}, {"[ ", " b ]+?"}, {"[ ( ", " ) ]+?"}, {"[ a ]+ % [ ", " ]"}, {"[ a ]+? %% [ ", " ]"},
	{"[ ", " ]:"}, {"[ :i ", " ]"}, {"[ :!r ", " ]+?"}, {"[ a | ", " ]"}, {"[ ", " | a ]"}, {"[ a || ", " ]"}, {"[ a & ", " ]"},
	{"[ :i ", " | :i b ]"}, {"<?before ", " >"}, {"<!before ", " >"}, {"<?after ", " >"}, {"'(' ~ ')' [ ", " ]"}, {"[ :my $v = 'x'; ", " ]+?"},
}

// Writing a pattern takes work in step with its depth. Had any part of it been
// written twice, as what's in a frugal repeat's brackets was, the work would
// double with each level. Every two things to nest are tried, one in the other.
func TestWritingGrowsWithTheDepth(t *testing.T) {
	nested := func(a, b [2]string, depth int) *Grammar {
		src := "'a'"
		for range depth {
			src = a[0] + b[0] + src + b[1] + a[1]
		}
		g, err := Compile("grammar G { regex TOP { <?before " + src + " > . } }")
		if err != nil {
			return nil // Raku refuses some, and so does grammar
		}
		return g
	}
	tried := 0
	for _, a := range wrappers {
		for _, b := range wrappers {
			small, large := nested(a, b, 3), nested(a, b, 6)
			if small == nil || large == nil {
				continue
			}
			tried++
			for _, w := range writes {
				few := testing.AllocsPerRun(1, func() { w.do(small) })
				many := testing.AllocsPerRun(1, func() { w.do(large) })
				if many > 4*few+100 { // twice the depth; doubling would give 8 to 64 times
					t.Errorf("%s of %s%s…%s%s: %.0f allocations at a depth of 3, and %.0f at 6", w.name, a[0], b[0], b[1], a[1], few, many)
				}
			}
		}
	}
	t.Logf("%d pairs tried", tried)
	if tried < 900 {
		t.Errorf("only %d pairs compiled", tried)
	}
}

// Writing a regex takes work in step with its length, however many of its
// characters can't be seen.
func TestWritingARegexGrowsWithItsLength(t *testing.T) {
	size := func(n int) uint64 {
		src := strings.Repeat("\\\u200b", n)
		var before, after runtime.MemStats
		runtime.ReadMemStats(&before)
		regexText(src)
		runtime.ReadMemStats(&after)
		return after.TotalAlloc - before.TotalAlloc
	}
	if few, many := size(500), size(4000); many > 16*few {
		t.Errorf("%d bytes for 500 characters, and %d for 4,000", few, many)
	}
}
