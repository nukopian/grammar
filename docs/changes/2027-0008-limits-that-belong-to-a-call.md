# 2027-0008. Limits that belong to a call, not the whole program

**Status:** shipped, unreleased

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

## What happened

It was built as planned, and each part of Done when is met, but for 0.4 ns on one benchmark, below.

- **The same as the variables.** `TestLimitsOfACall` makes every call that takes options, on a grammar and on its native form, which it finds by
  reflection, so a call added later is tested too. Each is made with a limit from the options and with the same limit from the
  variables. All 4,482 pairs gave the same result or the same error, and the limits were reached both in calls that panic and in those that
  return an error. An error still ends "(see StepLimit)" or "(see DepthLimit)", as that's where the limit is explained.
- **Different limits at once.** `TestLimitsAtOnce` has eight goroutines search one grammar, each with its own limit. It passes with the race
  detector on, which now runs it on every push.
- **One without the other.** `TestLimitsAlone` checks that a call given only one of the two uses the variable for the other, and that the
  last one given counts.

- **Planted faults.** The two limits were mixed up in two ways, and each of the 12 places where a call passes its limits on was made to
  leave them out, one at a time. The tests failed for all 14.

### The first version made some searches slower

Each call copied its options again for every place in the text that it tried. The first version kept both limits in the options, which
made them 16 bytes bigger. Measured with the program's functions put in eight different orders, a lookbehind with a limit took 3.2 percent longer than in v0.18.1, and
turning away a text of one line took 50.0 ns, where it took 48.7.

Two changes put that right. The options hold a pointer to the limits, which is nil unless the call was given one. And the function that tries a
place (`runState`) is given a pointer to the options, so they're no longer copied for each place. That made some searches faster than in v0.18.1.

### Measurements

Everything was compared with v0.18.1 on an Apple M2, in turn on the same machine, with the functions in eight or ten different orders.

- **Every benchmark** is level with v0.18.1 or faster, but for one. A lookbehind with a limit is 3 percent faster, and so are a search for any of 300
  literals, and one for a word list that could start at most places.
- **The one that's slower** is turning away a text of one line, by 0.4 ns in 49, or 0.8 percent. The options are still one pointer bigger, and each call makes one
  set of them. It's the same 0.4 ns however long the text, so it was left.
- **`BenchmarkLookbehind` was changed.** It made new options for every place, which no search does, and now makes them once. Both versions were measured with
  that change.

### What it did to the design

- **The links between files** are as they were: 77 in the largest group that depend on each other, and no file uses one that it didn't before. The first version
  had `options.go` use the variables in `errors.go`. The final one leaves that to `newState`, which read them already.
- **The rule about limits is in one place.** `newState` chooses between a limit from the call and the variable. Nothing that matches was touched.
- **Sizes:** `options.go` has 256 lines, where it had 227, and `calls.go` has 723, where it had 714.

## Taking it up

There's nothing to do. A program that sets `StepLimit` or `DepthLimit` as it starts works as it did.

To hold one call to a limit of its own, give it the option:

```go
m, err := g.ParseErr(text, grammar.MaxSteps(100_000), grammar.MaxDepth(1_000))
```

Zero or less is no limit, as it is for the variables. A program that changes the variables between calls, to give some texts a lower limit
than others, can use the options instead. That's also safe when other goroutines are matching.
