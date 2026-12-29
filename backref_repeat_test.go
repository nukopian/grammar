package grammar

import "testing"

// A backreference to a capture made more than once matches the last, and
// those before it that it follows with nothing between, as Raku's
// !BACKREF does: other captures between them don't matter, but text does.
func backrefCases() []rakuCase {
	const rules = ` token x { \w }; token y { \w }; token e { '' }; token w { \w? } }`
	return []rakuCase{
		{Src: `grammar RefPlus { regex TOP { (a)+ $0 b } }`, Inputs: []string{"aab", "aaab", "aaaab", "aaaaaab"}},
		{Src: `grammar RefNamed { token TOP { <x>+ '-' $<x> };` + rules, Inputs: []string{"ab-ab", "ab-b", "a-a", "ab-a b", "ab-abab"}},
		{Src: `grammar RefSep { token TOP { <x>+ % ',' '-' $<x> };` + rules, Inputs: []string{"a,b-b", "a,b-ab", "a,b-a,b", "a-a"}},
		{Src: `grammar RefCount { token TOP { <x> ** 2..3 '-' $<x> };` + rules, Inputs: []string{"ab-ab", "abc-abc", "abc-c", "abc-bc"}},
		{Src: `grammar RefStar { token TOP { (a)* '-' $0 } }`, Inputs: []string{"-", "a-a", "aa-aa", "aa-a", "-a"}},
		{Src: `grammar RefOpt { token TOP { <x> <x>? '-' $<x> };` + rules, Inputs: []string{"a-a", "ab-ab", "ab-b"}},
		{Src: `grammar RefTwice { token TOP { <x> <x> ',' <x> <x> '-' $<x> };` + rules, Inputs: []string{"ab,cd-cd", "ab,cd-d", "ab,cd-abcd"}},
		{Src: `grammar RefInside { token TOP { [ <x> $<x> ]+ };` + rules, Inputs: []string{"aabb", "aabab", "aaaa", "aaabab"}},
		{Src: `grammar RefBetween { token TOP { [ <x> <y> ]+ '-' $<x> };` + rules, Inputs: []string{"abcd-c", "abcd-ac", "abcd-abc"}},
		{Src: `grammar RefEmptyBetween { token TOP { [ <x> <e> ]+ '-' $<x> };` + rules, Inputs: []string{"ab-ab", "ab-b"}},
		{Src: `grammar RefEmptyLast { token TOP { <w>+ % ',' '-' $<w> };` + rules, Inputs: []string{"a,-", "a,-a", "a,b-b"}},
		{Src: `grammar RefEmptyBeside { token TOP { <x> $<x>=[ '' ] '-' $<x> };` + rules, Inputs: []string{"a-a", "a-"}},
		{Src: `grammar RefAlias { token TOP { [ $<k>=<x> ]+ '-' $<k> '-' $<x> };` + rules, Inputs: []string{"ab-ab-ab", "ab-b-b", "ab-ab-b"}},
		{Src: `grammar RefSelfAlias { token TOP { [ $<x>=<x> ]+ '-' $<x> };` + rules, Inputs: []string{"ab-ab", "ab-b"}},
		{Src: `grammar RefLook { token TOP { <x> <x> <?after $<x>=[ \w ]> '-' $<x> };` + rules, Inputs: []string{"ab-ab", "ab-b"}},
		{Src: `grammar RefGroup { token TOP { ( (\w)+ '-' $0 )+ % ',' } }`, Inputs: []string{"ab-ab,cd-cd", "ab-ab,cd-d"}},
		{Src: `grammar RefBack { regex TOP { <x>+ $<x> <x> $<x> };` + rules, Inputs: []string{"ababcc", "abababc", "aabcc", "abbccc", "aabb"}},
		{Src: `grammar RefQuant { token TOP { <x>+ '-' $<x>+ };` + rules, Inputs: []string{"ab-abab", "ab-ab", "ab-abb"}},
		{Src: `grammar RefFold { token TOP { :i <x>+ '-' $<x> };` + rules, Inputs: []string{"ab-ab", "ab-AB"}},
		{Src: `grammar RefAll { token TOP { $<all>=[ <x>+ % ',' ] '-' $<all> };` + rules, Inputs: []string{"a,b-a,b", "a,b-b"}},
	}
}

func init() { rakuCases = append(rakuCases, backrefCases()...) }

// Without Raku, the few that matter most.
func TestBackrefRepeated(t *testing.T) {
	for _, c := range []struct {
		src, text string
		want      bool
	}{
		{`token TOP { <x>+ '-' $<x> }`, "ab-ab", true},
		{`token TOP { <x>+ '-' $<x> }`, "ab-b", false},
		{`token TOP { <x>+ % ',' '-' $<x> }`, "a,b-b", true},
		{`token TOP { <x>+ % ',' '-' $<x> }`, "a,b-ab", false},
	} {
		if got := MustCompile(`grammar G { ` + c.src + `; token x { \w } }`).Parse(c.text).Defined(); got != c.want {
			t.Errorf("%s on %q: %t", c.src, c.text, got)
		}
	}
}
