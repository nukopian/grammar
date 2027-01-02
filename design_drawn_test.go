package grammar_test

import (
	"encoding/json"
	"fmt"
	"go/types"
	"iter"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// The parse and the concepts that docs/DESIGN.md draws; see design_test.go for
// the rest of the page.

// designProgram is the program whose parse is drawn.
const designProgram = "testdata/design"

// waysProgram parses the same text in other ways, for the table of them. It's
// only ever run with the watched copy of the package.
const waysProgram = `package main

import "github.com/nukopian/grammar"

var pay = grammar.MustCompile("grammar Pay { token TOP { <amount> '-' <amount> }; token amount { '£' \\d+ } }")

func main() {
	native := grammar.Actions(map[string]func(grammar.Match) any{
		"amount": func(m grammar.Match) any { return m.Text() },
	})
	pay.Parse("£30-£40")
	pay.ParseNative("£30-£40", native)
	pay.Find("pays £30-£40 an hour")
	pay.FindNative("pays £30-£40 an hour", native)
	pay.Find("pays well")
	pay.ParseErr("£30-£40")
	pay.ParseErr("£30 to £40")
}
`

// ways says what each call of waysProgram's main shows, in order.
var ways = []string{
	"`Parse`", "`ParseNative`, with a native action",
	"`Find`", "`FindNative`, with a native action", "`Find`, in a text that can't hold a match",
	"`ParseErr`", "`ParseErr`, when the text doesn't match",
}

// steps are the functions watched, each with the Go, if any, that says which
// rule it's for. Those that open a call are first. Which ones are worth
// drawing is a choice; the order they run in, and what runs them, isn't.
var steps = []struct{ name, rule string }{
	{"Grammar.Parse", ""}, {"Grammar.ParseNative", ""}, {"Grammar.Find", ""}, {"Grammar.FindNative", ""}, {"Grammar.ParseErr", ""},
	{"Grammar.prepare", ""},
	{"nfc", ""},
	{"Grammar.read", ""},
	{"Grammar.newState", ""},
	{"Grammar.scanner", ""},
	{"Grammar.runState", ""},
	{"call.match", "n.name"},
	{"call.captured", "r.name"},
	{"state.result", ""},
	{"builder.build", ""},
	{"actions.call", "rule"},
	{"state.native", ""},
	{"builder.runActions", "m.rule"},
	{"newParseError", ""},
	{"Grammar.done", ""},
}

const entrySteps = 5 // how many of steps open a call

// watcher is added to the watched copy: watch says that a function has started,
// what it's for, and which watched function it was called from, while a call
// that opens a parse is running.
const watcher = `package grammar

import (
	"fmt"
	"os"
)

var watching []string

func watch(name, rule string, opens bool) func() {
	if len(watching) == 0 && !opens {
		return func() {}
	}
	from := ""
	if len(watching) > 0 {
		from = watching[len(watching)-1]
	}
	fmt.Fprintf(os.Stderr, "watch\t%s\t%s\t%s\n", from, name, rule)
	watching = append(watching, name)
	return func() { watching = watching[:len(watching)-1] }
}
`

// taken is a step a parse took.
type taken struct{ from, name, rule string }

// watched is a call that was watched: its steps in order, and what the
// program printed.
type watched struct {
	steps   []taken
	printed string
}

// watchParses runs designProgram and waysProgram with a copy of the package in
// which each of steps says when it starts. The copy has the files in instead,
// if any, in place of what's on disk, and src is what readSource made of the
// same. It fails if no parse takes one of the steps.
func watchParses(t *testing.T, src packageSource, instead map[string]string) (parse watched, others []watched, err error) {
	t.Helper()
	here, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	type insert struct {
		at   int
		text string
	}
	inserts := map[string][]insert{}
	for i, s := range steps {
		d, ok := src.declared[s.name]
		if !ok || d.body == 0 {
			return parse, nil, fmt.Errorf("%s is a step on the page, and there's no such function", s.name)
		}
		rule := s.rule
		if rule == "" {
			rule = `""`
		}
		inserts[d.file] = append(inserts[d.file], insert{d.body, fmt.Sprintf(" defer watch(%q, %s, %t)();", s.name, rule, i < entrySteps)})
	}
	dir := t.TempDir()
	replace := map[string]string{}
	put := func(path, text string) {
		to := filepath.Join(dir, fmt.Sprintf("%d.go", len(replace)))
		if err := os.WriteFile(to, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
		replace[filepath.Join(here, filepath.FromSlash(path))] = to
	}
	for file, ins := range inserts {
		text, ok := instead[file]
		if !ok {
			b, err := os.ReadFile(file)
			if err != nil {
				t.Fatal(err)
			}
			text = string(b)
		}
		slices.SortFunc(ins, func(a, b insert) int { return b.at - a.at }) // from the end, so the places hold
		for _, in := range ins {
			text = text[:in.at] + in.text + text[in.at:]
		}
		put(file, text)
	}
	put("design_watcher.go", watcher)
	put(designProgram+"/ways/main.go", waysProgram)
	overlay, err := json.Marshal(map[string]any{"Replace": replace})
	if err != nil {
		t.Fatal(err)
	}
	list := filepath.Join(dir, "overlay.json")
	if err := os.WriteFile(list, overlay, 0o644); err != nil {
		t.Fatal(err)
	}
	run := func(program string) ([]watched, error) {
		var out, log strings.Builder
		cmd := exec.Command("go", "run", "-overlay", list, "./"+program)
		cmd.Stdout, cmd.Stderr = &out, &log
		if err := cmd.Run(); err != nil {
			return nil, fmt.Errorf("the watched %s: %v\n%s", program, err, log.String())
		}
		var calls []watched
		for _, line := range strings.Split(log.String(), "\n") {
			f := strings.Split(line, "\t")
			if len(f) != 4 || f[0] != "watch" {
				continue
			}
			if f[1] == "" {
				calls = append(calls, watched{printed: strings.TrimSpace(out.String())})
			}
			c := &calls[len(calls)-1]
			c.steps = append(c.steps, taken{f[1], f[2], f[3]})
		}
		return calls, nil
	}
	drawn, err := run(designProgram)
	if err != nil {
		return parse, nil, err
	}
	if len(drawn) != 1 {
		return parse, nil, fmt.Errorf("%s made %d calls, not one parse", designProgram, len(drawn))
	}
	if others, err = run(designProgram + "/ways"); err != nil {
		return parse, nil, err
	}
	if len(others) != len(ways) {
		return parse, nil, fmt.Errorf("the other ways in made %d calls, and %d are described", len(others), len(ways))
	}
	seen := map[string]bool{}
	for _, c := range append(drawn, others...) {
		for _, s := range c.steps {
			seen[s.name] = true
		}
	}
	for _, s := range steps {
		if !seen[s.name] {
			return parse, nil, fmt.Errorf("%s is a step on the page, and no parse took it", s.name)
		}
	}
	return drawn[0], others, nil
}

// parseDiagram draws a watched parse in Mermaid: a column for each part that
// had something to do, and an arrow for each step, from the part that called.
func parseDiagram(parts []part, src packageSource, parse watched) string {
	column := func(step string) int {
		for i, p := range parts {
			if step != "" && slices.Contains(p.files, src.declared[step].file) {
				return i
			}
		}
		return -1 // the program
	}
	name := func(col int) string {
		if col < 0 {
			return "you"
		}
		return fmt.Sprintf("p%d", col)
	}
	has := map[int]bool{}
	var arrows strings.Builder
	for _, s := range parse.steps {
		from, to := column(s.from), column(s.name)
		has[to] = true
		fmt.Fprintf(&arrows, "  %s->>%s: %s\n", name(from), name(to), strings.TrimSpace(s.name+" "+s.rule))
	}
	var b strings.Builder
	b.WriteString("```mermaid\nsequenceDiagram\n  participant you as Your program\n")
	for i, p := range parts {
		if has[i] {
			fmt.Fprintf(&b, "  participant p%d as %s\n", i, p.name)
		}
	}
	return b.String() + arrows.String() + "```"
}

func stepsTable(src packageSource) string {
	var b strings.Builder
	b.WriteString("| Step | In | What the code says of it |\n|---|---|---|\n")
	for _, s := range steps {
		d := src.declared[s.name]
		fmt.Fprintf(&b, "| `%s` | `%s` | %s |\n", s.name, d.file, inCell(d.does))
	}
	return strings.TrimSpace(b.String())
}

// inCell is s as a table's cell has it: * and < are Go's and Raku's here, not
// Markdown's.
func inCell(s string) string {
	return strings.NewReplacer("|", `\|`, "*", `\*`, "<", `\<`).Replace(s)
}

// waysTable has the steps of each other call, each step once, in the order
// they first ran. The call's own name is left out, as the row has it.
func waysTable(calls []watched) string {
	var b strings.Builder
	b.WriteString("| Call | Its steps, in the order each first runs |\n|---|---|\n")
	for i, c := range calls {
		var names []string
		for _, s := range c.steps[1:] {
			if !slices.Contains(names, s.name) {
				names = append(names, s.name)
			}
		}
		fmt.Fprintf(&b, "| %s | %s |\n", ways[i], codeList(names))
	}
	return strings.TrimSpace(b.String())
}

// concept is one of the page's main ideas, and the Go type that is it.
type concept struct{ idea, typ string }

// concepts are those drawn. Which types they are is a choice; how they relate
// comes from the code.
var concepts = []concept{
	{"grammar", "Grammar"},
	{"rule", "rule"},
	{"node", "Node"},
	{"call to a rule", "call"},
	{"word list", "WordList"},
	{"pattern list", "PatternList"},
	{"code assertion", "code"},
	{"capture", "capList"},
	{"match", "mnode"},
	{"actions", "actions"},
	{"native match", "Match"},
	{"scalar data", "scalar.SV"},
	{"native grammar", "NativeGrammar"},
}

// makers are the functions drawn as arrows, from what each is given to what it
// gives back.
var makers = []struct{ name, from, to string }{
	{"Words", "WordList", "Node"},
	{"state.ruleOf", "call", "rule"},
	{"call.captured", "rule", "capList"},
	{"state.native", "mnode", "Match"},
	{"state.result", "mnode", "scalar.SV"},
}

// conceptArrow goes from a concept to another, by their types: solid for a
// field that holds it, and dotted for the rest.
type conceptArrow struct {
	from, to, label string
	dotted          bool
}

// typeName is a named type as the page has it, without its package if it's
// grammar's own.
func typeName(pkg *types.Package, t *types.Named) string {
	if o := t.Obj(); o.Pkg() != nil && o.Pkg() != pkg {
		return o.Pkg().Name() + "." + o.Name()
	}
	return t.Obj().Name()
}

// mentions adds to found each named type that t is made of, or that a function
// of type t is given or gives back, without looking inside a named type.
func mentions(pkg *types.Package, t types.Type, found map[string]bool) {
	each := func(tuple *types.Tuple) {
		for v := range tuple.Variables() {
			mentions(pkg, v.Type(), found)
		}
	}
	switch t := t.(type) {
	case *types.Named:
		found[typeName(pkg, t)] = true
		for arg := range t.TypeArgs().Types() {
			mentions(pkg, arg, found)
		}
	case *types.Map:
		mentions(pkg, t.Key(), found)
		mentions(pkg, t.Elem(), found)
	case *types.Signature:
		each(t.Params())
		each(t.Results())
	case interface{ Elem() types.Type }: // a pointer, a slice, an array or a channel
		mentions(pkg, t.Elem(), found)
	}
}

// allFields gives the fields of st, with those of a struct that's embedded in it in
// that one's place.
func allFields(st *types.Struct) iter.Seq[*types.Var] {
	return func(yield func(*types.Var) bool) {
		for f := range st.Fields() {
			if in, ok := f.Type().Underlying().(*types.Struct); ok && f.Embedded() {
				for f := range allFields(in) {
					if !yield(f) {
						return
					}
				}
			} else if !yield(f) {
				return
			}
		}
	}
}

// conceptArrows works out how the concepts relate: each field of one that
// mentions another, each that's a kind of another, and each of makers, once
// it's been checked that the function takes and gives what's said.
func conceptArrows(src packageSource, concepts []concept, makers []struct{ name, from, to string }) ([]conceptArrow, error) {
	drawn := map[string]bool{}
	for _, c := range concepts {
		drawn[c.typ] = true
	}
	var out []conceptArrow
	scope := src.pkg.Scope()
	for _, c := range concepts {
		if strings.Contains(c.typ, ".") {
			continue // another package's, so what it holds isn't grammar's design
		}
		obj, ok := scope.Lookup(c.typ).(*types.TypeName)
		if !ok {
			return nil, fmt.Errorf("the page's %s is the type %s, which doesn't exist", c.idea, c.typ)
		}
		if st, ok := obj.Type().Underlying().(*types.Struct); ok {
			fields := map[string][]string{}
			for f := range allFields(st) {
				found := map[string]bool{}
				mentions(src.pkg, f.Type(), found)
				for to := range found {
					if drawn[to] {
						fields[to] = append(fields[to], f.Name())
					}
				}
			}
			for _, to := range slices.Sorted(maps.Keys(fields)) {
				out = append(out, conceptArrow{c.typ, to, strings.Join(fields[to], ", "), false})
			}
		}
		for _, other := range concepts {
			o, ok := scope.Lookup(other.typ).(*types.TypeName)
			if !ok || other == c {
				continue
			}
			if i, ok := o.Type().Underlying().(*types.Interface); ok && types.Implements(types.NewPointer(obj.Type()), i) {
				out = append(out, conceptArrow{c.typ, other.typ, "is a", true})
			}
		}
	}
	for _, m := range makers {
		var fn types.Object
		if recv, method, ok := strings.Cut(m.name, "."); ok {
			if r := scope.Lookup(recv); r != nil {
				fn, _, _ = types.LookupFieldOrMethod(types.NewPointer(r.Type()), true, src.pkg, method)
			}
		} else {
			fn = scope.Lookup(m.name)
		}
		f, ok := fn.(*types.Func)
		if !ok {
			return nil, fmt.Errorf("%s is an arrow on the page, and there's no such function", m.name)
		}
		takes, gives := map[string]bool{}, map[string]bool{}
		sig := f.Signature()
		for v := range sig.Params().Variables() {
			mentions(src.pkg, v.Type(), takes)
		}
		if sig.Recv() != nil {
			mentions(src.pkg, sig.Recv().Type(), takes)
		}
		for v := range sig.Results().Variables() {
			mentions(src.pkg, v.Type(), gives)
		}
		if !takes[m.from] || !gives[m.to] {
			return nil, fmt.Errorf("the page has %s from a %s to a %s, which isn't what it takes and gives", m.name, m.from, m.to)
		}
		out = append(out, conceptArrow{m.from, m.to, m.name, true})
	}
	return out, nil
}

func conceptsDiagram(concepts []concept, arrows []conceptArrow) string {
	at := map[string]int{}
	var b strings.Builder
	b.WriteString("```mermaid\nflowchart TD\n")
	for i, c := range concepts {
		at[c.typ] = i
		fmt.Fprintf(&b, "  c%d[\"%s\"]\n", i, c.idea)
	}
	for _, a := range arrows {
		line := "-->"
		if a.dotted {
			line = "-.->"
		}
		fmt.Fprintf(&b, "  c%d %s|\"%s\"| c%d\n", at[a.from], line, a.label, at[a.to])
	}
	return b.String() + "```"
}

func conceptsTable(src packageSource, concepts []concept) string {
	var b strings.Builder
	b.WriteString("| Concept | Type | In | What the code says of it |\n|---|---|---|---|\n")
	for _, c := range concepts {
		d, ok := src.declared[c.typ]
		file := "`" + d.file + "`"
		if !ok {
			file, d.does = "[scalar](https://github.com/nukopian/scalar)", "another module's, so its own documentation has it"
		}
		fmt.Fprintf(&b, "| %s | `%s` | %s | %s |\n", c.idea, c.typ, file, inCell(d.does))
	}
	return strings.TrimSpace(b.String())
}

// checkDrawingsNotice fails if a change to the code that the drawings are
// there to show doesn't change them.
func checkDrawingsNotice(t *testing.T, src packageSource) {
	t.Helper()
	planted := func(file, old, new string) (packageSource, map[string]string) {
		b, err := os.ReadFile(file)
		if err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(string(b), old) {
			t.Fatalf("%s no longer has %q, to plant a change in", file, old)
		}
		instead := map[string]string{file: strings.Replace(string(b), old, new, 1)}
		return readSource(t, instead), instead
	}
	doc, err := os.ReadFile(designPath)
	if err != nil {
		t.Fatal(err)
	}
	parts := designParts(string(doc))

	// Parse reads the text before its options.
	parse := "Parse(text string, opts ...Option) *scalar.SV {\n\to, in := g.prepare(opts), []rune(nfc(text))"
	swapped, instead := planted("calls.go", parse, strings.Replace(parse, "o, in := g.prepare(opts), []rune(nfc(text))", "in := []rune(nfc(text))\n\to := g.prepare(opts)", 1))
	if w, _, err := watchParses(t, swapped, instead); err != nil {
		t.Error(err)
	} else if d := parseDiagram(parts, swapped, w); strings.Contains(string(doc), d) || !strings.Contains(d, "sequenceDiagram") {
		t.Error("a parse whose steps are in another order draws the same")
	}
	// A step that's still declared, but that nothing takes now.
	gone, instead := planted("calls.go", "defer g.finish(st, &o, parse)\n\treturn st.result(g.runState(st, o.pos, true, &o))", "return st.result(g.runState(st, o.pos, true, &o))")
	if w, _, err := watchParses(t, gone, instead); err != nil {
		t.Error(err)
	} else if strings.Contains(string(doc), parseDiagram(parts, gone, w)) {
		t.Error("a parse that leaves a step out draws the same")
	}

	arrows, err := conceptArrows(src, concepts, makers)
	if err != nil {
		t.Fatal(err)
	}
	held, _ := planted("words.go", "type WordList struct {", "type WordList struct {\n\tplanted *Grammar")
	if now, err := conceptArrows(held, concepts, makers); err != nil {
		t.Error(err)
	} else if conceptsDiagram(concepts, now) == conceptsDiagram(concepts, arrows) {
		t.Error("a concept that holds another draws as if it didn't")
	}
	if _, err := conceptArrows(src, append(slices.Clone(concepts), concept{"planted", "Planted"}), nil); err == nil {
		t.Error("a concept whose type doesn't exist isn't noticed")
	}
	for _, m := range []struct{ name, from, to string }{{"Words", "PatternList", "Node"}, {"Words", "WordList", "rule"}, {"Planted", "WordList", "Node"}, {"state.planted", "call", "rule"}} {
		if _, err := conceptArrows(src, concepts, []struct{ name, from, to string }{m}); err == nil {
			t.Errorf("an arrow that isn't so isn't noticed: %v", m)
		}
	}
}
