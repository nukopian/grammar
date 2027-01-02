# 2027-0012. A recipe for changing a word list while a program runs

**Status:** in progress

**Decisions:** None.

**Origin:** roadmap 2027-0012

**Started:** 2027-01-02, from c46bd7d

## Background

A word list holds phrases and what each one means, and a grammar that's given one matches any of its phrases. A grammar can be
used by several goroutines at once, but a list can't be added to while one of them is searching. So a service that
runs for weeks, and learns new synonyms as it goes, needs another way to take them in.

## The plan

**Serves:** learning

**What:** a recipe in the how-to that builds a new list and a new grammar, and swaps them in for the old ones in one step, with Go's
`atomic.Pointer`, while searches go on.

**Why:** it can be done today, and nothing shows how but half a line in the reference's gaps. The obvious way, adding to the list in
place, is a data race: it may work for months, and then crash or miss a match.

**What's known:** grammar needs no change. A finished grammar is never written to by a search in a way that two goroutines can see, and one that's been
swapped out carries on working for a search that had already started with it.

**Where each piece belongs:**

- **The recipe** is an Example function in `example_howto_test.go`, with the others, and its text goes in the how-to after
  "Checking a word list", as both are about a list that comes from a store.
- **The check that it's safe** is a test that runs the recipe's way of doing it with many searches and many changes at once. `scripts/race.sh` names it, so
  that CI runs it with the race detector on every push.

**Steps:**

1. The recipe, and the test, seen to fail when the list is changed in place instead.
2. The how-to, a link to it from the reference's Word lists, and its row taken out of the gaps.

**A review of its own?** No: no code that matches is changed.

**Done when** the how-to has a recipe for it, whose program is run by a test, with the race detector on, while searches go on
in other goroutines; and the reference links to it where it describes word lists, and its gaps no longer have the
row.
