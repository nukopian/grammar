# 2026-0070. Wash-up since v0.13.1

**Status:** in progress

**Scope:** `v0.13.1..75b44c0`, whose only code is 2026-0069's: larger phrase tables,
shared between rules.

**Started:** 2026-12-31, from 75b44c0941f0ee3678be6f9f5c642d016e261d8c

## Findings

F1 to F5 are in no release, and all are from two reviews of 75b44c0, one of the code and
one of the documents. No search gave another result.

- **F1. With 80 or more long phrases, every search took ten times as long,** 2.4 µs a
  line for 0.2. Reproduce it with: `token TOP { 'a sentence' | 'another' | … }`, each of
  about 110 letters. Their table would have been too large, and what v0.13.1 did instead
  had been taken out. **Got through because:** it was measured on titles and places,
  which are many short words, and against no check, not against the last release.
  **Fixed** by looking for the start of a long phrase (`TestPhraseTableTooLarge`).
- **F2. A first search with 5,000 long ids took 2 seconds,** for 11 ms, and so did the
  first after any change to any list or grammar. **Got through because:** the lists
  measured had words of a few lengths, and it slowed with the number of lengths. **Fixed**
  with a tree that gives up once it's too large.
- **F3. A list whose case matters, beside a phrase whose case doesn't, took up to 4 times
  as long,** as in `@w | :i 'zebra'` with 1,000 titles. The table found each in any case,
  and then all were looked for one at a time. **Got through because:** the record listed
  it under what wasn't measured, and nobody went back. **Fixed** with a table for each,
  which also took lists of 300 to 700 to a third of v0.13.1's time or less.
- **F4. Old tables were kept until the next change,** so a program that changed a list once
  kept twice as much for good. **Fixed**: a rule's old ones go when it's searched for
  again (`TestPhraseTablesLetGo`).
- **F5. The documents said that rules share a table, and only those of one grammar do;
  that nothing past 3,000 titles has a table, and 24,211 UK ones do;** and that what's
  slower starts at many thousands, where it starts at about 3,000. **Fixed** in the
  CHANGELOG, MAINTAINING, the reference and 2026-0069's record.
- **F6. No test would have noticed if `'nurse'` and `:i 'nurse'` had shared a table,**
  which loses matches. Nor if a rule with nothing to find in ASCII had shared its own.
  **Fixed** with `TestPhraseTablesNotShared`, which fails with either planted.

## Suspected and cleared

- **A changed list could be answered from an old table.** **Checked by:** the review of
  the code, at 75b44c0: 48,000 searches with a list, a rule, a role or a grammar extended
  between them, against v0.13.1, and none differed; and by reading, as what's shared goes by
  the phrases themselves. **Not covered:** changing a list during a search, which isn't
  allowed.
- **Searches at once could mix them up.** 8 goroutines over 40 rules, with other
  grammars compiled meanwhile, are clean under the race detector, at 75b44c0.

## Tried and reverted

- **Reading the text twice, once for each table.** Short lists took up to 90 ns more a
  line. In one pass they take what they did, or less.

## Left

- **A table for each rule whose phrases differ,** and for each grammar. It's in the
  CHANGELOG, and matters to a program with hundreds.

## Checks

On the code with F1 to F6 fixed:

- **Tests:** the whole suite, with Raku compared, `go vet`, `gofmt` and staticcheck, all
  clean. 19 bugs were planted, and the tests caught each.
- **Fuzzing:** `FuzzWords` for 40 seconds and `FuzzMatch` for 60 found nothing.
- **Benchmarks:** eight runs of each in turn with v0.13.1, Participle's among them. None
  is slower by more than the 2 percent that runs differ by.
- **Rehearsal:** jdc-lab's pipeline gives the same output over 29,597 postings, its 35
  packages' tests pass, and its sieve takes the 1.39 ms a posting it did. The 28 packages'
  tests of another program that uses grammar pass.

## Lessons

- **A change that's measured only on what it's for finds only what it's for.** F1 to F3
  were each a kind of list left out, and each was found within minutes by someone
  who hadn't chosen the lists.
