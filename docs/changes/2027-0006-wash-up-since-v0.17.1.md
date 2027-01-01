# 2027-0006. Wash-up since v0.17.1

**Status:** shipped in v0.18.0

**Scope:** `v0.17.1..5b08758`, and this wash-up's commits after it. One change is in it, the clean-up,
[2026-0072](2026-0072-a-first-clean-up.md).

**Started:** 2027-01-01, from 5b08758

**Finished:** 2027-01-01

## Background

The clean-up is five changes to how grammar's code is arranged. Two split large files, and keep what matches a text apart
from what reads a grammar. The third puts all that writes Raku's syntax, such as the text that an error message quotes, in
one place. The fourth is a test that no part of the code has forgotten a kind of node, which is what a grammar is made of.
The fifth replaces twelve functions for code assertions with five.

Each change had a review and a wash-up of its own before the next one was pushed, and what they found, F1 to F27, is in the
clean-up's record. This one looks at the five together, and compares them with v0.17.1.

## Findings

The numbers go on from the clean-up's own, which end at F27.

- **F28. Writing a grammar as EBNF or a diagram took twice as long for each level of nested repeats.** It happened when a
  repeat that takes as few as it can, such as `+?`, had one thing in its brackets, and was inside another like it. At 20
  levels, `EBNF` took 144 milliseconds, where v0.17.1 took 14 microseconds. At the one to three levels that people write, it
  cost about 20 small allocations of memory at most.
  - **Since:** c04f7a1, the clean-up's third change, so no release has it.
  - **Reproduce it with:** `token { <?before [ ( [ ( 'a' ) ]+? ) ]+? > . }`, nested 20 deep, and `EBNF`.
  - **Cause:** the code wrote what was in the brackets, saw that it needed the brackets kept, threw that away and wrote it again.
    Each level did this to everything inside it.
  - **Got through because:** no benchmark writes a grammar out, and the tests of what's written compare the text and not the
    work. It's the second fault of the kind in that change, after F27, and the first was mended without a search for others.
  - **Fixed in** 7c819d2. `TestWritingGrowsWithTheDepth` nests every pair of 34 things that a pattern can be put in, one inside
    the other, and fails if the work doubles with each level. With the fault put back it makes 191 reports.
- **F29. Quoting a regex took work that grew with the square of its length,** if it had backslashes before characters that
  can't be seen. 4,000 of those took 51 MB of memory for a failed parse, where v0.17.1 took 17 KB. It's also from c04f7a1, and was
  fixed in 7c819d2. `TestWritingARegexGrowsWithItsLength` fails without that.
- **F30. The fuzzing of lookbehinds could fail when nothing was wrong.** It did once here. A regex may run for 100
  milliseconds by the clock, and one that takes less than half a millisecond was left waiting for longer, as the computer was
  busy. The same input then ran 2,000 times in a second. The limit for these tests is now ten seconds, in b7b3acc, and the
  input is kept.
- **F31. The CHANGELOG left two things out.** One was the cost of F21's mend: a rule such as `rule title { @titles? }`
  takes about 0.2 microseconds more for each title, as it now has the list's canonical value. The other was an error that
  is worded differently. Both are in it now.
- **F32. Nothing stopped the code from becoming more tangled.** A test held which files each depend on all the others, and
  not how many links there are between them, so a new link between two of those files changed nothing that it looked at. There
  are 160 links, and the test now fails if there are more, since 27285ce.

## Suspected and cleared

- **The clean-up might have changed what something matches,** as it moved most of the code that matches.
  - **Checked by:** running 9,474 grammars on v0.17.1 and on this, which is 44,123 pairs of a grammar and a text, and comparing
    the matches, captures, values, searches, and traces. None differed. All the error messages were the same but five, which have an
    unseen character that's now written by its number.
  - **Not covered:** traces and steps were compared for two texts of each grammar. Few cases were new ones
    for lists of patterns, parameters and variables.
- **F21's mend might give a word list a wrong value, or lose one.** 166,980 lines of output were compared with v0.17.1's, from 23 ways
  to write a list and 11 things beside it. 28,628 differed, each only in gaining the list's own canonical value.
- **A failed parse of nested repeats seemed to have F28's fault too,** as its work also doubles with each level. It's the matching
  that does, and v0.17.1 takes the same, to within two allocations. It's from trying each way to divide the text, as Raku does.

## Tried and reverted

None.

## Left

- **Quoting a character that can't be seen costs about twice what it did in v0.17.1,** 1,935 allocations where it took 975, in
  a search that fails and whose grammar has many of them. It's the cost of writing each by its number, and only such text pays it.
- **The tangle itself** is the next clean-up's, [roadmap 2027-0007](ROADMAP.md), which was planned before this wash-up found
  anything, and isn't one of its findings.

## Checks

- **CI:** passed at 7c819d2, on Linux with Rakudo, macOS and Windows, with 30 seconds of each fuzz target. It has to pass on
  the commit that's tagged too, which is this record's last.
- **Tests:** the whole suite passes at 7c819d2, and `go vet`, `gofmt` and staticcheck find nothing. So does the whole sweep, of
  grammars made from every pair of the pieces of Raku's syntax and a sample of every three, compared with Rakudo 2025.11.
- **Race detector:** every test passed with it at 5b08758. What came after changed no code that runs at once with other code.
- **Fuzzing:** each of the seven targets for 60 seconds at 5b08758. F30 was all that they found.
- **Against the last release:** all 48 of grammar's benchmarks take the same time as in v0.17.1, and 0.1 percent more on average,
  which is less than they vary by. Memory is the same to within 0.3 percent, and so is the number of steps.
- **Rehearsal:** two programs that use grammar were built on 7c819d2. Their tests passed and their whole output was the same
  as before. They take the same time as on v0.17.1: jdc-lab's pipeline, over 29,597 postings, took 17.0 seconds, and 16.9 on v0.17.1,
  on average over six runs of each. jdc-lab needed two calls renamed, as Upgrading says, and the other program needed nothing.
- **Design:** [DESIGN.md](../DESIGN.md) was reread. Its decisions still stand. It has two new rules from the clean-up, that
  nothing which matches needs Raku's syntax and that every kind of node is considered, and F32's number.
- **Secrets and vulnerabilities:** gitleaks found nothing in the whole history, and govulncheck found nothing.
- **Reviewed by:** a session of Claude's that wrote none of the code, in a copy of its own. It compared the whole clean-up with
  v0.17.1, and found F28, F29 and F31. It then reviewed the mends, up to 7c819d2, and found nothing wrong. It compared what `EBNF` and the diagrams
  give for 9,498 grammars before and after them, and all were the same.

## Lessons

- **A test of what's written doesn't see how much work it took.** Writing the same text twice is invisible in the text. F27 and F28
  were both that, in the same change. The code that writes a grammar now has a test of its work as well.
- **Run every benchmark, and not the usual few.** F27 was in none of the few. MAINTAINING.md's release steps now ask for all of them.
- **After the first fault of a kind, try every combination of that kind.** It wasn't done after F27, and F28 was there to
  be found.
- **A limit by the clock fails on a busy computer.** A limit on steps doesn't.
