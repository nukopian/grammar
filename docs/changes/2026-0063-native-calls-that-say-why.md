# 2026-0063. Native calls that say why, and a native `Split`

**Status:** in progress

**Decisions:** in 2026-0061's
[record](2026-0061-a-grammar-says-which-match-it-gives.md): D5, the native form
is complete before a grammar can be declared native, and D10, the names end in
`Native`.

**Origin:** roadmap 2026-0063

**Started:** 2026-12-29, from 34b5fb0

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
