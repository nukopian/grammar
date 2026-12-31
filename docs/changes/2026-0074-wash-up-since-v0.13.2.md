# 2026-0074. Wash-up since v0.13.2

**Status:** shipped in v0.14.0

**Scope:** `v0.13.2..8775de3`, and the commits of this wash-up after it. The code in it is 2026-0056's, which draws railroad diagrams, and
2026-0071's, which changed how CI runs the race detector.

**Started:** 2026-12-31, from 8775de3

**Finished:** 2026-12-31

## Background

A railroad diagram draws a rule of a grammar as a track to follow from left to right. `DiagramText`
draws one with characters and `DiagramSVG` as a picture. Both draw the rules that `EBNF` prints: the
code that prints EBNF, in `ebnf.go`, writes them with marks round the parts that EBNF can't say, and
`diagram.go` reads that, lays it out on a grid of characters and writes the grid out.

The race detector is Go's tool for finding two goroutines that use the same data unsafely. CI now
runs it on each push only for the tests that start goroutines, which `scripts/race.sh` names, and
every Monday for all the tests.

"The draft" below is the code as it stood at 8775de3, before this wash-up.

## Findings

Two reviewers looked at the draft: one at the code that draws, and one at the documents, CI and the
scripts. Neither found a change in how anything matches.

- **F1. A drawing lost where `:i` stops.** `:i` ignores case up to the end of its brackets. The
  grammar `[ :i a ] b` was drawn as `:i`, then "a", then "b", as if case were ignored for both. A
  reader would have believed it.
  - **Cause:** `EBNF` prints brackets for this, and a drawing has none.
  - **Got through because:** the test compares a drawing with its rule after taking out brackets
    that make no difference to the order of things. It took out the ones that show where `:i`
    stops too, so it saw no difference.
  - **Fixed:** the drawing now has a box with `:!i` where `:i` stops, if more follows
    (`TestDiagramText`, `TestDiagramBoxes`).
- **F2. `EBNF` had the same fault in some grammars,** v0.13.2's included. It left the brackets out
  if `:i` was inside a capture, as in `(:i a) b`, at the end of inner brackets, in one of several
  alternatives, in the separator of a repeat, or before `&`. The first fix still missed
  `[ :i a | b ] | c`, a choice inside a choice, and a pattern list with `:i` in one
  pattern, which the second round of review found. That round also found the same fault inside
  comments, where `<?before [:i a] | b>` was printed as `<?before :i 'a' | 'b'>`. It's in the
  boxes of a drawing too, as they hold the same text.
  - **Found by** checking whether F1's fix could rely on the brackets.
    Running the reviewer's checker on the mended code then found two more: `[ [:i a] | b :i c ]`,
    where the second branch has a `:i` too but doesn't start with it, and `:i [ a | [:!i b] ]`.
  - **Got through because:** the code looked for `:i` only directly in a sequence, and the tests
    had only that case. Each round of fixes was then tested with cases chosen by hand, which were
    the ones that the fix had been written for.
  - **Fixed** (`TestEBNFAdverbBrackets`), and `TestEBNFAdverbScope` now checks 5,000 random rules
    on every run: each text has to be under the same `:i` in the EBNF as it is in the grammar. For
    13,991 grammars, 591 of them from the tests and the rest random, the output differs from
    v0.13.2's only by brackets and the spaces beside them.
- **F3. Drawing could panic, or draw something else, for a name given from Go.** A word list made
  with `NewWordList("my list")` was drawn as two rules, `my` and `list`. One called `(x` made the
  draft panic. In v0.13.2, `EBNF` printed such names as they were, which made EBNF that can't be
  read, and for a name with `[` in it, in a long rule, it never returned.
  - **Got through because:** every test, and the fuzzing, made its grammars from source, where a
    name can only be an ordinary one.
  - **Fixed:** `EBNF` and the drawings both write such a name with hyphens, as `my-list`
    (`TestDiagramOddNames`). At first a rule called `my list` could take the name of one that was
    really called `my-list`, and `a-` was left as it was, though `FromEBNF` can't read it. The
    second round of review found both (`TestEBNFNamesAndLists`).
- **F4. The SVG's classes couldn't safely be used.** A box and the words in it had the same
  class, so a page that set the colour of `.rule` hid the words. The names were also common ones,
  such as `note` and `text`, which a page may already use for something else.
  - **Got through because:** nobody had tried a style on a picture.
  - **Fixed** before the names were released: they all start with `railroad-`, and a box and its
    words are in a group, so each can be given a colour by itself.
- **F5. The documents said that only one long part could make a drawing wider than was asked.**
  Brackets inside brackets do it too, as each needs room for its track.
  - **Got through because:** the test works out the narrowest that a drawing can be, brackets
    included, so it passed. The documents were written without looking at what it allows.
  - **Fixed** in the guide, the reference, the CHANGELOG and the code's comments.
- **F6. Spaces inside quotes were lost in a box.** `<!before 'a  b'>`, with two spaces, was drawn
  with one. A regex on several lines was joined into one, so three different ones looked alike.
  - **Got through because:** no test had two spaces together, or a regex on several lines.
  - **Fixed:** spaces are kept, and a new line is drawn as `\n`.
- **F7. A choice of 50,000 things took 11 seconds to draw in the draft,** as each branch drew the
  line down from the top again. It now takes 0.05 seconds (`TestDiagramWideChoice`).
  - **Got through because:** the widest choice that had been timed had 3,000 things in it.
- **F8. Some emoji put the end of a line out of place,** such as a heart, or a thumb with a skin
  colour. They're now counted as two columns, which is how most terminals show them
  (`TestColumns`).
  - **Got through because:** the tests had Japanese and an accent, and no emoji.
- **F9. `TestRaceScript` missed four ways that a test can start a goroutine:** in a method, in a
  function kept in a package's variable, by `time.AfterFunc`, and in a helper that shares its name
  with one in the other test package. No test today uses any of them. It now sees all four. It still
  doesn't see a function that's given to a variable after it's declared, which its comment says.
  - **Got through because:** its own test had only the ways that the tests used then.
- **F10. `scripts/race.sh` said nothing when Raku wasn't installed,** though the tests that compare
  with Raku then pass without doing so. It now prints a warning.
  - **Got through because:** it had only been run where Raku is installed.
- **F11. The commit that opened this record failed `TestDesign`,** as DESIGN.md has a list of
  wash-ups that wasn't rewritten.
  - **Got through because:** Claude ran only the roadmap's test before a commit that changed only documents.
- **F12. Smaller things in the documents.** The guide didn't say that a text can follow the track
  and still not match. It explained only one of the arrow's two meanings: the way back to
  repeat, and not the way on to a rule's next line. MAINTAINING said that a failed
  Monday run always means a race. 2026-0071's record gave two figures for CI's time without saying
  that they were from different runs. All are fixed.
- **F13. In a comment, a choice under `:i` lost its brackets beside `&`.** `&` holds tighter than
  `|`. The lookahead `<?before :i c & [a | b]>` means "c, and also a or b", but was printed as
  `<?before :i 'c' & :i 'a' | 'b'>`, which means "c and a, or else b". v0.13.2 has this fault too,
  and so has a box in a drawing. The third round of review found it.
  - **Got through because:** the tests compared the printed text with what was expected of it, and
    never read it back as a grammar.
  - **Fixed.** `TestEBNFCommentMeansTheSame` prints 5,000 random lookaheads, reads each back as a
    grammar and checks that both match the same short texts. The reviewer's own check, over 30,000,
    found 2,262 that differed in v0.13.2 and 341 before this fix. One is left, which is the
    difference from Raku under Left.
- **F14. `TestEBNFAdverbScope`, new in this wash-up, could pass without checking anything,** if no
  grammar compiled or if its reader found no text. The third round of review found this by planting
  both. It now counts what it checks, and fails if a text is missing. The fourth round found that
  `TestEBNFCommentMeansTheSame` could still compare almost nothing, and it now counts too.

## Suspected and cleared

- **Does a drawing's track ever lead somewhere the rule doesn't?** No, but for F1.
  - **Checked by:** a reviewer's own checker, which reads only the printed characters. It agreed
    with up to 60,000 random rules at each of five widths.
  - **Not covered:** text that isn't plain ASCII, and where brackets end, which is how it missed F1.
- **Can text in a grammar break the SVG, or put a script into a page?** No. `xmllint` accepted every
  picture made from control characters, invalid UTF-8, quotes, `</text><script>` and the like.
  - **Not covered:** no script was tried in a browser.
- **Can a grammar be drawn by several goroutines at once?** Yes. Eight drew, printed and parsed with
  the same one under the race detector, which found nothing.
- **Does anything still go unchecked in CI that v0.13.2's checked?** Only the race detector on tests
  with one goroutine, which is what 2026-0071 meant to do.

## Left

- **A difference from Raku in matching,** which v0.13.2 has too. `:!r` lets a token go back and try
  another way, up to the end of its brackets. In Raku, what comes after the brackets can send it back
  into them, so `token TOP { [ :!r a+ ] a }` matches "aa". In grammar it can't, so this doesn't match.
  The third round's check came upon it through `&`, and looking for the cause showed that it's wider.
  Iain decided to mend it after v0.14.0, as nothing else in this release changes how anything matches.
  It's roadmap 2026-0075, which has what's known, and the reference lists it as a gap.
- **A box for `&` doesn't show how far back it goes.** In `a [ b & c ] d`, the drawing and the EBNF
  both have `& c` after "b", with nothing to say that it doesn't cover "a". The reference says so,
  and what to do.
- **A program that embeds `*Grammar` beside another type with a method called `DiagramText`** stops
  compiling if it calls that name. Any new method can do this, so the CHANGELOG doesn't list it.
- **`FromEBNF` can write a grammar that `Compile` refuses,** if a name in the EBNF has `_`, then an
  accent written as a character of its own, then a letter. v0.13.2 does this too. `Compile` gives an
  error, so nobody is misled, and only a name made in Go code is likely to be like this.
- **The roadmap's ideas:** Iain kept all three, 2026-0052, 2026-0065 and 2026-0073.

## Checks

- **CI:** passed at 6c19abc on Linux with Go 1.25 and with the newest Go, on macOS and on Windows,
  with the fuzzing and the scans for secrets. No code but a test has changed since.
- **Tests:** the whole suite passes on that code, with the results compared with Raku's, and
  `go vet`, `gofmt` and staticcheck find nothing. 45 bugs were put in on purpose, one at a time,
  and the tests caught them all.
- **Race detector:** `scripts/race.sh all`, which runs every test with it, passed at 6c19abc.
- **Fuzzing:** `FuzzEBNF` for 60 seconds and `FuzzFromEBNF` for 30 seconds found nothing.
- **Against v0.13.2:** for 13,991 grammars, `EBNF` differs for 3,035, and only in brackets and
  spacing. Nothing that matches or searches has changed since v0.13.2, so there were no benchmarks to
  compare.
- **Rehearsal:** at e87caec, jdc-lab's pipeline gave the same output for 29,597 postings as with
  v0.13.2, and the tests of its 35 packages passed. So did those of the 28 packages of another program
  that uses grammar. Only the code that prints EBNF has changed since, and neither program calls it.
- **Design:** the reviewer of the documents reread [DESIGN.md](../DESIGN.md). Every decision still
  stands. The one about diagrams was reworded, as it held advice for whoever changes the code, which
  is now beside the code.
- **Secrets and vulnerabilities:** gitleaks found nothing in the whole history, and govulncheck
  found nothing.
- **Reviewed by:** two sessions of Claude's that wrote none of the code, each in a copy of its own.
  One looked at the code, at 8775de3, e87caec, 71e38b0 and 6c19abc, and found nothing to change in the
  last. The other looked at the documents, CI and the scripts, at the first two. Only a test and the
  documents have changed since.

## Lessons

- **Tests written for a fix covered what the fix was written for.** `:i` was mended in `EBNF` three
  times, each time with cases chosen by hand, and each time a check on random grammars found a case
  that was left. That check is now one of the project's own tests. When a fault is about how parts
  combine, the first test should combine them at random.
- **What's printed should be read back.** Two printed texts can look right and mean something else.
  Reading them as grammars, and comparing what they match, found the fault in F13, and led to one in
  how grammar matches that nobody was looking for.
- **A test that skips what it can't use has to count what's left.** Two of this wash-up's new tests
  could pass without checking anything.
- **The first explanation of a fault was too narrow.** The difference from Raku looked like one of
  `&`. Trying it without `&` took a minute, and showed that it was wider.
