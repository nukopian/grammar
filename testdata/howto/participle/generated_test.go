package main

import (
	"fmt"
	"math/rand"
	"strings"
	"testing"

	"github.com/alecthomas/participle/v2"
)

// The Participle side with the lexer that its experimental generator writes
// from payLexer's rules, in lexer_generated_test.go. Its command, at v2.1.4's
// commit, was given payLexer's JSON:
//
//	participle gen lexer main --name Generated < lexer.json | gofmt
//
// with two rules changed, as the generator can't match either as it is. A
// character on its own that isn't ASCII is compared with one byte, so `£`
// became `[£₤]`; and `.` never matches the text's last character, so it
// became `[^\r\n]`, which means the same here, as Whitespace comes first.
var generatedParser = participle.MustBuild[pRange](
	participle.Lexer(GeneratedLexer),
	participle.Elide("Whitespace"),
	participle.CaseInsensitive("Word"),
)

func withGenerated(text string) (Pay, error) {
	r, err := generatedParser.ParseString("", text)
	if err != nil {
		return Pay{}, err
	}
	return r.pay(), nil
}

// findWithGenerated is findWithParticiple with the generated lexer.
func findWithGenerated(text string) []Pay {
	var found []Pay
	for i := 0; i < len(text); {
		j := strings.Index(text[i:], "£")
		if j < 0 {
			break
		}
		i += j
		r, err := generatedParser.ParseString("", text[i:], participle.AllowTrailing(true))
		if err != nil {
			i += len("£")
			continue
		}
		found = append(found, r.pay())
		i += r.EndPos.Offset
	}
	return found
}

func TestGeneratedAgrees(t *testing.T) {
	for _, text := range []string{one, "£18.50 per hour", "£30,000 to £35,000 PA", "£21k", "£45k – 55,000 pa", "£1 p.a.", "", "x"} {
		a, errA := withParticiple(text)
		b, errB := withGenerated(text)
		if a != b || (errA == nil) != (errB == nil) {
			t.Errorf("%q: %+v %v, generated %+v %v", text, a, errA, b, errB)
		}
	}
	r := rand.New(rand.NewSource(1))
	parts := []string{"£", "£45k", "£45,000", "£18.50", "£7", " ", " ", "-", " – ", " to ", "per", " per annum", " PER Hour", " p.a.", " pa", "k", "é", "1,00", ".", "and ", "£1 per day"}
	for range 50000 {
		var b strings.Builder
		for range 1 + r.Intn(7) {
			b.WriteString(parts[r.Intn(len(parts))])
		}
		text := b.String()
		p, errP := withParticiple(text)
		g, errG := withGenerated(text)
		if p != g || (errP == nil) != (errG == nil) {
			t.Fatalf("%q: %+v %v, generated %+v %v", text, p, errP, g, errG)
		}
		if a, b := findWithParticiple(text), findWithGenerated(text); fmt.Sprint(a) != fmt.Sprint(b) {
			t.Fatalf("%q: found %+v, generated %+v", text, a, b)
		}
	}
	for _, text := range []string{long, long + " ", "We pay £45k – £55,000 per annum, plus a £5k bonus. Weekend shifts: £18.50 per hour."} {
		if a, b := findWithParticiple(text), findWithGenerated(text); fmt.Sprint(a) != fmt.Sprint(b) {
			t.Errorf("%q: found %+v, generated %+v", text[max(0, len(text)-40):], a, b)
		}
	}
}

func BenchmarkParseGenerated(b *testing.B) {
	for b.Loop() {
		withGenerated(one)
	}
}

func BenchmarkFindGenerated(b *testing.B) {
	for b.Loop() {
		findWithGenerated(long)
	}
}
