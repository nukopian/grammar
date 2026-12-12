# 2026-0026. Phrase needs

**Status:** shipped in v0.5.6

**Decisions:** None.

**Origin:** roadmap 2026-0026

**Started:** 2026-12-12, in `experiment/2026-0026-phrase-needs`

**Finished:** 2026-12-12, on its branch, for merging into `develop`

## The plan

As the roadmap had it:


**Serves:** speed

**Size:** M (3)

**What:** needs as strings as well as characters, so that `Find` and
the rest reject a text with none of the phrases every match needs: a
word list needs one of its phrases' first words, a literal itself, in
any case under `:i` or `FoldCase`, and an alternation the union of its
branches'. The text is checked for them before it's read into runes, as
needs of characters are (roadmap 2026-0023).

**Why:** a word list's needs are only its phrases' first letters,
which most lines of prose hold, so jdc-lab still checks by hand for a
phrase's first word, or a day's first letters, before its pattern and
schedule grammars; those checks save about 30% of its time (2026-11-08).
Schedule's check may not be matched: it passes a line only if it has a
digit, a day's first three letters, or "M", "F" and "-" all present,
for "M - F", and an alternation needs the union of its branches', so
that branch could weaken Schedule's needs to a single common letter or
"-". Pattern's word list should gain fully.

**Done when** jdc-lab's `MayHold` check for its pattern grammar can go,
and its check for its schedule grammar only if that grammar's needs stay
as sharp as the check (an "M - F" branch's needs kept sharp, or the
check kept, and why), each measured with jdc-lab's
`BenchmarkFindSamples`, with its output unchanged, not assumed; behind
a switch with a differential test and a planted bug; and the
reference's gap is gone.


**What's known now (2026-12-12):** jdc-lab's sieve, which places an
ad's lines, asks each line about its cues: grammars of a word list of
phrases, a pattern list, or both, searched with `Find`. Profiled over
3,000 ads, those searches were 1.34 s of the sieve's 3.40 s (39%); there
were 718,049 of them, over 63,851 distinct lines, and 98% found nothing.
Each cue can start at almost any letter, and needs one of almost any
letter, so each search tries almost every position. Matching phrases
was 0.17 s of it; most of the rest was trying each position.

A phrase's first word is often a common one in the lab's cues ("to find
out more", "we'd love to hear from you", "if you"), which almost every
line holds. So each phrase will need its longest word instead, which,
like the first, every match of it holds.

**Steps:**

1. Work out phrase needs beside the character needs, as `needs.go`
   does: a literal of two characters or more needs itself; a word list
   needs, for each of its phrases (plurals included), the phrase's
   longest word, a run of characters between spacing; a sequence the
   best of its items' needs; an alternation, a pattern list and a
   repeat as character needs do. Under `:i` or `FoldCase`, in any case.
2. Answer only for ASCII text, as `rejects` does: NFC leaves it as it
   is, and its case folds within ASCII. A phrase with a character that
   isn't ASCII can't match ASCII text, so it adds nothing; a literal
   that isn't ASCII, under `:i`, needs nothing, as the Kelvin sign
   matches "k".
3. Check the text for any of them in one pass, by their first
   character, in `rejects`, after the character needs.
4. Behind a switch, `skipPhraseNeeds`, with `TestNeedsChangeNothing`
   run both ways and a planted bug to show it would notice; a
   benchmark of a word list over lines of prose.
5. Measure with jdc-lab's sieve over 3,000 ads, its output unchanged
   byte for byte, and its `BenchmarkFindSamples` with `MayHold`'s
   checks for the pattern and schedule grammars, and without.

## What happened

- **Outcome:** a search rejects a text holding none of its phrase
  needs, with results unchanged: `BenchmarkFindPhrases` took 84% less
  time, and jdc-lab's sieve 21.6% less, its output the same byte for
  byte. Of Done when: jdc-lab's `MayHold` check for its pattern grammar
  can go, as phrase needs beat it; its check for its schedule grammar
  can't, as the roadmap foresaw (below).
- **Changes from the plan:** none.
- **Measurements,** grammar's benchmarks, 10 runs each, interleaved,
  `develop` against the branch: `FindPhrases` 258.0 to 42.5 µs
  (−83.5%), 136.1 to 34.8 KiB (−74%), 1,542 to 462 allocations (−70%);
  `FindRules` −2.9%; `Parse` and `FindProse` +0.5% and +0.6%;
  `FindAll` and `FindLines` unchanged.

  jdc-lab's `facts.BenchmarkFindSamples`, 8 runs each, interleaved,
  with this branch: with `MayHold`'s checks, 606 ms; without its
  pattern grammar's check, 571 ms (−6.0%, 1.7% more allocations), as
  the check by hand lowercases each line; without that and its schedule
  grammar's, 645 ms (+6.5%, 10% more allocations), as Schedule's "M - F"
  branch leaves it needing one of "M", "-" or a digit. Without both
  checks, `develop` took 1,002 ms: phrase needs took 36% off that.

In jdc-lab, through its `go.work`, with a `go.work` for each grammar
(`develop` at 012bff8, each branch, and both merged), on an Apple M2:

| jdc-lab, 2026-12-12 | `develop` | 2026-0032 | 2026-0026 | both |
|---|---|---|---|---|
| sieve over 3,000 ads, best of 3, mean of 2 | 5.79 s | 5.36 s (−7.5%) | 4.54 s (−21.6%) | 4.25 s (−26.7%) |
| full run, `pipeline run -serial`, wall, mean of 2 | 43.1 s | 42.6 s (−1.3%) | 39.6 s (−8.1%) | 39.2 s (−9.1%) |
| full run, CPU, mean of 2 | 81.5 s | 81.2 s (−0.4%) | 74.8 s (−8.2%) | 74.3 s (−8.9%) |

The full runs' stages, wall time, mean of 2 serial runs, 29,597 ads:

| stage | `develop` | 2026-0032 | 2026-0026 | both |
|---|---|---|---|---|
| blocks | 5.66 s | 6.16 s | 5.05 s | 5.08 s |
| heading-counts | 7.17 s | 6.87 s | 5.72 s | 5.76 s |
| sections | 11.00 s | 10.93 s | 9.94 s | 9.91 s |
| boilerplate | 8.64 s | 8.29 s | 8.46 s | 8.15 s |
| view | 10.66 s | 10.32 s | 10.46 s | 10.29 s |

Every output was the same, byte for byte: the sieve's chunks for the
3,000 ads, and every run's files but the run's name in its summaries.
The view's wall time moves little as its classifier, running beside
the sieve, dominates it; the sieve alone is the first table's first
row. 2026-0032's blocks stage was slower in both its runs (6.49 and
5.82 s, against 5.74 and 5.59), unexplained, as both merged isn't.

- **Tests:** `TestPhrases` says what each form needs;
  `TestPhrasesChangeNothing` searches lists with each option that
  changes how a phrase is written (`FoldCase`, `LooseSpacing`,
  `JoinedSpacing`, `Plurals`, `ExactAcronyms`, phrases with accents, a
  dash as spacing), a pattern list and literals under `:i`, in texts
  written each way, both ways. A case-sensitive comparison planted in
  the check failed it 1,232 times, and an alternation ignoring a branch
  needing nothing failed `TestNeedsChangeNothing`. The Kelvin sign
  can't be tested as a literal, as a grammar's source is read in NFC,
  which makes it a K; the long s is tested instead. `FuzzMatch` ran a
  minute and `FuzzWords` half a minute.
- **Wash-up, 2026-12-12:** finding a set's least phrases compared each
  phrase with every other kept before giving up past 512, so a list of
  20,000 phrases, each with a word of its own, took 5.4 s to work out,
  on the first search, where v0.5.5's first search took 38 µs. It now
  gives up as soon as it has kept 513, so each phrase is compared with
  at most 512: 50,000 phrases take 0.23 s, against 34 s.
  `TestPhrasesGiveUpEarly` checks it.
- **What's left:** jdc-lab takes up the release and drops `MayHold`'s
  check for its pattern grammar; its schedule grammar's check stays.
  A rejected search still allocates (roadmap 2026-0027).
