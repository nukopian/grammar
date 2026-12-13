package grammar_test

// The tour in docs/HOWTO.md builds a pay grammar step by step. Each step
// is a grammar in a ```raku block after <!-- tour: step -->, and what it
// prints is the ``` block after the <!-- tour: output --> that follows.
// TestTourMatchesRaku runs every step with the code between tour:start and
// tour:end below, which is the guide's program for the tour,
// testdata/howto/tour/main.go, and compares what it prints with the
// guide; then runs it in Rakudo, where that's installed, and compares the
// matches. To fill in the outputs after changing a step:
//
//	go test -run TestTourMatchesRaku -update

import (
	"bytes"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"
	"os/exec"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/nukopian/grammar"
	"github.com/nukopian/scalar"
)

// tour:start
const posting = "We pay £45k – £55,000 per annum, plus a £5k bonus. Weekend shifts: £18.50 per hour."

// run finds every match of the grammar in the posting, and shows each.
func run(src string) {
	g := grammar.MustCompile(src)
	for _, m := range g.FindAll(posting).All() {
		show(m, "")
	}
}

// show prints the text a match matched, then each capture inside it,
// by name, indented beneath it.
func show(m *scalar.SV, indent string) {
	fmt.Printf("%q\n", m.At("~").Str())
	var names []string
	for name := range m.HV().All() {
		if name != "~" && name != "from" && name != "to" {
			names = append(names, name)
		}
	}
	slices.Sort(names)
	for _, name := range names {
		capture := m.HV().Get(name)
		if capture.Kind() == scalar.ArrayRef { // captured more than once
			for _, each := range capture.AV().All() {
				fmt.Printf("%s  %s: ", indent, name)
				show(each, indent+"  ")
			}
			continue
		}
		fmt.Printf("%s  %s: ", indent, name)
		show(capture, indent+"  ")
	}
}

// tour:end

const (
	tourPath    = "docs/HOWTO.md"
	tourProgram = "testdata/howto/tour/main.go"
)

// A whole program in the guide is <!-- program: dir --> before a ```go
// block that's dir's main.go, and, if the guide shows what it prints,
// <!-- program: output --> before a ``` block, ahead of the next program.
var (
	guideProgram = regexp.MustCompile("(?s)<!-- program: (\\S+) -->\n```go\n(.*?)```\n")
	guideOutput  = regexp.MustCompile("(?s)<!-- program: output -->\n```\n(.*?)```\n")
)

// The guide's whole programs are the files in testdata, as written, and
// each runs with go run, printing what the guide says where it shows
// that. To copy a program and its output into the guide after changing
// it:
//
//	go test -run TestHowtoPrograms -update
func TestHowtoPrograms(t *testing.T) {
	gobin, err := exec.LookPath("go")
	if err != nil {
		t.Fatal("the guide's programs are run with go run, and go isn't on the PATH")
	}
	doc, err := os.ReadFile(tourPath)
	if err != nil {
		t.Fatal(err)
	}
	programs := guideProgram.FindAllSubmatchIndex(doc, -1)
	if n := bytes.Count(doc, []byte("<!-- program: ")) - bytes.Count(doc, []byte("<!-- program: output -->")); n != len(programs) {
		t.Fatalf("%s has %d program markers, but %d are followed by a ```go block", tourPath, n, len(programs))
	}
	outputs := guideOutput.FindAllSubmatchIndex(doc, -1)
	updated := slices.Clone(doc)
	for i := len(programs) - 1; i >= 0; i-- { // from the end, so the offsets hold
		p := programs[i]
		dir := string(doc[p[2]:p[3]])
		src, err := os.ReadFile(dir + "/main.go")
		if err != nil {
			t.Fatal(err)
		}
		cmd := exec.Command(gobin, "run", "./"+dir)
		if _, err := os.Stat(dir + "/go.mod"); err == nil {
			// A module of its own, such as the Participle program, whose
			// dependency grammar's users shouldn't fetch: run it there,
			// outside any go.work.
			cmd = exec.Command(gobin, "run", ".")
			cmd.Dir = dir
			cmd.Env = append(os.Environ(), "GOWORK=off")
		}
		var stderr strings.Builder
		cmd.Stderr = &stderr
		out, err := cmd.Output()
		if err != nil {
			t.Fatalf("go run ./%s: %v\n%s", dir, err, stderr.String())
		}
		type part struct {
			what       string
			start, end int
			want       []byte
		}
		parts := []part{{"code", p[4], p[5], src}}
		next := len(doc)
		if i+1 < len(programs) {
			next = programs[i+1][0]
		}
		for _, o := range outputs {
			if o[0] > p[1] && o[0] < next {
				parts = append([]part{{"output", o[2], o[3], out}}, parts...) // the later first
				break
			}
		}
		for _, part := range parts {
			if bytes.Equal(doc[part.start:part.end], part.want) {
				continue
			}
			if !updating() {
				t.Errorf("%s's %s for %s isn't what it should be:\n%s\nrun: go test -run TestHowtoPrograms -update", tourPath, part.what, dir, part.want)
			}
			updated = slices.Concat(updated[:part.start], part.want, updated[part.end:])
		}
	}
	if updating() && !bytes.Equal(updated, doc) {
		if err := os.WriteFile(tourPath, updated, 0o644); err != nil {
			t.Fatal(err)
		}
	}
}

var (
	tourStep   = regexp.MustCompile("(?s)<!-- tour: step -->\n```raku\n(.*?)```\n")
	tourOutput = regexp.MustCompile("(?s)<!-- tour: output -->\n```\n(.*?)```\n")
)

func TestTourMatchesRaku(t *testing.T) {
	doc, err := os.ReadFile(tourPath)
	if err != nil {
		t.Fatal(err)
	}
	steps := tourStep.FindAllSubmatchIndex(doc, -1)
	outputs := tourOutput.FindAllSubmatchIndex(doc, -1)
	if len(steps) == 0 {
		t.Fatalf("%s has no tour steps", tourPath)
	}
	if len(outputs) != len(steps) {
		t.Fatalf("%s has %d tour steps but %d outputs: each step needs one", tourPath, len(steps), len(outputs))
	}

	// The program the guide shows for the tour, which TestHowtoPrograms
	// runs, is the Go that runs here.
	program, err := os.ReadFile(tourProgram)
	if err != nil {
		t.Fatal(err)
	}
	if want := tourSource(t); !strings.Contains(string(program), want) {
		t.Errorf("%s doesn't end with tour_test.go's code between tour:start and tour:end; copy it in:\n%s", tourProgram, want)
	}

	srcs := make([]string, len(steps))
	updated := slices.Clone(doc)
	for i := len(steps) - 1; i >= 0; i-- { // from the end, so the offsets hold
		srcs[i] = string(doc[steps[i][2]:steps[i][3]])
		if outputs[i][0] < steps[i][1] || (i+1 < len(steps) && outputs[i][0] > steps[i+1][0]) {
			t.Fatalf("tour step %d's output isn't between it and the next step", i+1)
		}
		got := printed(t, srcs[i])
		if want := string(doc[outputs[i][2]:outputs[i][3]]); got != want {
			if !updating() {
				t.Errorf("tour step %d prints\n%s\nbut the guide says\n%s\nrun: go test -run TestTourMatchesRaku -update", i+1, got, want)
			}
			updated = slices.Concat(updated[:outputs[i][2]], []byte(got), updated[outputs[i][3]:])
		}
	}
	if updating() && !bytes.Equal(updated, doc) {
		if err := os.WriteFile(tourPath, updated, 0o644); err != nil {
			t.Fatal(err)
		}
	}

	// Raku joins in where it's installed; CI fails if it wasn't compared.
	if _, err := exec.LookPath("raku"); err != nil {
		t.Log("Raku not compared: raku isn't installed")
		return
	}
	searches := make([]rakuSearch, len(srcs))
	for i, src := range srcs {
		searches[i] = rakuSearch{Src: src, Text: posting}
	}
	want := rakuFindAll(t, searches)
	for i, src := range srcs {
		got := grammar.MustCompile(src).FindAll(posting)
		if d := got.Diff(want.Get(i)); d != "" {
			gj, _ := got.MarshalJSON()
			wj, _ := want.Get(i).MarshalJSON()
			t.Errorf("tour step %d matches differently in Raku: %s\n got: %s\nwant: %s", i+1, d, gj, wj)
		}
	}
}

// updating says whether the test was run with -update, the flag that
// internal/docref defines.
func updating() bool {
	f := flag.Lookup("update")
	return f != nil && f.Value.String() == "true"
}

// tourSource is this file's code between tour:start and tour:end.
func tourSource(t *testing.T) string {
	t.Helper()
	src, err := os.ReadFile("tour_test.go")
	if err != nil {
		t.Fatal(err)
	}
	_, after, _ := strings.Cut(string(src), "// tour:start\n")
	code, _, ok := strings.Cut(after, "\n// tour:end\n")
	if !ok {
		t.Fatal("tour_test.go needs // tour:start and // tour:end")
	}
	return code
}

// printed is what run prints for the grammar src.
func printed(t *testing.T, src string) string {
	t.Helper()
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	stdout := os.Stdout
	os.Stdout = w
	done := make(chan string)
	go func() {
		b, _ := io.ReadAll(r)
		done <- string(b)
	}()
	func() {
		defer func() { os.Stdout = stdout; w.Close() }()
		run(src)
	}()
	return <-done
}

// rakuSearch is a grammar to search a text with in Raku, and the word
// lists it uses, as Raku arrays.
type rakuSearch struct {
	Src   string              `json:"src"`  // one grammar or more
	Name  string              `json:"name"` // the one to search with, if there's more than one
	Text  string              `json:"text"`
	Lists map[string][]string `json:"lists,omitempty"`
	Raku  string              `json:"raku,omitempty"` // Raku to run first, such as a code assertion's sub
}

// rakuFindAll finds every match of each search's grammar in its text in
// Raku, as FindAll does: the first match at or after a position, then on
// from its end.
func rakuFindAll(t *testing.T, searches []rakuSearch) *scalar.SV {
	t.Helper()
	in, _ := json.Marshal(searches)
	const script = `
use MONKEY-SEE-NO-EVAL;
sub conv($m) {
    given $m {
        when Match {
            my %h = '~' => ~$m, from => $m.from, to => $m.to;
            for $m.hash.kv -> $k, $v { %h{$k} = conv($v) if $v.defined }
            for $m.list.kv -> $i, $v { %h{~$i} = conv($v) if $v.defined }
            %h
        }
        when Positional { [ $m.map(&conv) ] }
        default { Any }
    }
}
my @out;
for @(Rakudo::Internals::JSON.from-json($*IN.slurp)) -> $s {
    my $prelude = ($s<lists> // {}).pairs.map(-> $p {
        "my \@{$p.key} = " ~ ($p.value.elems ?? $p.value.map({ "'" ~ .subst("\\", "\\\\", :g).subst("'", "\\'", :g) ~ "'" }).join(", ") !! "()") ~ ";\n"
    }).join ~ ($s<raku> // '') ~ "\n";
    my $src = $s<src>.subst(/^^ \h* (grammar | role) >>/, { "my $0" }, :g);
    my $g = EVAL $prelude ~ $src ~ ($s<name> ?? "\n;" ~ $s<name> !! '');
    my $text = $s<text>;
    my @found;
    my $pos = 0;
    while $pos <= $text.chars {
        my $m = $g.subparse($text, :$pos);
        if $m { @found.push: conv($m); $pos = $m.to > $m.from ?? $m.to !! $pos + 1 }
        else  { $pos++ }
    }
    @out.push: @found;
}
print Rakudo::Internals::JSON.to-json(@out, :!pretty);
`
	cmd := exec.Command("raku", "-e", script)
	cmd.Stdin = bytes.NewReader(in)
	var stderr strings.Builder
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		t.Fatalf("raku: %v: %s", err, stderr.String())
	}
	want, err := scalar.FromJSON(out)
	if err != nil {
		t.Fatalf("raku's output: %v", err)
	}
	return want
}
