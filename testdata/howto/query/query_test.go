package main

import (
	"math/rand"
	"strings"
	"testing"

	"github.com/alecthomas/participle/v2"
)

// The same parser with the lexer that Participle's experimental generator
// writes from queryLexer's rules, in lexer_generated_test.go. Its command, at
// v2.1.4's commit, was given queryLexer's JSON:
//
//	participle gen lexer main --name Generated < lexer.json | gofmt
var generatedParser = participle.MustBuild[pQuery](
	participle.Lexer(GeneratedLexer),
	participle.Elide("Whitespace"),
	participle.CaseInsensitive("Keyword"),
	participle.Map(unquote, "String"),
)

func withGenerated(text string) (*pQuery, error) {
	return generatedParser.ParseString("", text)
}

// The queries the benchmarks parse, fixed before either side was written.
var queries = []struct{ name, text string }{
	{"shortest", "FIND jobs"},
	{"flat", `FIND jobs WHERE location = "Southampton" AND salary >= 45000 AND remote = true SORT BY salary DESC LIMIT 20`},
	{"nested", query},
	{"long", "FIND jobs WHERE " + strings.TrimSuffix(strings.Repeat(`(salary >= 45000 AND location = "Leeds") OR `, 25), " OR ")},
}

// maker makes up queries as lists of tokens, so that they can be broken
// too.
type maker struct{ *rand.Rand }

func (r maker) pick(from ...string) string { return from[r.Intn(len(from))] }

func (r maker) either(word string) string {
	return r.pick(word, word, strings.ToLower(word), word[:1]+strings.ToLower(word[1:]))
}

func (r maker) name() string {
	return r.pick("jobs", "salary", "location", "a", "_b2", "Orange", "android", "find_me", "limits", "bye", "trueish")
}

func (r maker) value() string {
	return r.pick("0", "7", "45000", "18.50", "007", `""`, `"Southampton"`, `"a \ b"`, "\"x\ny\"", `"AND (é £) = "`, r.either("TRUE"), r.either("FALSE"))
}

func (r maker) any(depth int) []string {
	var out []string
	for i := range 1 + r.Intn(3) {
		if i > 0 {
			out = append(out, r.either("OR"))
		}
		for j := range 1 + r.Intn(3) {
			if j > 0 {
				out = append(out, r.either("AND"))
			}
			if depth > 0 && r.Intn(3) == 0 {
				out = append(append(append(out, "("), r.any(depth-1)...), ")")
			} else {
				out = append(out, r.name(), r.pick("=", "!=", "<", "<=", ">", ">="), r.value())
			}
		}
	}
	return out
}

func (r maker) query() []string {
	out := []string{r.either("FIND"), r.name()}
	if r.Intn(4) > 0 {
		out = append(append(out, r.either("WHERE")), r.any(3)...)
	}
	if r.Intn(2) == 0 {
		out = append(out, r.either("SORT"), r.either("BY"), r.name())
		if way := r.pick("", "ASC", "DESC"); way != "" {
			out = append(out, r.either(way))
		}
	}
	if r.Intn(2) == 0 {
		out = append(out, r.either("LIMIT"), r.pick("0", "20", "999"))
	}
	return out
}

// text joins tokens with some space or, where neither side is a word, often
// none.
func (r maker) text(tokens []string) string {
	var b strings.Builder
	b.WriteString(r.pick("", "", " ", "\n"))
	for i, t := range tokens {
		if i > 0 {
			tight := !isWord(tokens[i-1][len(tokens[i-1])-1]) || !isWord(t[0])
			if !tight || r.Intn(2) == 0 {
				b.WriteString(r.pick(" ", " ", "  ", "\n", "\t"))
			}
		}
		b.WriteString(t)
	}
	b.WriteString(r.pick("", "", " ", "\n"))
	return b.String()
}

func isWord(c byte) bool {
	return c == '_' || '0' <= c && c <= '9' || 'a' <= c && c <= 'z' || 'A' <= c && c <= 'Z'
}

// Both give the same tree for a query, and refuse the same broken ones.
func TestSameTrees(t *testing.T) {
	agree := func(text string) bool {
		t.Helper()
		p, errP := withParticiple(text)
		g, errG := withGrammar(text)
		if (errP == nil) != (errG == nil) {
			t.Fatalf("%q\nParticiple: %v\ngrammar:    %v", text, errP, errG)
		}
		if errP == nil && asJSON(p) != asJSON(g) {
			t.Fatalf("%q\nParticiple: %s\ngrammar:    %s", text, asJSON(p), asJSON(g))
		}
		if q, err := withGenerated(text); (err == nil) != (errP == nil) || err == nil && asJSON(q) != asJSON(p) {
			t.Fatalf("%q\nParticiple:     %s %v\ngenerated lexer: %s %v", text, asJSON(p), errP, asJSON(q), err)
		}
		return errP == nil
	}
	for _, q := range queries {
		if !agree(q.text) {
			t.Errorf("%s is refused", q.name)
		}
	}
	for _, text := range broken {
		if agree(text) {
			t.Errorf("%q isn't refused", text)
		}
	}
	r := maker{rand.New(rand.NewSource(1))}
	refused := 0
	for range 20000 {
		tokens := r.query()
		if text := r.text(tokens); !agree(text) {
			t.Fatalf("%q is refused", text)
		}
		i, j := r.Intn(len(tokens)), r.Intn(len(tokens))
		switch r.Intn(3) {
		case 0:
			tokens = append(tokens[:i:i], tokens[i+1:]...)
		case 1:
			tokens[i], tokens[j] = tokens[j], tokens[i]
		case 2:
			tokens[i] = r.pick("AND", ")", "(", "=", "jobs", "5", "%", "LIMIT", `"`)
		}
		if len(tokens) > 0 && !agree(r.text(tokens)) {
			refused++
		}
	}
	if refused < 5000 {
		t.Errorf("only %d broken queries were refused", refused)
	}
	t.Log(refused, "broken queries refused by both")
}

func benchmark[T any](b *testing.B, parse func(string) (T, error)) {
	for _, q := range queries {
		b.Run(q.name, func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				if _, err := parse(q.text); err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}

func BenchmarkParticiple(b *testing.B) { benchmark(b, withParticiple) }
func BenchmarkGenerated(b *testing.B)  { benchmark(b, withGenerated) }
func BenchmarkGrammar(b *testing.B)    { benchmark(b, withGrammar) }
