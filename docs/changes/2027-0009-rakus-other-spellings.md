# 2027-0009. Raku's other spellings

**Status:** open

**Decisions:** D1 settled: those that published Raku grammars use. D2 settled: each form left out says why, whether it
could be added, and what that would take.

**Origin:** roadmap 2027-0009

## Background

Raku has several ways to write many of the things that go in a rule, such as `"x"`, `‘x’` and `｢x｣` for a piece of
text. grammar takes one or two of each. The others are errors when a grammar compiles, and the reference lists them
under "Raku syntax that isn't here", with what to write instead.

## Decisions

- [x] **D1.** Are all of them taken, or only those that real grammars use? Those that are used, on 2027-01-02, as
  recommended. Work starts by looking through published Raku grammars, and counting how many of these each one has.
  Every form that's taken has to be tested, documented and kept in step with Raku from then on.
- [x] **D2.** What's said of a form that's left out? Iain decided on 2027-01-02 that each one says why it wasn't added,
  whether it could be, and what it would take. That's for everything still in the list when this is done, and not only
  for the spellings looked at here. Until now the list has only said what to write instead.
