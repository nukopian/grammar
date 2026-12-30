# 2026-0064. Wash-up since v0.11.0

**Status:** in progress

**Decisions:** None.

**Origin:** a `TODO.md` task from grammar's own session, 2026-12-29 (grammar
d92c15fb0dce1b8ff375cc0eb620a16cacf694d0)

**Scope:** `v0.11.0..2cdd586`, and the documents that came after it. The release's
rehearsal, jdc-lab's whole output included, is left to the release.

**Started:** 2026-12-30, from d5569aa

## Findings

None of these is in a release, but for F4, F8 and F9.

- **F1. The guide's list of what to look for was short.** It's what a reader
  goes by when declaring a grammar native, as the compiler says nothing. It had
  left out a write through `At`, which changes a scalar match and does nothing to
  a native one; `Get` on a capture that repeats, which is a list or the first
  match; `FindAll`'s nil; a match put in scalar data; and no match as JSON. Since
  d92c15f. **Got through because:** the list came from a search of the methods
  that both kinds have, and stopped at their names. **Fixed in** 34eb138 and
  2cdd586, which found the first and last. `TestDeclaredNativeDiffers` has each,
  and fails if the two come to share another method, though it can't tell that a
  shared one differs in a new way.
- **F2. `At` kept long texts in memory.** Its cache held each path as it was
  given, so one cut from a text kept the whole text: 1,000 paths from texts of
  100 KB held 104 MB. Since c01e86d. **Got through because:** the cache's test
  counted the paths, and not what they held. **Fixed in** 34eb138, and in 2cdd586
  for no match, which went to scalar's cache (`TestKnownPathsKeepNoText`). scalar's
  own `At` does the same, and has a task for it.
- **F3. `Split` was 9 percent slower than in v0.11.0** on a text of 150 matches,
  with an allocation more for each, as pieces were added one at a time. Since
  032b319. **Got through because:** it was measured on one short text, where it
  hardly shows. **Fixed in** 34eb138 (`TestSplitAllocations`).
- **F4. What a scalar action writes to its match isn't in a native one,** though
  `At` and `Scalar` said that they give what `Parse` gives. In v0.11.0's `Scalar`
  too. **Got through because:** every action in the tests returned a value, and
  none wrote. **Documented in** 34eb138 and 2cdd586, and not changed: a native
  match has nowhere to keep it (`TestWritingToAMatch`).
- **F5. `At` said that writing to what it gives changes nothing.** Data that an
  action returns with autovivification off is shared, so that is changed.
  **Got through because:** the test wrote to a capture, and not to what an action
  made. **Documented in** 34eb138 (`TestWritingToAMatch`).
- **F6. No test compared the native calls' traces,** nor noticed a planted bug
  that wrote a trace twice when a search reached a limit. Nothing was wrong.
  **Got through because:** the native calls were compared by what they give.
  **Fixed in** 34eb138 (`TestNativeTraces`).
- **F7. staticcheck 0.8.2 crashed on a test,** which failed CI on d92c15f. **Got
  through because:** it wasn't run here before the commit. **Fixed in** 0c79bb2,
  by the session that wrote the test.
- **F8. The package's introduction said that matches are scalar values,** and
  nothing of native ones, as did CLAUDE.md. It's what pkg.go.dev shows first. In
  v0.11.0 too. **Got through because:** the tests of the documents check names,
  examples and links, and not what the prose says. Copilot found CLAUDE.md's.
  **Fixed in** the commit after 6fd876d, where the reference also says that
  `Native` doesn't decide what an action or an assertion is given.
- **F9. A query language takes up to 8 percent longer than in v0.10.2.** The
  longest went from 216 to 232 µs, and from 2,221 to 2,298 allocations. It came
  with v0.11.0, and nothing since has added to it. **Got through because:** the
  last wash-up compared benchmarks for pay, and these are in a module of their
  own. **Not fixed:** the guide, the reference and the README give the new
  figures.

## Suspected and cleared

- **That the calls reworked to be shared give something else.** **Checked by:**
  4,389,390 calls in v0.11.0 and now, comparing results, errors, panics and
  traces: all nine scalar calls on every Raku case's grammar, with its own texts
  and a share of the others', eight sets of options, and low limits of steps and
  of depth. They're the same. **Not covered:** word lists and patterns beyond
  those in the cases.
- **That a program with more paths than the cache holds is slowed by it.**
  **Checked by:** 100,000 paths in turn: 620 ns each, against 340 where they fit,
  and scalar's `At` 470 against 190. **Not covered:** many goroutines, beyond one
  run that showed no cliff.
- **That `Compile` taking a type that embeds a `*Grammar` breaks something.**
  Such a type was ignored, and now works as the grammar in it. **Checked by:**
  one that's extended. **Not covered:** one with nothing in it, which panics, as
  a nil `*Grammar` does.
- **That an action that panics, or reaches a limit in another grammar, is treated
  differently.** **Checked by:** both, through `ParseErr`, `FindErr`, `FindAllErr`
  and their native forms: the same.
- **That `To` no longer compiles in more places than Upgrading says.**
  **Checked by:** passing `To[T]` to a function, to a generic one, returning it,
  and keeping it in a variable with a type: all compile. staticcheck crashes on
  the last alone, as Upgrading says. `TestUpgradingAdvice` keeps the first. **Not covered:** a named
  type whose underlying type is `*scalar.SV`.

## Tried and reverted

None.

## Left

- **One planted bug of 20 is still missed:** `FindErrNative` telling the search for
  a limit that it wants every match. It only matters once a search has matched,
  and `FindErr` has returned by then, so it's thought to change nothing.
- **scalar's cache of paths** (F2), in scalar's `TODO.md`.
- **The Ideas,** 2026-0052 and 2026-0056: Iain kept both, on 2026-12-30.

## Checks

- **CI:** d92c15f and d5569aa failed on staticcheck (F7). 0c79bb2 passed but for
  macOS, which had no runner.
- **Fuzzing:** all six targets for 60 seconds on 34eb138's code. Nothing found.
  `FuzzFromEBNF` managed only 3,913 tries. `FuzzMatch` again on 2cdd586, which
  changed `At` on no match, for another 60: nothing.
- **Against the last release:** by benchstat over six runs in turn, on an Apple M2,
  `Parse`, `FindAll`, `To` and `FindErr` are the same, and `ParseErr` and
  `FindAllErr` about 1 percent slower, with the same allocations.
- **Tests:** the whole suite, with every comparison with Rakudo 2025.11 run and
  none skipped; staticcheck, govulncheck and vet.
- **Dogfooding:** jdc-lab's tests pass on 2cdd586, as on v0.11.0. Its whole output
  is to be compared at the release.
- **Design:** reread. Every decision stands. "A match is the same whichever way
  it's read" is about captures, text and made values, so F4 doesn't break it.
- **Reviewed by:** the session that wrote the native calls, 34eb138, where it
  found the rest of F1, F2 and F4, and nothing wrong in the code. Copilot read
  the documents twice, from a copy, but not the source, and ran nothing: it
  found half of F8, and asked for tests of traces at a limit, which
  `TestNativeTraces` has, 194 of them on searches that match first. As the first
  wrote what's being fixed, and the second didn't read it, a review by another is
  still to come.

## Lessons

- **A list of what differs has to say how it was made.** F1's was made from
  names, and what a name does is the part that differs.
- **"Changes nothing" and "gives the same" are claims to test by writing,** and
  not only by reading: F1, F4 and F5 are all writes.
- **Benchmarks in a module of their own are the ones that get left out** (F9).
