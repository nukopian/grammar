# 2026-0072. A first clean-up of how the code is organised

**Status:** open

**Decisions:** D1 settled: Claude proposes three to five changes, and Iain chooses. D2 settled: an
interface's old name is kept for one minor release.

**Origin:** roadmap 2026-0072

## Background

grammar's code has grown in layers, one feature at a time. [DESIGN.md](../DESIGN.md) says what its
parts are and which of them use which. Nobody has yet stood back and asked whether they're still
arranged well.

This is the first of several clean-ups, each kept to a few changes. They go on until one finds
nothing worth doing. Only two programs use grammar today, and both can be changed to match, so it's
the best time to change an interface.

## Decisions

- [x] **D1.** Which changes are made? Claude reads the code against DESIGN.md and proposes three to
  five, on 2026-12-31, as recommended. Each says what it improves, what it would break and how much
  work it is. Iain then chooses, and the chosen ones are listed here before work starts.
- [x] **D2.** How is an interface changed? The old name is kept for one minor release and marked
  `Deprecated:`, saying what to use instead, on 2026-12-31, as recommended. A program can then take up
  the version first and change its code after.
