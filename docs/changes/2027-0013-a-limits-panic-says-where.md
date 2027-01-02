# 2027-0013. A limit's panic says where it was reached

**Status:** open

**Decisions:** D1 settled: a call may take up to twice as long to give up, if measuring shows that it's no more than that.

**Origin:** roadmap 2027-0013

## Background

Two limits stop a match that would run for too long or go too deep, `StepLimit` and `DepthLimit`. Calls that return an
error, such as `ParseErr`, say which rule was being matched and where in the text. Calls that panic, such as `Parse`,
give only the grammar and the limit, as keeping track of the rule made every match slower. The plan is to do the match
again once a limit is reached, this time keeping track, so that only a match that fails this way pays for it.

## Decisions

- [x] **D1.** Is it worth taking up to twice as long to give up? Yes, on 2027-01-02, as recommended, if measuring shows that
  it's no more than that. With the default limit it's about half a second more. Code assertions run again too, and the
  reference will say so. A program that reaches a limit has already gone wrong, and knowing where is worth the wait.
