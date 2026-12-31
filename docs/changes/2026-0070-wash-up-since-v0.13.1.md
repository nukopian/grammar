# 2026-0070. Wash-up since v0.13.1

**Status:** shipped in v0.13.2

**Scope:** `v0.13.1..75b44c0`. The only code in it is 2026-0069's, which gave longer lists
of phrases a table, and had rules share one.

**Started:** 2026-12-31, from 75b44c0941f0ee3678be6f9f5c642d016e261d8c

**Finished:** 2026-12-31. Reworded the same day, after the release, as Iain found it hard to
follow. The findings and figures are the same.

## Background

Before a search, grammar works out which phrases a match must hold one of. If a text holds
none of them, it's skipped. This is the phrase check. It uses a table that looks for all
the phrases at once, and the table is made at a rule's first search, and again after a list
or a grammar changes.

"The draft" below is 2026-0069 as it stood at 75b44c0, before this wash-up. It was never
released. "The fixed version" is what v0.13.2 has.

## Findings

Two reviewers looked at the draft: one at the code, and one at the documents. Neither found
a search that gave a different result from v0.13.1. What they found was searches that had
become slower, memory that was kept too long, and mistakes in the documents.

- **F1. Searching for 80 or more long phrases had become ten times slower.** With phrases
  of about 110 letters, a line took 0.2 µs in v0.13.1, and 2.4 µs in the draft.
  - **Reproduce it with:** `token TOP { 'a sentence' | 'another' | … }`, with 80 or more
    sentences.
  - **Cause:** a table for so many letters would have been larger than the limit, so the
    draft made no check at all. v0.13.1 looked for such phrases one at a time instead, and
    the draft had removed that.
  - **Got through because:** I had measured only job titles and places, which are short,
    and had compared the draft with having no check, and not with v0.13.1.
  - **Fixed:** the check now looks for only the start of a long phrase, so that the table
    fits (`TestPhraseTableTooLarge`).
- **F2. The first search with a list of very long phrases had become about 200 times
  slower.** With 5,000 ids of 20 to 400 letters, it took about 10 ms in v0.13.1, and 2
  seconds in the draft. The same delay came back after any change to a list or a grammar,
  as the check is then worked out again.
  - **Cause:** the draft did more work for each different length of phrase in the list, and
    these ids had hundreds of different lengths.
  - **Got through because:** the words of the job titles and places I had measured come in
    only a few lengths.
  - **Fixed:** the phrases are now built into a tree, and the work stops as soon as the
    tree grows too large. The same search takes about 10 ms again.
- **F3. Mixing phrases whose case matters with phrases whose case doesn't had become up to
  four times slower,** compared with v0.13.1. An example is `@w | :i 'zebra'`, where `@w` is
  a list of 1,000 job titles whose case matters.
  - **Cause:** the draft's one table ignored case, so whenever it found something, each
    phrase had to be looked for again, one at a time, to check its case.
  - **Got through because:** 2026-0069's record already listed this as not measured, and I
    never went back to measure it.
  - **Fixed:** the two kinds of phrase now have a table each. With 300 to 700 titles, such a
    search now takes a third of the time it took in v0.13.1, or less.
- **F4. Old tables were kept for too long.** When a list changed, the old table stayed in
  memory beside the new one until the next change. A program that changed a list once then
  used twice the memory for as long as it ran.
  - **Fixed:** a rule's old table is dropped the next time that rule is searched for
    (`TestPhraseTablesLetGo`).
- **F5. The documents were wrong about three things:**
  - They said that rules share a table. Only rules in the same grammar do.
  - They said that no list of more than 3,000 titles has a table. The full list of 24,211
    UK job titles has one, as what counts is how many different words there are.
  - They said that the first search becomes slower from "many thousands" of phrases. It
    does so from about 3,000.
  - **Fixed** in the CHANGELOG, MAINTAINING, the reference and 2026-0069's record.
- **F6. The tests would have missed two possible bugs in sharing.** The draft had neither.
  - If `'nurse'` and `:i 'nurse'` had shared a table, searches would have missed matches.
  - A rule that no ASCII text can match could have shared the table of a rule that needs no
    phrases.
  - **Fixed** with `TestPhraseTablesNotShared`, which fails when either bug is put in.

Both reviewers then looked at the fixes, at a3e0a13. Again they found no search that gave a
different result. They found two more things:

- **F7. The CHANGELOG said that less had become slower than really had.**
  - It said that the first search with thousands of phrases could take twice as long as in
    v0.13.1. It can take up to five times as long, as three lengths of phrase are tried
    before the check is given up.
  - It didn't say that a line is no longer skipped if it holds the start of a long phrase
    but not the rest. When looking for 300 made-up sentences, a line took 1.6 µs in v0.13.1,
    and takes 2.3 µs in the fixed version.
  - **Got through because:** I hadn't measured a long list of ordinary words. And the
    sentences I had measured began with job titles, whose first 8 letters are rare in other
    text, so few lines held them.
  - **Fixed** in the CHANGELOG, and not in the code. Sentences taken whole from real
    postings, up to the 600 tried, were quicker than in v0.13.1.
- **F8. Short phrases were worked out three times, with the same answer each time.** The
  check tries cutting phrases to 32, 16 and then 8 letters, until the table fits. Phrases of
  8 letters or fewer are the same each time. With 20,000 codes of 8 letters, the first
  search took 12 ms, and takes 5 ms with this fixed.
  - **Got through because:** the tests checked the answer, and not how much work it took.
  - **Fixed:** a length is tried only if it makes some phrase shorter than the last one did
    (`TestMinimalTriesOnce`).

The reviewer of the code then looked at the fix for F8 alone, at 5f2f314. It gave the same
phrases as before for 1,600 random sets, and no code was changed after it. The reviewer
did find that the tests wouldn't notice if a length were skipped by mistake, and
`TestMinimalTriesShorter` now does.

## Suspected and cleared

- **Could a search use an old table after its list had changed?** No.
  - **Checked by:** 48,000 searches of the draft, with a list, rule, role or grammar
    extended between them. Every result was the same as v0.13.1's. Reading the code agrees:
    a table is only used again if the phrases are exactly the same.
  - **Not covered:** changing a list while a search is running, which isn't allowed.
- **Could searches running at the same time disturb each other?** No. 8 goroutines searched
  with 40 rules while other grammars were compiled, and the race detector found nothing.
  This was also run on the draft.

## Tried and reverted

- **Reading each line twice, once for each of F3's two tables.** With a short list, a line
  took up to 90 ns longer. Reading the line once, and using both tables as it goes, takes
  no longer than before.

## Left

- **Rules that need different phrases each have a table of their own,** and so does each
  grammar. That could use a lot of memory in a program with hundreds of such rules. The
  CHANGELOG says so.
- **One possible mistake still has no test.** Every change to a grammar or a list raises a
  counter, and a search reads the counter before it works out what a rule needs. If the
  code read it afterwards instead, a grammar compiled in the middle would leave an
  out-of-date answer in use. The code is right, but a test would have to change a grammar
  halfway through that work.

## Checks

These were run once F1 to F6 were fixed. All but the benchmarks and the sieve's time were run
again once F8 was.

- **Tests:** the whole suite passes, with the results compared with Raku's, and `go vet`,
  `gofmt` and staticcheck find nothing. 19 bugs were put in on purpose, one at a time, and
  the tests caught them all.
- **Fuzzing:** `FuzzWords` for 40 seconds and `FuzzMatch` for 60 seconds found nothing.
- **Benchmarks:** each was run eight times on v0.13.1 and eight times on the fixed version,
  in turn, those against Participle included. None is slower by more than 2 percent, which
  is how much one run differs from the next.
- **Rehearsal:** jdc-lab's pipeline gives the same output for 29,597 postings, and the tests
  of its 35 packages pass. Its sieve still takes 1.39 ms a posting. The tests of the 28
  packages of another program that uses grammar pass too.
- **Design:** the reviewer of the documents reread [DESIGN.md](../DESIGN.md). Every decision
  still stands.
- **Reviewed by:** two sessions of Claude's that wrote none of the code, each in a copy of
  its own. One looked at the code and one at the documents, first at 75b44c0 and again at
  a3e0a13. The first then looked at F8's fix, at 5f2f314. Only a test and the documents have
  changed since.

## Lessons

- **I measured only the lists the change was meant to help.** F1, F2 and F3 were each a
  kind of list I had left out. The reviewers, who hadn't chosen the lists, found all three
  within minutes.
