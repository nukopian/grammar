# 2026-0063. Native calls that say why, and a native `Split`

**Status:** shipped in v0.12.0

**Decisions:** in 2026-0061's
[record](2026-0061-a-grammar-says-which-match-it-gives.md): D5, the native form
is complete before a grammar can be declared native, and D10, the names end in
`Native`.

**Origin:** roadmap 2026-0063

**Started:** 2026-12-29, from 34b5fb0

**Finished:** 2026-12-29

## The plan

**Serves:** speed

**What:** `ParseErrNative`, `SubparseErrNative`, `FindErrNative`,
`FindAllErrNative` and `SplitNative`.

**Why:** a native match is much the quicker to get, but the calls that say why
there isn't one give only scalar data, so a program that wants both has to go
back to it. And 2026-0061 can't declare a grammar native until every call has a
native form.

**What's known:** a failure is worked out from the matcher's own tree and
tracker, before any scalar data is made, so the native forms can share all of
it. What differs is only how a match is handed over: by `state.result` or by
`state.native`, with the actions run as each of them needs. `Split`'s pieces are
text, so its native form can give a `[]string`.

**Steps:**

1. Have the calls that say why take how a match is handed over, rather than make
   scalar data themselves, and the same for `Split`.
2. The five calls, beside `ParseNative` and the rest.
3. Compare each with its scalar form in `TestNativeMatchesScalar`: the matches,
   the errors, field by field, the actions run, and the panics, with limits
   reached too. Plant a difference in each to see it noticed.
4. Benchmarks before and after, so that the scalar calls are no slower.
5. A recipe in the guide, the reference, the gap closed as far as this closes it,
   and the design page.

**Done when:** each gives the same matches and the same errors as the scalar
call, on every case in `rakuCases`.

## What happened

- **Outcome:** done as planned. On every case in `rakuCases`, each of the five
  gives the same matches as its scalar form, runs the same actions, and gives the
  same error, field by field. `TestNativeMatchesScalar` compares 585,000 results,
  135,000 of them errors. `TestNativeErrorsAgree` adds the limits, the options and
  an undeclared variable, and `FuzzMatch` compares them all too.
- **How:** `parseErr`, `findErr` and `split` are given a function that takes what's
  found, so the scalar and native forms share all that finds it and says why not.
- **Measurements,** on an Apple M2, with a range of pay, 2026-12-29:

  | Call | When it matches | When it doesn't |
  |---|---|---|
  | `ParseErr` | 2.88 µs, 43 allocations | 4.03 µs, 85 |
  | `ParseErrNative` | 0.76 µs, 6 | 4.00 µs, 84 |
  | `ParseNative` | 0.68 µs, 6 | 0.58 µs, 3 |

  A failure costs the same in either form, as working out why is nearly all of it.
  A program that expects many failures, and doesn't need the reason, is better off
  with `ParseNative`. `SplitNative` took 1.11 µs against `Split`'s 1.33. The scalar
  calls are no slower than before; `Split` makes two more small allocations, as it
  adds its pieces one at a time.
- **Planted differences:** five, one in each call, and one was missed at first:
  `FindAllErrNative` looking for a limit as `FindErrNative` does, which stops at the
  first match, so the error didn't say where the limit was reached. No case had a
  match and then a limit. One has now, and it's noticed.
- **Not covered:** calls with a `Trace`, which the native forms pass on as the
  scalar ones do, but which no test compares.
- **Size:** M (3) was too big. It took well under an hour, as the plan was right
  that the forms could share everything but the last step.
- **What's left:** nothing here. Paths and defaults on a native match are
  2026-0062.
