package grammar

import "testing"

// ExactAcronyms matches only what's written, spacing included: leaving it out
// is JoinedSpacing's. The two share a search that can branch.
func TestExactAcronymsKeepsSpacing(t *testing.T) {
	for _, opts := range [][]ListOption{
		{FoldCase(), ExactAcronyms()}, {ExactAcronyms()}, {FoldCase(), ExactAcronyms(), WholeWords()}, {FoldCase(), ExactAcronyms(), LooseSpacing()},
		{FoldCase(), ExactAcronyms(), JoinedSpacing()},
	} {
		l := NewWordList("l", opts...).Add("pen is").Add("NHS trust")
		joined := l.joined
		g := MustCompile(`grammar G { token TOP { :i @l } }`, l)
		for _, text := range []string{"penis", "NHSTrust"} {
			if got := g.Parse(text).Defined(); got != joined {
				t.Errorf("%d options: %q matches: %v", len(opts), text, got)
			}
			if got := l.Canonical(text) != nil; got != joined {
				t.Errorf("%d options: Canonical knows %q: %v", len(opts), text, got)
			}
		}
		if !g.Parse("Pen is").Defined() || !g.Parse("NHS Trust").Defined() || g.Parse("nhs trust").Defined() {
			t.Errorf("%d options: the phrases as written", len(opts))
		}
	}
}
