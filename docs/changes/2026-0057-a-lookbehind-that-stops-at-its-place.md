# 2026-0057. A lookbehind that stops at its place

**Status:** shipped in v0.13.0

**Decisions:** D1 settled: the pattern is still matched forwards, with the
text ended at the place. D2 settled: anchors, lookaheads and `WholeWords`
still look past it. D3 settled: a regex terminal stops too, unless it has
assertions of its own. D4 settled: a lookbehind finds any way its pattern can
end there, in a `token` too. D5 settled: a regex with assertions stops as well.
D6 settled: a regex in a lookbehind finds any way it can match, not its first.
D7 settled: so do a word list and a pattern list, not only their longest.

**Origin:** roadmap 2026-0057

**Started:** 2026-12-30, on the branch
`experiment/2026-0057-lookbehind-stops-at-its-place`, from
603e1dce687a1c4c89dec65f9207d3988b82eb17

**Finished:** 2026-12-30

## Decisions

Iain asked for the item to be taken up on 2026-12-30. D1 and D2 are what the
reference's gap already proposed, checked against Rakudo 2025.11; D3 is
Claude's.

- [x] **D1.** Read the pattern backwards, as Rakudo does, or forwards with the
  text ended at the place? Forwards, on 2026-12-30. Rakudo turns the text
  round, and the pattern, but not the rules it calls: `<?after <ab>>`, where
  `token ab { ab }`, isn't true after "ab", and is after "ba". Nobody wants
  that copied. What's left different is a `token` that would have to give
  something back: `<?after a+ ab>` is true after "aaab" in Raku, whose `a+`
  comes last, and isn't here.
- [x] **D2.** What still sees the text past the place? `^`, `$`, `^^`, `$$`,
  `<<`, `>>`, `<?before …>`, and the word boundaries of `<ws>` and
  `WholeWords`, on 2026-12-30. They take no text, and Raku's anchors see past
  it too: `<?after ab $>` isn't true after the "ab" of "abc".
- [x] **D3.** Does a regex terminal, `Re` in Go, stop at the place? Yes, on
  2026-12-30, but for one with an assertion in it, such as `\b` or `(?=x)`.
  regexp2 can only be given a shorter text, and an assertion would take the
  place for the end of the text: `\d+\b` would be true inside a number. Such a
  regex is matched over the whole text, as it was. Replaced by D5.
- [x] **D4.** Is it right that `<?after a+ ab>` isn't true after "aaab" in a
  `token`, where Raku's is? Iain asked, after D1 to D3 were built, for that to be
  improved unless it was better as it was. It wasn't: Raku means it, as
  [Synopsis 5](https://github.com/Raku/old-design-docs/blob/master/S05-regex.pod)
  has a lookbehind reverse the pattern. Neither is Raku's the best answer, as
  reading backwards only moves what's missed: `<?after a a+>` isn't true there
  after "aa". So, on 2026-12-30, a lookbehind matches as in a `regex`, and finds
  both. A `<!after …>` that misses a way to match lets through what it's there
  to stop. The reading of rules, lists and lookaheads forwards stays (D1): the
  Synopsis makes a pattern that can't be reversed illegal, and Rakudo gives no
  error and reads the rule against reversed text.
- [x] **D5.** Can a regex with an assertion stop at the place after all? Yes, on
  2026-12-30: regexp2 has a lookbehind of its own, which reads back from the
  place with the whole text in view. Iain agreed to it once
  `\bper(?: annum)?\b` was shown to miss the "per" of "per annum".
- [x] **D6.** Should a `Re` in a lookbehind keep its first match, as it does
  elsewhere? No, on 2026-12-30. D5 left some it missed, which were written down
  as limits. Iain said that seemed wrong, and it was: D4's rule had an exception
  that nobody would guess, and ``NotAfter(Re(`per|per annum`))`` let through what
  it was there to stop. He agreed to regexes being compiled for it as a grammar
  runs.
- [x] **D7.** Should a word list or a pattern list keep to its longest match
  there? No, on 2026-12-30, for D6's reason: with "per" and "per annum" in a
  list, `<?after @unit ' annum'>` wasn't true after "per annum", though
  `[ per | 'per annum' ] ' annum'` was. In a `token` that's called, a list still
  keeps its longest.

## The plan

**Serves:** Raku

**What:** Give the matcher's state an end beside its text. A lookbehind sets
it to its place while its pattern is matched, and a lookahead sets it back to
the end of the text. Whatever takes characters stops at it: literals, classes,
word lists, regexes, backreferences, variables, and the look ahead that puts an
alternation's branches in order.

**Why:** `<!after @unit>` lets through what it should stop, without a word,
when the text goes on to match a longer phrase in the list.

**What's known:** a list's longest phrase is kept between ordering an
alternation's branches and matching the one chosen (`listed`), so it mustn't be
carried from one end to another.

**Steps:**

1. Take the baseline, from a test binary built before the change.
2. Add cases to `rakuCases`, and see them fail.
3. Add the end, and read it wherever characters are taken.
4. Compare with v0.12.0's results, over every Raku case, to see that only
   lookbehinds changed, and only where a piece ran past.
5. Measure all the benchmarks.
6. Bring the reference, its table of differences and its gaps, and the
   CHANGELOG with its Upgrading, up to date.

**Done when** a word list, a `token` and an alternation in a lookbehind match
what ends at the place, as in Raku, nothing without a lookbehind matches
differently, and no benchmark is slower by more than the noise.

## What happened

- **Outcome:** a word list, a `token`, an alternation and a repeat in a
  lookbehind match what ends at the place, as do regexes, variables and
  backreferences. Fifteen cases joined `rakuCases` and agree with Rakudo, and
  `TestLookbehindStopsAtItsPlace` has what Raku can't be asked.
- **How:** `state.end` is where what takes text stops. `endAt` sets it for a
  lookaround's pattern and `backTo` puts it back, which is safe as a lookaround
  finishes with its pattern before anything after it is matched.
- **Compared with v0.12.0:** matches, failure reports and step counts over the
  Raku cases' grammars, 65,660 pairs of a grammar and a text that both runs had.
  Two grammars differ, both `<!after a* %% ','> b`. `a*` matches nothing at any
  place, so it should never be true, and was where the text went on with an "a".
- **Measurements:** no benchmark is slower, in time, memory or steps, over
  eight interleaved runs of each on an Apple M2 (`BenchmarkParse` 5.09 µs before
  and 5.00 µs after, `BenchmarkLookbehind` 14.1 ms and 14.0 ms). `NewCharacters`
  and `FindAnchored` looked 3% and 6% slower, and weren't in twelve runs more.
- **Planted bugs:** of nine, the first tests missed six. Four of those now have
  a test: a list's match kept across ends, each way, and branches put in order
  by text past the place, each way. The other two change no result: a branch
  tried that can't match, and a regex asked to start past the end.
- **A wrong first account of the old behaviour:** `<?after \d+>`, alone, was
  already true inside a number, as a repeat that's the whole of a lookbehind can
  give back. It ran past only with something before it, as in `'£' \d+`. Running
  the CHANGELOG's advice on v0.12.0 showed it.
- **Rakudo reads more backwards than the reference said:** a rule, a list and a
  lookahead in a lookbehind, not only a variable. The difference's row now says
  so.
- **Programs that use grammar:** the tests of three, jdc-lab's among them, give
  the same results on v0.12.0 and on this. Two of them fail some, the same on
  both. Nearly all their lookbehinds hold a single character, which can't run
  past.
- **What was left,** and was then taken up below: a piece that keeps its match gives nothing back to what
  follows it, as in `<?after a+ ab>`, and a `Re` with an assertion of its own can
  still run past. The first is in the reference's
  [gaps](../REFERENCE.md#engineering).

### Giving back, and regexes with assertions

Built the same day, on the branch
`experiment/2026-0057-lookbehind-gives-back`, for D4 and D5.

- **Outcome:** `TestLookbehindFindsAnyWay` checks 27 patterns, in a `token`, a
  `rule` and a `regex`, at every place of eleven texts, against the same pattern
  matched as a `regex` with no lookbehind. They agree everywhere.
- **Against Rakudo 2025.11:** it answered 25 of the 27. It never finished
  `[ a* ]+ b` or `[ ',' | a* ] ** 2..* b`. grammar is true wherever Raku is but
  once: Raku has `'a' ~ 'b' a*` true after "aba", which has no "b" at its end, as
  it doesn't turn `~` round rightly. Raku misses `a a+` in three places.
- **Repeats inside repeats:** `[ \w+ ' '? ]+ x` could divide a text in 2ⁿ ways
  before failing. The record of failures that limited repeats already keep
  stops that, and `TestLookbehindFailsSoon` holds it. The first version still
  took such a lookbehind 15 times as long over an 82-character text, 0.90 ms to
  13.2 ms.
- **The character before:** so a lookbehind isn't tried where the character just
  before can't be its last. That took it to 5 µs, and the unbounded half of
  `BenchmarkLookbehind` from 14.2 ms to 2.5 ms.
- **Measurements:** other benchmarks are as they were. A list and then optional
  spaces, `<!after @h \s ** 0..3>`, is 11% slower, as its pieces can now give
  back.
- **A cost found by measuring:** every lookbehind was 11% slower at first,
  because a variable changed after a closure had taken it goes on the heap.
- **Planted bugs:** seven, all caught in the end. Three weren't until their
  tests were made sharper: failures kept though something reads the captures, a
  regex's start left unchecked, and the state not put back for `Exhaustive`.
- **What was left,** the first of which was then taken up below: a `Re` with
  assertions, beside other pieces, can be missed
  where it could start in more than one place, or refers back to a group; and a
  lookbehind still starts from every place it could, which is in the reference's
  [gaps](../REFERENCE.md#engineering).

### Any way a regex can match

Built the same day, on the branch `experiment/2026-0057-re-any-way`, for D6.

- **Outcome:** `TestLookbehindFindsAnyWayRe` checks 28 patterns of regexes and
  literals, with `:i` and without, in five kinds of grammar, at every place of
  twelve texts, against regexp2 asked about each stretch. They agree everywhere.
- **How:** regexes and literals alone are joined into one, and regexp2 reads it
  back from the place. Otherwise a regex is asked for a match of each length it
  can have. [MAINTAINING.md](../MAINTAINING.md) has the rest.
- **Compared with `develop` before it:** the same results for all 65,630 pairs
  of a grammar and a text from the Raku cases.
- **Measurements:** a lookbehind at every place of a text of about 2,000
  characters, on an Apple M2:

  | Lookbehind | v0.12.0 | D5 | D6 |
  |---|---|---|---|
  | `\b\w+\b`, a space, `\w+\b` | 573 ms | 606 ms | 297 ms |
  | `[^.]*x`, a space | 544 ms | 188 ms | 327 ms |
  | `\d+`, a space, "per" | 252 ms | 7 ms | 8 ms |
  | `[^.]*`, a digit, a space | 487 ms | 121 ms | 2,191 ms |

  The last found nothing before, and now finds all 80. Written as one regex,
  it takes 8 ms. The other benchmarks are within 1.5 percent of what they were,
  over six interleaved runs.
- **Programs that use grammar:** the same three give the same test results as on
  v0.12.0.
- **What didn't work:** asking about every length in turn was up to ten times as
  slow, and ran past `StepLimit`, so only real matches are gone on from. And
  `(?<=\G[\s\S]{5,})` reads back to the start of the text when it fails, lazy or
  not, so "at least 5" is asked as not fewer.
- **Found on the way:** an alternation left out a branch that could go on only
  from a regex's second match, as the order to try them in comes from its first.
- **Planted bugs:** of thirteen, the first tests missed five: the branches'
  order, a regex and a literal under different `:i`, each way, a literal left
  unescaped, and a length one out. `TestLookbehindReBeside` and a pattern more now catch them.
  One more changes only the speed.
- **What was left,** and was then taken up below: a word list and a pattern list
  keep to their longest match.

### Shorter phrases

Built the same day, on the branch `experiment/2026-0057-lists-any-way`, for D7.

- **Outcome:** `TestLookbehindFindsAnyWayList` checks lists with eight sets of
  options, in six patterns and four kinds of grammar, against a list of each
  phrase alone, with no lookbehind. `TestLookbehindFindsAnyWayPatterns` checks
  pattern lists against regexp2. They agree everywhere.
- **A fault in D6's change, found here before it was released:** an alternation
  with a regex in it tried its branches as they were written. A `token` keeps the
  first way it finds, so with `token t { <r> }` and `regex r { a | <re> }`, where
  the regex is `ab`, `<?after <t> c>` stopped being true after "abc". D6's tests
  had no token that called a regex. The branches now go in their usual order,
  and those it leaves out come last.
- **Measurements:** a lookbehind at every place of a text of about 4,300
  characters, on an Apple M2. A word list, alone or with something after it,
  takes what it did. Pattern lists take more: `<@p> \s` went from 107 ms to
  136 ms, and `<@p> ** 1..3 % ' '` from 629 ms to 1,098 ms.
- **A cost found by measuring:** every match of a pattern list, in a lookbehind
  or not, made two more allocations at first, for a closure that only a
  lookbehind uses. It has a method of its own now, and `BenchmarkFindPhrases` is
  as it was.
- **Compared with `develop` before it:** the same results for all 65,660 pairs of
  a grammar and a text from the Raku cases, and for the tests of the three
  programs that use grammar.
- **Planted bugs:** of seven that change a result, the first tests missed three: a
  phrase one character shorter, a branch left out for its list's longest phrase,
  and a phrase that matches no text, which ran to `StepLimit`. Each has a test now.
- **What's left:** a lookbehind still starts from every place it could, as
  above.
