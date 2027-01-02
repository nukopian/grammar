# 2027-0001. Passing on any capture

**Status:** shipped, unreleased

**Decisions:** D1 settled: a capture made more than once is joined with spaces, as Raku does. D2 settled: a capture
needs another `{}` after a `( … )` or a lookaround that has one in it.

**Origin:** roadmap 2027-0001

**Started:** 2027-01-02, from 375fd12

## Background

A rule can take a value, and the rule that calls it can pass it text that has already been matched, as in
`<close($<q>)>`. The same text can be put in a string, as in `"$<q>"`. Two kinds of capture can't be used in
either way yet: one that's made more than once, as `<q>+` does, and one from outside the `( … )` that it's used in.

## Decisions

- [x] **D1.** Should a capture made more than once be joined with spaces, as Raku does? Yes, on 2027-01-02, as
  recommended, as Raku is what grammar follows. It can surprise: where `<q>+` matched "ab", a letter at a time,
  what's passed on is "a b". The reference will say so. This is for a string too, as Raku does the same there:
  `<q>+ "-" {} "$<q>"` matches "ab-a b" in Rakudo 2025.11, and not "ab-ab".
- [x] **D2.** Should a capture be an error when a `{}` in a `( … )` or a lookahead has come between it and where it's used? In
  `<q> {} ( '-' {} x ) "$<q>"`, Raku passes nothing, as the last `{}` was the group's own, so only the group's captures are ready. grammar
  passes `<q>`, as it has since v0.10.0, which brought arguments. This was found while asking Raku about the rest, and isn't needed for it. Recommended: make it an error that says to put
  a `{}` after the group, as for any other capture that isn't ready, so that a grammar that compiles means the same in both. A program that has one
  would stop compiling until the `{}` is added. Settled as recommended by Iain, on 2027-01-02, and done as part of this item.

## The plan

**Serves:** Raku

**What:** a capture made more than once can be passed to a rule, or put in a string, as its matches joined with spaces. So can one from outside the
`( … )` that it's used in.

**Why:** Raku does both, and a grammar written for Raku doesn't compile here. The ways round change the grammar.

**What's known,** from 100 small grammars run in Rakudo 2025.11:

- A capture that can be made more than once is a list even when it's made once or never, so with none it's empty text, where one that's optional has no value.
- `$<name>` reads the match as it was when a `{}` last ran, and of the scope that it ran in. So a `( … )` can read what's outside it until a `{}` runs inside. From
  then on it can read only its own.
- When a `regex` gives an item of `<q>+` back, Rakudo's list still has the item, though its final match doesn't. That's a fault, and grammar gives what's there.

**Where each piece belongs:**

- **Whether a capture can be read** is worked out as the grammar compiles, by the check in `params.go` that does it now (`valueCheck`). It learns about loops, which it
  could leave out while a repeated capture was always an error, and keeps what's readable from outside apart from a scope's own.
- **Reading it** is in the same file, where a value is worked out (`capVal.eval`).
- **Reaching outside a group:** a group whose code assertion needs to know where it started begins its captures with a mark. A group that reads what's outside gets the same mark, which
  holds the captures outside. Everything that goes through captures passes over that mark already.
- **What a scope can capture** is known to `scope`, in `grammar.go`, which keeps only the ones made more than once. It'll keep them all.

**Steps:**

1. Tests first: the grammars tried in Rakudo, as cases that run in both languages.
2. The change.
3. The reference, its rows and its gap, and the CHANGELOG.
4. Every benchmark against v0.18.1.

**A review of its own?** No: nothing about what matches changes but for grammars that were errors. The release's review covers it.

**Done when** both are passed on as Raku does, with cases that run in both languages; the errors and the
documents no longer say that they can't be; no benchmark is slower than in the release before; and the code is as well organised as before.

## What happened

Both kinds of capture are passed on, and put in strings, as Raku does. A capture that can be made more than once is joined with spaces, and a `( … )` or a lookaround can
use what was ready outside it, until a `{}` or a code assertion runs inside.

- **The check follows repeats now.** What a repeat's first time round leaves is what its second starts with. So in `<q> {} [ "$<q>" <q> ]+` the second time round would use a
  capture that isn't ready, and it's an error.
- **D2 was done as part of this.** After a `( … )` or a lookaround with a `{}` or a code assertion in it, nothing captured before is ready until another `{}`. Such a grammar
  compiled in v0.18.1, and gave a capture that Raku doesn't.
- **A list in a lookaround is still an error.** In `<?before <q>+ {} '-' "$<q>" >`, v0.18.1 used the last `<q>`, where Raku joins them all. A lookaround has no scope of its own
  here, so the two can't be told apart as it matches. It's an error now, which says what to write, and it has a row in the reference.
- **A fault in Rakudo, found on the way.** Once a `{}` has run, Rakudo 2025.11 still passes on a capture that it has since given back. In v0.18.1 grammar already
  forgot it, as it does now, but no document said so. It has a row in "Differences from Raku", with a command that shows it.

### Changes from the plan

- **Grammars made at random found what 100 written by hand hadn't.** `TestValuesMatchRaku` puts captures, repeats, groups, lookarounds and `{}` together at random, and compares
  those that compile with Rakudo. It found the fault in Rakudo, that `<q> $<q>=<q>` passes on the second match twice, and that a
  lookaround's captures could be taken for the ones outside. CI runs 500 of them, and `scripts/sweep.sh` runs 36,000.
- **Two kinds of grammar that compiled are now errors,** where the plan had none: D2's, and a list in a lookaround. Both are in the CHANGELOG's Upgrading.

### Measurements

Everything was compared with v0.18.1 on an Apple M2, in turn on the same machine.

- **Every benchmark,** with the program's functions put in eight different orders, is level with v0.18.1 or faster, by 1.3 percent on average, which is what 2027-0013 had gained. Three
  looked 1 to 4 percent slower at first, and were level when each was timed for longer.
- **Raku:** the 36,000 random grammars match as in Rakudo, and so does every pair of pieces of its syntax, and the sets of three.
- **The programs that use grammar** compile, give the same output, and pass their tests.
- **Planted faults:** thirteen, such as a loop walked only once, or a copied group that forgets that it reads what's outside. The tests noticed eight at first. Each of the other five
  was given a test, and all thirteen are noticed now.

### What it did to the design

- **Where the pieces went:** as planned. What can be read is worked out in `params.go` as the grammar compiles, and read there too. A group that reads what's outside starts with the same mark that a code
  assertion needs, so nothing else that goes through captures had to change.
- **One list of what reads a capture.** `capsOfValues` finds every capture that a value uses, for the repeats (`keysRead`) and for the groups. `keysRead` had its own copy.
- **Links between files:** 77 in the largest group that depend on each other, as before.
- **Sizes:** `params.go` has 646 lines, where v0.18.1 had 521, as the check has more to follow. `node.go` has 1740, where v0.18.1 had 1726. `quant.go` has 986, where v0.18.1 had 996.

### What's left

In Raku a lookaround sees only its own captures, for `$<q>` and `$0` as well as for values. In `<q> [ <!before $<q> > . ]* $<q>`, Rakudo's `$<q>` inside the lookahead is nothing,
so it never stops there. Here it's the quotation mark, which is what most people would mean. And in `(.) <?before (.) '-' $0 >`, `$0` is the lookahead's own capture in Raku, and the first one
here. This is how it was in v0.18.1 and before, and nothing said so. It isn't changed by this item, and is for Iain to decide.

## Taking it up

Nothing that compiled has to change, but for two kinds of grammar. Each is an error when the grammar compiles, so running the program, or its tests, finds it.

- **A capture that's used after a `( … )` or a lookaround with a `{}` or a code assertion in it,** as in `<q> {} ( \w+ {} ) <close($<q>)>`. The error is "$<q> isn't ready to use
  here, as in Raku: put another {} before here". Do that, as `<q> {} ( \w+ {} ) {} <close($<q>)>`. It matches the same text, in v0.18.1 too, so it can be changed before
  the version is.
- **A capture used inside the lookaround that makes it,** where it can be made more than once or is made outside too. Capture what you need once, with a name that's used nowhere else:
  `<?before $<all>=[ <q>+ ] {} '-' "$<all>" >`. That compiles in v0.18.1 too. It gives the text as it was, with no spaces between the matches.

To use what's new, take out any `$<all>=[ … ]` that was only there to get round the old errors. Mind the spaces: `"$<q>"`, where `<q>+` matched "ab", is "a b".
