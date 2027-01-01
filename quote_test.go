package grammar

import (
	"fmt"
	"os/exec"
	"runtime"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"testing"

	"github.com/nukopian/scalar"
)

// trickyText is each character that has to be written with care, and some that
// join others, with texts of one, two and three of them.
func trickyText() []string {
	var chars []string
	for _, r := range "a_1 '\"\\$@%&{}<>[]().:;-,|#^?!/«é\n\r\t\x00\b\x1b\x7f\u0085\u00a0\u00ad\u0301\u093f\u200b\u200d\u2028\u3000\ufeff\u0e33\uff9e\U0001f3fb" {
		chars = append(chars, string(r))
	}
	texts := slices.Clone(chars)
	for _, a := range chars {
		for _, b := range chars {
			texts = append(texts, a+b)
			for _, c := range []string{"a", "\u0301", "\uff9e", "'", "(", "\u200b"} {
				texts = append(texts, a+b+c)
			}
		}
	}
	for i, s := range texts {
		texts[i] = nfc(s)
	}
	slices.Sort(texts)
	return slices.Compact(texts)
}

// readable says what's wrong with written text: a character in it that can't be
// seen, or one that joins what's before it there.
func readable(written string) string {
	for i, r := range []rune(written) {
		if unseen(r) {
			return fmt.Sprintf("has %U in it, which can't be seen", r)
		}
		if joins(r) && strings.ContainsRune(`'"]`, []rune(written)[i-1]) {
			return fmt.Sprintf("has %U joined to what's before it", r)
		}
	}
	return ""
}

// TestQuotedTextReadsBack: text that's written in Raku's syntax can be read, and
// means the same when it's put in a grammar: as a literal, as an argument, and in
// a string after a variable and after a capture.
func TestQuotedTextReadsBack(t *testing.T) {
	after := func(v val, s string) string { return joinVal{[]val{v, text(s)}}.String() }
	for _, s := range trickyText() {
		lit := rakuLit([]rune(s))
		for _, c := range []struct{ written, grammar, text string }{
			{lit, "token TOP { %s }", s},
			{lit, "token TOP { <is(%s)> }; token is($x) { $x }", s},
			{after(varVal{"x"}, s), "token TOP { <of('n')> }; token of($x) { <is(%s)> }; token is($y) { $y }", nfc("n" + s)},
			{after(varVal{"*X"}, s), "token TOP { :my $*X = 'n'; <is(%s)> }; token is($y) { $y }", nfc("n" + s)},
			{after(capVal{"x"}, s), "token TOP { $<x>='n' {} <is(%s)> }; token is($y) { $y }", nfc("nn" + s)},
			{after(capVal{"0"}, s), "token TOP { ('n') {} <is(%s)> }; token is($y) { $y }", nfc("nn" + s)},
		} {
			if wrong := readable(c.written); wrong != "" {
				t.Fatalf("%q is written as %s, which %s", s, c.written, wrong)
			}
			g, err := Compile("grammar G { " + fmt.Sprintf(c.grammar, c.written) + " }")
			if err != nil {
				t.Fatalf("%q is written as %s in %s: %v", s, c.written, c.grammar, err)
			}
			if !g.Parse(c.text).Bool() {
				t.Fatalf("%q is written as %s in %s, which doesn't match %q", s, c.written, c.grammar, c.text)
			}
		}
	}
}

// TestQuotedTextMatchesRaku: and Raku reads it as the same text. With -sweep all, it
// takes the texts of three characters too.
func TestQuotedTextMatchesRaku(t *testing.T) {
	if _, err := exec.LookPath("raku"); err != nil {
		t.Skip("raku isn't on the PATH")
	}
	texts := trickyText()
	if *sweep == "" {
		texts = slices.DeleteFunc(texts, func(s string) bool { return len([]rune(s)) > 2 })
	}
	const at = 4 // as many Rakus at once
	for part := range at {
		t.Run(fmt.Sprint(part), func(t *testing.T) {
			t.Parallel()
			var b strings.Builder
			b.WriteString("my $x = 'n'; 'n' ~~ /$<x>=(n)/;\nsub same($n, $is, *@ords) { say $n unless $is eq @ords>>.chr.join }\n")
			line := func(i int, written, text string) {
				fmt.Fprintf(&b, "same(%d, %s", i, written)
				for _, r := range text {
					fmt.Fprintf(&b, ", %d", r)
				}
				b.WriteString(");\n")
			}
			for i := part; i < len(texts); i += at {
				s := texts[i]
				line(i, rakuLit([]rune(s)), s)
				line(i, joinVal{[]val{varVal{"x"}, text(s)}}.String(), "n"+s)
				line(i, joinVal{[]val{capVal{"x"}, text(s)}}.String(), "n"+s)
			}
			b.WriteString("say 'done';\n")
			cmd := exec.Command("raku", "-")
			cmd.Stdin = strings.NewReader(b.String())
			out, err := cmd.CombinedOutput()
			if got := strings.TrimSpace(string(out)); err != nil || got != "done" {
				t.Errorf("Raku reads some as other text, by number: %v\n%.2000s", err, got)
			}
		})
	}
}

// TestMessagesCanBePasted: text, a value or a class that an error message shows is
// written as a grammar has to write it.
func TestMessagesCanBePasted(t *testing.T) {
	for _, c := range []struct{ body, text, want string }{
		{`token TOP { "it's" }`, "", `expected 'it\'s', found end of text`},
		{`token TOP { 'a\\b' }`, "", `expected 'a\\b', found end of text`},
		{`token TOP { "a\x[200B]b" }`, "", `expected "a\x[200B]b", found end of text`},
		{`token TOP { \x[200B] }`, "", `expected "\x[200B]", found end of text`},
		{`token TOP { "a\n" }`, "", `expected "a\n", found end of text`},
		{`token TOP { :i "it's" }`, "", `expected 'it\'s' (ignoring case), found end of text`},
		{`token TOP { :my $x = "it's"; $x }`, "", `expected 'it\'s' ($x), found end of text`},
		{"token TOP { <[\u200b a\n  b]> }", "", `expected <[\x[200B] a b]>, found end of text`},
		{"token TOP { <[\\\u200b]> }", "", `expected <[\x[200B]]>, found end of text`},
		{"token TOP { <[\u200b\u0301]> }", "", `expected <[\x[200B]\x[301]]>, found end of text`},
		{"token TOP { <[a] # one\n + [b #] #`( two\n ) - [\\  \\]]  > }", "", `expected <[a] + [b #] - [\  \]]>, found end of text`},
		{"token TOP { <[\u0915\u093f \u0301]> }", "", "expected <[\u0915\u093f \\x[301]]>, found end of text"}, // on a letter, and not
		{"token TOP { <[\\x[41] #]> }", "", `expected <[\x[41] #]>, found end of text`},                        // no comments in a set
		{"token TOP { <[\\x[41] #`(]> }", "", "expected <[\\x[41] #`(]>, found end of text"},
		{"token TOP { \\\u200b }", "", `expected \x[200B], found end of text`},
	} {
		_, err := MustCompile("grammar G { " + c.body + " }").ParseErr(c.text)
		if err == nil || !strings.HasSuffix(err.Error(), c.want) {
			t.Errorf("%s: %v, not %s", c.body, err, c.want)
		}
	}
}

// TestClassesReadBack: a character class made from any three pieces, in one set or two,
// is shown so that it can be read, and then has the same characters, under :i and not. It
// takes one in seven of them, or all with -sweep all.
func TestClassesReadBack(t *testing.T) {
	pieces := []string{"", " ", "\n", "a", "Q", "#", "#`(", "#`[", "[", "(", ">", "<", "'", "a..c", "\\]", "\\[", "\\\\", "\\ ", "\\-", "\\#",
		"\\d", "\\W", "\\n", "\\x[41]", "\\X[41]", "\\x[41,42]", "\\x[41]..\\x[43]", "\\x41", "\\c[65]", "\u200b", "\\\u200b", "\u0301", "\u0345", "\u0e33"}
	joins := []string{"", " ", "] + [", "] - [", "]  # one ] [\n + [", "] #`( two ] ) - [", "]+:L-["}
	var chars []rune
	for r := rune(0); r < 0x400; r++ {
		chars = append(chars, r)
	}
	chars = append(chars, 0xe33, 0x1fbe, 0x200b, 0x2028)
	n, compared := 0, 0
	for _, a := range pieces {
		for i, b := range pieces {
			for j, c := range pieces {
				if n++; *sweep != "all" && n%7 != 0 {
					continue
				}
				source := "<[" + a + b + joins[(i+j)%len(joins)] + c + "]>"
				g, err := Compile("grammar G { token TOP { " + source + " } }")
				if err != nil {
					continue
				}
				is, ok := g.lookup("TOP").body.(class)
				if !ok {
					continue
				}
				again, err := Compile("grammar G { token TOP { " + is.desc + " } }")
				if err != nil {
					t.Fatalf("%q is shown as %q: %v", source, is.desc, err)
				}
				back := again.lookup("TOP").body.(class)
				for _, r := range chars {
					if is.in(r) != back.in(r) || is.raku.inCI(r) != back.raku.inCI(r) {
						t.Fatalf("%q is shown as %q, which differs on %U", source, is.desc, r)
					}
				}
				compared++
			}
		}
	}
	if compared < 5000 {
		t.Errorf("only %d were compared", compared)
	}
	t.Logf("%d classes compared, of %d", compared, n)
}

// TestRegexText: a Re is shown with what can't be seen in it by its number, which means the same.
func TestRegexText(t *testing.T) {
	for _, c := range []struct{ pattern, want string }{
		{"a\u200bb", `a\u200Bb`},
		{"[\u200b\u00ad]", `[\u200B\u00AD]`},
		{"\\\u200b", `\u200B`},
		{"\\\\\u200b", `\\\u200B`},
		{"a b", "a b"},
	} {
		got := regexText(c.pattern)
		if got != c.want {
			t.Errorf("%q is shown as %s, not %s", c.pattern, got, c.want)
		}
		for _, s := range []string{"a\u200bb", "\u200b", "\\\u200b", "\u00ad", "a b"} {
			a, b := New("G").Regex("TOP", Re(c.pattern)), New("G").Regex("TOP", Re(got))
			if everyMatch(a, s) != everyMatch(b, s) {
				t.Errorf("%q and %s differ on %q", c.pattern, got, s)
			}
		}
	}
}

// everyMatch is what g gives for text when it's parsed, and when it's searched, with
// every capture.
func everyMatch(g *Grammar, text string) (out string) {
	defer func() {
		if r := recover(); r != nil {
			if !strings.Contains(fmt.Sprint(r), "match too long") {
				panic(r)
			}
			out = "too long" // where it gave up depends on how the rule is laid out
		}
	}()
	dump := func(m *scalar.SV) string {
		j, _ := m.MarshalJSON()
		return string(j)
	}
	out = dump(g.Parse(text))
	for _, m := range g.FindAll(text).All() {
		out += " " + dump(m)
	}
	return out
}

// TestRulesReadBack: a rule put together from any two pieces of Raku's syntax is written
// so that it can be read, and then matches the same, with the same captures. It takes the
// pairs that the sweep compares with Raku: a sample, or all of them with -sweep all. Each
// is tried in a third piece too, one after another of these.
func TestRulesReadBack(t *testing.T) {
	every := 40
	if *sweep == "all" {
		every = 1
	}
	defer func(limit int) { StepLimit = limit }(StepLimit)
	StepLimit = 200_000
	around := []string{"<?before %s >", "<!before %s >", "<?after %s >", "( %s )", "$<z>=[ %s ]", "$<z>=( %s )",
		"[ %s ]+", "[ %s ]+? %% ','", "[ %s ] ** 1..2 %%%% ','", "a+ %% [ %s ]", "a+ %%%% [ %s ]", "<?before $<z>=[ %s ] >",
		"<?before a+ %% [ %s ] >", "[ b || %s ]", "[ %s | b ]", "[ :i %s ]", "[ %s && . ]", "[ %s ]?", "<?before [ %s ]: >", "<?before [ a+ %% [ %s ] ]: >", "'a' ~ 'b' [ %s ]"}
	// The rules are made by one goroutine, as what makes them isn't for sharing, and read
	// back by several.
	type rule struct {
		kind, body string
		texts      []string
	}
	rules := make(chan rule, 64)
	var compared, tooLong atomic.Int64
	var workers sync.WaitGroup
	for range runtime.GOMAXPROCS(0) {
		workers.Add(1)
		go func() {
			defer workers.Done()
			uses := swUses()
			for r := range rules {
				n, long := ruleReadsBack(t, r.kind, r.body, r.texts, uses)
				compared.Add(int64(n))
				tooLong.Add(int64(long))
			}
		}()
	}
	pairs, next := 0, 0
	swPairs(func(form string, n swNode) {
		if pairs++; pairs%every == 0 {
			for _, c := range swMake(n, int64(pairs), []string{"token", "rule", "regex"}, []int{0, 1}) {
				rules <- rule{c.Kind, c.Body, c.Inputs}
				if c.Kind != "rule" { // whose spaces would match in the third piece too
					rules <- rule{c.Kind, fmt.Sprintf(around[next%len(around)], c.Body), c.Inputs}
					next++
				}
			}
		}
	})
	close(rules)
	workers.Wait()
	if n, long := compared.Load(), tooLong.Load(); n < 50_000 || long > n/1000 {
		t.Errorf("only %d were compared, %d of them too long to finish", n, long)
	}
	t.Logf("%d compared, %d of them too long to finish, from one in %d of %d pairs", compared.Load(), tooLong.Load(), every, pairs)
}

// ruleReadsBack writes a rule, reads it back, and compares what each matches, giving
// how many texts it compared, and how many of those gave up in both.
func ruleReadsBack(t *testing.T, kind, body string, texts []string, uses []Use) (compared, tooLong int) {
	g, err := Compile("grammar G {"+swHelpers+kind+" TOP { "+body+" } }", uses...)
	if err != nil {
		return 0, 0
	}
	as := kind
	if kind == "rule" {
		as = "token" // what a rule's spaces match is written out
	}
	written := rakuText(g.lookup("TOP").body)
	again, err := Compile("grammar G {"+swHelpers+as+" TOP { "+written+" } }", uses...)
	if err != nil {
		t.Errorf("%s { %s }, written as %s: %v", kind, body, written, err)
		return 0, 0
	}
	for _, s := range texts {
		a, b := everyMatch(g, s), everyMatch(again, s)
		if a != b {
			t.Errorf("on %q, %s { %s } gives %s\nand as written, %s, gives %s", s, kind, body, a, written, b)
			return compared, tooLong
		}
		if compared++; a == "too long" {
			tooLong++
		}
	}
	return compared, tooLong
}

// TestRepeatsReadBack: a repeat is written so that it's read as the same one, with
// each way it can give back, separator and count.
func TestRepeatsReadBack(t *testing.T) {
	texts := []string{"", "a", "aa", "aaa", "a,a", "a,a,", "a,", "aaaa", "a,a,a,a"}
	n := 0
	for _, item := range []string{"a", "<u>", "[ a | b ]", "$<k>=<u>", "$<k>=[ a ]", "( a )", "$<k>=( a )", "$<k>=<j=u>", "[ ^ | a ]"} {
		for _, count := range []string{"+%s", "*%s", "?%s", " **%s 2", " **%s 1..2", " **%s 1..*"} {
			for _, gives := range []string{"", "?", "!", ":"} {
				for _, sep := range []string{"", " % ','", " %% ','", " % [ $<s>=( ',' ) ]", " %% [ $<s>=<c> ]"} {
					for _, rest := range []string{"", " ','", " a"} {
						source := item + fmt.Sprintf(count, gives) + sep
						compile := func(s string) *Grammar {
							g, err := Compile("grammar G { regex TOP { " + s + rest + " }; token u { a }; token c { ',' } }")
							if err != nil {
								t.Fatalf("%s, written as %s: %v", source, s, err)
							}
							return g
						}
						g := compile(source)
						body := g.lookup("TOP").body
						if rest != "" {
							body = body.(seq)[0]
						}
						written := rakuText(body)
						again := compile(written)
						for _, s := range texts {
							if a, b := everyMatch(g, s), everyMatch(again, s); a != b {
								t.Errorf("on %q, %s gives %s, and as written, %s, gives %s", s, source, a, written, b)
							}
							n++
						}
					}
				}
			}
		}
	}
	if n < 10000 {
		t.Errorf("only %d were compared", n)
	}
	named := func(names ...string) Node {
		n := Call("u")
		for _, name := range names {
			n = Named(name, n)
		}
		return n
	}
	list := NewWordList("l")
	list.Add("a", "a")
	body := func(s string) Node {
		return MustCompile("grammar G { token TOP { "+s+" } }", list).lookup("TOP").body
	}
	for _, c := range []struct {
		node Node
		want string
	}{
		{First(Lit("b"), Words(list)), "'b' || [ @l ]"}, // in brackets, its longest phrase is taken
		{body("[ b || @l ]"), "'b' || @l"},
		{body("[ || @l ]"), "[ || @l ]"},
		{body("[ b || a @l | @l ]"), "'b' || 'a' @l | @l"},
		{CallWith("f", Seq(Seq(Backref("q"), Lit("x")), Lit("y"))), `<f("$<q>\x[78]y")>`}, // as one string
		{Plus(named("a", "b")), "$<b>=<a=u>+"},
		{Plus(named("a", "b", "c")), "[ $<c>=[ $<b>=<a=u> ] ]+"},
	} {
		if got := rakuText(c.node); got != c.want {
			t.Errorf("written as %s, not %s", got, c.want)
		}
	}
}
