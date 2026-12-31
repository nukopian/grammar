package grammar

import (
	"go/ast"
	goparser "go/parser"
	"go/token"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
)

// CI runs only some tests with the race detector on every push, as it's slow
// and finds nothing in a test with one goroutine. TestRaceScript checks that
// scripts/race.sh, which names them, has every test that starts a goroutine,
// so that a new one can't be left out.
func TestRaceScript(t *testing.T) {
	script, err := os.ReadFile("scripts/race.sh")
	if err != nil {
		t.Fatal(err)
	}
	list := regexp.MustCompile(`(?s)\nshared='\n(.*?)'\n`).FindSubmatch(script)
	if list == nil {
		t.Fatal("scripts/race.sh has no list of tests, shared='…'")
	}
	named := strings.Fields(string(list[1]))
	files, err := filepath.Glob("*_test.go")
	if err != nil {
		t.Fatal(err)
	}
	var src []string
	for _, f := range files {
		b, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		src = append(src, string(b))
	}
	starts := testsWithGoroutines(t, src)
	if len(starts) == 0 {
		t.Fatal("no test starts a goroutine, so this checks nothing")
	}
	for _, name := range starts {
		if !slices.Contains(named, name) {
			t.Errorf("%s starts a goroutine: add it to scripts/race.sh, so that CI runs it with the race detector", name)
		}
	}
	for _, name := range named {
		if !slices.Contains(starts, name) {
			t.Errorf("scripts/race.sh names %s, which isn't a test that starts a goroutine: take it out", name)
		}
	}
}

// The ways of starting a goroutine that testsWithGoroutines finds, and what it
// passes over.
func TestTestsWithGoroutines(t *testing.T) {
	src := []string{`package p
func TestStatement(t *testing.T) { go work() }
func TestInside(t *testing.T) { t.Run("x", func(t *testing.T) { for { go func() {}() } }) }
func TestGroup(t *testing.T) { var wg sync.WaitGroup; wg.Go(func() {}) }
func TestParallel(t *testing.T) { t.Parallel() }
func TestHelper(t *testing.T) { helper() }
func TestPassed(t *testing.T) { each(deeper) }
func TestAlone(t *testing.T) { alone() }
func TestNames(t *testing.T) { helper := 1; _ = helper; x.deeper(); _ = y{deeper: 1} }
func TestMethod(t *testing.T) { var p pool; p.fill() }
func TestVariable(t *testing.T) { for _, c := range cases { c() } }
func TestLater(t *testing.T) { time.AfterFunc(1, work) }
func TestOtherPackage(t *testing.T) { same() }
func same() {}
func (p pool) fill() { go work() }
func BenchmarkGo(b *testing.B) { go work() }
func alone() {}`, `package p
func helper() { deeper() }
func deeper() { go work() }
func Exported() { go work() }
var cases = []func(){func() { go work() }}`, `package p_test
func same() { go work() }
func helper() {}
func TestOutside(t *testing.T) { helper() }
func TestOutsideToo(t *testing.T) { same() }
func TestImported(t *testing.T) { p.Exported() }`}
	want := []string{"TestGroup", "TestHelper", "TestImported", "TestInside", "TestLater", "TestMethod",
		"TestOutsideToo", "TestParallel", "TestPassed", "TestStatement", "TestVariable"}
	if got := testsWithGoroutines(t, src); !slices.Equal(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
}

// testsWithGoroutines returns the names, sorted, of the tests in some files'
// source that start a goroutine, or that use a function, a method or a package's
// variable there that does. It knows a method by its name alone, so it may name
// a test for another type's method, and never misses one for it. It doesn't see
// a function that's given to a variable after it's declared, as init might.
func testsWithGoroutines(t *testing.T, src []string) []string {
	t.Helper()
	starts := map[string]bool{}   // whether a function starts one, by its package and name
	uses := map[string][]string{} // the functions it uses
	for _, s := range src {
		f, err := goparser.ParseFile(token.NewFileSet(), "", s, 0)
		if err != nil {
			t.Fatal(err)
		}
		method := func(name string) string { return "." + name }
		plain := func(name string) string { return f.Name.Name + "." + name }
		read := func(name string, body ast.Node) {
			if _, ok := starts[name]; !ok { // methods of one name share an entry
				starts[name] = false
			}
			var look func(n ast.Node) bool
			look = func(n ast.Node) bool {
				switch n := n.(type) {
				case *ast.GoStmt:
					starts[name] = true
				case *ast.SelectorExpr: // a method or field isn't the function of that name
					if slices.Contains([]string{"Go", "Parallel", "RunParallel", "AfterFunc"}, n.Sel.Name) {
						starts[name] = true
					}
					uses[name] = append(uses[name], method(n.Sel.Name))
					if x, ok := n.X.(*ast.Ident); ok { // or it's another package's: grammar.Helper
						uses[name] = append(uses[name], x.Name+"."+n.Sel.Name)
					}
					ast.Inspect(n.X, look)
					return false
				case *ast.KeyValueExpr: // nor is a struct's field
					ast.Inspect(n.Value, look)
					return false
				case *ast.Ident: // nor is a local variable, whose Obj says so
					if n.Obj == nil || n.Obj.Kind == ast.Fun || f.Scope.Objects[n.Name] == n.Obj {
						uses[name] = append(uses[name], plain(n.Name))
					}
				}
				return true
			}
			ast.Inspect(body, look)
		}
		for _, d := range f.Decls {
			switch d := d.(type) {
			case *ast.FuncDecl:
				switch {
				case d.Body == nil:
				case d.Recv != nil:
					read(method(d.Name.Name), d.Body)
				default:
					read(plain(d.Name.Name), d.Body)
				}
			case *ast.GenDecl:
				for _, spec := range d.Specs {
					v, ok := spec.(*ast.ValueSpec)
					if !ok {
						continue
					}
					for _, name := range v.Names {
						for _, value := range v.Values {
							read(plain(name.Name), value)
						}
					}
				}
			}
		}
	}
	for again := true; again; {
		again = false
		for name, does := range starts {
			if !does && slices.ContainsFunc(uses[name], func(u string) bool { return starts[u] }) {
				starts[name], again = true, true
			}
		}
	}
	var tests []string
	for name, does := range starts {
		if _, name, _ := strings.Cut(name, "."); does && strings.HasPrefix(name, "Test") && name != "TestMain" {
			tests = append(tests, name)
		}
	}
	slices.Sort(tests)
	return tests
}
