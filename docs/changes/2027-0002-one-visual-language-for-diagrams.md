# 2027-0002. One visual language for railroad diagrams

**Status:** shipped in v0.17.1

**Decisions:** D1 settled: a wrapped row's arrow is at its right-hand end, pointing right, with no line to the next
row. D2 settled: every repeat has an arrow on its way back, smaller in the SVG than it is now. D3 settled: in the SVG, track curves where it forks and joins. D4
settled: the row that a rule carries on along starts with an arrow too.

**Origin:** roadmap 2027-0002

**Started:** 2027-01-01, in d4e509ab058a3c48fcbad4cf7e1dd5b74a3ee126

**Finished:** 2027-01-01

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
- [x] **D4.** How does the row that a rule carries on along start? With an arrow that points right, like the one that ended the
  row before, as in IBM's diagrams. Iain asked for it on 2027-01-01, once the work had started and there was a picture to
  look at, in which such a row started with plain track. The two arrows are a pair, so it's clear that a row starts in the
  middle of a rule.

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

## What happened

- **Outcome:** each mark means one thing, in text and in SVG, and the reference has a table of them with an example. A rule
  that's too long for its row is now drawn like this:

  ```
  ●───"aaaa"──"bbbb"──"cccc"─→

    →─"dddd"───────────────────●
  ```

  In v0.17.0 it was drawn like this, with the same arrow as a repeat has:

  ```
  ●───"aaaa"──"bbbb"──"cccc"─┐
    ┌───────────←────────────┘
    └─"dddd"───────────────────●
  ```

- **How it's checked:** `TestDiagramsSayWhatEBNFDoes` draws every grammar that's compared with Raku, at four widths, and follows
  the track as a reader would. At an arrow that ends a row, it goes on from the next arrow below that starts one. It also notes
  which way it turns at each fork and join, and the SVG's curves have to be those, and no others. Before this, it checked
  only that the plain corners were curved. Six bugs were put in on purpose. Five were noticed, and the test was
  changed to notice the last, a line that went on into a corner that a curve cuts off.
- **Changes from the plan:** the arrow at the start of a row, which is D4. The curves are twice the size of the old corners, at
  8 pixels, so that they can be seen.
- **A diagram's size** hasn't changed: a row that carries on takes as many characters across as it did, and as many rows down.

## Taking it up

Nothing in a program's code has to change. If a program keeps a diagram, in a document or in a test that compares one, it will
differ: in text, where a rule is longer than its row, and in SVG, wherever there's a fork or a repeat. Draw it again. The SVG's
classes are the same. An arrow that ends or starts a row has the class `railroad-mark`, as a repeat's does.
