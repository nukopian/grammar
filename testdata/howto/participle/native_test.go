package main

import (
	"fmt"
	"strconv"
	"strings"
	"testing"

	"github.com/nukopian/grammar"
)

// The grammar side of the comparison done natively: native actions, and
// ToNative to fill the struct.
var nativeActs = grammar.Actions(map[string]func(grammar.Match) any{
	"amount": func(m grammar.Match) any {
		n, _ := strconv.ParseFloat(strings.ReplaceAll(m.Get("num").Text(), ",", ""), 64)
		if m.Get("k").Defined() {
			n *= 1000
		}
		return n
	},
	"money":  func(m grammar.Match) any { return m.Get("amount").Made() },
	"period": func(m grammar.Match) any { return strings.TrimSpace(m.Text()) },
})

func withNative(text string) (Pay, error) {
	m := payGrammar.ParseNative(text, nativeActs)
	if !m.Defined() {
		_, err := payGrammar.ParseErr(text)
		return Pay{}, err
	}
	return grammar.ToNative[Pay](m)
}

func findWithNative(text string) []Pay {
	found, _ := grammar.ToAllNative[Pay](payGrammar.FindAllNative(text, nativeActs))
	return found
}

func TestNativeAgrees(t *testing.T) {
	for _, text := range []string{one, "£18.50 per hour", "£30,000 to £35,000 PA", "£21k", "£45k – 55,000 pa"} {
		a, errA := withGrammar(text)
		b, errB := withNative(text)
		if a != b || fmt.Sprint(errA) != fmt.Sprint(errB) {
			t.Errorf("%q: %+v %v, native %+v %v", text, a, errA, b, errB)
		}
	}
	if a, b := findWithGrammar(long), findWithNative(long); fmt.Sprint(a) != fmt.Sprint(b) || len(b) != 2 {
		t.Errorf("found %+v, native %+v", a, b)
	}
}

func BenchmarkParseNative(b *testing.B) {
	for b.Loop() {
		withNative(one)
	}
}

func BenchmarkFindNative(b *testing.B) {
	for b.Loop() {
		findWithNative(long)
	}
}
