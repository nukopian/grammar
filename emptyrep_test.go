package grammar

import "fmt"

// Repeats of something that can match no text, as Raku has them: one that
// can't go on for ever keeps its empty matches. Raku never returns from the
// others, such as <a>* and <a>+, so they aren't here.
func init() {
	for i, body := range []string{
		"<a>? c?", "<a> ** 2 c?", "<a> ** 0..2 c?", "<a> ** 1..3 c?", "(b*)? c?", "(b*) ** 0..2 c?",
		"[ <a> ]? c?", "[ <a> ] ** 1..2 c?", "<a>?? c", "<a>? % ',' c?", "<a>* % ',' c?", "<a>+ % ',' c?",
		"<a>+ %% ',' c?", "<a> ** 0..2 % ',' c?", "[ <a> || c ]? c?", "[ c <a> ]* c?", "$<x>=[ b* ]? c?", "$<x>=[ b* ] ** 0..2 c?", "<a>? <a>?",
	} {
		for _, kind := range []string{"regex", "token"} {
			rakuCases = append(rakuCases, rakuCase{
				Src:    fmt.Sprintf("grammar Empty%s%c { %s TOP { %s }; %s a { b* } }", kind, 'A'+i, kind, body, kind),
				Inputs: []string{"", "c", "bb", "bbc", "b,b", "b,bc", ",", "b,,", "cbcb"},
			})
		}
	}
}
