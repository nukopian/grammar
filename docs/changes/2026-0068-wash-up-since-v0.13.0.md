# 2026-0068. Wash-up since v0.13.0

**Status:** shipped in v0.13.1

**Scope:** `v0.13.0..b517b5b`, whose only code is 2026-0067's phrase table.

**Started:** 2026-12-31, from b517b5b6e7f93d177ea970d6328f4de22c1906fb

**Finished:** 2026-12-31

## Findings

None is in a release. No search was found to give another result: they're what was
written about the table, and what the tests didn't hold. F1 to F5 are from the review of
the documents, and F6 to F9 from that of the code, which met F1, F3 and F5 as well.

- **F1. The CHANGELOG said that a first search is 5 to 12 percent slower, and it can be
  half as long again.** With 40 job titles it went from 26 to 38 µs. **Got through
  because:** it was measured with phrases made up to be alike, which share most of
  their letters, and so have a small table. **Fixed** in the CHANGELOG, the reference
  and 2026-0067's record.
- **F2. It said that only a list that changes has the table made again.** Compiling any
  grammar does too, and a rule needn't have a list: `'Apply' | 'Send'` has a table.
  That grammars and lists share one count of changes isn't new. **Got through because:**
  nobody asked who else pays. **Fixed** in the CHANGELOG and the reference.
- **F3. It gave the cost of a single phrase as 30 ns a text, and it's 30 ns a line.** In
  4,000 characters it's 2.5 µs, half as long again. **Got through because:** only lines
  were measured. **Fixed** in the CHANGELOG.
- **F4. 2026-0067's record said why `BenchmarkFindPhrases` is 10 percent slower, and its
  own numbers didn't bear it out.** The check takes no longer on those lines, and the
  search takes 33 ns more. **Got through because:** one true thing, that the processor
  learns six lines, was taken for the whole answer. **Fixed** by saying that the rest
  isn't known.
- **F5. Nothing told a user that the tables take memory.** Each rule keeps its own, so
  300 rules that share a list of 250 words kept 32 MB, where they kept 3.4. **Got through
  because:** the size was measured for jdc-lab's, and kept to the record. **Fixed** in
  the CHANGELOG.
- **F6. The CHANGELOG said that it takes the same time however many phrases there are.**
  Past about 300 different words, or more if they're short, the table would be too
  large, so there's none, and a search takes about ten times as long as with 300.
  That's what it took in v0.13.0.
  **Got through because:** the 400 phrases that were measured were alike. **Fixed** in
  the CHANGELOG and MAINTAINING.
- **F7. No test would have noticed if "Z" were left out of the letters that have a
  case,** so that "ZEBRA" is missed under `FoldCase`. **Got through because:** the
  made up phrases have few letters, so that a text nearly holds many. **Fixed** with
  `TestPhraseTableEveryCharacter`, which fails with that planted.
- **F8. No test would have noticed if lists of a few hundred words had lost their
  table,** and the speed with it. **Fixed** with `TestPhraseTableForManyWords`, which
  fails with the limit cut to 4,096 entries.
- **F9. Nothing said that a search can take twice as long where the case of some phrases
  matters and of others doesn't,** as the text may be gone through twice: 280 to 611 µs
  at worst, in 160 KB. From the review of the code. **Fixed** in the CHANGELOG.

## Suspected and cleared

- **Something slowed v0.13.0 by 1 to 3 percent, and could be a mistake.** 2026-0067
  found it, on about half the benchmarks, and left it unexplained. It's the price of
  the lookbehind fix (roadmap 2026-0057): the matcher now notes whether it's in a
  lookbehind, and sets that aside and puts it back around everything that keeps one
  match. **Checked by:** taking that out, which would be wrong in a lookbehind, in a
  copy. The gap with v0.12.0 went from 1.7 to 0.7 percent, over twelve benchmarks, ten
  runs of each in turn. **Not covered:** the other 0.7, which may be the place that
  every literal and class now stops at, in place of the end of the text.

- **A search could give another result with the table.** It answers before the search
  does, so a phrase it misses is a match lost, without a word. **Checked by:** the
  review, with v0.13.0 beside it: 24,300 made up grammars over 583,200 texts, by ten
  calls each, with each option of a list, text that isn't UTF-8 and lists that change;
  240 lists of 40 to 800 phrases; 60,000 sets of phrases against `strings.Contains`; and
  tables of up to exactly 65,535 entries. None differs. A bug planted in it was noticed.
  Searches from 8 goroutines at once are clean under the race detector. **Not covered:**
  `Forms`, pattern lists, protos, roles and `Extend` in those grammars, though the Raku
  cases have some of each, and a list that changes during a search, which isn't allowed.

## Tried and reverted

- **Setting it aside only when it's set,** which nearly always saves two writes. It
  gained nothing: `BenchmarkFindProse` without needs took 445 µs with this and without it,
  where v0.12.0 takes 434.

## Left

- **Where 30 to 50 ns a line goes,** outside the check (F4).
- **A larger table, and more than 512 phrases** (F6). 2026-0067's D2 leaves the second to
  be measured, and the two go together.
- **A table for each rule, though they share a list** (F5). It matters to a program with
  hundreds of rules, and none is known.

## Checks

- **CI:** b517b5b passed on Linux with Go 1.25 and the latest, macOS and Windows, with
  its fuzzing and its scan for secrets. The commits after it change tests, documents and
  one comment.
- **Fuzzing:** `FuzzMatch` for 60 seconds and `FuzzWords` for 40, and nothing found.
- **Against the last release:** no benchmark moved by more than about 1 percent but
  `BenchmarkFindPhrases`; 2026-0067's record has them all, with v0.12.0 beside.
- **Dogfooding:** jdc-lab's pipeline over 29,597 ads gives what it does on v0.12.0, and
  its 35 packages' tests pass. So do the 28 of another program that uses grammar.
- **Design:** [DESIGN.md](../DESIGN.md) reread. Every decision still stands, and it has
  the new switch.
- **Reviewed by:** two sessions of Claude's that wrote none of it, in copies, both at
  b517b5b: one the code and one the documents. The second then reviewed the fixes, at
  5fe1d5f, and found four things in their wording, which are put right.

## Lessons

- **Phrases that are made up to be alike flatter a table, as lines that repeat flatter a
  loop.** F1, F3 and F6 are all from measuring one kind of list or text, and writing it
  down for every kind. A figure for users wants the worst case beside the usual one.
