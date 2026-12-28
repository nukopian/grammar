# 2026-0048. Native code assertions

**Status:** shipped in v0.10.0

**Decisions:** settled as D4 in [2026-0045's record](2026-0045-native-matches-and-actions.md):
code assertions get a native form, shipping with native matches.

**Origin:** roadmap 2026-0048

**Depends on:** 2026-0045

**Started:** 2026-12-28, from 1008764, on the branch
`experiment/2026-0045-native-matches`

**Finished:** 2026-12-28

## The plan

**Serves:** speed

**What:** `AssertionNative` and `AssertionWithNative`, whose functions are
given a `Match`, beside `Assertion` and `AssertionWith`; and in grammars
built in Go, `AssertNative`, `AssertNotNative`, `AssertWithNative` and
`AssertNotWithNative`. A grammar can use both forms, and either works with
any call and any actions. Values come as strings, as only text and numbers
can be passed, and either is matched as its text.

**Why:** an assertion builds the match so far as scalar data each time
it's reached. jdc-lab's grammars use two, so without this the native route
can't be tried there in full, and jdc-lab is a critical test of it.

**What's known:** a native match costs nothing for what isn't read, so
there's no need to name the captures a function reads. A native assertion
can read made values, so with one in the grammar, actions must keep what
they make on the matches from the start of the parse, whichever call it is.

**Steps:**

1. The baseline, on `BenchmarkAssert` and `BenchmarkAssertReads`.
2. The functions, and a test that every Raku case with an assertion gives
   the same results in either form, each function shown the same matches in
   the same order, with actions of either form. A planted bug.
3. jdc-lab's `pay` and `implausible` reworked on this checkout, its edits
   left uncommitted, and its output over the ads compared, with the time
   each way.
4. A recipe, the reference and the CHANGELOG.

**Done when** both forms agree on every case with an assertion, and
jdc-lab's two, reworked on this checkout, give the same output, with the
time each way measured.

## What happened

- **Outcome:** done, against its Done when. `TestNativeAssertionsAgree` runs
  every Raku case that has an assertion in both forms: each function is
  shown the same matches in the same order, with the same values, and the
  results are the same, by `FindAll` and `FindAllNative`, with actions of
  either form. Three planted bugs each made it fail.
- **The benchmark,** a search whose check is reached at every figure, on an
  Apple M2 with Go 1.26:

  | | Time | Allocations |
  |---|---|---|
  | `BenchmarkAssert`, every capture built | 1.08 ms | 18,760 |
  | `BenchmarkAssertReads`, two named | 0.69 ms | 9,168 |
  | `BenchmarkAssertNative` | 0.32 ms | 2,428 |

- **In jdc-lab,** `pay` and `implausible` were made native. The pipeline's
  output over 29,597 ads was the same in every file, and so were all
  120,439 facts in their 952,836 lines. Reading the facts of 2,000 ads,
  medians of five runs, old and new in turn:

  | | Time | Allocations |
  |---|---|---|
  | as it was | 526 ms | 2.01 million |
  | its two assertions native | 467 ms, 11 percent less | 1.40 million |
  | its facts read from `FindAllNative` too | 444 ms, 16 percent less | 1.03 million |

  The first run of the comparison gave 9 percent for the assertions, and
  the quickest runs of each differ by 9 and 14 percent. The third row was
  tried in a copy, not kept: it's for jdc-lab to take up.
- **Values are strings** in a native assertion, not scalars, as the plan
  says. An undefined one is `""`, which can't be told from an empty one.
