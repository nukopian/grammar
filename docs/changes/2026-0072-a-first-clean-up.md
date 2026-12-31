# 2026-0072. A first clean-up of how the code is organised

**Status:** open

**Decisions:** D1 settled: Claude proposes three to five changes, and Iain chooses. D2 settled: an
interface's old name isn't deprecated automatically, but where it's worth it. D3 settled: all five
proposed changes are made. D4 settled: the seven names that change 5 replaces are removed,
unless D5's trial goes badly. D5 settled: a branch in each program that uses grammar tries it first.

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
- [x] **D2.** How is an interface changed? Each old name is looked at by itself: it's either kept and
  marked `Deprecated:`, saying what to use instead, or removed at once. Iain decided this on
  2026-12-31, as minor releases are fairly frequent at the moment. It replaces what was settled
  earlier that day, that every old name is kept for one minor release, and it departs from the shared
  practice, which says the same.
- [x] **D3.** Which of these five are made? All of them, in this order, on 2026-12-31, as
  recommended. Claude proposed them that day, after reading the code against DESIGN.md. The first three only move or
  join code that users never see. The sizes are the roadmap's.

- [x] **D4.** Change 5 leaves seven names with nothing of their own to do, such as `AssertionNative`.
  Are they deprecated or removed? Removed, on 2026-12-31, as recommended. The two programs that use
  grammar call one of them, twice, and the compiler points to each call. Iain asked that this record,
  and not only the CHANGELOG, says in detail what changed and what a program has to do about it. One
  of the two programs isn't being changed this week, so it may take this up long after it was made,
  and across several releases. "Taking it up", below, is for whoever does that.
- [x] **D5.** How do the programs that use grammar take this up safely, when one of them may not be
  touched for some time? Each gets a branch that tries it, and a task in its `TODO.md`, on 2026-12-31,
  as recommended. A program stays on the version in its `go.mod` until someone changes it, so nothing
  breaks while it waits. The steps are:
  1. **Once v0.15.0 is released,** each program gets a branch that changes only the version of grammar.
     Its tests are run, and its whole output compared where it can be. That separates what v0.15.0
     changes from what this does.
  2. **Before this is released,** each branch is moved to the new code by following "Taking it up" and
     nothing else. If a program needs more than its calls renamed, work stops, and the names are
     deprecated instead of removed.
  3. **Each program's `TODO.md` has a task** that names its branch, what changed, what was checked and
     what's left. Iain decides when a branch is merged.

  jdc-lab calls `AssertionNative` twice. The other program calls only `Assertion`, which stays, so this
  should need no change there.

### 1. Split the two largest files by what they do

**Size:** S (2)

`node.go` has 2,960 lines and `grammar.go` has 1,732, which together is three
tenths of the package's code, not counting tests. Each does several jobs:

- `node.go` has the state of a match in progress, every kind of node, regexes, repeats, and calls to
  rules. Regexes, repeats and calls would each get a file: `re.go`, `quant.go` and `call.go`.
- `grammar.go` has a grammar and its rules, the calls that parse and search, the limits and errors,
  and the code that turns a match into scalar data. The calls that give scalar data are here,
  those that give native matches are in `match.go`, and `native.go` has more of both. All the calls
  would go in `calls.go`, the limits and errors in `errors.go`, and the code that builds results in
  `build.go`, which belongs to the Results part.

**What it improves:** someone looking for how a search or a repeat works has one file to open.

**What it breaks:** nothing. It's moves alone, so the tests stay as they are. `git blame` needs
`-C` to follow the moved lines.

### 2. Keep the reading of Raku's syntax in the Syntax part

**Size:** XS (1)

DESIGN.md says that the Syntax part reads a grammar's source, and the Matcher part matches. But the
code that reads a rule's parameters and `:my` is in `params.go` and `vars.go`, which are the
Matcher's. So each of the two parts uses the other. Moving that code to the Syntax part, and the
small `Use` interface to the Grammar part, leaves Syntax using Matcher and not the other way round.
A test would then hold it so.

**What it improves:** one of DESIGN.md's two-way arrows becomes one-way, which is the first time
that any has.

**What it breaks:** nothing.

### 3. One place that writes Raku's syntax

**Size:** S (2)

Four files write a piece of a grammar back as Raku source: `ebnf.go` for comments and diagrams,
`fromebnf.go` for a new grammar, `trace.go` for a trace, and `node.go` for error messages. Each has
its own way to write a character that can't be seen, and they differ. Given a zero-width space,
which is U+200B, `FromEBNF` writes `\x[200B]`, but an error message prints the character itself, so
the reader sees nothing there. `rakuLit`, in `ebnf.go`, has a comment that says it escapes such a
character, and it doesn't. An error message also writes `'it's'` for text that has to be written
`'it\'s'`. One file, `raku.go`, would do it for all four.

**What it improves:** what an error message, a trace, a diagram and `FromEBNF` show can be pasted
into a grammar, and means the same.

**What it breaks:** the wording of an error message changes for text that has a quote or an unseen
character in it. A program that compares whole messages would notice.

### 4. A test that every kind of node is thought about everywhere

**Size:** S (2)

A grammar is made of nodes, and there are 24 kinds. The code asks which kind a node is in 45 places,
such as the one that works out which characters a match can start with. Go doesn't say when a kind is
missing from one of them, and it then gets whatever the default is. That's usually right, and
sometimes the comment there says why, but nothing checks. A new kind means finding all 45 by hand.

The test would list, for each place, the kinds that it leaves to its default. It fails when a kind
is in neither the code nor the list. DESIGN.md would gain it as a rule.

**What it improves:** adding a kind of node can't quietly go wrong in a place that nobody looked at.
Reading each list for the first time may also find a mistake that's there today.

**What it breaks:** nothing.

### 5. Five functions for code assertions, not twelve

**Size:** S (2)

A code assertion is a Go function that a grammar calls to ask whether a match can go on. Twelve
exported functions make one: `Assertion` and `Assert` and `AssertNot`, then each again for a function
that takes values, for one that's given a native match, and for one that does both. Go can tell
which kind of function it's been given, as `To` already does with a match. So `Assertion`, `Assert`,
`AssertNot`, `AssertWith` and `AssertNotWith` would each take any kind that fits. A trial of
`Assertion` that takes all four kinds works, and callers write no types.

**What it improves:** seven names fewer to learn, and one way to do it: give it your function.

**What it breaks:** a program that calls one of the other seven, such as `AssertionNative`, won't
compile until it's changed; see Taking it up. A program that keeps `Assertion` itself in a variable, without calling
it, would have to say which kind it wants. Of the two programs that use grammar, jdc-lab calls
`AssertionNative` twice, and would call `Assertion`. The other needs no change.

## Taking it up

What a program that uses grammar has to change, for someone who has only this page. It's a draft until
the changes are made. It's then checked by changing both programs in a scratch copy, following only
what's here, and comparing their whole output with the release before.

**Changes 1, 2 and 4** need nothing. They move code, or add a test, and no name or behaviour that a
program can see is different.

**Change 3** needs nothing, unless a program compares the whole text of an error message or a trace. The
text of a literal is then written as a grammar has to write it: `'it\'s'` for `'it's'`, and `\x[200B]`
for a character that can't be seen. Save the new text, or look for a part of it that has neither.

**Change 5** needs a new name for each call to one of these seven. The function that's given to it, and
the other arguments, stay as they are. The compiler says "undefined" at each call, so none can be
missed. To find them first, search for `Assert` and `Native`, or `AssertionWith`, in one name.

| Until then | Write instead |
|---|---|
| `AssertionWith(name, fn)` | `Assertion(name, fn)` |
| `AssertionNative(name, fn)` | `Assertion(name, fn)` |
| `AssertionWithNative(name, fn)` | `Assertion(name, fn)` |
| `AssertNative(name, fn)` | `Assert(name, fn)` |
| `AssertNotNative(name, fn)` | `AssertNot(name, fn)` |
| `AssertWithNative(name, fn, args...)` | `AssertWith(name, fn, args...)` |
| `AssertNotWithNative(name, fn, args...)` | `AssertNotWith(name, fn, args...)` |

- **A program that keeps one of the functions in a variable,** without calling it, has to say which kind of
  function it wants, as Go can no longer tell. No program we know of does this.
- **The new names don't take a native function in v0.15.0 or before,** so the version and these names
  change in the same commit.
- **To check it:** the program's tests pass, and its output is the same as before.

## Considered and left out

- **`ToNative` and `ToAllNative`,** which `To` and `ToAll` now do for a native match too. They could go
  the same way as in 5, but DESIGN.md has a decision that a call has a form ending in `Native`, so
  that would be a change to the decision. It's better taken alone.
- **The four searches for what a rule needs, starts with, or is anchored to,** in `needs.go`,
  `phrases.go` and `starts.go`. They walk a grammar in the same way, and could share the walk. They're
  what makes a search quick, so the change needs measuring. The test in 4 should come first, as it
  would show where they differ.
- **More packages.** 17 of the 26 files depend on each other in a circle, so none of those can move to
  a package of its own yet.
