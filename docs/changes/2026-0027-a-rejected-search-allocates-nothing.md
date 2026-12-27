# 2026-0027. A rejected search allocates nothing

**Status:** shipped, unreleased

**Decisions:** None.

**Origin:** roadmap 2026-0027, from roadmap 2026-0023
([record](2026-0023-rejecting-a-text-that-cant-hold-a-match.md))

**Started:** 2026-12-27, on `develop`, from 1041fa9

**Finished:** 2026-12-27

## The plan

**Serves:** speed

**What:** `Find` and `FindAll` return without allocating when they
reject a text by its needs (roadmap 2026-0023): today `FindAll` still makes
its empty array, a call with options such as `Outermost` makes those,
and text that isn't ASCII isn't checked at all. Profile a rejected
search's allocations first; the fix may need an empty result from
scalar that can't be changed.

**Why:** jdc-lab still checks by hand for a digit before four of its
grammars, which needs already reject: without those checks, it makes
20% more allocations and 25% more bytes, and takes 2.4% longer
(2.30 against 1.92 million allocations, 478 against 466 ms, on
2026-11-09). If rejection were free, those checks could go.

**Done when** a rejected `Find` and `FindAll`, with an option, allocate
nothing, shown by a benchmark that reports allocations; the reference's
gap is gone; and jdc-lab has a task in its `TODO.md` to measure again
dropping `MayHold`'s checks for a digit, whose steps include reworking
`TestSkipLinesChangeNothing`'s count of lines skipped by every grammar,
which reads `MayHold` for Pay.

## What happened

- **Outcome:** done for a caller that asks only whether there's a match,
  with `Defined` or `Length`, whichever options it gives:
  `TestRejectedSearchAllocatesNothing` counts none, where there were
  three, on Go 1.25 and 1.26. It isn't quite done for one that goes on to
  `Items` or `All`, for which `FindAll`'s empty array is still made, one
  allocation, as reading it that way keeps hold of it. That's what's left
  in the reference's gaps.
- **How:** `Find` and `FindAll` are now small enough for Go to inline,
  with the search in functions of their own, so the undef or the empty
  array can be on the caller's stack. Each caller still gets one of its
  own, so nothing needed changing in scalar, as the plan thought it might.
  The options are read into one kept from call to call.
- **Text that isn't ASCII** is checked for the characters it needs too, in
  NFC, before it's read into runes. The curly quotes, dashes, bullets and
  ellipses that prose is full of, and the euro sign, now take the NFC
  check's shortcut, which `TestInertCharacters` checks beside every
  Unicode character. Phrase needs still answer only for ASCII.
- **Measurements,** on an Apple M2, against 01c879e, twelve runs of each,
  interleaved. The builds compared hold the other changes of the day too:

  | Benchmark | Time | Allocations |
  |---|---|---|
  | `BenchmarkFindPhrases` | 12% less | 48% fewer |
  | `BenchmarkFindProse` | 0.6% less | 9% fewer |
  | `BenchmarkFindLines` | 1% more | 5% fewer |
  | `BenchmarkFindAll` | 3% more | 1 fewer |
  | `BenchmarkParse` | the same | 1 fewer |

  `BenchmarkFindAll`'s 3% is 0.7 µs on a 4 KB text, and wasn't tracked
  down.
- **Tried and changed:** the day's line endings first gave every character
  class one more field, which took a parse 3% longer, as the matcher
  copies a class at every character. What few classes need is behind a
  pointer now, and the 3% is gone.
- **In jdc-lab,** reading the facts in 2,000 ads without its four checks
  by hand for a digit makes 9% more allocations and 10% more bytes, where
  it was 20% and 25%. It took 571 ms against 559, which five runs of each
  can't tell from chance. So the checks still save a little, and whether
  to keep them is a task in its `TODO.md`.
