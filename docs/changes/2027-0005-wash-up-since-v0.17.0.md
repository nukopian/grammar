# 2027-0005. Wash-up since v0.17.0

**Status:** shipped in v0.17.1

**Scope:** `v0.17.0..74c7b22`, and this wash-up's commit after it. One change is in it,
[2027-0002](2027-0002-one-visual-language-for-diagrams.md).

**Started:** 2027-01-01, from 74c7b22

**Finished:** 2027-01-01

## Background

A railroad diagram draws a grammar's rule as a track, which is followed from left to right. `DiagramText` draws it in
characters, and `DiagramSVG` as a picture. The change gives each mark in one a single meaning. A rule that's too long for
its row ends the row with a `→`, and carries on after another `→` at the start of a row below. A `←` is only on the way back
of a repeat. In the picture, track curves where it forks and joins.

Only `diagram.go` changed, which nothing else in grammar calls. So nothing that a grammar matches can have changed.

## Findings

None are in the drawing itself. F1 and F2 were found by the independent review, and F3 is from one of its notes.

- **F1. The guide still described the old drawing.** It said that a longer rule carries on "with an arrow on the way to it", and nothing is
  drawn on the way now.
  - **Got through because:** the reference had the same words and was changed, and nobody searched the guide for them.
  - **Fixed by** saying what's drawn now.
- **F2. No test would have noticed an arrow in the SVG that pointed the wrong way.** The arrows were right. But with the `→` turned round or out of its
  place, every test of the diagrams passed.
  - **Got through because:** the tests compared the picture's track and its text with the drawing in characters, and left out the arrows and the
    discs. The guide's picture is compared whole, and no rule in it is too long for its row.
  - **Fixed by** checking that each arrow and disc is in its place, and that each arrow points the right way. Eleven such
    bugs, put in on purpose, fail the test. Three that only changed a mark's shape, such as a lopsided arrow, don't; the guide's picture holds the
    shape of a disc and of a repeat's arrow.
- **F3. The reference didn't say enough about where a row carries on.** Where a long rule comes after a choice whose branches are long too,
  the nearest `→` below can be in one of those branches, and not the one to go on from.
  - **Fixed by** saying that after a fork or a repeat, the row to go on from is below all of it.

## Suspected and cleared

- **The new drawing might be bigger, or slower to make.**
  - **Checked by:** the review, which drew 350 random grammars at 14 widths in v0.17.0 and now. All 4,900 drawings have the same width and height,
    and took 77 seconds to make in both. A picture of a choice between 30,000 things is 9.7 MB, and was 7.9 MB, as each has two more curves.
- **Curves might run into boxes, arrows or each other.**
  - **Checked by:** a script of the review's that measured 1,200 random pictures for curves that meet a box or an arrow. That curves don't meet
    each other was checked only by looking at six pictures, and by reading the code: two curves take 16 pixels, and forks are at least 18 apart.
- **A repeat inside a repeat, with separators, takes twice as long to draw for each level.** That's so, and it was in v0.17.0. EBNF has no way to write a
  list with separators but to write its item twice, so what's to be drawn doubles too. Sixteen levels take a tenth of a second.

## Tried and reverted

None.

## Left

None.

## Checks

- **CI:** passed at 74c7b22, on Linux with Rakudo, macOS and Windows, with the fuzzing and the scan for secrets. It has to pass on the commit that's
  tagged too, which is this record's last.
- **Tests:** the whole suite passes, and `go vet`, `gofmt` and staticcheck find nothing.
- **Race detector:** `scripts/race.sh all`, which runs every test with it, passed at 74c7b22.
- **Fuzzing:** `FuzzEBNF`, which draws every grammar it makes and reads the drawing back, found nothing in 90 seconds.
- **Rehearsal:** the tests of jdc-lab passed, and its pipeline's whole output, over 29,597 postings, was the same as before. It draws no diagrams.
- **Design:** [DESIGN.md](../DESIGN.md) was reread. Its decision about diagrams now says what the marks mean, and the rest still stands.
- **Secrets and vulnerabilities:** gitleaks found nothing in the whole history, and govulncheck found nothing.
- **Reviewed by:** a session of Claude's that wrote none of the code, in a copy of its own. It looked at the change before it was pushed, and then at
  the fixes above.

## Lessons

- **When a sentence in one document goes out of date, search the others for it.** The guide and the reference often say the same thing.
- **A picture's marks need checking as much as its lines do,** as they're what tells a reader which way to go.
