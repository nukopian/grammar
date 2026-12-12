# 2026-0032. A search anchored at the start tries only there

**Status:** shipped in v0.5.6

**Decisions:** None.

**Origin:** roadmap 2026-0032, from jdc-lab's session (dogfooding)

**Started:** 2026-12-12, in `experiment/2026-0032-anchored-search`

**Finished:** 2026-12-12, on its branch, for merging into `develop`

## The plan

**Serves:** speed

**What:** `Find`, `FindAll` and `Split` work out where a match can
start from its first characters, but not from an anchor: a grammar
whose every match starts with `^` is tried at every position its
characters allow, failing at `^` at all but the first. Work out, with
the starts, whether every match starts with `^` (only position 0 can
start one) or `^^` (only the start of a line can), and try only there.

**Why:** jdc-lab reads a line's opening with
`token TOP { ^ <-[\w]>* $<phrase>=[ [ \d+ \s+ ]? $<open>=@openings ] }`.
Its starts are almost every character, so `Find` tries almost every
position. Over 3,000 ads, `Find` took 465 ms and `Subparse`, which
tries only the start, 126 ms, with the same result on every line.
Raku's regex engine does the same for `^`.

**Steps:**

1. Beside a rule's starts, work out whether every match of it is
   anchored: an anchor `^` is; a sequence is if its first item is, or
   its first items match no text (anchors, lookarounds, code
   assertions) and the next is; an alternation, a pattern list and a
   call if all of their branches are; a conjunction if any branch is;
   a repeat if it must match once and its item is; a group, a capture
   and an adverb as what they hold. The same for `^^`. A rule reached
   again while it's worked out isn't.
2. In `scanner`, `^` sets `last` to 0, and `^^` skips each position
   that isn't the start of a line.
3. Behind `skipStarts`, so `TestStartsChangeNothing` and `FuzzMatch`
   cover it, with cases of anchored grammars added, and a planted bug
   to show they'd notice; a benchmark of an anchored grammar over
   lines of prose.
4. Measure with jdc-lab's sieve over 3,000 ads, its output unchanged
   byte for byte.

**Done when** an anchored search is tried only where its anchor can
hold, shown by its benchmark and by jdc-lab's sieve, with results
unchanged; and the reference says so in Speed.

## What happened

- **Outcome:** a search for a grammar whose every match starts with `^`
  tries only the start of the text, with results unchanged:
  `BenchmarkFindAnchored` took 27% less time, and jdc-lab's sieve 7.5%
  less, its output the same byte for byte. Done when is met but for
  `^^`, below.
- **Changes from the plan:** `^^` was dropped. Trying only the start of
  each line took `BenchmarkFindAll` 5% longer, 10 runs each, with the
  check in `scan.can`, moved there past the check of the starts, or in
  the search loops, asked only where `can` holds: the cost was the
  loops' code, not the work, as `FindAll` skips almost every position.
  With `can` as it was, the cost went. The lab needs only `^`.
- **Measurements,** grammar's benchmarks, 10 runs each, interleaved,
  `develop` against the branch: `FindAnchored` 211.0 to 154.4 µs
  (−26.8%), allocations unchanged; `FindLines` +0.8%; `FindAll`,
  `FindRules`, `Parse` and `FindProse` unchanged. A first measurement
  was taken with a video playing, and thrown away.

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

- **Tests:** `TestAnchors` says what each form is worked out as;
  `TestAnchorsChangeNothing` searches each grammar, anchored or not,
  both ways, from `Pos` too. A `^^` treated as `^` failed 504 checks,
  and a sequence that looked past an item matching text failed
  `TestAnchors`. `go test -race` passed, and `FuzzMatch` for a minute.
- **What's left:** nothing for `^`. `^^` would need the search loops'
  code reworked so the check costs nothing where it isn't wanted.
