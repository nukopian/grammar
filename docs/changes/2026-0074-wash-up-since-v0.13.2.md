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
