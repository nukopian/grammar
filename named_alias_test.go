package grammar

import (
	"strings"
	"testing"

	"github.com/nukopian/scalar"
)

// TestNamedAlias: Named round an Alias in Go is $<z>=<q=p>, and the text of
// each, native matches, CheckPath and the syntax a grammar is printed in agree.
func TestNamedAlias(t *testing.T) {
	p := Named("u", Lit("a"))
	for _, c := range []struct {
		node Node
		text string
		kind scalar.Kind
	}{
		{Named("z", Alias("q", "p")), "$<z>=<q=p>", scalar.HashRef},
		{Named("z", AliasOnly("q", "p")), "$<z>=<q=.p>", scalar.HashRef},
		{Named("z", Seq(Alias("q", "p"), Seq())), "", scalar.Undef},
	} {
		g := New("G").Token("TOP", c.node).Token("p", p)
		if got := g.Parse("a").At("z.u").Kind(); got != c.kind {
			t.Errorf("%s: z.u is %v", rakuText(c.node), got)
		}
		if err := g.CheckPath("z.u"); (err == nil) != (c.kind != scalar.Undef) {
			t.Errorf("%s: CheckPath: %v", rakuText(c.node), err)
		}
		if got := g.ParseNative("a").At("z.u"); got.Defined() != (c.kind != scalar.Undef) {
			t.Errorf("%s: a native z.u is %v", rakuText(c.node), got)
		}
		if got := strings.TrimSpace(rakuText(c.node)); c.text != "" && got != c.text {
			t.Errorf("printed %s, not %s", got, c.text)
		}
	}
	a := Alias("q", "p")
	Named("z", a)
	if got := rakuText(a); got != "<q=p>" {
		t.Errorf("Named changed the call it was given: %s", got)
	}
	// Each has the names of the call it was given, and its own.
	three := Named("c", Named("b", a))
	d, e := Named("d", three), Named("e", three)
	if got, want := rakuText(d)+" "+rakuText(e), "$<d>=[ $<c>=[ $<b>=<q=p> ] ] $<e>=[ $<c>=[ $<b>=<q=p> ] ]"; got != want {
		t.Errorf("printed %s, not %s", got, want)
	}
	// What a repeat's item captures counts as read under any of its names.
	for _, name := range []string{"p", "q", "b", "c", "d"} {
		if !captures(d, map[string]bool{name: true}) {
			t.Errorf("%s isn't among the captures of %s", name, rakuText(d))
		}
	}
	if captures(d, map[string]bool{"e": true}) {
		t.Errorf("e is among the captures of %s", rakuText(d))
	}
	// With %%, a name before the item would be for all of the text.
	for _, c := range []struct {
		item Node
		want string
	}{
		{Named("z", a), "[ $<z>=<q=p> ]+ %% ','"},
		{Named("z", Capture(Lit("a"))), "[ $<z>=( 'a' ) ]+ %% ','"},
		{a, "<q=p>+ %% ','"},
		{Backref("z"), "$<z>+ %% ','"},
	} {
		n := Plus(c.item).SepTrailing(Lit(","))
		if got := rakuText(n); got != c.want {
			t.Errorf("printed %s, not %s", got, c.want)
		}
	}
}
