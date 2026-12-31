# 2026-0070. Wash-up since v0.13.1

**Status:** shipped in v0.13.2

**Scope:** `v0.13.1..75b44c0`, whose only code is 2026-0069's: larger phrase tables,
shared between rules.

**Started:** 2026-12-31, from 75b44c0941f0ee3678be6f9f5c642d016e261d8c

**Finished:** 2026-12-31

## Findings

F1 to F5 are in no release, and all are from two reviews of 75b44c0, one of the code and
one of the documents. No search gave another result.

- **F1. With 80 or more long phrases, every search took ten times as long,** 2.4 µs a
  line for 0.2. Reproduce it with: `token TOP { 'a sentence' | 'another' | … }`, each of
  about 110 letters. Their table would have been too large, and what v0.13.1 did instead
  had been taken out. **Got through because:** it was measured on titles and places,
  which are many short words, and against no check, not against the last release.
  **Fixed** by looking for the start of a long phrase (`TestPhraseTableTooLarge`).
- **F2. A first search with 5,000 ids of 20 to 400 letters took 2 seconds,** for about
  10 ms, and so did the first after any change to any list or grammar. **Got through
  because:** the lists measured had words of a few lengths, and it slowed with the number
  of lengths. **Fixed** with a tree that gives up once it's too large.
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

Second reviews of both, at a3e0a13, once those were fixed, found no search that gave
another result, and:

- **F7. The CHANGELOG understated what's slower.** A first search with thousands of
  phrases that don't fit takes up to five times as long, not twice, as three lengths of
  them are tried. And a line that holds the start of a long phrase isn't turned away: with
  300 made-up sentences, a line takes 2.3 µs for 1.6. **Got through because:** I measured
  lists of names and long ids, and not of words, and the sentences I measured began with
  job titles, whose first 8 letters are rare. **Fixed** in the CHANGELOG. Whole lines of
  real postings were quicker, up to the 600 tried.
- **F8. Phrases too short to cut were worked out three times for the same answer.** 20,000
  codes of 8 letters took 12 ms, and take 5 now. **Got through because:** only the answer
  was tested, not the work. **Fixed** by trying a length only if it cuts something the last
  didn't (`TestMinimalTriesOnce`).

A third review, of F8's fix alone, at 5f2f314, found that it gives the same phrases, over
1,600 sets made up at random, and changed no code. A length skipped by mistake would have
passed the tests, and `TestMinimalTriesShorter` now catches that.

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
- **No test holds that a rule's generation is read before the work and not after.** It is,
  and a grammar compiled meanwhile would otherwise leave an old answer in place. A test
  would have to change a grammar halfway through.

## Checks

On the code with F1 to F6 fixed, and the tests and fuzzing again with F8:

- **Tests:** the whole suite, with Raku compared, `go vet`, `gofmt` and staticcheck, all
  clean. 19 bugs were planted, and the tests caught each.
- **Fuzzing:** `FuzzWords` for 40 seconds and `FuzzMatch` for 60 found nothing.
- **Benchmarks:** before F8, eight runs of each in turn with v0.13.1, Participle's among them. None
  is slower by more than the 2 percent that runs differ by.
- **Rehearsal:** jdc-lab's pipeline gives the same output over 29,597 postings, its 35
  packages' tests pass, and its sieve takes the 1.39 ms a posting it did. The 28 packages'
  tests of another program that uses grammar pass. All but the sieve's time was run again
  after F8.
- **Design:** [DESIGN.md](../DESIGN.md) was reread, in the second review of the documents.
  Every decision still stands.
- **Reviewed by:** two sessions of Claude's that wrote none of it, in copies, one the code
  and one the documents, both at 75b44c0 and again at a3e0a13. The first then reviewed F8's
  fix, at 5f2f314. What came after is a test, and the documents.

## Lessons

- **A change that's measured only on what it's for finds only what it's for.** F1 to F3
  were each a kind of list left out, and each was found within minutes by someone
  who hadn't chosen the lists.
