# 2026-0057. A lookbehind that stops at its place

**Status:** in progress

**Decisions:** D1 settled: the pattern is still matched forwards, with the
text ended at the place. D2 settled: anchors, lookaheads and `WholeWords`
still look past it. D3 settled: a regex terminal stops too, unless it has
assertions of its own.

**Origin:** roadmap 2026-0057

**Started:** 2026-12-30, on the branch
`experiment/2026-0057-lookbehind-stops-at-its-place`, from
603e1dce687a1c4c89dec65f9207d3988b82eb17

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
