# 2027-0013. A limit's panic says where it was reached

**Status:** in progress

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
