package grammar_test

// docs/REFERENCE.md kept honest (roadmap 2026-0039): every code block is
// tested, every exported name and piece of syntax has a place, each
// feature links to a recipe in the guide, and what it names and links to
// exists. The not-yet lists hold what the rewrite (roadmap 2026-0040) is
// to put right, and only shrink.

import (
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/nukopian/grammar"
	"github.com/nukopian/grammar/internal/docref"
	"github.com/nukopian/scalar"
)

const referencePath = "docs/REFERENCE.md"

func readReference(t *testing.T) string {
	t.Helper()
	b, err := os.ReadFile(referencePath)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

// referenceExamples are the examples the reference shows, whose grammars
// TestReferenceMatchesRaku runs in Raku.
var referenceExamples = []string{"example_reference_test.go"}

// referenceTexts are the texts each of them searches, as recipeTexts are
// the guide's.
var referenceTexts = map[string]recipeRaku{
	"ExampleCompile_uses": {texts: []string{"From £450 per day"},
		lists: map[string][]string{"units": {"hour", "day"}}},
	"ExampleGrammar_Parse_spacesInRules": {texts: []string{
		"up to £500 per day", "up  to £500 per   day", "upto £500 per day",
	}},
	"ExampleAssertion_backtracking": {
		texts: []string{"5-1234"},
		raku:  `sub hourly($/) { +$<max> <= 100 }`,
		checks: []grammar.Use{grammar.Assertion("hourly", func(m *scalar.SV) bool {
			return m.At("max.~").Int() <= 100
		})},
	},
	"ExampleAssertion_reads": {
		texts: []string{"Ref 20417: £450, or 60 per hour"},
		raku:  `sub pay($/) { $<cur>.elems > 0 || $<period>.defined }`,
		checks: []grammar.Use{grammar.Assertion("pay", func(m *scalar.SV) bool {
			return len(m.At("cur").AV().Items()) > 0 || m.At("period").Defined()
		}, "cur", "period")},
	},
	"ExampleJoinedSpacing_spellings":         {skip: "its word list folds case and loosens spacing, which Raku's arrays don't"},
	"ExamplePlurals_regular":                 {skip: "its word list folds case and makes plurals, which Raku's arrays don't"},
	"ExampleNewWordList_madeValues":          {skip: "its word list folds case and makes canonical values, which Raku's arrays don't"},
	"ExampleListOption_effects":              {skip: "its word lists have options, which Raku's arrays don't"},
	"ExampleGrammar_Find_roleCallsBack":      {texts: []string{"Salary: £30,000 per annum"}},
	"ExampleGrammar_Find_protoExtended":      {texts: []string{"£40000 pa", "£600 pw", "£18 ph", "£18 per hour"}},
	"ExampleGrammar_Extend_sharedParent":     {texts: []string{"£18 a hour", "£18 per year", "£18 per hour"}},
	"ExampleGrammar_Parse_whatAMatchHolds":   {texts: []string{"45", "45 per day AB CD"}},
	"ExampleGrammar_Find_accents":            {texts: []string{"Our café is open", "Our café is open"}},
	"ExampleGrammar_CheckPath_lists":         {texts: []string{"£30-£40"}},
	"ExampleCompile_ruleInClass":             {texts: []string{"Offices at LS1 4DY and M1 2OV."}},
	"ExampleGrammar_ParseErr_missingBracket": {texts: []string{"Senior Engineer (Remote, FTC", "Senior Engineer (Remote, FTC)"}},
	"ExampleGrammar_FindErr_furthest":        {texts: []string{"£45 or £46 - TBC", "£45 or £46", "Salary: competitive", "Pay: £45 - £46"}},
	"ExampleDiagramWidth_marks":              {skip: "it draws a grammar, which Raku has nothing like, and parses nothing"},
	"ExampleGrammar_Parse_variableUndone":    {skip: "Raku leaves the variable set, which TestDifferencesFromRaku runs in both"},
	"ExampleGrammar_Find_noMatch":            {texts: []string{"Salary negotiable", "Salary £30"}},
}

func TestReferenceMatchesRaku(t *testing.T) {
	examplesMatchRaku(t, referenceExamples, "referenceTexts", referenceTexts)
}

// exampleBlocks is an example as docref writes it: its marker, code,
// output and whole program.
var (
	exampleBlocks = regexp.MustCompile("(?s)<!-- recipe: \\w+ -->\n```go\n.*?\n```\n(?:\n```\n.*?\n```\n)?\n<details>.*?</details>\n")
	codeBlock     = regexp.MustCompile("(?ms)^```([^\n]*)\n(.*?)^```$")
	fuzzTarget    = regexp.MustCompile(`-fuzz '\^(\w+)\$'`)
)

// withoutCode is the reference's prose and tables, its code blocks left
// out.
func withoutCode(doc string) string {
	return codeBlock.ReplaceAllString(exampleBlocks.ReplaceAllString(doc, ""), "")
}

// Every code block is an example, which TestReferenceExamples checks, or a
// shell command, checked here: a raku one runs, and a fuzz target exists.
func TestReferenceCodeRuns(t *testing.T) {
	funcs := testFuncs(t)
	for _, m := range codeBlock.FindAllStringSubmatch(exampleBlocks.ReplaceAllString(readReference(t), ""), -1) {
		lang, code := m[1], strings.TrimSpace(m[2])
		target := fuzzTarget.FindStringSubmatch(code)
		switch {
		case lang == "sh" && target != nil:
			if !funcs[target[1]] {
				t.Errorf("%s isn't a fuzz target: %s", target[1], code)
			}
		case lang == "sh" && strings.HasPrefix(code, "raku "):
			if _, err := exec.LookPath("raku"); err != nil {
				t.Log("Raku not compared: raku isn't installed")
				continue
			}
			if out, err := exec.Command("sh", "-c", code).CombinedOutput(); err != nil {
				t.Errorf("%s: %v\n%s", code, err, out)
			}
		default:
			t.Errorf("a code block no test runs: make it an example in %s, or link to the guide's recipe:\n%s", referenceExamples[0], m[0])
		}
	}
}

// testFuncs are the names of the functions in the package's test files.
func testFuncs(t *testing.T) map[string]bool {
	t.Helper()
	out := map[string]bool{}
	paths, _ := filepath.Glob("*_test.go")
	for _, path := range paths {
		f, err := parser.ParseFile(token.NewFileSet(), path, nil, 0)
		if err != nil {
			t.Fatal(err)
		}
		for _, d := range f.Decls {
			if fn, ok := d.(*ast.FuncDecl); ok {
				out[fn.Name.Name] = true
			}
		}
	}
	return out
}

// features is the reference's account of what grammar does, without its
// code blocks: everything before the differences, the tests and the gaps,
// where a mention isn't a place of its own.
func features(t *testing.T) string {
	t.Helper()
	doc, _, ok := strings.Cut(withoutCode(readReference(t)), "\n## Differences from Raku\n")
	if !ok {
		t.Fatal("the reference has no Differences from Raku")
	}
	return doc
}

var codeSpan = regexp.MustCompile("``[^\n]+?``|`[^`\n]+`")

// spans are the code spans in features, a table's \| as |.
func spans(t *testing.T) []string {
	t.Helper()
	var out []string
	for _, s := range codeSpan.FindAllString(features(t), -1) {
		out = append(out, strings.ReplaceAll(strings.Trim(s, "`"), `\|`, "|"))
	}
	return out
}

// exportedNames are the package's exported functions, types, variables
// and methods. A method whose name another type or function has too is
// Type.Name, so that one's place isn't taken for the other's; Error
// methods go with their types.
func exportedNames(t *testing.T) []string {
	t.Helper()
	type name struct{ recv, name string }
	var names []name
	count := map[string]int{}
	add := func(recv string, id *ast.Ident) {
		if id.IsExported() && !(recv != "" && id.Name == "Error") {
			names = append(names, name{recv, id.Name})
			count[id.Name]++
		}
	}
	paths, _ := filepath.Glob("*.go")
	for _, path := range paths {
		if strings.HasSuffix(path, "_test.go") {
			continue
		}
		f, err := parser.ParseFile(token.NewFileSet(), path, nil, 0)
		if err != nil {
			t.Fatal(err)
		}
		for _, d := range f.Decls {
			switch d := d.(type) {
			case *ast.FuncDecl:
				if d.Recv == nil {
					add("", d.Name)
					continue
				}
				typ := d.Recv.List[0].Type
				if star, ok := typ.(*ast.StarExpr); ok {
					typ = star.X
				}
				if id, ok := typ.(*ast.Ident); ok && id.IsExported() {
					add(id.Name, d.Name)
				}
			case *ast.GenDecl:
				for _, spec := range d.Specs {
					switch spec := spec.(type) {
					case *ast.TypeSpec:
						add("", spec.Name)
					case *ast.ValueSpec:
						for _, id := range spec.Names {
							add("", id)
						}
					}
				}
			}
		}
	}
	var out []string
	for _, n := range names {
		if n.recv != "" && count[n.name] > 1 {
			out = append(out, n.recv+"."+n.name)
		} else {
			out = append(out, n.name)
		}
	}
	slices.Sort(out)
	return out
}

// checkNotYet fails t for each of all that isn't found and isn't in
// notYet, and for each in notYet that is, or that isn't in all.
func checkNotYet(t *testing.T, does, doesnt, list string, all, notYet []string, found func(string) bool) {
	t.Helper()
	for _, name := range all {
		switch ok, waiting := found(name), slices.Contains(notYet, name); {
		case ok && waiting:
			t.Errorf("%q %s now: take it off %s", name, does, list)
		case !ok && !waiting:
			t.Errorf("%q %s", name, doesnt)
		}
	}
	for _, name := range notYet {
		if !slices.Contains(all, name) {
			t.Errorf("%s has %q, which doesn't exist", list, name)
		}
	}
}

// Every exported name is in a code span in the reference.
func TestEveryNameInTheReference(t *testing.T) {
	spans := spans(t)
	checkNotYet(t, "has a place in the reference", "has no place in the reference", "referenceNamesNotYet", exportedNames(t), referenceNamesNotYet, func(name string) bool {
		re := regexp.MustCompile(`\b` + regexp.QuoteMeta(name) + `\b`)
		return slices.ContainsFunc(spans, re.MatchString)
	})
}

var referenceNamesNotYet = []string{} // every name has a place: keep it so

// Every piece of syntax is in a code span in the reference.
func TestEverySyntaxInTheReference(t *testing.T) {
	spans := spans(t)
	patterns := map[string]*regexp.Regexp{}
	var all []string
	for _, f := range syntaxFeatures {
		all = append(all, f.name)
		patterns[f.name] = regexp.MustCompile(f.pattern)
	}
	checkNotYet(t, "has a place in the reference", "has no place in the reference", "referenceSyntaxNotYet", all, referenceSyntaxNotYet, func(name string) bool {
		return slices.ContainsFunc(spans, patterns[name].MatchString)
	})
}

var referenceSyntaxNotYet = []string{} // every piece has a place: keep it so

var heading = regexp.MustCompile(`(?m)^#{2,4} (.+)$`)

// Each feature's section links to a recipe in the guide.
func TestReferenceLinksToRecipes(t *testing.T) {
	doc := features(t)
	linked := map[string]bool{}
	var all []string
	heads := heading.FindAllStringSubmatchIndex(doc, -1)
	for i, h := range heads {
		end := len(doc)
		if i+1 < len(heads) {
			end = heads[i+1][0]
		}
		name := doc[h[2]:h[3]]
		if slices.Contains(noRecipe, name) {
			continue
		}
		all = append(all, name)
		linked[name] = strings.Contains(doc[h[1]:end], "](HOWTO.md#")
	}
	checkNotYet(t, "links to a recipe", "links to no recipe in the guide", "referenceLinksNotYet", all, referenceLinksNotYet, func(name string) bool { return linked[name] })
}

// noRecipe are the sections that aren't a feature's: the opening table,
// headings with only an introduction to the sections under them, and how
// text is read, which is no feature to use, and has its example there.
var noRecipe = []string{"What you might assume", "Writing a grammar", "Errors", "Accented letters: text is read in NFC"}

var referenceLinksNotYet = []string{}

var (
	link     = regexp.MustCompile(`\]\(([^)\s]+)\)`)
	notSlug  = regexp.MustCompile(`[^\p{L}\p{N}_\- ]`)
	testName = regexp.MustCompile(`\b(?:Test|Benchmark|Fuzz|Example)[A-Z]\w*`)
)

// anchors are the anchors GitHub gives a document's headings.
func anchors(t *testing.T, path string) map[string]bool {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	out := map[string]bool{}
	for _, m := range regexp.MustCompile(`(?m)^#{1,6} (.+)$`).FindAllStringSubmatch(codeBlock.ReplaceAllString(string(b), ""), -1) {
		slug := strings.ReplaceAll(notSlug.ReplaceAllString(strings.ToLower(m[1]), ""), " ", "-")
		out[slug] = true
	}
	return out
}

// TestRoadmap: the roadmap keeps the practice's rules, and every change record
// is listed.
func TestRoadmap(t *testing.T) { docref.CheckRoadmap(t, "docs/changes") }

// What the documents link to exists, and so do the tests that the reference,
// MAINTAINING.md and DESIGN.md name: MAINTAINING has the matcher's history,
// which names many. The CHANGELOG and the records may name one that has gone.
func TestReferenceResolves(t *testing.T) {
	funcs := testFuncs(t)
	namesTests := []string{referencePath, "docs/MAINTAINING.md", designPath}
	records, err := filepath.Glob("docs/changes/*.md")
	if err != nil {
		t.Fatal(err)
	}
	for _, doc := range slices.Concat(namesTests, []string{"README.md", "CHANGELOG.md", "docs/HOWTO.md"}, records) {
		b, err := os.ReadFile(doc)
		if err != nil {
			t.Fatal(err)
		}
		text := withoutCode(string(b))
		for _, m := range link.FindAllStringSubmatch(codeSpan.ReplaceAllString(text, ""), -1) {
			if strings.Contains(m[1], "://") {
				continue
			}
			path, anchor, hasAnchor := strings.Cut(m[1], "#")
			file := doc
			if path != "" {
				file = filepath.Join(filepath.Dir(doc), path)
			}
			if _, err := os.Stat(file); err != nil {
				t.Errorf("%s links to %s: %v", doc, m[1], err)
			} else if hasAnchor && !anchors(t, file)[anchor] {
				t.Errorf("%s links to %s, but %s has no such heading", doc, m[1], file)
			}
		}
		for _, name := range testName.FindAllString(text, -1) {
			if slices.Contains(namesTests, doc) && !funcs[name] {
				t.Errorf("%s names %s, which isn't in the package's tests", doc, name)
			}
		}
	}
}
