# 2026-0051. A search skips to its next start sooner

**Status:** in progress

**Decisions:** None.

**Origin:** roadmap 2026-0051

**Started:** 2026-12-28, on the branch
`experiment/2026-0051-skip-to-the-next-start`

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
