# 2026-0061. A grammar says which match it gives

**Status:** open

**Decisions:** D1 settled: by the grammar's type, declared once. D2 settled:
nothing that works now changes. D3 settled: `ParseScalar` and `ParseNative`
work on either. D4 settled: a grammar gives scalar data unless it's declared
native. D5 settled: the native form is complete before it can be declared. D6
settled: a path reads the same on both. D7 open: its name. D8 open: what a path
gives back. D9 open: defaults. D10 open: the names of the native error forms.
D11 open: whether `To` and `Assertion` can take either match.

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

`Native` is a sketch of the name: see D7.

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
- [ ] **D7.** What's the method called? `Native()` is the recommendation: it's
  short, and it's the word the calls use already.
- [ ] **D8.** What does `At` give back? A path to a capture is a `Match`. One
  that ends in `~` is text and one in `made` is any Go value, and may go on into
  it, as `made.currency` does. A `Match` can't hold those today. Either `At`
  gives a value of another type that can, or a `Match` learns to, or `At` stops
  at captures, and `Text` and `Made` do the rest, which would mean changing D6.
- [ ] **D9.** What's the native way to give a default, as scalar's `Or` does?
  It depends on D8: `Or` on whatever `At` gives back, or a method for text
  alone.
- [ ] **D10.** What are the native error forms called on an ordinary grammar:
  `ParseErrNative`, which is the recommendation, as `Native` ends the others, or
  `ParseNativeErr`? On a native grammar they're `ParseErr` and the rest.
- [ ] **D11.** Can `To`, `ToAll` and `Assertion` take either kind of match under
  one name, by generics, as `Actions` does by its argument? If so, `ToNative`,
  `ToAllNative` and `AssertionNative` are only for whoever wants to be explicit.
  It hasn't been tried. Whatever is chosen, calls written today must compile as
  they stand.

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
has to list these three beside how to declare a grammar native. `At` on both
adds a fourth shared name, which is why D6 matters.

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
