# 2026-0049. Parsing leaves an action's own data alone

**Status:** shipped in v0.10.1

**Decisions:** D1 settled: scalar gets one new method, `Quieted`. D2
settled: a match's `made` is the match's own copy, unless the data is quiet
already. D3 settled: both faults ship together.

**Origin:** roadmap 2026-0049

**Depends on:** scalar 2026-0013

**Started:** 2026-12-28, from 578dd71, on the branch
`experiment/2026-0049-actions-own-data`

**Finished:** 2026-12-28

## Decisions

- [x] **D1.** How is it done? With a new scalar method, `Quieted`, on
  2026-12-28. It gives a value with autovivification off, copying only what
  has it on. grammar can't do it alone: scalar passes a hash's setting on
  to whatever is stored in it, so turning it off in a match alone still
  writes to what an action made; and with the action's data left as it was,
  reading a missing key under `made` would write to it instead.
- [x] **D2.** What's a match's `made`, then? The match's own copy, on
  2026-12-28, so a change to it doesn't reach the action's data. Data with
  autovivification off already is shared, as nothing need be written to it,
  which is the way to keep a big table from being copied. The native calls
  still give exactly what the action returned.
- [x] **D3.** Do the two faults ship together? Yes, on 2026-12-28, as one
  cure mends both: a match with autovivification off from the moment it's
  built.

## The plan

**Serves:** Raku

**What:** each match has autovivification off as soon as it's built, not
once the whole result is. What an action returned goes into it through
scalar's `Quieted`.

**Why:** two faults, both in v0.10.0 and before:

- **Parsing writes to an action's data.** It turns autovivification off in
  a hash or array the action returned, even one the action keeps, which
  changes it, and is a data race between goroutines.
- **An action that reads a capture that isn't there adds it.** Autovivification
  is still on while actions run, so with a pay range's `max` missing, an
  action that reads `m.At("max.num.~")` leaves the result with a `max` that
  never matched. Read under another action's `made`, it writes to that
  action's data. Raku adds nothing, and the reference says that reading
  never changes a match.

**What's known:** measured in a prototype, on a small pay parse whose action
returned a new scalar hash: 3% longer, where copying the whole match took
41% longer. Nested hashes took 7% longer, not 48%, a table of 1,000 keys
2.5 times as long, not 4, and a parse with no actions, or ones that return
text, no longer. Data nested 400 deep took 2% longer, as what's been copied
once isn't copied again.

**Steps:**

1. The Raku case: an action that reads a capture that isn't there.
2. The change in `build`, `result`, `Match.Scalar` and the assertions.
3. Tests, under the race detector: the action's data unchanged, by every
   call, whatever kind of value holds it, and what's quiet shared. Planted
   bugs.
4. The benchmarks again, the comparison with Participle among them, and
   every figure and claim in the documents that moves.
5. The reference, the CHANGELOG and the gap.
6. jdc-lab's output, unchanged.

**Done when** no parse writes to an action's data, reading in an action
changes nothing, the Raku tests agree, and today's calls are no slower but
where an action returns scalar data.

## What happened

- **Outcome:** done, against its Done when. `TestActionsKeepTheirData` has
  actions return a table they keep, in seven ways and by each kind of
  action, to several goroutines, and other actions, code assertions and the
  caller read what isn't there. The table is as it was, and so is each
  match, by every call, under the race detector. It failed on the code
  before. A Raku case has an action read a capture that isn't there, and
  the matches agree. Six planted bugs were each caught.
- **Today's calls are as quick as they were,** medians of eight runs, old
  and new in turn, on an Apple M2 with Go 1.26. `BenchmarkParse` took 4.84
  µs, from 4.91, with the same 85 allocations. The searches, `ParseErr`,
  the assertions, `To`, the native calls and the comparison with Participle
  moved by half a percent or less, but `ToNative`, 1.7% quicker.
- **An action that returns scalar data pays for the copy**
  (`BenchmarkActions`):

  | The action returns | Before | After |
  |---|---|---|
  | text | 5.14 µs | 5.13 µs |
  | a new hash | 5.39 µs | 5.52 µs |
  | hashes inside a hash | 6.25 µs | 6.63 µs |
  | a table of 1,000 keys | 14.0 µs | 37.4 µs |
  | the same table, read-only | 14.0 µs | 4.9 µs |

- **Changed from the plan:** the advice for a big table. It was to be quiet,
  so that it's shared, not copied. But listing a hash's keys keeps their
  order, so goroutines reading their matches raced on it, which would have
  moved the race, not mended it. The reference says to lock it as well, and
  `TestMatchesReadAtOnce` checks both that and the copy.
- **The documents' figures** were measured again, and some had been stale
  before this: a lookbehind with a limit takes 0.16 ms, not 0.25, and a
  search with a code assertion 1.07 and 0.70 ms, not 1.85 and 1.44.
- **In jdc-lab,** which uses no actions, every stage's output is the same
  over 29,597 ads, and so is every fact and check.
- **Found by the wash-up,** before any release: native actions that build
  scalar data inside scalar data were copied once for every match above
  them. A native action reads what the one below it returned, itself, not
  the match's quiet copy. With matches 400 deep, `Parse` took 25 ms, where
  v0.10.0 took 1.1. What they made is now quieted all at once, when the
  match is built, and it takes 1.2 ms. The test that nested data is copied
  once had only tried scalar actions. The first fix kept the list on the
  builder, which put its map on the heap, two allocations more in every
  parse; the list is passed along instead.
- **A Go map or slice** an action returns is made into scalar data, and
  then copied, as nothing says it's new: 77 µs for 1,000 keys, from 57.
- **What's left:** an action's own code is still its author's to make safe,
  and `Made` on a native match gives what the action returned, itself.
