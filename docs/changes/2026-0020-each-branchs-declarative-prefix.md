# 2026-0020. Each branch's declarative prefix

**Status:** in progress, on `experiment/2026-0020-longest-token`

**Decisions:** all settled on 2026-12-27, as recommended. D1: one branch
for all three items. D2: Rakudo's prefixes, exactly. D3: a word list
doesn't end one, a difference to list. D4: the order first, then the
automaton. D5: what counts as worth shipping. D6: `Trace` shows what's
tried, and `ParseErr` still reports every branch. D7: v0.9.0, with no
option to turn it off.

**Started:** 2026-12-27, from c8f7e5f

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
