package grammar

import (
	"slices"
	"strings"
	"testing"
)

// verbForms gives the forms of a phrase that starts with a verb, as a
// caller's function might.
func verbForms(phrase string) []string {
	verb, rest, found := strings.Cut(phrase, " ")
	if found {
		rest = " " + rest
	}
	return []string{verb + "s" + rest, verb + "ing" + rest}
}

func TestForms(t *testing.T) {
	german := func(phrase string) []string { return []string{phrase + "in", phrase + "innen"} }
	for _, c := range []struct {
		name       string
		opts       []ListOption
		phrases    []string
		text       string
		want, made string
	}{
		{"a form", []ListOption{Forms(verbForms)}, []string{"visit clients"}, "visiting clients", "visiting clients", "visit clients"},
		{"the phrase itself", []ListOption{Forms(verbForms)}, []string{"visit clients"}, "visit clients", "visit clients", "visit clients"},
		{"no such form", []ListOption{Forms(verbForms)}, []string{"visit clients"}, "visited clients", "", ""},
		{"without the option", nil, []string{"visit clients"}, "visiting clients", "", ""},
		{"FoldCase", []ListOption{Forms(verbForms), FoldCase()}, []string{"Visit"}, "VISITING", "VISITING", "Visit"},
		{"case matters", []ListOption{Forms(verbForms)}, []string{"visit"}, "visitING", "visit", "visit"},
		{"WholeWords", []ListOption{Forms(verbForms), WholeWords()}, []string{"visit"}, "visiting", "visiting", "visit"},
		{"JoinedSpacing", []ListOption{Forms(verbForms), JoinedSpacing()}, []string{"follow up"}, "followingup", "followingup", "follow up"},
		{"LooseSpacing", []ListOption{Forms(verbForms), LooseSpacing()}, []string{"follow up"}, "following-up", "following-up", "follow up"},
		{"the option's place", []ListOption{WholeWords(), FoldCase(), Forms(verbForms)}, []string{"visit"}, "Visits", "Visits", "visit"},
		// Each option is given the phrase as added, so they never multiply.
		{"Plurals as well", []ListOption{Forms(german), Plurals()}, []string{"Entwickler"}, "Entwicklers", "Entwicklers", "Entwickler"},
		{"no plural of a form", []ListOption{Forms(german), Plurals()}, []string{"Entwickler"}, "Entwicklerins", "Entwicklerin", "Entwickler"},
		{"two functions, the first", []ListOption{Forms(verbForms), Forms(german)}, []string{"x"}, "xing", "xing", "x"},
		{"two functions, the second", []ListOption{Forms(verbForms), Forms(german)}, []string{"x"}, "xinnen", "xinnen", "x"},
		{"not a form of a form", []ListOption{Forms(verbForms), Forms(german)}, []string{"x"}, "xingin", "xing", "x"},
		{"ExactAcronyms", []ListOption{FoldCase(), ExactAcronyms(), Forms(verbForms)}, []string{"audit IT"}, "Auditing it", "", ""},
		{"ExactAcronyms, in capitals", []ListOption{FoldCase(), ExactAcronyms(), Forms(verbForms)}, []string{"audit IT"},
			"Auditing IT", "Auditing IT", "audit IT"},
		// Stray spaces in a form don't matter, nor how its accents are written.
		{"spacing and NFC", []ListOption{Forms(func(string) []string { return []string{"  cafe\u0301   work "} })},
			[]string{"barista"}, "caf\u00e9 work", "caf\u00e9 work", "barista"},
		{"nothing given", []ListOption{Forms(func(string) []string { return nil })}, []string{"visit"}, "visits", "visit", "visit"},
		{"an empty form", []ListOption{Forms(func(string) []string { return []string{"", " "} })}, []string{"visit"}, "x", "", ""},
	} {
		l := NewWordList("l", c.opts...)
		for _, p := range c.phrases {
			l.Add(p)
		}
		if got, made := listMatch(l, c.text); got != c.want || made != c.made {
			t.Errorf("%s: %q on %q = %q (made %q), want %q (made %q)", c.name, c.phrases, c.text, got, made, c.want, c.made)
		}
	}
}

// The function is given each phrase, synonyms included, in NFC, with single
// spaces, and its case as written, even where the list ignores case.
func TestFormsGiven(t *testing.T) {
	var given []string
	note := func(phrase string) []string { given = append(given, phrase); return nil }
	NewWordList("l", FoldCase(), Forms(note)).Add("Visit  Clients", " cafe\u0301 ", "").AddAs("X", "PM")
	if want := []string{"Visit Clients", "caf\u00e9", "PM"}; !slices.Equal(given, want) {
		t.Errorf("given %q, want %q", given, want)
	}
	// Rules in the synonym format too.
	given = nil
	if err := NewWordList("l", Forms(note)).AddRules("call on => visit"); err != nil {
		t.Fatal(err)
	}
	slices.Sort(given)
	if want := []string{"call on", "visit"}; !slices.Equal(given, want) {
		t.Errorf("from rules, given %q, want %q", given, want)
	}
}

// Forms are made, not added, as plurals are: Phrases, Len and Ambiguous
// show only what was added, while Canonical knows the forms. A form that
// two phrases share means both.
func TestFormsHidden(t *testing.T) {
	l := NewWordList("l", Forms(func(phrase string) []string {
		return []string{strings.TrimSuffix(phrase, "e") + "ing", phrase}
	})).Add("bath").Add("bathe")
	if got := l.Phrases(); !slices.Equal(got, []string{"bath", "bathe"}) {
		t.Errorf("Phrases() = %q", got)
	}
	if l.Len() != 2 {
		t.Errorf("Len() = %d", l.Len())
	}
	if got := l.Ambiguous(); len(got) != 0 {
		t.Errorf("Ambiguous() = %q, want none", got)
	}
	if got := l.Canonical("bathing"); !slices.Equal(got, []string{"bath", "bathe"}) {
		t.Errorf("Canonical(bathing) = %q", got)
	}
}

// A phrase added as itself beats a form made from another, whichever was
// added first.
func TestFormsRealPhraseWins(t *testing.T) {
	for _, order := range [][2]string{{"build", "building"}, {"building", "build"}} {
		for _, opts := range [][]ListOption{{Forms(verbForms)}, {Forms(verbForms), FoldCase()}} {
			l := NewWordList("l", opts...).Add(order[0]).Add(order[1])
			if _, made := listMatch(l, "building"); made != "building" {
				t.Errorf("added %q: building means %q", order, made)
			}
			if l.Len() != 2 {
				t.Errorf("added %q: Len() = %d", order, l.Len())
			}
		}
	}
}
