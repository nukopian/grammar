package grammar

import (
	"bytes"
	"encoding/json"
	"os/exec"
	"strings"
	"testing"
)

// layouts are grammars whose rules and declarations are laid out in
// different ways on a line. Raku needs a new line, a ; or a } after the
// } that ends a rule or a grammar, so some it refuses; grammar refuses
// the same ones.
var layouts = []string{
	// Arguments straight after the name, and escapes in double quotes.
	"grammar G { token TOP { <f('a')> <f: 'a'> <k=f('a')> }; token f($x) { $x } }",
	"grammar G { token TOP { <f ('a')> }; token f($x) { $x } }",
	"grammar G { token TOP { <f : 'a'> }; token f($x) { $x } }",
	"grammar G { token TOP { <k=f ('a')> }; token f($x) { $x } }",
	"grammar G { token TOP { <.f ('a')> }; token f($x) { $x } }",
	`grammar G { token TOP { "\q" } }`,
	`grammar G { token TOP { "\d" } }`,
	`grammar G { token TOP { "\x" } }`,
	`grammar G { token TOP { "\x[4" } }`,
	`grammar G { token TOP { "\_" } }`,
	`grammar G { token TOP { '\d' } }`,
	"grammar G { token TOP { a } }",
	"grammar G { token TOP { <b> }; token b { b } }",
	"grammar G { token TOP { <b> } token b { b } }",
	"grammar G { token TOP { <b> } # a comment\n token b { b } }",
	"grammar G { token TOP { <b> }\t\n\ttoken b { b } }",
	"grammar G {\n  token TOP { a }   }",
	"grammar G { proto token x {*} token x:sym<a> { a } token TOP { <x> } }",
	"grammar G { proto token x {*}\n token x:sym<a> { a }\n token TOP { <x> } }",
	"grammar G { proto token x {*}; token x:sym<a> { a }; token TOP { <x> } }",
	"grammar G { token TOP { a } } grammar H { token TOP { b } }",
	"grammar G { token TOP { a } }; grammar H { token TOP { b } }",
	"grammar G { token TOP { a } }\ngrammar H { token TOP { b } }",
	"role R { token r { a } } grammar G does R { token TOP { <r> } }",
	"role R { token r { a } }\ngrammar G does R { token TOP { <r> } }",
	"grammar G { token TOP { a }; }",
	"grammar G { token TOP { a } };",
	"grammar G { token TOP { a } } # done",
}

func TestLayoutErrors(t *testing.T) {
	for _, c := range []struct{ src, want string }{
		{"grammar G { token TOP { <b> } token b { b } }", "line 1, column 31: put a new line or ; after the } that ends rule TOP, as Raku needs"},
		{"grammar G { proto token x {*} token x:sym<a> { a } }", "after the } that ends proto x"},
		{"grammar G { token TOP { <x> }\n proto token x {*}\n token x:sym<a> { a } token x:sym<b> { b } }", "after the } that ends rule x:sym<a>"},
		{"grammar G { token TOP { a } } grammar H { token TOP { b } }", "column 31: put a new line or ; after the } that ends grammar G"},
		{"role R { token r { a } } grammar G does R { token TOP { <r> } }", "after the } that ends role R"},
	} {
		_, err := Compile(c.src)
		if err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%q: %v, want %q", c.src, err, c.want)
		}
	}
}

// TestLayoutsMatchRaku compiles each layout in grammar and in Raku, and
// checks the two accept the same ones.
func TestLayoutsMatchRaku(t *testing.T) {
	if _, err := exec.LookPath("raku"); err != nil {
		t.Skip("raku isn't installed")
	}
	in, _ := json.Marshal(layouts)
	const script = `
use MONKEY-SEE-NO-EVAL;
for @(Rakudo::Internals::JSON.from-json($*IN.slurp)) -> $src {
    my $ok = so try { EVAL $src.subst(/^^ \h* (grammar | role) >>/, { "my $0" }, :g); True };
    say $ok ?? 'ok' !! 'refused';
}
`
	cmd := exec.Command("raku", "-e", script)
	cmd.Stdin = bytes.NewReader(in)
	out, err := cmd.Output()
	if err != nil {
		t.Fatalf("raku: %v", err)
	}
	answers := strings.Fields(string(out))
	if len(answers) != len(layouts) {
		t.Fatalf("raku answered %d layouts of %d: %q", len(answers), len(layouts), out)
	}
	refused := 0
	for i, src := range layouts {
		_, err := Compile(src)
		if got := map[bool]string{true: "ok", false: "refused"}[err == nil]; got != answers[i] {
			t.Errorf("%q: grammar %s it (%v), Raku %s it", src, map[bool]string{true: "takes", false: "refuses"}[err == nil], err, map[string]string{"ok": "takes", "refused": "refuses"}[answers[i]])
		}
		if answers[i] == "refused" {
			refused++
		}
	}
	if refused == 0 || refused == len(layouts) {
		t.Errorf("Raku refused %d of %d layouts: the test needs some of each", refused, len(layouts))
	}
}
