# 2026-0032. A search anchored at the start tries only there

**Status:** in progress

**Decisions:** None.

**Origin:** roadmap 2026-0032, from jdc-lab's session (dogfooding)

**Started:** 2026-12-12, in `experiment/2026-0032-anchored-search`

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
