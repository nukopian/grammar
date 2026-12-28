# 2026-0047. `ParseErr` tracks failures only once there is one

**Status:** shipped in v0.10.0

**Decisions:** settled as D7 in [2026-0045's record](2026-0045-native-matches-and-actions.md):
slower failures are a fair price for quicker matches.

**Origin:** roadmap 2026-0047

**Started:** 2026-12-28, from 27bc8ad, on the branch
`experiment/2026-0047-parseerr-tracks-lazily`

**Finished:** 2026-12-28

## The plan

**Serves:** speed

**What:** `ParseErr` and `SubparseErr` match as `Parse` and `Subparse` do,
and match again, tracking failures, only if the text doesn't match, as
`FindErr` does.

**Why:** tracking takes a third of a pay parse, 12.5 µs against 8.4, even
when the text matches. Programs gain without changing a line.

**What's known:** a limit's error says where it was reached, which only
tracking knows, so a match stopped by one is made again too. A trace must
be written once. Actions run on a match, so they still run once, unless
a code assertion asks for them. An assertion that doesn't always answer
the same could let the second try match, where the first didn't.

**Steps:**

1. Benchmarks for `ParseErr` on a text that matches, one that doesn't and
   one that reaches `StepLimit`, taken before the change.
2. The change, behind a switch, `trackLate`.
3. A test that compares both ways: every Raku case, limits reached, traces
   and actions, and an assertion that changes its mind. A planted bug, to
   show it would notice.
4. The benchmarks again, and the comparison with Participle.
5. jdc-lab's output, unchanged, if it calls either.
6. The reference, the gap and the CHANGELOG.

**Done when** the matches and errors are the same as before, and the
benchmarks show the gain, and what failures cost.

## What happened

- **Outcome:** done, against its Done when, but for one difference, below.
  `TestTrackLateChangesNothing` compares both ways, over every Raku case's
  own texts and a sample of the others', with limits reached and not. Three
  planted bugs each made it fail: matching without needing the whole text,
  leaving out the reason, and tracing the first try.
- **Measurements,** on an Apple M2 with Go 1.26, medians of six runs:

  | `BenchmarkParseErr` | Before | After |
  |---|---|---|
  | a text that matches | 9.7 µs, 223 allocations | 5.1 µs, 85 |
  | one that doesn't | 3.9 µs, 102 | 4.7 µs, 107 |
  | one that reaches `StepLimit`, set to 10,000 | 1.16 ms | 1.72 ms |

  `BenchmarkParse` is unchanged, at 5.0 µs.
- **Against Participle,** parsing pay into a struct went from 12.5 to
  8.4 µs, against its 5.5, which closes about 59 percent of the gap.
  Finding pay is unchanged, at 31.0 µs against 11.4, as `FindAll` never
  tracked failures.
- **The one difference** is for the better. Tracking tries branches that
  `Parse` can see won't match, so it takes more steps, and `ParseErr` could
  reach a limit on a text that `Parse` matches. A branch that calls itself
  for ever was enough, as in `TestParamsRecurse`, which expected the error
  and was changed. It gives the match now. The comparison allows that
  alone, and only where `Parse` gives the same match.
- **Changed from the plan:** a traced parse is tracked from the start, as
  before. The plan was to trace the first try, but `ParseErr`'s traces show
  the branches `Parse` skips, so they'd have come out shorter. The test
  found it.
- **Not needed:** step 5, as jdc-lab calls neither.
