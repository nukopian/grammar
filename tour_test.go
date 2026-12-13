package grammar_test

// The tour in docs/HOWTO.md builds a pay grammar step by step. Each step
// is a grammar in a ```raku block after <!-- tour: step -->, and what it
// prints is the ``` block after the <!-- tour: output --> that follows.
// TestTourMatchesRaku runs every step with the Go the guide shows, which
// is the code between tour:start and tour:end below, and compares what it
// prints with the guide; then runs it in Rakudo, where that's installed,
// and compares the matches. To fill in the outputs after changing a step:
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

const tourPath = "docs/HOWTO.md"

var (
	tourStep    = regexp.MustCompile("(?s)<!-- tour: step -->\n```raku\n(.*?)```\n")
	tourOutput  = regexp.MustCompile("(?s)<!-- tour: output -->\n```\n(.*?)```\n")
	tourHarness = regexp.MustCompile("(?s)<!-- tour: harness -->\n```go\n(.*?)```\n")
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

	// The Go the guide shows is the Go that runs here.
	harness := tourHarness.FindSubmatch(doc)
	if harness == nil {
		t.Fatalf("%s needs the tour's Go after <!-- tour: harness -->", tourPath)
	}
	if want := tourSource(t); string(harness[1]) != want {
		t.Errorf("%s's tour Go isn't tour_test.go's, between tour:start and tour:end; copy it in:\n%s", tourPath, want)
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
	want := rakuFindAll(t, srcs)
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

// rakuFindAll finds every match of each grammar in the posting in Raku,
// as FindAll does: the first match at or after a position, then on from
// its end.
func rakuFindAll(t *testing.T, srcs []string) *scalar.SV {
	t.Helper()
	in, _ := json.Marshal(map[string]any{"posting": posting, "srcs": srcs})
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
my $in = Rakudo::Internals::JSON.from-json($*IN.slurp);
my $posting = $in<posting>;
my @out;
for @($in<srcs>) -> $src {
    my $g = EVAL $src.subst(/^ \s* grammar >>/, 'my grammar');
    my @found;
    my $pos = 0;
    while $pos <= $posting.chars {
        my $m = $g.subparse($posting, :$pos);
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
