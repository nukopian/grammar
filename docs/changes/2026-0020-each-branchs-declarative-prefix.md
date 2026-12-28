# 2026-0020. Each branch's declarative prefix

**Status:** shipped in v0.9.0

**Decisions:** all settled on 2026-12-27, as recommended. D1: one branch
for all three items. D2: Rakudo's prefixes, exactly. D3: a word list
doesn't end one, a difference to list. D4: the order first, then the
automaton. D5: what counts as worth shipping. D6: `Trace` shows what's
tried, and `ParseErr` still reports every branch. D7: v0.9.0, with no
option to turn it off.

**Started:** 2026-12-27, from c8f7e5f

**Finished:** 2026-12-27

**Origin:** roadmap 2026-0020, split from 2026-0007 (true longest-token
matching). This record keeps the decisions and measurements for
2026-0021, the automaton, and 2026-0022, alternation decided by it, too,
as none is of use without the others.

## Decisions

All settled on 2026-12-27, each as recommended.

- [x] **D1.** One branch for all three? Settled: yes,
  `experiment/2026-0020-longest-token`, brought into `develop` only once
  2026-0022 passes D5. The first two change nothing anyone would see, so
  if the third doesn't pay, none of it should be there to maintain.
- [x] **D2.** Whose prefixes? Settled: Rakudo 2025.11's, exactly,
  as the table below has them, each row a case in `rakuCases`. That
  takes in what looks like an oddity: `a ** 1` ends the prefix, where
  `a ** 1..2` and `\w ** 2` don't.
- [x] **D3.** Does a word list end the prefix? In Rakudo an array does:
  `[ @y | @z ]` takes "ab" from `@y`, though `@z` has "abcd". Here a list
  is measured, and the longest phrase wins. Settled: keep that, for
  lists alone, and list it as a difference. A list is only text, so it
  could be declarative, and following Rakudo would change what
  `[ @cues | @others ]` matches without a word. The other choice was to
  follow Rakudo, and have such grammars put the longer list first.
  Pattern lists, `<@pats>`, are regexes, so they'd end it either way.
- [x] **D4.** In what order is it built? Settled: the order first.
  Once prefixes are known (2026-0020), a branch's can be measured by
  matching it alone, which is enough to try branches as Raku does. That
  gives Raku's answers without an automaton. The automaton (2026-0021)
  then has only to be faster than that, behind a switch, and compared
  with it, so what it's worth is measured apart from what being faithful
  costs.
- [x] **D5.** What's worth shipping? Settled: every Raku case and
  random grammar agrees; `[ … ]` of 20 literals is at least twice as
  fast; no existing benchmark is more than 2 percent slower; and
  jdc-lab reads facts no slower. If the order passes and the automaton
  doesn't, ship the order without it, provided it costs no more than 2
  percent, and drop 2026-0021.
- [x] **D6.** What do `ParseErr` and `Trace` show? Raku tries branches
  in order and stops at the first that matches, so a losing branch is
  never tried. Settled: `Trace` shows what's tried, which brings it
  closer to Raku's tracer. `ParseErr` picks the same branch, but still
  tries the others when it fails, so a report names everything that
  could have matched there, as now.
- [x] **D7.** What does it go in? Settled: v0.9.0, with no option to
  turn it off. An existing grammar can match differently, where a
  branch's longest match and its longest prefix disagree, so jdc-lab's
  output is compared before it ships, and each change in it explained.

## What Raku does

Each was asked of Rakudo 2025.11 on 2026-12-27. The text is "abcd", and
the grammar `[ $<two>=[ab] | $<one>=[ X c ] ] .*`, where X matches "ab".
`one` wins if the prefix goes on through X, and `two` if X ends it.

| The prefix goes on through | It ends at |
|---|---|
| literals, classes, `.`, `:i` | `{}` |
| `?`, `+`, `*`, `** 2`, `** 1..2`, and the frugal forms | `** 1` and `** 1..1` |
| `%` separators | a backreference |
| `[ … ]`, `( … )` and `$<k>=` | `<?before …>`, `<!before …>` and `<?after …>` |
| `\|`, and the first branch of `\|\|` | the other branches of `\|\|` |
| `<rule>`, `<.rule>`, `<k=rule>`, a proto, a `regex`, and a rule called with arguments | a method |
| `<?rule>`, for one of the grammar's own | `<?alpha>`, `<!ww>` and `<ws>` |
| `<?{ … }>` and `<!{ … }>` | `&` and `&&` |
| `^`, `$`, `<<` and `<?>` | `@list` and `<@list>` |
| `:my $x = …;` | `$x`, and a string with a variable in it |

- The branch with the longest prefix is tried first. If it fails further
  on, the next longest is, and of equal ones, the first written.
- What follows the prefix counts for nothing. `[ a {} bcd | ab ]` takes
  "ab" of "abcd", where grammar takes "abcd".
- A literal gains nothing over a class: `[ \w\w | ab ]` takes the first.

## What it could gain

Measured on 2026-12-27 at v0.8.0, on an Apple M2.

**Large alternations gain a lot.** The most an automaton could save is
the time over the winning branch alone, here for branches that all start
alike, so that skipping by first character can't help:

| | All branches | The winner alone | At most |
|---|---|---|---|
| 5 literals | 7.2 µs | 4.6 µs | 1.6 times |
| 20 literals | 13.5 µs | 4.2 µs | 3.2 times |
| 100 literals | 48.5 µs | 4.2 µs | 11.6 times |
| a proto of 5 | 15.9 µs | 13.6 µs | 1.2 times |
| a proto of 20 | 22.4 µs | 13.6 µs | 1.7 times |
| a proto of 100 | 57.0 µs | 13.6 µs | 4.2 times |
| `\|` nested 4 deep in a `regex` | 0.82 µs | 0.42 µs | 2 times |
| `\|` nested 8 deep in a `regex` | 7.3 µs | 0.42 µs | 18 times |
| `\|` nested 12 deep in a `regex` | 109 µs | 0.42 µs | 263 times |

The last three double their work with each level, which would be gone.

**jdc-lab gains little.** Alternation takes 16 percent of the time
`facts.Find` spends on 2,000 ads, and that includes the winning branches,
so the gain is less than that, before the automaton's own cost. Of 5.2
million branches, the first character already rules out 72 percent. Of
the 1.5 million tried, 5 percent match, and the rest mostly fail at
once, so there's little work left to save.

So the case for it is matching as Raku does, and grammars with large
alternations or many variants. It isn't jdc-lab's speed.

## The plan

On the branch:

1. **Baseline:** save the benchmarks, with the table's shapes added to
   them, and jdc-lab's output and time.
2. **2026-0020:** the prefix of each branch and variant, kept on the
   alternation as its starts are, with each row above tested.
3. **2026-0022, without the automaton:** try branches in the order of
   their measured prefixes, and compare with Raku on random grammars.
   Measure: this is the first go or no-go.
4. **2026-0021:** the automaton, behind a switch, compared with step 3 on
   every case and in the fuzz tests. Measure: the second.
5. **Close the gaps:** the reference's differences and gaps, the how-to,
   the CHANGELOG and jdc-lab's output.

## What happened

- **NQP's source replaced steps 2 and 3.** Rakudo's rules for where a prefix
  ends are whatever `QRegex::NFA` makes of the code it's given, so
  `prefix.go` builds the same states in the same way, rather than following
  the table above. That meant having the automaton from the start: the order
  and the speed came together, not one after the other as D4 had it. The
  check D4 wanted is still there: with `prefixTables` off, every order is
  worked out afresh for the text, and the results are compared.
- **The last line of "What Raku does" is wrong.** A literal does gain over a
  class: of prefixes as long, the one that starts with the longer literal is
  first, so `[ \w\w | ab ]` takes the second. The probe had put each in a
  capture, and a capture isn't a literal.
- **More oddities than `a ** 1`.** `<:Lu>` ends a prefix and `<[A..Z]>`
  doesn't; `<x=alpha>` does and `<alpha>` doesn't; and once a prefix has
  ended in one place, a second ending goes back to the first and carries on,
  so in `[ [ x {} | a ] {} bc | ab ]` the first is tried first. Each is a
  case in `prefixThrough` or found by the random grammars.
- **Rakudo can lose sight of a branch altogether,** and then never tries it,
  so `[ [ x || y ] a | bc ]` doesn't match "ya". It does the same past
  `x* % y`, and where a grammar has its own `ident` or `alpha`. Following it
  there would have made grammars that work stop matching, so such a branch
  is tried here after the rest: a difference D2 didn't foresee, now listed.
  So is an alternation straight after `~`, which Rakudo reads as `||`.
- **Word lists are part of the automaton** (D3), and a phrase is a literal.
  The first version matched every list at every place, which made
  `BenchmarkFindLines` 80 percent slower. Now a list is matched for the
  order only where its first characters fit and it could change the order.
- **Rules are added to the automaton as the text reaches them.** Rakudo adds
  them all at the start, which doubles the states for each level of rules
  that call the next in two branches.
- **`ParseErr` no longer doubles its work** at each level of nested
  alternations either (D6), as it matches the losing branches once.
- **Compared with Rakudo** on about 6,000 random grammars, some 40,000
  matches, a few of which still differed at the end of the first pass.
  Running those down found three mistakes in the port, each now a case in
  `prefixThrough`: `<+upper+[ab]>` calls `upper`, so ends the prefix where a
  call does; a literal alone in its brackets, as in `[ab] c`, isn't joined
  to the one after; and `<[a..c]-[b]> ** 1..2` adds nothing after its first
  ending.
- **An accident not copied:** Rakudo counts a literal towards a prefix that
  ends before it, if it looks at the literal first, so
  `[ a | a [ b \d | {} ] ]` and `[ a | a [ {} | b \d ] ]` go different ways
  on "abx". It's listed as a difference. That and the backtracking below
  account for the differences left in the random grammars. A tenth of the
  grammars crash Rakudo's own automaton ("Invalid to edge 0 in NFA
  statelist"), so weren't compared.
- **Older differences turned up,** nothing to do with order. Rakudo
  backtracks into a `regex` that a proto chose, so `regex TOP { <p> a }`
  matches "aba" where `p:sym<a>` is `\w+`: that was quick to put right, and
  is. It also lets a quantifier in a `rule` backtrack when a space follows
  it, and one with `%%` anywhere, as its mark against backtracking goes on
  the quantifier and space together, not on the quantifier. Copying that
  would slow every `rule`, for what looks like an accident, so it's listed
  as a difference instead.
- **The benchmarks that decided it** were run on 2026-12-27, on an M2 with
  nothing else running, v0.8.0 and this in turn, ten times each. The first
  run failed D5: `FindPhrases` was 32 percent slower, and unbounded
  lookbehind 2.6. A phrase was matched three times, and a pattern list
  tried wherever another branch might start; and a flag added to literals
  had made them bigger to copy. With those fixed, and a lookbehind's
  details no longer looked up at every position:

  | Benchmark | v0.8.0 | Now | Change |
  |---|---|---|---|
  | `Alternation`, 5 words | 5.72 µs | 4.17 µs | −27% |
  | `Alternation`, 20 words | 10.24 µs | 4.19 µs | −59% |
  | `Alternation`, 100 words | 32.65 µs | 4.21 µs | −87% |
  | `Proto`, 5 variants | 5.35 µs | 4.05 µs | −24% |
  | `Proto`, 20 variants | 9.85 µs | 4.07 µs | −59% |
  | `Proto`, 100 variants | 31.83 µs | 4.12 µs | −87% |
  | `Nested`, 4 levels | 2.29 µs | 0.67 µs | −71% |
  | `Nested`, 8 levels | 32.96 µs | 1.11 µs | −97% |
  | `Nested`, 12 levels | 527.5 µs | 1.36 µs | −99.7% |
  | `Lookbehind`, bounded | 247.2 µs | 157.5 µs | −36% |
  | The other 15 | | | −3.8% to +1.6% |

- **It passes D5:** 20 literals are 2.4 times as fast, nothing is more than
  2 percent slower, and jdc-lab reads facts 7.6 percent faster (561 to 518
  ms, 8 runs each), its output the same over 29,597 ads.
- **The wash-up before v0.9.0 found two costs** that no benchmark had
  looked for, and both are fixed. The first search of text beyond ASCII was
  slow, as each new character copied the table of those before it: 20,000
  Chinese characters took 270 ms, and take 14 now, against 7 in v0.8.0,
  with later searches faster than in v0.8.0. And goroutines sharing a
  grammar waited for each other where a list overlaps other branches, as
  the automaton's lock was held while the list was matched: eight took as
  long as one, and now take a third as long.
- **Two costs are left,** both small. With a list among branches that match
  the same text, as in `[ @jobs | \w+ \s developer | senior \s \w+ ]`, a
  search takes about a third longer than in v0.8.0, on a grammar made to be
  the worst case. And the first parse after any grammar or list in the
  program changes works the order out again: for an alternation of 100
  words that took 0.17 ms, against 0.07 before. A program that builds
  its lists and compiles its grammars before it parses pays it only once.
- **A slowdown that wasn't one:** after those fixes `FindPhrases` measured
  5 percent slower, in code that none of this touches. Built eight times
  with the linker's `-randlayout`, which shuffles where functions go, the
  versions before and after had medians of 39.3 and 39.2 µs. The first
  attempt, padding the package with unused functions, had seemed to rule
  layout out, and was wrong. jdc-lab reads facts 8.7 percent faster than
  with v0.8.0, its output the same.
