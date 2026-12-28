# 2026-0051. A search skips to its next start sooner

**Status:** shipped in v0.10.2

**Decisions:** None.

**Origin:** roadmap 2026-0051

**Started:** 2026-12-28, on the branch
`experiment/2026-0051-skip-to-the-next-start`

**Finished:** 2026-12-28

## The plan

**Serves:** speed

**What:** `Find`, `FindAll`, `Split` and the errors for them ask the scan
`can` at each position in turn. Give it a method that returns the next
position where a match can start instead, going through the characters in one
loop, with no call for each.

**Why:** a profile of `FindAllNative` finding pay at the end of a 4 KB
posting, about 22 µs on an Apple M2:

| Part | Share | About |
|---|---|---|
| asking each position whether a match can start there | 51% | 11 µs |
| reading the text into runes, and checking it's in NFC | 32% | 7 µs |
| matching, and building the two results | 17% | 4 µs |

A plain loop over nearly the same text takes 2.5 µs looking each character up
in a table, and 1.3 µs comparing it with one. So the ceiling is about 9 µs,
and the search would take about 13.

**What's known:** positions are asked in order. A regex terminal in the
starts is asked where it next matches, and one that has timed out skips
nothing, so those keep the present way. The table covers ASCII; other
characters are looked up in a map.

**Steps:**

1. Take the baseline: `BenchmarkFindAll`, `FindRe`, `FindProse`, `FindLines`,
   `FindRules`, `FindPhrases` and `FindAnchored`, and the pay comparison's
   `BenchmarkFindNative` and `BenchmarkFindGrammar`.
2. Add the method, with a test that it gives the positions `can` does, from
   every position of every text, for every Raku case's grammar, and plant a
   bug to show that the test notices.
3. `skipStarts` is the switch, as now: `TestStartsChangeNothing` compares
   the searches with it on and off.
4. Try comparing with a single character where there's only one start, and
   keep it only if it pays.
5. Profile again, for 2026-0052.

**Done when** the searches give the same results, `BenchmarkFindNative` is
faster by most of what the profile allows, and no other benchmark is slower.

## What happened

- **Outcome:** the searches find the same, and `BenchmarkFindNative` went from
  21.7 µs to 12.1, a little better than the plan's 13. No benchmark got
  slower. Medians, taken in turn on an Apple M2 with Go 1.26:

  | Benchmark | Before | After |
  |---|---|---|
  | `BenchmarkFindNative` | 21.7 µs | 12.1 µs |
  | `BenchmarkFindGrammar` | 31.7 µs | 21.9 µs |
  | `BenchmarkFindAll` | 26.7 µs | 17.0 µs |
  | `BenchmarkFindRe` | 39.3 µs | 20.7 µs |
  | `BenchmarkFindPhrases` | 39.8 µs | 38.5 µs |
  | `BenchmarkFindLines` | 373 µs | 358 µs |
  | `BenchmarkFindRules` | 301 µs | 294 µs |
  | `BenchmarkFindProse` | 275 µs | 275 µs |
  | `BenchmarkFindAnchored` | 152 µs | 152 µs |

  Allocations are the same throughout.
- **Changed from the plan:** regexes were to keep the old way. But a scan
  already knows where each next matches, so the loop runs as far as the
  nearest of those, and the search for a grammar that's one `Re` takes half
  the time. A regex that has timed out still skips nothing.
- **One starting character:** comparing with it, rather than looking in the
  table, took about 1.2 µs more off the pay search, some 9 percent. It was
  kept: it's a few lines, and pay in one currency is a common case.
- **The tests:** `TestNextStarts` compares the scan with asking the starts of
  each position alone, from every position of every text. A bug planted in
  each of its three paths (the regexes, the one character and the table) made
  it fail. Nothing calls `can` any more, so it's gone, and its test's version
  is written without the scan's memory of where a regex next matches.
- **For 2026-0052:** the profile now has reading the text into runes and
  checking it's in NFC at 61 percent, about 7 µs of 12; matching and building
  the results at 22 percent; and the scan at 17, about 2 µs. Against
  Participle's 5.4 µs with its generated lexer, the reading is all that's
  left to gain.
- **In jdc-lab,** its whole output was compared between v0.10.1 and this, at
  ba5a95c8e4b44b42f9457df8cc73fc08035c6f73: every pipeline stage's is the same
  over 29,597 ads, and so are all 120,439 facts and 12,706 checks in the
  952,836 lines of its samples.
- **The wash-up** found no fault in it, but missed one: see the next point. Every search and error report was the
  same as v0.10.1's on 45,000 made-up texts, for nine grammars, some starting
  with several regexes, or with a regex or a character. `TestNextStarts` had
  none of that last kind, so it has two now.
- **A fault found after the wash-up,** before any release had it. Copilot,
  reviewing this record, asked for a test of a grammar that can start with a
  character or a slow regex. The scan asked the regexes where they next match
  before it looked at the character it was on, so `Find` for `'a'` or
  `(?:x|xx)+y`, on "a" and 45 x's, ran the regex to its timeout twice: 202
  ms, where v0.10.1 took under 1. A regex that wasn't slow still searched the
  rest of the text for nothing, taking 17 µs, not 9, on 5 KB with the match
  at its start. Results and errors were the same, which is why nothing had
  noticed: every check until then compared what was found, not what was asked.
  The scan now looks at the character first, and `TestNextAsksNoMore` checks
  that each regex is asked from the same places as going position by position.
  The gains above are unchanged, and jdc-lab's whole output, compared again
  with v0.10.1's, is still the same.
