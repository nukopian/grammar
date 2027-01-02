# 2027-0008. Limits that belong to a call, not the whole program

**Status:** open

**Decisions:** D1 settled: a limit is set for a call. D2 settled: `MaxSteps(n)` and `MaxDepth(n)`. D3 settled: the
variables stay as the defaults, and aren't deprecated.

**Origin:** roadmap 2027-0008

## Background

A match can go on for a very long time, or call itself so deeply that Go ends the program. Two limits stop it
first: `StepLimit`, on how much work one call such as `Parse` or `FindAll` may do, and `DepthLimit`, on how deep it
may go. Both are package variables, so each has one value for the whole program. Changing one while another
goroutine is matching is a data race.

## Decisions

- [x] **D1.** Is a limit set for a call, a grammar or both? A call only, on 2027-01-02, as recommended. That's where
  the other options are, such as `Pos` and `Rule`. A limit on a grammar would need rules for what a grammar that
  extends it gets.
- [x] **D2.** What are the options called? `MaxSteps(n)` and `MaxDepth(n)`, on 2027-01-02, as recommended. In Go, an
  option can't have the same name as a variable in its package, and these say what they do.
- [x] **D3.** What happens to the variables? They stay as the defaults for a call that doesn't give a limit, and
  aren't deprecated, on 2027-01-02, as recommended. A program that wants one setting for everything still has a use
  for them, and none that sets them today has to change.
