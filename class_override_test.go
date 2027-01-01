package grammar

import (
	"os/exec"
	"runtime"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
)

// The grammars of TestClassesCallAnExtensionsRules, and the texts each rule is tried on.
const (
	classBase = `grammar A {
	token TOP { <+alpha>+ }
	token n { <-alpha>+ }
	token s { <+alpha +digit>+ }
	token m { <+alnum -digit>+ }
	proto token y {*}
	token y:sym<a> { <+alpha>+ }
	token r($x = 'x') { $x <+alpha> }
	token i { :i <+alpha>+ }
	token c { <TOP> ' ' [ <+alpha> | <+digit> ]+ }
	rule w { <+alpha> <+digit> }
	regex g { <+alpha>+ x }
}`
	classExtended = `grammar B is A { token alpha { x } }`
	classAgain    = `grammar C is B { token digit { y } }`
	classRole     = `role R { token z { <+alpha>+ } }`
	classComposed = `grammar D does R { token alpha { x } }`
)

var (
	classRules = strings.Fields("TOP n s m y r i c w g p")
	classTexts = []string{"ab", "xx", "yy", "12", "1x2", "xX", "x y", "x 1", "ab 1", "xx xy", "a 1", "xxx"}
)

// A class that names a built-in rule calls an extension's own version of it, as in Raku,
// though the extension is compiled after the grammar that has the class.
func TestClassesCallAnExtensionsRules(t *testing.T) {
	list := MustPatternList("pl", `<+alpha>+`)
	a := MustCompile(strings.TrimSuffix(classBase, "}")+"	token p { <@pl> }\n}", list)
	before := a.Parse("ab").Defined()
	b := MustCompile(classExtended, a)
	c := MustCompile(classAgain, b)
	d := MustCompile(classComposed, MustCompile(classRole))

	var got strings.Builder
	for _, rule := range classRules {
		got.WriteString(rule)
		for _, g := range []*Grammar{a, b, c} {
			got.WriteString(" ")
			for _, text := range classTexts {
				got.WriteString(map[bool]string{true: "1", false: "0"}[g.Parse(text, Rule(rule)).Defined()])
			}
		}
		got.WriteString("\n")
	}
	for _, text := range classTexts {
		got.WriteString(map[bool]string{true: "1", false: "0"}[d.Parse(text, Rule("z")).Defined()])
	}
	if !before || !a.Parse("ab").Defined() {
		t.Error("the grammar that was extended matches differently")
	}

	// A search finds what a parse matches, and a change to a grammar is seen.
	if m := b.Find("ab xx").At("~").Str(); m != "xx" {
		t.Errorf("Find gives %q", m)
	}
	late := a.Extend("Late")
	if !late.Parse("ab").Defined() {
		t.Error("an extension with no rules doesn't match")
	}
	late.Token("alpha", Lit("z"))
	if late.Parse("ab").Defined() || !late.Parse("zz").Defined() {
		t.Error("a rule added later isn't called")
	}

	// Several parses at once make the rule once each, or share it.
	var wg sync.WaitGroup
	e := MustCompile(classExtended, a)
	for range 8 {
		wg.Go(func() {
			if e.Parse("ab").Defined() || !e.Parse("xx").Defined() {
				t.Error("parses at once differ")
			}
		})
	}
	wg.Wait()

	if _, err := exec.LookPath("raku"); err != nil {
		t.Skip("raku isn't installed")
	}
	src := "my @pl = '<+alpha>+';\n" + strings.TrimSuffix(classBase, "}") + "token p { <@pl> }\n}\n" +
		classExtended + "\n" + classAgain + "\n" + classRole + "\n" + classComposed + `
my @texts = ` + "'" + strings.Join(classTexts, "', '") + "'" + `;
for <` + strings.Join(classRules, " ") + `> -> $r { say $r, ' ', (A, B, C).map(-> $g { @texts.map({ +so $g.parse($_, :rule($r)) }).join }).join(' ') }
print @texts.map({ +so D.parse($_, :rule<z>) }).join;`
	out, err := exec.Command("raku", "-e", src).CombinedOutput()
	if err != nil {
		t.Fatalf("%v: %s", err, out)
	}
	if got.String() != string(out) {
		t.Errorf("here:\n%s\nin Raku:\n%s", got.String(), out)
	}
}

// Extensions of one grammar that are first used at once each read its rules again for
// themselves. They shared the list of adverbs in force, so one could read a rule as if
// another's :i were on in it, and keep that.
func TestExtensionsReadRulesAtOnce(t *testing.T) {
	a := MustCompile(`grammar A {
	token TOP { <q1> | <q2> }
	token q1 { [ :i zz || b <+alpha> || y <+alpha> ] }
	token q2 { [ zz || c <+alpha> ] }
}`)
	for range 2_000 {
		var wg sync.WaitGroup
		var ready, bad atomic.Int32
		for range 8 {
			b := MustCompile(`grammar B is A { token alpha { x } }`, a)
			wg.Go(func() {
				for ready.Add(1); ready.Load() < 8; {
					runtime.Gosched()
				}
				if !b.Parse("Yx").Defined() || b.Parse("Cx").Defined() {
					bad.Add(1)
				}
			})
		}
		wg.Wait()
		if bad.Load() > 0 {
			t.Fatal("an extension's rules are read with another's adverbs")
		}
	}
}

// A variant that's read again for an extension keeps its place among those as long, so the
// first one declared is still the match, as in Raku.
func TestVariantsReadAgainKeepTheirOrder(t *testing.T) {
	a := MustCompile(`grammar A {
	token TOP { <y> }
	proto token y {*}
	token y:sym<a> { $<p>=[<+alpha>+] }
	token y:sym<b> { $<q>=[\w+] }
}`)
	b := MustCompile(`grammar B is A { token alpha { <[x]> } }`, a)
	for _, g := range []*Grammar{a, b} {
		if m := g.Parse("xx"); m.At("y").At("p").At("~").Str() != "xx" {
			t.Errorf("the first variant isn't the match: %s", m.Dump())
		}
	}
}
