# 2026-0061. A grammar says which match it gives

**Status:** shipped in v0.12.0

**Decisions:** D1 settled: by the grammar's type, declared once. D2 settled:
nothing that works now changes. D3 settled: `ParseScalar` and `ParseNative`
work on either. D4 settled: a grammar gives scalar data unless it's declared
native. D5 settled: the native form is complete before it can be declared. D6
settled: a path reads the same on both. D7 settled: `Native()`. D8 settled: a
path gives scalar data, made only for what it ends at. D9 settled: scalar's `Or`
after a path, and `TextOr` on a native match. D10 settled: `ParseErrNative` and
the rest, with `Native` last. D11 settled: `To` and `ToAll` take either match,
and the assertions stay as they are. D12 settled: `Get` refuses the names a match
keeps for itself.

**Origin:** roadmap 2026-0061. It keeps the decisions for 2026-0062, reading a
native match by path, and 2026-0063, native error forms and `Split`, too.

**Depends on:** 2026-0062 and 2026-0063

**Started:** 2026-12-29, from 5b0ba1f

**Finished:** 2026-12-29

## The idea

A match can be read as scalar data or as plain Go values, a native match. Today
the call decides, and `Native` is part of its name: `ParseNative`, `FindNative`,
`FindAllNative`. A grammar is nearly always read one way throughout, so it can
say which where it's declared:

```go
var Pay   = grammar.MustCompile(src)          // Pay.Parse gives scalar data, as now
var Hours = grammar.MustCompile(src).Native() // Hours.Parse gives a Match
```

## Decisions

Settled by Iain on 2026-12-29, as recommended, but for those still open.

- [x] **D1.** How does a grammar say which match it gives? By its type: a method
  gives the native form of a grammar, whose `Parse`, `Subparse`, `Find` and
  `FindAll` give a `Match`. A setting on the grammar couldn't do it, as a Go
  method has one return type, fixed when the program compiles.
- [x] **D2.** Does anything break? No, but for two small things agreed later, in
  D11 and D12. `Parse` on an ordinary grammar gives
  scalar data, as it does now, and no name is taken away. The other way was to
  give `Parse` a new meaning over three releases: deprecate it, take it out so
  that the compiler finds every call, then bring it back giving a `Match`. That
  protects only a program that stops at each release, so it was dropped.
- [x] **D3.** What about one call that wants the other kind? `ParseScalar` and
  the rest join `ParseNative` and the rest, and both work on either form of
  grammar. They're also for a program that would rather say it at each call.
  `Parse` is documented as `ParseScalar` on an ordinary grammar, and as
  `ParseNative` on a native one.
- [x] **D4.** Which is a grammar that says nothing? Scalar. It's the more
  forgiving to read, and what a grammar needs while it's being worked out. A
  grammar that has settled adds one word.
- [x] **D5.** Can the native form come before it's complete? No. If it had no
  `ParseErr` of its own, Go would pass on the ordinary one, and a native grammar
  would give scalar data from one of its calls. So 2026-0063 comes first. It
  also has to work wherever a grammar does: extended by another, given to
  `Compile`, checked with `CheckPath`, and handed on as EBNF.
- [x] **D6.** Does `At` on a native match read the paths that scalar's does?
  Yes: `min.amount`, with `~` and `made` included. Two methods with one name
  mustn't mean two things, as code written for one can compile against the
  other. `Get` stays for a capture by its plain name.
- [x] **D7.** What's the method called? `Native()`: it's short, and it's the
  word the calls use already.
- [x] **D8.** What does `At` give back? Scalar data. It walks the path through the
  native match, as a `Get` for each step would, and makes a value only for what
  the path ends at. So `m.At("max.amount.~").Str()` compiles and means the same
  on both kinds of match, and so do `from`, `to` and `made.currency`. Two others
  were turned down. A `Match` couldn't hold text or a made value, and every
  `Str` and `Int` after a path would stop compiling. A type of its own would be
  a small scalar, built again. The price is that a path to a whole capture
  builds it, even to ask only whether it's there: `Get` is better for that.
- [x] **D9.** What's the native way to give a default, as scalar's `Or` does?
  After a path, scalar's own `Or`. After `Get`, a new method, `TextOr`:
  `m.Get("min").Get("k").TextOr("none")` gives the text, or the default if
  there's no such capture. It keeps the text of a capture that matched nothing,
  which `cmp.Or(m.Get("k").Text(), "none")` replaces. `GetOr` was turned down:
  `Get` gives a `Match`, and nobody can write one as a default. There's no
  `MadeOr`, as what it gave would still need its type checked.
- [x] **D10.** What are the native error forms called on an ordinary grammar?
  `ParseErrNative` and the rest, as `Native` ends the other names, and not
  `ParseNativeErr`. On a native grammar they're `ParseErr` and the rest.
- [x] **D11.** Can `To`, `ToAll` and `Assertion` take either kind of match under
  one name, by generics, as `Actions` does by its argument? They can, and `To`
  and `ToAll` will, so that `To[Pay](Hours.Parse(text))` goes on compiling when
  `Hours` is declared native. `ToNative` and `ToAllNative` stay, for whoever
  wants to be explicit. The six assertion functions stay as they are. An
  assertion's kind is set by its own function, not by the grammar, so there's
  less to gain, and the captures that `Assertion` names to be built mean nothing
  to a native function: that can't compile now, and would fail only as the
  program runs. The price is a bare `nil`, as in `To[Pay](nil)`, which no longer
  compiles, as Go can't tell which kind it is. The release says so under
  Upgrading.
- [x] **D12.** What does `Get` do with `~`, `from`, `to` and `made`, the names a
  match keeps for itself? It panics, and names the method to use instead. No
  capture can have those names, so today it quietly gives no match, where
  scalar's `Get("made")` gives the made value. It changes
  something that compiles now, but only a read that can't find anything, so the
  release says so under Upgrading.

## What's known

Measured on 2026-12-29 with v0.11.0, and scalar v0.6.8.

**What compiles for both kinds of match, and differs.** Declaring a grammar
native changes what its calls give, so its program's code has to change too. Of
scalar's 122 methods and a `Match`'s 12, three share a name: `Defined`, which
means the same, `Get` and `String`. For "42", with an action on the rule that
makes "top":

| Code | Scalar | Native |
|---|---|---|
| `m.String()`, or printing `m` | `HASH(0x…)` | `42` |
| `m.Get("made").String()` | `top` | empty, as no capture is called `made` |
| `m` as JSON | the whole tree | `"42"` |

Everything else fails to compile, which is the better way to break. The guide
has to list them beside how to declare a grammar native. D12 makes the second
one a panic. `At` on both adds a fourth shared name, which is why D6 matters.

**What a path costs.** A sketch of D8's `At`, thrown away after, parsing "£45k –
£55,000 per year" and reading four pieces of text from the match, on an Apple M2
with Go 1.26:

| Route | Time | Allocations |
|---|---|---|
| `Parse`, then `At` | 4.6 µs | 82 |
| `ParseNative`, then the sketch's `At` | 1.3 µs | 22 |
| `ParseNative`, then `Get` | 1.0 µs | 14 |

One piece of text took 93 ns by the sketch and 43 ns by `Get`. Asking whether a
capture is there took 330 to 720 ns by the sketch, as it builds the capture, and
20 ns by `Get`.

**One name for both kinds.** Tried on 2026-12-29 in a scratch copy, with `To`,
`ToAll` and the six assertion functions each made to take either:

- jdc-lab and another program compiled as they were, and their tests passed.
  So did grammar's own, but for two uses of a bare `nil`, one of them in a test
  moved to the shared names, and the tests that hold the documents to the code.
  The comparisons with
  Raku and the four slowest tests weren't run, as nothing about matching had
  changed. Go 1.25 and 1.26 compiled the same.
- `To` took as long as before on scalar data, about 1.25 µs for a struct of two
  fields. On a native match it took 203 ns, where `ToNative` took 188, for one
  allocation more.
- With `To` left in `values.go`, that file and `into.go` depended on each other,
  which `TestDesignRules` refused. In `into.go`, beside `ToNative`, it passed.
- The compiler's message for a function of the wrong type lists both types that
  would do, and is about twice as long.

**In programs that use grammar.** jdc-lab, and another program, were searched
for a scalar match that's printed, given to anything that takes any type, or
read with a method that both have. There were none, but for `Defined`. The search
found all six cases planted in a program of its own. With the names swapped in a
scratch copy, both stopped compiling, at calls to `Items`.

## The work

In the order it's done:

1. **2026-0063:** the calls that say why there's no match, and `Split`, in
   native forms.
2. **2026-0062:** `At` and defaults on a native match.
3. **2026-0061:** `ParseScalar` and the rest, and the native form of a grammar.
4. **Afterwards,** jdc-lab takes it up a grammar at a time, its output the same,
   each in a commit of its own. It gets a task for that at the release.

Each has its plan written when it starts.

## The plan

Written on 2026-12-29, when the work started, with 2026-0062 and 2026-0063 done.

**Serves:** speed

**What:** `Native()` on a grammar, which gives a `NativeGrammar`; `ParseScalar`
and the eight others; and `To` and `ToAll` for either kind of match.

**How the native form is made.** It holds the ordinary grammar, embedded, so that
`Name`, `CheckPath`, `EBNF`, `ParseNative` and `ParseScalar` are the grammar's own,
and the ordinary one is there as `Hours.Grammar`. The nine calls that give a match
or pieces of text are written over it. Building goes on with the ordinary grammar:
`Token`, `Extend` and the rest give a `*Grammar`, as now, so `Native()` is the last
word of a declaration.

**Steps:**

1. `ParseScalar`, `SubparseScalar`, `FindScalar`, `FindAllScalar`,
   `ParseErrScalar`, `SubparseErrScalar`, `FindErrScalar`, `FindAllErrScalar` and
   `SplitScalar`.
2. `NativeGrammar`, with its nine calls, and `Compile` taking one as it takes a
   grammar.
3. `To` and `ToAll` moved to `into.go`, and made to take either.
4. A test, by reflection, that every call that gives scalar data has a `Scalar` and
   a `Native` form, and that no call on a native grammar gives any but the
   `Scalar` ones. A call added later then can't be forgotten.
5. Benchmarks: a native grammar's `Parse` against `ParseNative`, and `To` before
   and after.
6. A recipe, with what to look for when a grammar's declared native; the
   reference; the CHANGELOG, with Upgrading; and the design page, with the decision.
7. The programs that use grammar built on it, their output the same.

**Done when:** a native grammar gives native matches from every call, works
wherever an ordinary one does, and the guide says what to look for when declaring
one. `To` and `ToAll` take either kind of match.

## What happened

- **Outcome:** done as planned. `Native()` gives a `*NativeGrammar`, whose nine
  calls give native matches. It's given to `Compile`, extended, and checked with
  `CheckPath` as any grammar is, and `To` and `ToAll` take either kind of match.
- **What holds it:** `TestNativeGrammarIsNative` goes through every method by
  reflection. A call that gives scalar data with no `Scalar` or `Native` form, or
  that a native grammar passes on, fails it: with a native grammar's own `FindErr`
  taken out, it said so. `TestNativeGrammarCalls` compares what each gives.
- **Measurements,** on an Apple M2, 2026-12-29. A native grammar's `Parse` takes as
  long as `ParseNative`, with the same allocations. `To` on scalar data takes what it
  did, with the same 86 allocations for a struct from `BenchmarkToNative`, and on a
  native match one more than `ToNative`'s 9, for about 20 ns.
- **Changes from the plan:** none. One thing the decisions didn't foresee: `To` kept
  without being called, as `read := grammar.To[Pay]`, no longer compiles either, as
  Go can't tell which kind it's for. It's under Upgrading with the bare `nil`, and
  what to write instead is compiled by `TestUpgradingAdvice`.
- **Found by CI:** staticcheck 0.8.2 crashes where `To[string]` is kept in a
  variable whose type is written out, though Go compiles it. The test did that, so
  it doesn't now, and Upgrading says to write the whole of it. staticcheck hadn't
  been run here before the commit.
- **What compiles for both and differs** is a table in the guide, and
  `TestDeclaredNativeDiffers` keeps the rows about printing, JSON and `Get` true. The
  row about `UnmarshalText` was known already, and `TestToNativeReadsText` has it.
- **Left as it is:** `Token`, `Extend` and the rest give an ordinary grammar when
  called on a native one. A chain that ends with one of them isn't native, and its
  type says so. The documents say to put `Native()` last.
- **In programs that use grammar:** jdc-lab and another program build on it as they
  are, and their tests pass. Neither was changed to declare a grammar native, and
  their whole output wasn't compared: that's for the release's rehearsal.
- **Size:** M (3) was about right for the three together, and too big for this one,
  which took well under an hour.
- **What's left:** jdc-lab takes it up a grammar at a time, after the release.
