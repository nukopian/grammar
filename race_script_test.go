package grammar

import (
	"go/ast"
	goparser "go/parser"
	"go/token"
	"maps"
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
func BenchmarkGo(b *testing.B) { go work() }
func alone() {}`, `package p
func helper() { deeper() }
func deeper() { go work() }`}
	want := []string{"TestGroup", "TestHelper", "TestInside", "TestParallel", "TestPassed", "TestStatement"}
	if got := testsWithGoroutines(t, src); !slices.Equal(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
}

// testsWithGoroutines returns the names, sorted, of the tests in some files'
// source that start a goroutine, or that use a function there that does.
func testsWithGoroutines(t *testing.T, src []string) []string {
	t.Helper()
	starts := map[string]bool{}   // whether a function starts one
	uses := map[string][]string{} // the names a function uses
	for _, s := range src {
		f, err := goparser.ParseFile(token.NewFileSet(), "", s, 0)
		if err != nil {
			t.Fatal(err)
		}
		for _, d := range f.Decls {
			fn, ok := d.(*ast.FuncDecl)
			if !ok || fn.Recv != nil || fn.Body == nil {
				continue
			}
			name := fn.Name.Name
			starts[name] = false
			var look func(n ast.Node) bool
			look = func(n ast.Node) bool {
				switch n := n.(type) {
				case *ast.GoStmt:
					starts[name] = true
				case *ast.CallExpr:
					if s, ok := n.Fun.(*ast.SelectorExpr); ok && slices.Contains([]string{"Go", "Parallel", "RunParallel"}, s.Sel.Name) {
						starts[name] = true
					}
				case *ast.SelectorExpr: // a method or field isn't the function of that name
					ast.Inspect(n.X, look)
					return false
				case *ast.KeyValueExpr: // nor is a struct's field
					ast.Inspect(n.Value, look)
					return false
				case *ast.Ident: // nor is a local variable, whose Obj says so
					if n.Obj == nil || n.Obj.Kind == ast.Fun {
						uses[name] = append(uses[name], n.Name)
					}
				}
				return true
			}
			ast.Inspect(fn.Body, look)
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
	maps.DeleteFunc(starts, func(name string, does bool) bool {
		return !does || !strings.HasPrefix(name, "Test") || name == "TestMain"
	})
	return slices.Sorted(maps.Keys(starts))
}
