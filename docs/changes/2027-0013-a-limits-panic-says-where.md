# 2027-0013. A limit's panic says where it was reached

**Status:** shipped, unreleased

**Decisions:** D1 settled: a call may take up to twice as long to give up, if measuring shows that it's no more than that.

**Origin:** roadmap 2027-0013

**Started:** 2027-01-02, from 661c05b

## Background

Two limits stop a match that would run for too long or go too deep, `StepLimit` and `DepthLimit`. Calls that return an
error, such as `ParseErr`, say which rule was being matched and where in the text. Calls that panic, such as `Parse`,
give only the grammar and the limit, as keeping track of the rule made every match slower. The plan is to do the match
again once a limit is reached, this time keeping track, so that only a match that fails this way pays for it.

## Decisions

- [x] **D1.** Is it worth taking up to twice as long to give up? Yes, on 2027-01-02, as recommended, if measuring shows that
  it's no more than that. With the default limit it's about half a second more. Code assertions run again too, and the
  reference will say so. A program that reaches a limit has already gone wrong, and knowing where is worth the wait.

## The plan

**Serves:** debugging

**What:** every call that panics at a limit, or because a variable isn't there, names the rule that was being matched and the place in the text. It
does the match again to find them. A call that reaches no limit does nothing more than before.

**Why:** the panic is what most programs see first, and it says only which grammar gave up. To find the rule to blame, the text has to be run again with
`FindErr` or `Trace`, and the text may be one of thousands.

**What's known:**

- `FindErr` searches again already, with what keeps track of failures (the tracker). That tries branches that `Find` can see won't
  match, so it takes more steps, and can give up in another rule than the one that `Find` was in. It also takes longer.
- The tracer, which `Trace` uses, keeps track of the rule without trying anything more, so a second search with it takes the same steps and gives up at
  the same place. All it has to do here is keep track, without writing anything.
- A panic's own stack is still in use while the second search runs, and may be deep. `DepthLimit` keeps one search within a quarter of Go's stack, and
  a program can have raised it. Two searches on one stack could then end the program, so the second has a goroutine, and so a stack, of its own.

**Where each piece belongs:**

- **The second search** goes in `calls.go`, in one function that every call uses, in place of `FindErr`'s own (`limitWhere`). The calls that panic use it
  as they finish, where they hand back the state of the match.
- **What fills in the rule and the place** goes in `errors.go`, once for the three errors that have them.
- **Giving up** happens in four places in the matcher, each of which fills in the same four fields. They share one function, in `node.go`.
- **The tracer** in `trace.go` can keep track without writing.
- `Split` has a search loop of its own, which is `FindAll`'s without its options. It uses `FindAll`'s, so that there's one fewer to search again.

**Steps:**

1. Tests first: every call that takes options, at each kind of limit, has to name the same rule and place as the others.
2. The change.
3. How long giving up takes, against v0.18.1, for D1.
4. The reference, its gap taken out, the how-to if it says otherwise, and the CHANGELOG.
5. Every benchmark against v0.18.1.

**A review of its own?** No: nothing about what matches changes. The release's review covers it.

**Done when** every call that panics at a limit says where, as those that return an error do; no benchmark of a match that reaches no limit is slower than in the
release before; giving up takes no more than twice as long; the reference says that the panics give the place, and its gaps no longer have the row;
and the code is as well organised as before.

## What happened

Every call that panics at a limit, or because a variable isn't there, now names the rule and the place. Done when is met, but that giving up took
2.16 times as long in the worst case measured, where D1 says twice, and that one benchmark is 0.4 ns slower. Both are below.

- **All the calls.** `TestEveryCallSaysWhere` makes every call that takes options, on a grammar and its native form, with each of seven sets of options, and stops it at
  each of the two limits and at a missing variable. What each says has to be what it says when it's traced, as a traced match keeps track from the start.
- **`ParseErr` and `FindErr` use the same search.** They kept track with the failure tracker, which takes more steps than the first match did, so the rule
  they named could be another than the one where the match gave up. It's now exactly that one.
- **The second search changes nothing else.** If an assertion panics the second time, ends its goroutine or answers differently, the call still panics with what the
  first match gave up with, and only the place is missing (`TestSayingWhereGoesWrong`).
- **An old fault, mended.** In v0.18.1 `FindErr` searched again on the stack that the first search had filled. With Go's limit on a stack
  set to 130 MB, a deep match ended the program in v0.18.1, and now returns its error. With Go's usual limit, 1 GB, that needs a
  `DepthLimit` raised well past the default.

### Changes from the plan

- **The tracer isn't what keeps track.** The plan was to use the one that `Trace` writes with. That made giving up 2.1 to 2.7 times as long, mostly in
  memory for each rule called. Instead there's now one list of the rules being matched (`state.calls`), which the tracker, the tracer and the second search
  all use. The tracker and the tracer each had a list of their own.
- **A mistake that came with it.** A proto's own name was left on the list after it had matched, so a limit reached later was blamed on the proto. The first tests
  didn't notice, as they compared a match with its trace, and both were wrong. It was found by reading the code. `TestARuleThatIsOverIsNotBlamed` now has eleven kinds
  of rule, each in six positions, and failed 180 times before the mend.
- **Another made most searches 1 to 3 percent slower.** Go copies a small function into the code that calls it, which saves the call, and the one that counts
  how deep a match is (`deeper`) had become slightly too big. What it does at the limit is now a function of its own, which is never copied. The
  same was done for the one that counts steps (`tick`), which had always been too big, and that made most matches faster than in v0.18.1.

### Measurements

Everything was compared with v0.18.1 on an Apple M2, in turn on the same machine.

- **Giving up at the default limit** took 2.0 to 2.16 times as long as in v0.18.1, for five grammars: 1.2 seconds for the first, where it took 0.6. `ParseErr` takes 0.62
  to 0.87 times as long as it did, and `FindErr` the same or less.
- **Every benchmark,** with the program's functions put in eight different orders, is level with v0.18.1 or faster, by 1.3 percent on average. A search for any of 300
  literals is 5 percent faster, and a lookbehind with a limit 5.5 percent. These include what 2027-0008 gained. The exception is the 0.4 ns on turning away a line of text, which
  is [2027-0008's](2027-0008-limits-that-belong-to-a-call.md).
- **The programs that use grammar** give the same output, and pass their tests.
- **Raku:** every pair of pieces of its syntax, and the sets of three, match as they did.
- **Planted faults:** thirteen were planted, such as a call that doesn't look for the place, or a rule left on the list. The tests noticed twelve. The other was in telling
  `Parse` from `Subparse` in the second search. It can't make a difference, as a match that gave up hadn't matched yet, so the code for it was taken out.

### What it did to the design

- **Links between files:** 77 in the largest group that depend on each other, as before. `calls.go` uses one file fewer.
- **Fewer copies of a rule.** The list of the rules being matched is kept in one place, where there were two. Giving up is one function (`giveUp`), where four places each filled in the same
  fields. There's one second search, where `FindErr` had its own. `Split` uses `FindAll`'s loop.
- **Sizes:** `calls.go` has 727 lines, where v0.18.1 had 714, `errors.go` has 247 lines, where v0.18.1 had 220, `node.go` has 1732 lines, where v0.18.1 had 1726, `call.go` has 336 lines, where v0.18.1 had 340, `trace.go` has 64 lines, where v0.18.1 had 77.

## Taking it up

A program that catches these panics gets the rule and the place in `Rule`, `Offset`, `Line` and `Column`, and in the message. Three things can affect one:

- **Comparing the message.** It has ", in amount from line 1, column 9" in it now. Use the error's type instead:

  ```go
  defer func() {
      if e, ok := recover().(*grammar.StepLimitError); ok {
          log.Printf("gave up in %s, line %d", e.Rule, e.Line)
      }
  }()
  ```

  A real program should panic again with anything else that it recovers.
- **Giving up takes about twice as long.** A program that reaches the limit often can lower it, with `MaxSteps` for one call or `StepLimit` for them all.
- **Code assertions are called again, from another goroutine,** once a limit is reached. One that counts its calls will count more, and
  one that uses something only its own goroutine may use needs a lock.
