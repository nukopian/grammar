# 2026-0074. Wash-up since v0.13.2

**Status:** in progress

**Scope:** `v0.13.2..8775de3`. The code in it is 2026-0056's, which draws railroad diagrams, and
2026-0071's, which changed how CI runs the race detector.

**Started:** 2026-12-31, from 8775de3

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
  - **Got through because:** the test that follows a drawing's track treats a sequence inside
    another as one long sequence, so it couldn't see the brackets go.
  - **Fixed:** the drawing now has a box with `:!i` where `:i` stops, if more follows
    (`TestDiagramText`, `TestDiagramBoxes`).
- **F2. `EBNF` had the same fault in some grammars,** v0.13.2's included. It left the brackets out
  if `:i` was inside a capture, as in `(:i a) b`, at the end of inner brackets, in one of several
  alternatives, in the separator of a repeat, or before `&`.
  - **Found by** checking whether F1's fix could rely on the brackets.
  - **Got through because:** the code looked for `:i` only directly in a sequence, and the tests
    had only that case.
  - **Fixed** (`TestEBNFAdverbBrackets`). For 13,991 grammars, 591 of them from the tests and
    the rest random, the output differs from v0.13.2's only by added brackets, and only where a
    grammar uses `:i` or `:!i`.
- **F3. Drawing could panic, or draw something else, for a name given from Go.** A word list made
  with `NewWordList("my list")` was drawn as two rules, `my` and `list`. One called `(x` made the
  draft panic. In v0.13.2, `EBNF` printed such names as they were, which made EBNF that can't be
  read, and for a name with `[` in it, in a long rule, it never returned.
  - **Got through because:** every test, and the fuzzing, made its grammars from source, where a
    name can only be an ordinary one.
  - **Fixed:** `EBNF` and the drawings both write such a name with hyphens, as `my-list`
    (`TestDiagramOddNames`).
- **F4. The SVG's classes couldn't safely be used.** A box and the words in it had the same
  class, so a page that set the colour of `.rule` hid the words. The names were also common ones,
  such as `note` and `text`, which a page may already use for something else.
  - **Got through because:** I never tried a style on a picture.
  - **Fixed** before the names were released: they all start with `railroad-`, and a box and its
    words are in a group, so each can be given a colour by itself.
- **F5. The documents said that only one long part could make a drawing wider than was asked.**
  Brackets inside brackets do it too, as each needs room for its track.
  - **Got through because:** the test allowed for it, and I didn't write down what it allowed.
  - **Fixed** in the guide, the reference, the CHANGELOG and the code's comments.
- **F6. Spaces inside quotes were lost in a box.** `<!before 'a  b'>`, with two spaces, was drawn
  with one. A regex on several lines was joined into one, so three different ones looked alike.
  - **Fixed:** spaces are kept, and a new line is drawn as `\n`.
- **F7. A choice of 50,000 things took 11 seconds to draw,** as each branch drew the line down
  from the top again. It takes 0.05 seconds now (`TestDiagramWideChoice`).
- **F8. Some emoji put the end of a line out of place,** such as a heart, or a thumb with a skin
  colour. They're now counted as two columns, which is how most terminals show them
  (`TestColumns`).
- **F9. `TestRaceScript` missed four ways that a test can start a goroutine:** in a method, in a
  function kept in a package's variable, by `time.AfterFunc`, and in a helper that shares its name
  with one in the other test package. No test today uses any of them. It now sees all four.
- **F10. `scripts/race.sh` said nothing when Raku wasn't installed,** though the tests that compare
  with Raku then pass without doing so. It now prints a warning.
- **F11. The commit that opened this record failed `TestDesign`,** as DESIGN.md has a list of
  wash-ups that wasn't rewritten.
  - **Got through because:** I ran only the roadmap's test for a change to documents.
- **F12. Smaller things in the documents.** The guide didn't say that a text can follow the track
  and still not match. It explained one of an arrow's two meanings. MAINTAINING said that a failed
  Monday run always means a race. 2026-0071's record gave two figures for CI's time without saying
  that they were from different runs. All are fixed.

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

- **A box for `&` doesn't show how far back it goes.** In `a [ b & c ] d`, the drawing and the EBNF
  both have `& c` after "b", with nothing to say that it doesn't cover "a". The reference says so,
  and what to do.
- **A program that embeds `*Grammar` beside another type with a method called `DiagramText`** stops
  compiling if it calls that name. Any new method can do this, so the CHANGELOG doesn't list it.
