# 2026-0054. Every way a pattern can match

**Status:** open

**Decisions:** D1 settled: `Exhaustive()`, for `FindAll`, `FindAllNative` and
`FindAllErr`. D2 open: whether to keep matches of the same text. D3 open:
what bounds the number of matches. D4 open: what it means with `Overlap` and
`Outermost`.

**Origin:** roadmap 2026-0054

## Decisions

- [x] **D1.** What is it called, and which calls take it? `Exhaustive()`, on
  2026-12-29, from Raku's `:exhaustive`, short form `:ex`, as `Overlap` is
  from `:overlap`. `FindAll`, `FindAllNative` and `FindAllErr` take it, and
  the others ignore it, as they ignore `Overlap`. Raku's `.parse` ignores
  `:ex` too.
- [ ] **D2.** Are matches of the same text all kept? A pattern can match the
  same text in more than one way: `[ a | a ]` on "a" gives "a" twice in Raku,
  and `(a+) (a*)` on "aa" gives "aa" twice, with different captures.
  Recommended: keep them all, as Raku does. Those that differ only in their
  captures are often the reason to ask, and a caller can drop the rest.
- [ ] **D3.** What bounds the number of matches? It can double with each
  character: `[a|a]+ $` has 524,286 on 18 of them in Raku. `StepLimit` counts
  the whole search's steps, 10 million by default, so it does stop one, but
  only after keeping every match so far, which could take gigabytes.
  Recommended: rely on `StepLimit`, measure the memory a search takes to
  reach it, and warn in the reference. If the measurement is bad, count each
  match kept as more steps. The other choice is a limit of its own, as an
  argument, which Raku does not have.
- [ ] **D4.** What does it mean with `Overlap` or `Outermost`? With `Overlap`
  it changes nothing, as in Raku, since it already tries every position.
  Raku has no `Outermost`. Recommended: panic if that is given too, saying
  why, as the two ask for opposite things. That can be relaxed later, where
  a meaning chosen now could not be changed.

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

The plan is written here when work starts, once the decisions are settled.
