package grammar_test

import (
	"fmt"
	"go/ast"
	"go/importer"
	"go/parser"
	"go/token"
	"go/types"
	"maps"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
)

// docs/DESIGN.md says only what something here keeps true. What's between a
// pair of <!-- design:name --> markers is written from the code: after
// changing how the files fit together, rewrite it with
//
//	go test -run TestDesign -update
//
// and read what changed, as it's the design that did.
const designPath = "docs/DESIGN.md"

// tangled are the files that each depend on all the others here, directly or
// not. The list only shrinks: a file that leaves it comes off, and none is
// added. Give the new code a place that doesn't need the rest instead. Splitting
// one of them gives files as tangled as it was: node.go was split into it,
// quant.go, call.go and re.go, and grammar.go into it, calls.go and build.go,
// and readvars.go is from params.go and vars.go (roadmap 2026-0072). Iain agreed
// on 2027-01-02 that the list grow from 17 to 22 for those.
var tangled = []string{
	"assert.go", "build.go", "call.go", "calls.go", "caps.go", "grammar.go", "lookbehind.go", "match.go",
	"needs.go", "node.go", "params.go", "patterns.go", "phrases.go", "prefix.go", "quant.go", "re.go", "readvars.go", "starts.go", "syntax.go", "trace.go", "vars.go", "words.go",
}

// tangledLinks is how many links there are between the files of that list, where
// a link is one file using what another declares. Splitting a file makes the list
// longer, though the code is no more tangled, so it's this that says whether the
// design is getting worse. It only goes down.
const tangledLinks = 160

// packageSource is the package without its tests: what each file uses that another
// declares, by file, and its speed switches.
type packageSource struct {
	files    []string
	uses     map[string]map[string]bool
	switches []speedSwitch
	pkg      *types.Package
	declared map[string]declaration // by name: Compile, or call.match for a method
	asks     map[string][]string    // the kinds of node that each place leaves out; see kinds_test.go
}

// declaration is a function or a type: the file it's in, the first sentence
// of its comment, without its name, and for a function, where in the file its
// body starts, just after the brace.
type declaration struct {
	file, does string
	body       int
}

// firstSentence is the first sentence of the comment on name, up to a colon if
// it has one, without name.
func firstSentence(doc *ast.CommentGroup, name string) string {
	does, _, _ := strings.Cut(strings.Join(strings.Fields(doc.Text()), " "), ". ")
	does, _, _ = strings.Cut(does, ": ")
	return strings.TrimSuffix(strings.TrimPrefix(does, name+" "), ".")
}

// speedSwitch is a package variable that's true, and that tests turn off.
type speedSwitch struct{ name, file, does string }

// readSource type-checks the package's source, from the files named if any
// are given in place of what's on disk.
func readSource(t *testing.T, instead map[string]string) packageSource {
	t.Helper()
	paths, err := filepath.Glob("*.go")
	if err != nil {
		t.Fatal(err)
	}
	src := packageSource{uses: map[string]map[string]bool{}, declared: map[string]declaration{}}
	fset := token.NewFileSet()
	var parsed []*ast.File
	for _, path := range paths {
		if strings.HasSuffix(path, "_test.go") {
			continue
		}
		var text any
		if s, ok := instead[path]; ok {
			text = s
		}
		f, err := parser.ParseFile(fset, path, text, parser.ParseComments)
		if err != nil {
			t.Fatal(err)
		}
		src.files = append(src.files, path)
		src.uses[path] = map[string]bool{}
		parsed = append(parsed, f)
	}
	info := &types.Info{Uses: map[*ast.Ident]types.Object{}, Types: map[ast.Expr]types.TypeAndValue{}}
	conf := types.Config{Importer: importer.ForCompiler(fset, "source", nil)}
	pkg, err := conf.Check("grammar", fset, parsed, info)
	if err != nil {
		t.Fatal(err) // without every type, a use could be missed
	}
	src.pkg = pkg
	src.asks = kindsLeftOut(pkg, info, parsed)
	for id, obj := range info.Uses {
		if obj.Pkg() != pkg {
			continue
		}
		from, to := fset.Position(id.Pos()).Filename, fset.Position(obj.Pos()).Filename
		if from != to {
			src.uses[from][to] = true
		}
	}
	for _, f := range parsed {
		for _, d := range f.Decls {
			if fn, ok := d.(*ast.FuncDecl); ok {
				name := fn.Name.Name
				if fn.Recv != nil {
					name = strings.TrimPrefix(types.ExprString(fn.Recv.List[0].Type), "*") + "." + name
				}
				at := fset.Position(fn.Body.Lbrace)
				src.declared[name] = declaration{at.Filename, firstSentence(fn.Doc, fn.Name.Name), at.Offset + 1}
				continue
			}
			g := d.(*ast.GenDecl)
			if g.Tok == token.TYPE {
				for _, spec := range g.Specs {
					s := spec.(*ast.TypeSpec)
					src.declared[s.Name.Name] = declaration{file: fset.Position(s.Pos()).Filename, does: firstSentence(g.Doc, s.Name.Name)}
				}
			}
			if g.Tok != token.VAR {
				continue
			}
			for _, spec := range g.Specs {
				v := spec.(*ast.ValueSpec)
				if len(v.Names) != 1 || len(v.Values) != 1 {
					continue
				}
				if val, ok := v.Values[0].(*ast.Ident); !ok || val.Name != "true" {
					continue
				}
				name := v.Names[0].Name
				src.switches = append(src.switches, speedSwitch{name, fset.Position(v.Pos()).Filename, firstSentence(g.Doc, name)})
			}
		}
	}
	return src
}

// reach is every file that file uses, directly or not.
func (s packageSource) reach(file string) map[string]bool {
	seen, todo := map[string]bool{}, []string{file}
	for len(todo) > 0 {
		f := todo[len(todo)-1]
		todo = todo[:len(todo)-1]
		for to := range s.uses[f] {
			if !seen[to] {
				seen[to] = true
				todo = append(todo, to)
			}
		}
	}
	return seen
}

// knots are the groups of files that each depend on all the others in the
// group, in order.
func (s packageSource) knots() [][]string {
	reach := map[string]map[string]bool{}
	for _, f := range s.files {
		reach[f] = s.reach(f)
	}
	var out [][]string
	done := map[string]bool{}
	for _, f := range s.files {
		if done[f] {
			continue
		}
		var knot []string
		for _, g := range s.files {
			if reach[f][g] && reach[g][f] {
				knot = append(knot, g)
				done[g] = true
			}
		}
		if len(knot) > 0 {
			out = append(out, knot)
		}
	}
	return out
}

// part is a row of the page's table of parts.
type part struct {
	name  string
	files []string
}

var goFile = regexp.MustCompile("`(\\w+\\.go)`")

// designParts reads the table of parts, whose rows are a name in bold, what
// belongs in it, and its files.
func designParts(doc string) []part {
	var out []part
	_, section, _ := strings.Cut(doc, "\n## The parts\n")
	section, _, _ = strings.Cut(section, "\n## ")
	for _, line := range strings.Split(section, "\n") {
		cells := strings.Split(line, "|")
		if len(cells) != 5 || !strings.HasPrefix(strings.TrimSpace(cells[1]), "**") {
			continue
		}
		p := part{name: strings.Trim(strings.TrimSpace(cells[1]), "*")}
		for _, m := range goFile.FindAllStringSubmatch(cells[3], -1) {
			p.files = append(p.files, m[1])
		}
		out = append(out, p)
	}
	return out
}

// checkParts says which files aren't in exactly one part, or don't exist.
func checkParts(parts []part, files []string) error {
	in := map[string]string{}
	for _, p := range parts {
		for _, f := range p.files {
			if !slices.Contains(files, f) {
				return fmt.Errorf("%s has %s, which isn't one of the package's files", p.name, f)
			}
			if in[f] != "" {
				return fmt.Errorf("%s is in %s and in %s", f, in[f], p.name)
			}
			in[f] = p.name
		}
	}
	for _, f := range files {
		if in[f] == "" {
			return fmt.Errorf("%s isn't in any part: say in %s where it belongs", f, designPath)
		}
	}
	return nil
}

// partsDiagram draws which part uses which, in Mermaid: a line with an arrow
// at each end is two parts that use each other.
func partsDiagram(parts []part, src packageSource) string {
	of := map[string]int{}
	for i, p := range parts {
		for _, f := range p.files {
			of[f] = i
		}
	}
	uses := map[[2]int]bool{}
	for from, tos := range src.uses {
		for to := range tos {
			if of[from] != of[to] {
				uses[[2]int{of[from], of[to]}] = true
			}
		}
	}
	var b strings.Builder
	b.WriteString("```mermaid\nflowchart TD\n")
	for i, p := range parts {
		fmt.Fprintf(&b, "  p%d[\"%s\"]\n", i, p.name)
	}
	for i := range parts {
		for j := range parts {
			switch {
			case uses[[2]int{i, j}] && uses[[2]int{j, i}]:
				if i < j {
					fmt.Fprintf(&b, "  p%d <--> p%d\n", i, j)
				}
			case uses[[2]int{i, j}]:
				fmt.Fprintf(&b, "  p%d --> p%d\n", i, j)
			}
		}
	}
	b.WriteString("```")
	return b.String()
}

func codeList(names []string) string {
	if len(names) == 0 {
		return "nothing"
	}
	return "`" + strings.Join(names, "`, `") + "`"
}

func filesTable(src packageSource) string {
	var b strings.Builder
	b.WriteString("| File | Uses |\n|---|---|\n")
	for _, f := range src.files {
		fmt.Fprintf(&b, "| `%s` | %s |\n", f, codeList(slices.Sorted(maps.Keys(src.uses[f]))))
	}
	return strings.TrimSpace(b.String())
}

func knotsText(src packageSource) string {
	var out []string
	for _, k := range src.knots() {
		out = append(out, fmt.Sprintf("%d of the %d files: %s.", len(k), len(src.files), codeList(k)))
	}
	if out == nil {
		return "None."
	}
	out = append(out, fmt.Sprintf("There are %d links between them, where a link is one file using what another declares.", len(src.knotLinks())))
	return strings.Join(out, "\n\n")
}

func switchesTable(src packageSource) string {
	var b strings.Builder
	b.WriteString("| Switch | In | What it does |\n|---|---|---|\n")
	for _, s := range src.switches {
		fmt.Fprintf(&b, "| `%s` | `%s` | %s |\n", s.name, s.file, s.does)
	}
	return strings.TrimSpace(b.String())
}

var rowLead = regexp.MustCompile(`^\| \*\*(.+?)\*\*(.*?[^\\])\|`)

// rakudoDiffers lists the reference's differences whose rows say what Rakudo
// 2025.11 does: those where the build is what grammar doesn't follow, rather
// than something grammar hasn't, or does its own way.
func rakudoDiffers(t *testing.T, reference string) string {
	t.Helper()
	_, section, ok := strings.Cut(reference, "\n## Differences from Raku\n")
	if !ok {
		t.Fatal("the reference has no Differences from Raku")
	}
	section, _, _ = strings.Cut(section, "\n### ")
	var out []string
	for _, line := range strings.Split(section, "\n") {
		if m := rowLead.FindStringSubmatch(line); m != nil && strings.Contains(m[2], "Rakudo 2025.11") {
			out = append(out, "- "+strings.TrimRight(m[1], ",.")+".")
		}
	}
	return strings.Join(out, "\n")
}

// washUps links to the records of the wash-ups, newest first.
func washUps(t *testing.T) string {
	t.Helper()
	paths, err := filepath.Glob("docs/changes/*-wash-up-*.md")
	if err != nil {
		t.Fatal(err)
	}
	slices.Sort(paths)
	slices.Reverse(paths)
	var out []string
	for _, path := range paths {
		b, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		title, _, _ := strings.Cut(strings.TrimPrefix(string(b), "# "), "\n")
		out = append(out, "- ["+title+"](changes/"+filepath.Base(path)+")")
	}
	return strings.Join(out, "\n")
}

// TestDesign: docs/DESIGN.md's generated parts are what the code gives, every
// file is in one part of the design, and every decision says when it was made
// and what holds it.
func TestDesign(t *testing.T) {
	read := func(path string) string {
		b, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		return string(b)
	}
	doc, src := read(designPath), readSource(t, nil)
	parts := designParts(doc)
	if err := checkParts(parts, src.files); err != nil {
		t.Fatal(err)
	}
	if err := checkDecisions(doc, testFuncs(t)); err != nil {
		t.Error(err)
	}
	parse, ways, err := watchParses(t, src, nil)
	if err != nil {
		t.Fatal(err)
	}
	arrows, err := conceptArrows(src, concepts, makers)
	if err != nil {
		t.Fatal(err)
	}
	got := doc
	for _, g := range []struct{ name, text string }{
		{"parts", partsDiagram(parts, src)},
		{"files", filesTable(src)},
		{"program", "```go\n" + read(designProgram+"/main.go") + "```\n\nIt prints `" + parse.printed + "`."},
		{"parse", parseDiagram(parts, src, parse)},
		{"steps", stepsTable(src)},
		{"ways", waysTable(ways)},
		{"concepts", conceptsDiagram(concepts, arrows)},
		{"types", conceptsTable(src, concepts)},
		{"tangled", knotsText(src)},
		{"switches", switchesTable(src)},
		{"rakudo", rakudoDiffers(t, read(referencePath))},
		{"washups", washUps(t)},
	} {
		open, end := "<!-- design:"+g.name+" -->\n", "\n<!-- /design:"+g.name+" -->"
		before, rest, ok := strings.Cut(got, open)
		_, after, ok2 := strings.Cut(rest, end)
		if !ok || !ok2 {
			t.Fatalf("%s has no %s block", designPath, g.name)
		}
		got = before + open + g.text + end + after
	}
	if got == doc {
		return
	}
	if updating() {
		if err := os.WriteFile(designPath, []byte(got), 0o644); err != nil {
			t.Fatal(err)
		}
		return
	}
	t.Errorf("%s isn't what the code gives now: if the change to the design is meant, run go test -run TestDesign -update, and read what changed", designPath)
}

// checkDecisions says which decision has no date, or doesn't say what holds
// it: tests that exist, or that nothing does.
func checkDecisions(doc string, tests map[string]bool) error {
	_, section, ok := strings.Cut(doc, "\n## Decisions\n")
	if !ok {
		return fmt.Errorf("%s has no Decisions", designPath)
	}
	section, _, _ = strings.Cut(section, "\n## ")
	decisions := strings.Split(section, "\n### ")[1:]
	if len(decisions) == 0 {
		return fmt.Errorf("%s has no decision", designPath)
	}
	for _, d := range decisions {
		name, body, _ := strings.Cut(d, "\n")
		if !regexp.MustCompile(`(?m)^\*\*Decided:\*\* \d{4}-\d\d-\d\d`).MatchString(body) {
			return fmt.Errorf("%q doesn't say when it was decided", name)
		}
		_, held, ok := strings.Cut(body, "\n**Held by:** ")
		if !ok {
			return fmt.Errorf("%q doesn't say what holds it", name)
		}
		held, _, _ = strings.Cut(held, "\n\n")
		names := testName.FindAllString(held, -1)
		if len(names) == 0 && !strings.HasPrefix(held, "no test") {
			return fmt.Errorf("%q names no test, nor says that no test holds it", name)
		}
		for _, n := range names {
			if !tests[n] {
				return fmt.Errorf("%q is held by %s, which doesn't exist", name, n)
			}
		}
	}
	return nil
}

// TestDesignRules: the code keeps the rules that DESIGN.md gives.
func TestDesignRules(t *testing.T) {
	src := readSource(t, nil)
	if err := checkTangled(src, tangled); err != nil {
		t.Error(err)
	}
	if err := checkLinks(src, tangledLinks); err != nil {
		t.Error(err)
	}
	if err := checkSwitches(src.switches, switchedOff(t)); err != nil {
		t.Error(err)
	}
	if err := checkSyntaxUses(readParts(t), src, readSyntax); err != nil {
		t.Error(err)
	}
}

// readParts are the parts in the page's table.
func readParts(t *testing.T) []part {
	t.Helper()
	doc, err := os.ReadFile(designPath)
	if err != nil {
		t.Fatal(err)
	}
	return designParts(string(doc))
}

// checkTangled says how the files that depend on each other differ from those
// listed.
func checkTangled(src packageSource, listed []string) error {
	var now []string
	for _, k := range src.knots() {
		now = append(now, k...)
	}
	for _, f := range now {
		if !slices.Contains(listed, f) {
			return fmt.Errorf("%s now depends on a file that depends on it, directly or not: undo that, as the list of such files only shrinks", f)
		}
	}
	for _, f := range listed {
		if !slices.Contains(now, f) {
			return fmt.Errorf("%s is no longer tangled with the rest: take it off the list, so that it stays so", f)
		}
	}
	return nil
}

// knotLinks are the links between files that depend on each other, as "a.go uses
// b.go", in order.
func (src packageSource) knotLinks() []string {
	var links []string
	for _, k := range src.knots() {
		for _, from := range k {
			for _, to := range k {
				if from != to && src.uses[from][to] {
					links = append(links, from+" uses "+to)
				}
			}
		}
	}
	slices.Sort(links)
	return links
}

// checkLinks says whether the files that depend on each other have more links
// between them than the number given, or fewer.
func checkLinks(src packageSource, most int) error {
	switch n := len(src.knotLinks()); {
	case n > most:
		return fmt.Errorf("the files that depend on each other have %d links between them, and had %d: "+
			"take the new one out, as the number only goes down (the table of files in %s shows which it is, with -update)", n, most, designPath)
	case n < most:
		return fmt.Errorf("the files that depend on each other have %d links between them, and had %d: lower tangledLinks to %d, so that it stays so", n, most, n)
	}
	return nil
}

// readSyntax are the parts that may use the Syntax part: a pattern in a list is
// written in Raku's syntax, and FromEBNF reads EBNF with a grammar written in it.
var readSyntax = []string{"Lists", "EBNF"}

// checkSyntaxUses says which part uses the Syntax part that isn't one of those
// allowed, and by which files.
func checkSyntaxUses(parts []part, src packageSource, allowed []string) error {
	i := slices.IndexFunc(parts, func(p part) bool { return p.name == "Syntax" })
	if i < 0 {
		return fmt.Errorf("%s has no Syntax part", designPath)
	}
	for _, p := range parts {
		if p.name == "Syntax" {
			continue
		}
		used := ""
		for _, from := range p.files {
			for _, to := range parts[i].files {
				if src.uses[from][to] {
					used = from + " uses " + to
				}
			}
		}
		switch may := slices.Contains(allowed, p.name); {
		case used != "" && !may:
			return fmt.Errorf("%s, so %s needs Raku's syntax: move what reads it to the Syntax part", used, p.name)
		case used == "" && may:
			return fmt.Errorf("%s no longer uses the Syntax part: take it off the list, so that it stays so", p.name)
		}
	}
	return nil
}

// switchedOff are the package's variables that a test sets.
func switchedOff(t *testing.T) map[string]bool {
	t.Helper()
	out := map[string]bool{}
	paths, _ := filepath.Glob("*_test.go")
	for _, path := range paths {
		f, err := parser.ParseFile(token.NewFileSet(), path, nil, 0)
		if err != nil {
			t.Fatal(err)
		}
		ast.Inspect(f, func(n ast.Node) bool {
			if a, ok := n.(*ast.AssignStmt); ok && a.Tok == token.ASSIGN {
				for _, l := range a.Lhs {
					if id, ok := l.(*ast.Ident); ok {
						out[id.Name] = true
					}
				}
			}
			return true
		})
	}
	return out
}

// checkSwitches says which speed switch no test turns off.
func checkSwitches(switches []speedSwitch, off map[string]bool) error {
	for _, s := range switches {
		if !off[s.name] {
			return fmt.Errorf("no test turns %s off, in %s, so nothing shows that it changes no result", s.name, s.file)
		}
		if s.does == "" {
			return fmt.Errorf("%s, in %s, has no comment to say what it does", s.name, s.file)
		}
	}
	return nil
}

// TestDesignChecksNotice: each check on the design fails for what it's there
// to catch, on a change made only here.
func TestDesignChecksNotice(t *testing.T) {
	src := readSource(t, nil)
	lines, err := os.ReadFile("lines.go")
	if err != nil {
		t.Fatal(err)
	}
	nfc, err := os.ReadFile("nfc.go")
	if err != nil {
		t.Fatal(err)
	}
	// nfc.go uses nothing of the package's, and the matcher uses it.
	joined := readSource(t, map[string]string{"nfc.go": string(nfc) + "\nvar _ Node = class{}\n"})
	if checkTangled(joined, tangled) == nil {
		t.Error("a file that joins the tangle isn't noticed")
	}
	if filesTable(joined) == filesTable(src) {
		t.Error("a new use isn't in the table of files")
	}
	if checkTangled(src, append([]string{"nfc.go"}, tangled...)) == nil {
		t.Error("a file that has left the tangle isn't noticed")
	}
	links := len(src.knotLinks())
	if checkLinks(src, links) != nil {
		t.Error("the number of links there are is refused")
	}
	if checkLinks(src, links+1) == nil {
		t.Error("a link that has gone isn't noticed")
	}
	// trace.go and prefix.go are both in the tangle, and trace.go doesn't use
	// prefix.go, so a link to it changes the count and not the list of files.
	trace, err := os.ReadFile("trace.go")
	if err != nil {
		t.Fatal(err)
	}
	linked := readSource(t, map[string]string{"trace.go": string(trace) + "\nvar _ = prefixTables\n"})
	if err := checkTangled(linked, tangled); err != nil {
		t.Error(err)
	}
	if checkLinks(linked, links) == nil {
		t.Error("a new link between two files of the tangle isn't noticed")
	}
	// lines.go is the matcher's, and nothing that matches may read Raku's syntax.
	reads := readSource(t, map[string]string{"lines.go": string(lines) + "\nvar _ = (*parser).eof\n"})
	if checkSyntaxUses(readParts(t), reads, readSyntax) == nil {
		t.Error("a matcher that reads Raku's syntax isn't noticed")
	}
	if checkSyntaxUses(readParts(t), src, append([]string{"Trace"}, readSyntax...)) == nil {
		t.Error("a part that no longer reads Raku's syntax isn't noticed")
	}
	checkDrawingsNotice(t, src)
	added := readSource(t, map[string]string{"lines.go": string(lines) + "\n// planted is a switch.\nvar planted = true\n"})
	if checkSwitches(added.switches, switchedOff(t)) == nil {
		t.Error("a switch that no test turns off isn't noticed")
	}
	if checkSwitches(src.switches, switchedOff(t)) != nil || len(src.switches) == 0 {
		t.Error("the switches there are now fail the check, or weren't found")
	}

	all := []part{{"A", []string{"a.go", "b.go"}}, {"B", []string{"c.go"}}}
	if err := checkParts(all, []string{"a.go", "b.go", "c.go"}); err != nil {
		t.Error(err)
	}
	for name, files := range map[string][]string{"a new file": {"a.go", "b.go", "c.go", "d.go"}, "a file that's gone": {"a.go", "b.go"}} {
		if checkParts(all, files) == nil {
			t.Errorf("%s isn't noticed", name)
		}
	}
	if checkParts(append(all, part{"C", []string{"a.go"}}), []string{"a.go", "b.go", "c.go"}) == nil {
		t.Error("a file in two parts isn't noticed")
	}

	tests := map[string]bool{"TestReal": true}
	for body, ok := range map[string]bool{
		"**Decided:** 2026-12-29\n**Held by:** `TestReal`.":                    true,
		"**Decided:** 2026-12-29\n**Held by:** no test: it's for us to argue.": true,
		"**Held by:** `TestReal`.":                                             false,
		"**Decided:** 2026-12-29":                                              false,
		"**Decided:** 2026-12-29\n**Held by:** good sense.":                    false,
		"**Decided:** 2026-12-29\n**Held by:** `TestGone`.":                    false,
	} {
		if err := checkDecisions("# D\n\n## Decisions\n\n### One\n\n"+body+"\n\nWhy.\n", tests); (err == nil) != ok {
			t.Errorf("%q: %v", body, err)
		}
	}
}
