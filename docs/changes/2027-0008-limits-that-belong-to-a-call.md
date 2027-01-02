# 2027-0008. Limits that belong to a call, not the whole program

**Status:** in progress

**Decisions:** D1 settled: a limit is set for a call. D2 settled: `MaxSteps(n)` and `MaxDepth(n)`. D3 settled: the
variables stay as the defaults, and aren't deprecated.

**Origin:** roadmap 2027-0008

**Started:** 2027-01-02, from f0a529b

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

## The plan

**Serves:** speed

**What:** two options, `MaxSteps(n)` and `MaxDepth(n)`, which set the limits for one call. A call given neither uses
`StepLimit` and `DepthLimit`, as now. Zero or less means no limit, as it does for the variables.

**Why:** there's one setting for the whole program. Any package can change it for the others, text from strangers can't be
held to a stricter limit than text you trust, and changing it while another goroutine is matching is a data race.

**What's known:** every call reads its options in `prepare`, in `options.go`, and then makes the state of a match with
`newState`, in `calls.go`. That's the only place that reads the two variables. What matches looks at the state's own copy of the limits,
so it doesn't have to change, and no match should be slower.

**Where each piece belongs:**

- **The options, and the limits that a call has,** go in `options.go`, with the other options. It's in the part of the design that holds the calls.
- **`newState`** is given the limits, and no longer reads the variables.
- **The variables and the errors** stay in `errors.go`, and their comments name the options.
- No file needs another that it didn't before, and nothing that matches is touched.

**Steps:**

1. Tests first: each call that takes options, with a limit from an option and from the variable, has to give the same result and the
   same error. Two goroutines match at once with different limits, with the race detector on.
2. The options.
3. The reference and the how-to, which show the options first, and the CHANGELOG.
4. Every benchmark against v0.18.1.

**Done when** two goroutines can match with different limits at once, with the race detector on; a limit given to a call gives
the same result and the same error as the variable set to that number; no benchmark is slower than in the release before; the
reference and the how-to show the options first; and the code is as well organised as before.
