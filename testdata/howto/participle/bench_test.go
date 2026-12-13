package main

import (
	"fmt"
	"strings"
	"testing"
)

// The figures in the reference's Speed section come from these: the same
// job, done by the functions the guide shows. Run them with
//
//	GOWORK=off go test -bench . -count 6
//
// in this folder.

const one = "£45k – £55,000 per annum"

// long is a posting with its pay at the end, after a lot of prose.
var long = strings.Repeat("We offer a competitive package and flexible working. ", 80) +
	"Salary: £45,000 - £55,000 p.a. plus a bonus of up to £5k."

func TestBothAgree(t *testing.T) {
	p, errP := withParticiple(one)
	g, errG := withGrammar(one)
	if p != g || errP != nil || errG != nil {
		t.Errorf("Participle %+v %v, grammar %+v %v", p, errP, g, errG)
	}
	if p, g := findWithParticiple(long), findWithGrammar(long); fmt.Sprint(p) != fmt.Sprint(g) || len(g) != 2 {
		t.Errorf("Participle found %+v, grammar %+v", p, g)
	}
}

func BenchmarkParseParticiple(b *testing.B) {
	for b.Loop() {
		withParticiple(one)
	}
}

func BenchmarkParseGrammar(b *testing.B) {
	for b.Loop() {
		withGrammar(one)
	}
}

func BenchmarkFindParticiple(b *testing.B) {
	for b.Loop() {
		findWithParticiple(long)
	}
}

func BenchmarkFindGrammar(b *testing.B) {
	for b.Loop() {
		findWithGrammar(long)
	}
}
