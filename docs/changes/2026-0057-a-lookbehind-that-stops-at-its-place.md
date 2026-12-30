# 2026-0057. A lookbehind that stops at its place

**Status:** unreleased

**Decisions:** D1 settled: the pattern is still matched forwards, with the
text ended at the place. D2 settled: anchors, lookaheads and `WholeWords`
still look past it. D3 settled: a regex terminal stops too, unless it has
assertions of its own.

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
  regex is matched over the whole text, as it was.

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
- **What's left:** a piece that keeps its match gives nothing back to what
  follows it, as in `<?after a+ ab>`, and a `Re` with an assertion of its own can
  still run past. The first is in the reference's
  [gaps](../REFERENCE.md#engineering).
