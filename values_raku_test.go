package grammar

import (
	"math/rand"
	"strings"
	"testing"
	"time"
)

// What vrMake puts grammars together from: captures, what makes them ready, and what
// reads them.
var (
	vrLeaves = []string{
		"<u>", "<u>", "<u>", "<u>+", "<u>?", "<u> ** 2", "$<u>=<u>", "$<v>=<u>",
		"{}", "{}", "{}", "<?{ yes($/) }>",
		`"$<u>"`, `"$<u>"`, `"$<u>"`, `"$<v>"`, "<p($<u>)>",
		`"-"`, `"-"`,
	}
	vrRound = []string{
		"( X )", "( X )", "( X )", "$<u>=( X )", "<?before X >", "<!before X >", "[ X ]", "$<u>=[ X ]",
		// From here on, what's in them can be given back.
		"( X )+", "( X )?", "[ X ]+", "[ X ]?", "[ X ]+ % '-'", "<u>+ % [ X ]", "[ X | '-' ]", "[ '-' | X ]", "[ X || '-' ]",
	}
	vrKept = 8 // how many of vrRound are never given back
)

// vrMake is a body for a token, at random. It leaves out what's in the reference's
// "Differences from Raku": in Rakudo, what's given back after a {} has run in it can
// still be read, so a {} only goes where nothing is given back.
func vrMake(r *rand.Rand, depth int) string {
	n := 1 + r.Intn(4)
	if depth == 0 {
		n = 2 + r.Intn(4)
	}
	var out []string
	for range n {
		if depth == 2 || r.Intn(3) > 0 {
			out = append(out, vrLeaves[r.Intn(len(vrLeaves))])
			continue
		}
		in, round := vrMake(r, depth+1), vrRound[r.Intn(len(vrRound))]
		if strings.Contains(in, "{") {
			round = vrRound[r.Intn(vrKept)]
		}
		out = append(out, strings.Replace(round, "X", in, 1))
	}
	return strings.Join(out, " ")
}

// A capture that's passed to a rule, or put in a string, has the text it has in Raku: in
// a repeat, a ( … ) or a lookaround, and however many times it was made. Which ones can
// be read where depends on the last {}, so grammars are made at random from all of them.
// Those that don't compile here aren't compared: Raku gives them no error, and a
// capture with nothing in it.
func TestValuesMatchRaku(t *testing.T) {
	needsRaku(t)
	want, seed, procs := 500, 0, 3
	if *sweep != "" {
		var parts int
		parts, seed, procs = swPart(t)
		want, seed = 24*1500/parts, seed+1
	}
	r := rand.New(rand.NewSource(int64(seed)))
	texts := strings.Split("1 1,11 1,111 1,11-1 1,121 2,12-1 2,11-1 1-1,1-1 1,111 11,1111 1,11111,1-1-1,12121,11-11,1211 2", ",")
	last := []string{""}
	for range 4 { // and all those of up to four characters
		var longer []string
		for _, s := range last {
			longer = append(longer, s+"1", s+"2", s+"-")
		}
		texts, last = append(texts, longer...), longer
	}
	var cases []swCase
	had := map[string]bool{}
	for len(cases) < want {
		body := vrMake(r, 0)
		if !strings.Contains(body, `"$`) && !strings.Contains(body, "<p(") || had[body] {
			continue
		}
		had[body] = true
		if _, err := Compile("grammar G { "+swHelpers+"\ntoken t { "+body+" }\n}", swUses()...); err == nil {
			cases = append(cases, swCase{Kind: "token", Body: body, Inputs: texts})
		}
	}
	hung, matched := 0, 0
	for i, res := range swRaku(t, cases, procs, 4*time.Second) {
		if res.hang {
			hung++ // Rakudo repeats an empty match for ever
			continue
		}
		for _, m := range res.match {
			if m.Defined() {
				matched++
			}
		}
		if d := swDiff(cases[i], res); d != "" {
			t.Errorf("token { %s }: %s", cases[i].Body, d)
		}
	}
	if hung > want/50 || matched < want {
		t.Errorf("of %d grammars, %d never ended in Raku, and %d texts matched", want, hung, matched)
	}
	t.Logf("%d grammars of the %d made compile here: %d texts matched", want, len(had), matched)
}
