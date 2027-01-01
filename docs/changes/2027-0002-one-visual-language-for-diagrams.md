# 2027-0002. One visual language for railroad diagrams

**Status:** open

**Decisions:** D1 settled: a wrapped row's arrow is at its right-hand end, pointing right, with no line to the next
row. D2 settled: every repeat has an arrow on its way back, smaller in the SVG than it is now. D3 settled: in the SVG, track curves where it forks and joins.

**Origin:** roadmap 2027-0002

## Background

A railroad diagram draws a grammar's rule as a track, which is followed from left to right. A rule that's too long
for its row carries on along another one below. A repeat, such as `a+`, has a way back under it, which runs from right
to left.

In v0.14.0 to v0.16.0, both have the same arrow, `←`, on a line that runs back to the left. In a long rule, a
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
