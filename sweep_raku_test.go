package grammar

// The sweep: grammars made from every pair of the pieces of Raku's syntax, and at
// random, each matched here and in Rakudo. See TestSweepMatchesRaku. What makes them is
// in sweep_pieces_test.go.

import (
	"bufio"
	"crypto/sha256"
	"encoding/json"
	"flag"
	"fmt"
	"maps"
	"math/rand"
	"os"
	"os/exec"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/nukopian/scalar"
)

type swCase struct {
	Kind   string   `json:"kind"` // token, rule or regex
	Body   string   `json:"body"`
	Inputs []string `json:"inputs"`

	// Gives are ways to write it here so that what Raku lets give back can: see
	// swMake.
	Gives [][2]string `json:"-"`
}

// swHelpers are the rules that each grammar has, to call.
const swHelpers = `
token u { \d }
token w { \w+ }
token e { a? }
regex r { a+ }
rule s { b c }
token p($x) { $x }
token m { $<in>=<u> ',' }
proto token y {*}
token y:sym<a> { <sym> }
token y:sym<ab> { <sym> }
`

// swPrelude is what Raku has for what grammar is passed by swUses.
const swPrelude = `my @l = 'a', 'ab', 'b c'; my @pl = 'a+', '\d b'; sub yes($/) { True }; sub no($/) { False }; `

// swScript has Raku compile the cases, many at a time, and match each on its texts,
// saying which it has started, so that one that never ends can be told.
const swScript = `
use MONKEY-SEE-NO-EVAL;
HELPERS
my $*ERR = open('/dev/null', :w);
sub q($s) { '"' ~ $s.NFC.list.map({ $_ < 32 || $_ == 34 || $_ == 92 || $_ > 126 ?? ($_ > 65535 ?? sprintf('\u%04x\u%04x', 0xD800 + (($_-65536) +> 10), 0xDC00 + (($_-65536) +& 1023)) !! sprintf('\u%04x', $_)) !! .chr }).join ~ '"' }
sub conv($m) {
    given $m {
        when Match {
            my @p = '"~":' ~ q(~$m), '"from":"' ~ $m.from ~ '"', '"to":"' ~ $m.to ~ '"';
            for $m.hash.sort(*.key) -> (:key($k), :value($v)) { @p.push(q($k) ~ ':' ~ conv($v)) if $v.defined }
            for $m.list.kv -> $i, $v { @p.push('"' ~ $i ~ '":' ~ conv($v)) if $v.defined }
            '{' ~ @p.join(',') ~ '}'
        }
        when Positional { '[' ~ $m.map(&conv).join(',') ~ ']' }
        default { 'null' }
    }
}
sub caps($m) { '[' ~ $m.caps.map({ q(~.key ~ ' ' ~ .value.from ~ ' ' ~ .value.to) }).join(',') ~ ']' }
my @cases = @(Rakudo::Internals::JSON.from-json(@*ARGS[0].IO.slurp));
my $uid = 0;
my $pack = @*ARGS[4].Int;
sub run($g, $case, $rule, $n) {
    my @o;
    say "s $n"; $*OUT.flush;
    for @($case<inputs>) -> $in {
        my $r = try { my $m = $g.parse($in, :$rule); $m ?? '[' ~ conv($m) ~ ',' ~ caps($m) ~ ']' !! 'null' };
        @o.push($r // '{"die":' ~ q((~$!).lines[0] // '') ~ '}');
    }
    say "r $n [" ~ @o.join(',') ~ ']'; $*OUT.flush;
}
my $from = @*ARGS[3].Int;
while $from < @cases {
    my $to = min($from + $pack, +@cases);
    my $src = "grammar G{$uid++} is SwH \{\n" ~ ($from ..^ $to).map({ "@cases[$_]<kind> t$_ \{ @cases[$_]<body> \}\n" }).join ~ '}';
    my $g = try EVAL $src;
    if !$!.defined {
        run($g, @cases[$_], "t$_", $_) for $from ..^ $to;
    } else {
        for $from ..^ $to -> $i {
            say "s $i"; $*OUT.flush;
            my $g1 = try EVAL "grammar G{$uid++} is SwH \{\n@cases[$i]<kind> t$i \{ @cases[$i]<body> \}\n}";
            if $!.defined { my $m = ((try $!.message) // (try $!.^name) // '?').subst("\n", ' ', :g).substr(0, 200); say "e $i " ~ q($m); $*OUT.flush }
            else { run($g1, @cases[$i], "t$i", $i) }
        }
    }
    $from = $to;
}
say "done"; $*OUT.flush;
`

type swResult struct {
	err   string
	hang  bool
	match []*scalar.SV // nil where raku said nothing
}

// swRaku runs the cases in Rakudo, in several processes.
func swRaku(t testing.TB, cases []swCase, procs int, limit time.Duration) []swResult {
	dir := t.TempDir()
	os.WriteFile(dir+"/pre", []byte(swPrelude), 0o600)
	os.WriteFile(dir+"/help", []byte(swHelpers), 0o600)
	os.WriteFile(dir+"/s.raku", []byte(strings.Replace(swScript, "HELPERS", swPrelude+"\ngrammar SwH {"+swHelpers+"}\n", 1)), 0o600)
	out := make([]swResult, len(cases))
	const chunk = 320
	jobs := make(chan int)
	var wg sync.WaitGroup
	for range procs {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for base := range jobs {
				part := cases[base:min(base+chunk, len(cases))]
				js, _ := json.Marshal(part)
				file := dir + "/c" + strconv.Itoa(base)
				kept := ""
				var raw []string
				if at := *sweepKeep; at != "" {
					kept = fmt.Sprintf("%s/%x", at, sha256.Sum256([]byte(swScript+swPrelude+swHelpers+string(js))))
					if data, err := os.ReadFile(kept); err == nil {
						for _, line := range strings.Split(string(data), "\n") {
							f := strings.SplitN(line, " ", 3)
							i, _ := strconv.Atoi(f[1])
							swRead(t, f, &out[base+i])
						}
						continue
					}
				}
				os.WriteFile(file, js, 0o600)
				pack := 40
				for from := 0; from < len(part); {
					cmd := exec.Command("raku", dir+"/s.raku", file, dir+"/pre", dir+"/help", strconv.Itoa(from), strconv.Itoa(pack))
					pipe, _ := cmd.StdoutPipe()
					var stderr strings.Builder
					cmd.Stderr = &stderr
					if err := cmd.Start(); err != nil {
						t.Error(err)
						return
					}
					timer := time.AfterFunc(limit, func() { cmd.Process.Kill() })
					at, done := from-1, false
					sc := bufio.NewScanner(pipe)
					sc.Buffer(nil, 64<<20)
					for sc.Scan() {
						timer.Reset(limit)
						f := strings.SplitN(sc.Text(), " ", 3)
						if f[0] == "done" {
							done = true
							break
						}
						if len(f) < 2 {
							continue
						}
						i, _ := strconv.Atoi(f[1])
						switch f[0] {
						case "s":
							at = i
						case "e", "r":
							swRead(t, f, &out[base+i])
							raw = append(raw, sc.Text())
						}
					}
					timer.Stop()
					cmd.Process.Kill()
					cmd.Wait()
					if done {
						break
					}
					if at < from { // died before it began one: compiling a pack
						if pack == 1 {
							at = from
						} else {
							pack = 1
							continue
						}
					}
					out[base+at] = swResult{hang: true}
					raw = append(raw, "h "+strconv.Itoa(at))
					from = at + 1
				}
				if kept != "" {
					os.WriteFile(kept, []byte(strings.Join(raw, "\n")), 0o600)
				}
			}
		}()
	}
	for i := 0; i < len(cases); i += chunk {
		jobs <- i
	}
	close(jobs)
	wg.Wait()
	return out
}

// swRead reads what Rakudo said of one case: e and an error, r and its matches, or h
// if it never answered.
func swRead(t testing.TB, f []string, r *swResult) {
	switch f[0] {
	case "h":
		r.hang = true
	case "e":
		if json.Unmarshal([]byte(f[2]), &r.err); r.err == "" {
			r.err = "?"
		}
	case "r":
		v, err := scalar.FromJSON([]byte(f[2]))
		if err != nil {
			t.Errorf("%v: %s", err, f[2])
			return
		}
		for _, m := range v.AV().All() {
			r.match = append(r.match, m)
		}
	}
}

func swUses() []Use {
	l := NewWordList("l")
	for _, s := range []string{"a", "ab", "b c"} {
		l.Add(s)
	}
	return []Use{l, MustPatternList("pl", "a+", `\d b`),
		Assertion("yes", func(*scalar.SV) bool { return true }), Assertion("no", func(*scalar.SV) bool { return false })}
}

func swCaps(m *scalar.SV) []string {
	var out []string
	for k, c := range Caps(m) {
		out = append(out, fmt.Sprintf("%s %d %d", k, c.At("from").Int(), c.At("to").Int()))
	}
	return out
}

// swDiff says how grammar's answer differs from Raku's, or "".
func swDiff(c swCase, r swResult) string {
	d, at := swDiffAs(c, r, 0)
	for at >= 0 && d != "" {
		explained := false
		for _, g := range c.Gives {
			as := swCase{Kind: g[0], Body: g[1], Inputs: c.Inputs[at : at+1]}
			if d, _ := swDiffAs(as, swResult{match: r.match[at : at+1]}, 0); d == "" {
				explained = true
				break
			}
		}
		if !explained {
			return d
		}
		d, at = swDiffAs(c, r, at+1)
	}
	return d
}

func swDiffAs(c swCase, r swResult, from int) (string, int) {
	g, err := Compile("grammar G { "+swHelpers+"\n"+c.Kind+" t { "+c.Body+" }\n}", swUses()...)
	switch {
	case r.hang || strings.Contains(r.err, "QAST::Block with cuid"): // a fault in Rakudo's compiler
		return "", -1
	case err != nil && r.err != "":
		return "", -1
	case err != nil:
		return "WON'T COMPILE HERE: " + strings.TrimPrefix(err.Error(), "grammar: "), -1
	case r.err != "":
		return "WON'T COMPILE IN RAKU: " + r.err, -1
	}
	for i, in := range c.Inputs {
		if i < from {
			continue
		}
		w := r.match[i]
		if w.Defined() && strings.HasPrefix(w.At("die").Str(), "Invalid to edge 0") {
			continue // see "A branch that Raku loses sight of"
		}
		if w.Defined() && w.At("die").Defined() {
			return fmt.Sprintf("on %q: RAKU DIES: %s", in, w.At("die").Str()), i
		}
		got, err := g.ParseErr(in, Rule("t"))
		_ = err
		if !got.Defined() || !w.Defined() {
			if got.Defined() != w.Defined() {
				return fmt.Sprintf("on %q: match here %v, in Raku %v", in, got.Defined(), w.Defined()), i
			}
			continue
		}
		caps := swCaps(got)
		stripMade(got)
		if d := got.Diff(w.Get(0)); d != "" {
			gj, _ := got.MarshalJSON()
			wj, _ := w.Get(0).MarshalJSON()
			return fmt.Sprintf("on %q: %s\n      here %s\n      raku %s", in, d, gj, wj), i
		}
		var rc []string
		for _, s := range w.Get(1).AV().All() {
			rc = append(rc, s.Str())
		}
		slices.Sort(rc)
		slices.Sort(caps)
		if !slices.Equal(caps, rc) {
			return fmt.Sprintf("on %q: CAPS here %v raku %v", in, caps, rc), i
		}
	}
	return "", -1
}

// swKnown are the differences the sweep leaves out: each is a row in the
// reference's "Differences from Raku", or something Rakudo can't compile.
var swKnown = []struct {
	why  string
	kind string // only in this kind of rule, if it's given; "random" is a grammar made at random
	in   *regexp.Regexp
}{
	{"a pattern list under :i", "", regexp.MustCompile(`:!?i.*<@pl>|<@pl>.*:!?i`)},
	// Rakudo keeps a pattern's case rule from one grammar to the next, too, and these are
	// all in one process, so one with no :i in it can have it from another.
	{"a pattern list beside something else", "random", regexp.MustCompile(`<@pl>`)},
	{"a second match of a pattern list in a regex", "", regexp.MustCompile(`:!r.*<@pl>`)},
	{"a second match of a pattern list in a regex", "regex", regexp.MustCompile(`<@pl>.*<@pl>|%%? ?[\[(]* ?<@pl>|<@pl>[ \])]*[+*]`)},
	{"a $ before another character and a letter", "", regexp.MustCompile(`[^$]\$[^\w\s<$'"\\][a-z_]`)},
	{"a | with no brackets of its own, beside a && or in a ||", "random", regexp.MustCompile(`&&.*\||\|.*&&|\|\|.*\|`)},
	{"$$ or ^^ in a lookbehind", "", regexp.MustCompile(`<[?!]after .*(\$\$|\^\^)`)},
	{"a word list in an alternation", "random", regexp.MustCompile(`@l.*\||\|.*@l`)},
	{"a choice with a space after it in a rule", "random", regexp.MustCompile(`\|.*[\])]( |$)`)},
	{"a frugal list that may be empty", "", regexp.MustCompile(`(\*\?|\?\?|\*\*\? ?0\.\.\S+?) ?%`)},
	{"a rule, list, variable or lookahead in a lookbehind", "", regexp.MustCompile(`<[?!]after [^a]*(<\.?\w|<[?!]|@|\$\w)`)},
	{"a rule, list, variable or lookahead in a lookbehind", "", regexp.MustCompile(`<[?!]after .*(<\.?[a-z@]|<[?!]|<\+\w|@|\$[<\w])`)},
	{"<.ws> in a lookbehind", "rule", regexp.MustCompile(`<[?!]after `)},
	{"a word list in an alternation", "", regexp.MustCompile(`@l ?\||\| ?@l`)},
	{"a name before a list's spaces", "rule", regexp.MustCompile(`\$<z>=.* %`)},
	{"a : after a bracket", "", regexp.MustCompile(`\] ?:`)},
	{"a frugal count of what can match in several ways", "", regexp.MustCompile(`[)\]] ?\*\*\? ?\d`)},
	{"an alternation straight after ~, or in a separator", "", regexp.MustCompile(`(~|%) ?[[(].*\|`)},
	{"a class with a - in a lookbehind", "", regexp.MustCompile(`<[?!]after .*<\[a\.\.c\]-`)},
	{"a name before a lookaround", "", regexp.MustCompile(`\$<z>=<[?!]\w`)},
	{"Rakudo can't compile a capture none of", "", regexp.MustCompile(`\*\* ?0\b(?:[^.]|$)`)},
}

// swSkip is what isn't worth asking: Rakudo can loop for ever on a named lookaround,
// and can't compile a capture that's repeated no times.
var swSkip = regexp.MustCompile(`\$<z>=<[?!]\w|\*\* ?0(?:[^.]|$)`)

func swWhy(c swCase, form string) string {
	for _, k := range swKnown {
		if (k.kind == "" || k.kind == c.Kind || k.kind == form) && k.in.MatchString(c.Body) {
			return k.why
		}
	}
	return ""
}

// sweep is how much of the sweep TestSweepMatchesRaku runs: a sample, unless it's
// given a part, such as 3/24, or "all". Each of 24 parts takes a minute and a half, with
// six processes. sweepKeep is a folder to keep Rakudo's answers in, so that a part can
// be compared again, after a change here, in seconds.
var (
	sweep     = flag.String("sweep", "", `the part of the sweep to run, such as 3/24, or "all"`)
	sweepKeep = flag.String("sweepkeep", "", "a folder to keep Rakudo's answers to the sweep in")
)

// swPart is what -sweep asks for: a part, counted from 0, of how many, and how many
// processes to use.
func swPart(t *testing.T) (parts, part, procs int) {
	if *sweep == "all" {
		return 1, 0, 6
	}
	if _, err := fmt.Sscanf(*sweep, "%d/%d", &part, &parts); err != nil || part < 1 || part > parts {
		t.Fatalf("-sweep is %q: give it a part, such as 3/24, or \"all\"", *sweep)
	}
	return parts, part - 1, 6
}

// Every pair of the pieces of Raku's syntax, in every arrangement in swPairs, and
// grammars put together from them at random, match here as they do in Raku, but for
// the differences in swKnown.
func TestSweepMatchesRaku(t *testing.T) {
	needsRaku(t)
	parts, part, random, procs := 300, 0, 150, 3
	if *sweep != "" {
		parts, part, procs = swPart(t)
		random = 24 * 4000 / parts
	}
	type made struct {
		form   string
		pieces []string
	}
	var cases []swCase
	var from []made
	add := func(form string, n swNode, seed int64) {
		var pieces []string
		n.names(func(s string) { pieces = append(pieces, s) })
		for _, c := range swMake(n, seed, []string{"token", "rule", "regex"}, []int{0, 1}) {
			if !swSkip.MatchString(c.Body) && len(c.Body) <= 200 {
				cases = append(cases, c)
				from = append(from, made{form, pieces})
			}
		}
	}
	r := rand.New(rand.NewSource(7))
	total := 0
	swPairs(func(form string, n swNode) {
		total++
		if r.Intn(parts) == part {
			add(form, n, int64(total))
		}
	})
	for i := range random {
		r := rand.New(rand.NewSource(int64(part)*1_000_003 + int64(i)))
		add("random", swRandom(r, 2+r.Intn(3)), int64(i))
	}

	results := swRaku(t, cases, procs, 4*time.Second)
	hung, texts, matched, known, unanswered := 0, 0, 0, map[string]int{}, 0
	seen := map[string]bool{} // each piece and arrangement that something matched
	for i, c := range cases {
		res := results[i]
		if res.hang {
			hung++ // a loop in Rakudo that never ends
			continue
		}
		if res.err == "" && len(res.match) != len(c.Inputs) {
			unanswered++
			continue
		}
		for _, m := range res.match {
			texts++
			if m.Defined() {
				matched++
				seen[from[i].form] = true
				for _, p := range from[i].pieces {
					seen[p] = true
				}
			}
		}
		if d := swDiff(c, res); d != "" {
			if why := swWhy(c, from[i].form); why != "" {
				known[why]++
				continue
			}
			t.Errorf("%s { %s }, %s: %s", c.Kind, c.Body, from[i].form, d)
		}
	}
	if unanswered > 0 || hung > len(cases)/100 {
		t.Errorf("Raku gave no answer to %d of %d grammars, and %d never ended", unanswered, len(cases), hung)
	}
	// What's compared is worth comparing only if it matches something.
	check := func(s string) {
		if !seen[s] && s != "<!>" && s != "** 0" {
			t.Errorf("nothing with %s in it matched", s)
		}
	}
	for _, a := range swAtoms {
		check(a.name)
	}
	for _, q := range swQuants {
		check(strings.TrimSpace(q.s))
	}
	for _, s := range []string{"|", "||", "&", "&&", "%", "%%", "~", "[ ]", "( )", "$<z>=", "<?before>", "<!before>", "<?after>", "<!after>",
		":i", ":!i", ":r", ":!r", ":s", ":!s"} {
		check(s)
	}
	t.Logf("%d of %d arrangements, and %d at random: %d grammars on %d texts, %d of them matched; %d grammars never ended in Raku",
		(len(cases)/6)-random, total, random, len(cases), texts, matched, hung)
	for _, why := range slices.Sorted(maps.Keys(known)) {
		t.Logf("%d left out: %s", known[why], why)
	}
}

// Brackets inside a repeat that can go back into its items, three deep: what's in each pair
// is kept or not as in Raku. The sweep puts pieces together in twos, and this takes three, as
// in [ [ a || ab ] ]+? c. It was 4,200 grammars when it was written; these are a share of them.
func TestNestedRepeatsMatchRaku(t *testing.T) {
	needsRaku(t)
	r := rand.New(rand.NewSource(1))
	pick := func(from ...string) string { return from[r.Intn(len(from))] }
	var node func(depth int) string
	node = func(depth int) string {
		if depth == 0 {
			return pick("a", "b", "ab", "'a'", "<r>", "<w>", "a+", `\w`, "ba")
		}
		in := node(depth - 1)
		switch r.Intn(10) {
		case 0, 1, 2:
			return "[ " + in + " " + pick("||", "|") + " " + node(depth-1) + " ]"
		case 3:
			return "[ " + in + " ]"
		case 4:
			return "[ :my $v = 'x'; " + in + " ]"
		case 5:
			return "( " + in + " )"
		case 6:
			return "$<n>=[ " + in + " ]"
		case 7:
			return "[ :i " + in + " ]"
		case 8:
			return in + " " + node(depth-1)
		}
		return "[ " + in + " ]" + pick("+?", "+!", "**! 1..2", "+")
	}
	texts := strings.Fields("abc aac abbc aabc ababc bac aababc Abc")
	var cases []swCase
	for range 600 {
		cases = append(cases, swCase{Kind: pick("token", "token", "rule"), Inputs: texts,
			Body: "[ " + node(1+r.Intn(3)) + " ]" + pick("+?", "+!", "*?", "??") + " " + pick("c", "b c")})
	}
	differ, matched := 0, 0
	for i, res := range swRaku(t, cases, 3, 20*time.Second) {
		for _, m := range res.match {
			if m.Defined() {
				matched++
			}
		}
		if d := swDiff(cases[i], res); d != "" {
			if differ++; differ <= 5 {
				t.Errorf("%s { %s }: %s", cases[i].Kind, cases[i].Body, d)
			}
		}
	}
	if matched < 500 {
		t.Errorf("only %d matches in Raku", matched)
	}
}
