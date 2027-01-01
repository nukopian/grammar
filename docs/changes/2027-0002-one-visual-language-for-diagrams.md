# 2027-0002. One visual language for railroad diagrams

**Status:** in progress

**Decisions:** D1 settled: a wrapped row's arrow is at its right-hand end, pointing right, with no line to the next
row. D2 settled: every repeat has an arrow on its way back, smaller in the SVG than it is now. D3 settled: in the SVG, track curves where it forks and joins.

**Origin:** roadmap 2027-0002

**Started:** 2027-01-01, in d4e509ab058a3c48fcbad4cf7e1dd5b74a3ee126

## Background

A railroad diagram draws a grammar's rule as a track, which is followed from left to right. A rule that's too long
for its row carries on along another one below. A repeat, such as `a+`, has a way back under it, which runs from right
to left.

In v0.14.0 to v0.17.0, both have the same arrow, `←`, on a line that runs back to the left. In a long rule, a
reader has to work out which is which.

## Decisions

- [x] **D1.** Where does a wrapped row's arrow go? At the right-hand end of the row, pointing right, on 2027-01-01, as
  recommended. The next row starts at the left, and no line is drawn between the two. Nothing then runs from
  right to left but a repeat, which is what tells them apart.
- [x] **D2.** Which repeats have an arrow on the way back? All of them, as now, but smaller in the SVG, on
  2027-01-01, as recommended. Without one, a way back looks like a branch, and a rule for when to leave it out would be
  one more thing for a reader to learn.
- [x] **D3.** Are the forks and joins curved? Yes, in the SVG, as Iain asked on 2027-01-01. Only plain corners are
  curved now. Where a branch leaves the track or joins it again, the two meet at a right angle, which looks the same
  whichever way it's followed. A curve there bends the way the reader is going, so it also says which way
  that is. A text diagram stays as it is, as the characters for drawing lines have no such curve.

## The plan

**Serves:** learning

**What:** each mark in a railroad diagram means one thing, in text and in SVG:

- **A filled disc** is the beginning or the end of a complete rule, and nothing else.
- **An arrow that points right,** at the end of a row, shows that the rule carries on along the next.
- **An arrow that points left** is on a repeat's way back.
- **Ordinary track has no arrows,** as it always goes from left to right.
- **Track curves where it forks and joins,** in the SVG, the way that it's followed.

**Why:** a long rule should be as easy to follow as a short one.

**Steps:**

1. In `diagram.go`, end a row that carries on with its arrow, and start the next with nothing leading to it.
2. Note which way each fork and join is followed as it's laid out, as the same shape can be either, and curve the SVG's track by that.
3. Have the tests' follower, which reads a diagram as a person would, find the next row with nothing drawn to it, and check
   that each curve bends the way it goes.
4. List the marks in the reference, and redraw the guide's picture.

**Done when** the reference lists the marks and what each means, text and SVG both follow it, a wrapped row can't be taken for a
repeat, and `TestDiagramsSayWhatEBNFDoes` still reads every diagram back as its rule.

It's to be a patch release, v0.17.1, as it adds nothing to the API.
