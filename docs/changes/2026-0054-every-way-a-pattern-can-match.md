# 2026-0054. Every way a pattern can match

**Status:** shipped in v0.11.0

**Decisions:** D1 settled: `Exhaustive()`, for `FindAll`, `FindAllNative` and
`FindAllErr`. D2 settled: matches of the same text are all kept. D3 settled:
`StepLimit` bounds the number of matches, each counted by its size. D4
settled: `Overlap` changes nothing, and `Outermost` panics.

**Origin:** roadmap 2026-0054

**Started:** 2026-12-29

**Finished:** 2026-12-29

## Decisions

- [x] **D1.** What is it called, and which calls take it? `Exhaustive()`, on
  2026-12-29, from Raku's `:exhaustive`, short form `:ex`, as `Overlap` is
  from `:overlap`. `FindAll`, `FindAllNative` and `FindAllErr` take it, and
  the others ignore it, as they ignore `Overlap`. Raku's `.parse` ignores
  `:ex` too.
- [x] **D2.** Are matches of the same text all kept? Yes, on 2026-12-29, as
  Raku does. A pattern can match the same text in more than one way:
  `[ a | a ]` on "a" gives "a" twice in Raku, and `(a+) (a*)` on "aa" gives
  "aa" twice, with different captures. Those that differ only in their
  captures are often the reason to ask, and a caller can drop the rest.
- [x] **D3.** What bounds the number of matches? `StepLimit`, on 2026-12-29,
  with a warning in the reference. The number can double with each
  character: `[a|a]+ $` has 524,286 on 18 of them in Raku. `StepLimit` counts
  the whole search's steps, 10 million by default, so it does stop one, but
  only after keeping every match so far, which could take gigabytes.
  So the memory a search takes to reach it is measured, and if that is bad,
  each match kept counts as more steps. The other choice was a limit of its
  own, as an argument, which Raku does not have.
- [x] **D4.** What does it mean with `Overlap` or `Outermost`? Settled on
  2026-12-29. With `Overlap` it changes nothing, as in Raku, since it already
  tries every position. Raku has no `Outermost`, so giving that too panics,
  saying why, as the two ask for opposite things. That can be relaxed later,
  where a meaning chosen now could not be changed.

## What is known

Found on 2026-12-29, with Rakudo 2025.11, before any plan:

- **The matcher already does the work.** A throwaway test matched a rule
  with a continuation that noted each match and returned false, so that the
  matcher tried every other way, from each position. It gave Raku's matches,
  in Raku's order, in all 13 cases tried: greedy and frugal repeats, `|` and
  `||`, tokens, captures, `&`, a lookbehind, empty matches, and branches that
  match the same text. The fast paths were on.
- **A `token` gives one match from each position,** as it never gives
  anything back, so `:ex` is the same as `:ov` for it, and for a word list.
- **A call to a proto commits to the variant it chose,** in Raku too, and
  gives only that one's matches.
- **Still to try:** variables, code assertions, actions, `Trace`, separated
  repeats, `~`, and `FindAllErr`'s second search when a limit is reached.

## The plan

**Serves:** Raku

**What:** an option, `Exhaustive()`, that has `FindAll`, `FindAllNative` and
`FindAllErr` give every way a pattern can match from each position, as Raku's
`:ex` does.

**Why:** it is a feature of Raku's that grammar lacks, and the matcher can
already try every way.

**Steps:**

1. Cases for it in the Raku tests, run with `:ex` in Rakudo, covering what
   is still to try as well as what was tried.
2. The option, with a continuation in `runState` that gives each match to
   `findAllIn` and returns false. The state must be right for the next way
   once a match has been built from it.
3. The differential tests, the fuzz target and the limits' tests take it, so
   the fast paths, starts and needs are shown to change nothing with it.
4. Measure the memory a search takes to reach `StepLimit` (D3).
5. A recipe in the guide, its place in the reference, and its gap removed.

**Done when** `FindAll` gives the matches Raku does, in the same order, on
cases checked against Raku, a search with far too many matches stops with an
error that says why, and the guide and reference cover the option.

## What happened

- **Outcome:** done as planned. `TestExhaustiveMatchesRaku` compares every
  match, its captures and the order with Raku's `:ex`, on 820 texts: those of
  every Raku case, and of 34 grammars written for it. 11 of the Raku cases are
  left out, each with why, and the test fails if one comes to agree.
- **The matcher needed no change,** as the throwaway test had suggested. What
  was new is what is done with the matches. They are handed on once a position
  has been tried in every way, so that no action runs in the middle of
  matching, and each is built afresh, as several can share a capture, and a
  change to one would have shown in another.
- **Actions run once for each capture,** not once for each match it is in.
- **The memory was bad (D3),** so each match kept counts as steps: ten for it
  and for each capture, and one for each 100 characters, about one for each
  100 bytes of scalar data. To reach the default `StepLimit`, on an Apple M2
  with Go 1.26:

  | Search | Before | After |
  |---|---|---|
  | `.*` on 6,000 letters, `FindAll` | 32.6 GB, 109 s | 0.9 GB, 3.1 s |
  | the same, `FindAllNative` | 1.3 GB, 0.8 s | 22 MB, 0.02 s |
  | `[ a \| a ]+` on 40 letters, `FindAll` | 0.7 GB, 0.8 s | 0.1 GB, 0.1 s |

  The cost is that a search which would have finished can stop:
  `FindAllNative` for `(\w)+` on 3,000 letters found 4.5 million matches in
  1.2 GB before, and is stopped now. `StepLimit` can be raised for one.
- **Other searches cost the same.** `BenchmarkParse`, `FindAll`, `FindLines`
  and `FindProse` were within the noise of the commit before, with the same
  allocations.
- **Planted bugs:** stopping after three ways, sharing captures between
  matches, not counting what is kept, not saying where the limit was reached,
  and running actions for each match, were each noticed. `FuzzMatch` ran for
  60 seconds with the new checks and found nothing.
- **Where Rakudo's `:ex` goes wrong:** it dies on going back into a `regex`
  with parameters, and loses the variables of one that has them, both listed
  as differences already, as they happen without `:ex` too. New to the list:
  once `:ex` has given a match, a check inside `( … )` is passed nothing for
  `$/`.
- **Two differences found that have nothing to do with `:ex`,** as comparing
  searches, and not only whole parses, showed them. A rule's repeat with a
  separator leaves the spaces after it, which Raku takes. And Rakudo goes back
  into `[ a+ ]:`, though not into `a+:`. The first is mended straight after
  this, and the second is left for a task of its own.
