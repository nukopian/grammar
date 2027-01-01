package grammar

import (
	"maps"
	"regexp"
	"slices"
	"strings"
	"testing"
	"time"
)

// What can be round a piece in a repeat, X here. Most decide whether what it matched is kept.
var swAround = []string{
	"[ X ]", "[ [ X ] ]", "( X )", "[ $<n>=[ X ] ]", "$<n>=[ X ]", "[ :my $v = 'x'; X ]", "[ :i X ]", "[ :!r X ]",
	"[ x || X ]", "[ X || x ]", "[ x | X ]", "[ || X ]", "[ X b? ]", "[ b? [ X ] ]", `[ <?before \w> X ]`, "[ X {} ]",
	"[ [ X ] <?{ yes($/) }> ]", "[ x ~ x [ X ] ]", "[ [ X ]: ]", "[ :!s [ X ] ]", `[ \w+ && [ X ] ]`,
}

// Pieces that can match a text in more than one way.
var swWays = []struct {
	s     string
	empty bool // it can match no text, which Rakudo can repeat for ever
}{
	{"a || ab", false}, {"a | ab", false}, {"<r>", false}, {"a+", false}, {"a+?", false}, {"a+!", false}, {"<w>", false},
	{"@l", false}, {"<@pl>", false}, {"a?", true}, {"a?? b?", true}, {"[ a || ab ] b?", false}, {"<y>", false}, {"<e>", true},
	{"( a || ab )", false}, {"a ** 1..2", false},
}

// swThreesKnown are the differences TestThreePiecesMatchRaku leaves out, beside swKnown's.
// Each is a row in the reference's "Differences from Raku".
var swThreesKnown = []struct {
	why, kind string
	in        *regexp.Regexp
}{
	{"a pattern list in a regex, or with its own :i", "", regexp.MustCompile(`:!?i.*<@pl>|:!r.*<@pl>`)},
	{"a pattern list in a regex, or with its own :i", "regex", regexp.MustCompile(`<@pl>`)},
	{"a repeat with a space after it in a rule", "rule", regexp.MustCompile(`(<w>|a\?\? b\?).*([^+*?][*?]|0\.\.2|1\.\.\*)( %%? ',')? (b )?c$`)},
	{"an alternation between the brackets of a ~", "", regexp.MustCompile(`~ x \[ a \| ab`)},
	{"a | with no brackets of its own, in a ||", "", regexp.MustCompile(`a \| ab \|\||\|\| a \| ab`)},
}

// Three pieces at once: each way of repeating, each thing that can be round a piece, and each
// piece that can match in more than one way, here and in Raku. The sweep takes them in twos.
// What needs three is mostly whether something in a repeat is kept: see record 2027-0004. There
// are 58,590, of which this runs a share, unless it's given -sweep.
func TestThreePiecesMatchRaku(t *testing.T) {
	needsRaku(t)
	parts, part, procs := 76, 7, 3 // not a multiple of the three kinds, or it would take only one
	if *sweep != "" {
		parts, part, procs = swPart(t)
	}
	var cases []swCase
	n := 0
	for _, q := range swQuants {
		for _, sep := range []string{"", " % ','", " %% ','"} {
			for _, around := range swAround {
				for _, way := range swWays {
					if q.s == ":" || q.hi == 0 || way.empty && q.many && sep == "" {
						continue
					}
					for i, kind := range []string{"token", "rule", "regex"} {
						if n++; n%parts != part {
							continue
						}
						texts := "abc aac ac aabc abbc ababc c bc"
						switch {
						case strings.Contains(around, "~"):
							texts = "xabxc xaxc xaxbc xaax,xabxc xax,xabxbc xabxxaxc"
						case sep != "":
							texts = "a,abc ab,a,c ab,bc aa,abc ,abc a,bc abc c"
						}
						body := func(q string) string {
							return strings.Replace(around, "X", way.s, 1) + q + sep + " " + []string{"c", "b c"}[(n/7+i)%2]
						}
						c := swCase{Kind: kind, Body: body(q.s), Inputs: strings.Fields(texts)}
						if sep == " %% ','" && kind != "regex" { // Raku forgets to keep these
							gives := &swQuant{in: &swAtom{}, q: q}
							swGives = 2
							c.Gives = [][2]string{{kind, body(gives.src(func() string { return "" }))}}
							swGives = 0
						}
						cases = append(cases, c)
					}
				}
			}
		}
	}
	hung, matched, known := 0, 0, map[string]int{}
	for i, res := range swRaku(t, cases, procs, 4*time.Second) {
		c := cases[i]
		if res.hang {
			hung++
			continue
		}
		for _, m := range res.match {
			if m.Defined() {
				matched++
			}
		}
		d := swDiff(c, res)
		if d == "" {
			continue
		}
		why := swWhy(c, "")
		for _, k := range swThreesKnown {
			if why == "" && (k.kind == "" || k.kind == c.Kind) && k.in.MatchString(c.Body) {
				why = k.why
			}
		}
		if why == "" {
			t.Errorf("%s { %s }: %s", c.Kind, c.Body, d)
		}
		known[why]++
	}
	if hung > len(cases)/100 || matched < len(cases)/6 { // a rule matches the least
		t.Errorf("of %d grammars, %d never ended in Raku, and %d texts matched", len(cases), hung, matched)
	}
	t.Logf("%d of %d grammars, and %d texts matched", len(cases), n, matched)
	for _, why := range slices.Sorted(maps.Keys(known)) {
		t.Logf("%d left out: %s", known[why], why)
	}
}
