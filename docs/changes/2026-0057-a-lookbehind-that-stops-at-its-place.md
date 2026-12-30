# 2026-0057. A lookbehind that stops at its place

**Status:** unreleased

**Decisions:** D1 settled: the pattern is still matched forwards, with the
text ended at the place. D2 settled: anchors, lookaheads and `WholeWords`
still look past it. D3 settled: a regex terminal stops too, unless it has
assertions of its own. D4 settled: a lookbehind finds any way its pattern can
end there, in a `token` too. D5 settled: a regex with assertions stops as well.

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
- **What's left:** a `Re` with assertions, beside other pieces, can be missed
  where it could start in more than one place, or refers back to a group; and a
  lookbehind still starts from every place it could, which is in the reference's
  [gaps](../REFERENCE.md#engineering).
