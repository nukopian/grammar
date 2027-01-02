# 2027-0001. Passing on any capture

**Status:** in progress

**Decisions:** D1 settled: a capture made more than once is joined with spaces, as Raku does. D2 open: what the rule around a `( … )` can read after a
`{}` in it.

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
- [ ] **D2.** Should a capture be an error when a `{}` in a `( … )` or a lookahead has come between it and where it's used? In
  `<q> {} ( '-' {} x ) "$<q>"`, Raku passes nothing, as the last `{}` was the group's own, so only the group's captures are ready. grammar
  passes `<q>`, as it has since v0.10.0, which brought arguments. This was found while asking Raku about the rest, and isn't needed for it. Recommended: make it an error that says to put
  a `{}` after the group, as for any other capture that isn't ready, so that a grammar that compiles means the same in both. A program that has one
  would stop compiling until the `{}` is added.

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
