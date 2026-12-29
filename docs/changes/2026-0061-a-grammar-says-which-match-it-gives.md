# 2026-0061. A grammar says which match it gives

**Status:** open

**Decisions:** D1 settled: by the grammar's type, declared once. D2 settled:
nothing that works now changes. D3 settled: `ParseScalar` and `ParseNative`
work on either. D4 settled: a grammar gives scalar data unless it's declared
native. D5 settled: the native form is complete before it can be declared. D6
settled: a path reads the same on both. D7 settled: `Native()`. D8 settled: a
path gives scalar data, made only for what it ends at. D9 settled: scalar's `Or`
after a path, and `TextOr` on a native match. D10 settled: `ParseErrNative` and
the rest, with `Native` last. D12 settled: `Get` refuses the names a match keeps
for itself. D11 open: whether `To` and `Assertion` can take either match.

**Origin:** roadmap 2026-0061. It keeps the decisions for 2026-0062, reading a
native match by path, and 2026-0063, native error forms and `Split`, too.

**Depends on:** 2026-0062 and 2026-0063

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
- [x] **D2.** Does anything break? No. `Parse` on an ordinary grammar gives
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
- [ ] **D11.** Can `To`, `ToAll` and `Assertion` take either kind of match under
  one name, by generics, as `Actions` does by its argument? If so, `ToNative`,
  `ToAllNative` and `AssertionNative` are only for whoever wants to be explicit.
  It hasn't been tried. Whatever is chosen, calls written today must compile as
  they stand.
- [x] **D12.** What does `Get` do with `~`, `from`, `to` and `made`, the names a
  match keeps for itself? It panics, and names the method to use instead. No
  capture can have those names, so today it quietly gives no match, where
  scalar's `Get("made")` gives the made value. It's the one change here to
  something that compiles now, and only for a read that can't find anything, so
  the release says so under Upgrading.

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
