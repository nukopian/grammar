# 2026-0072. A first clean-up of how the code is organised

**Status:** in progress

**Decisions:** D1 settled: Claude proposes three to five changes, and Iain chooses. D2 settled: an
interface's old name isn't deprecated automatically, but where it's worth it. D3 settled: all five
proposed changes are made. D4 settled: the seven names that change 5 replaces are removed,
unless D5's trial goes badly. D5 settled: a branch of jdc-lab tries it first.
D6 settled: a sweep of the whole syntax against Raku comes first, with every pair of its
parts. D8 settled: a name
doesn't change which spaces count in a `rule`, though it does in Raku.
D7 settled: nothing is left worse, and everything a change affects is made good.
D9 settled: where the sweep finds a difference, grammar copies Raku, unless Raku is wrong, and the
reference covers all of Raku's syntax. D10 settled: three
places where copying Raku costs more than it gives: one is mended, one is an idea, and one stays as it is.

**Origin:** roadmap 2026-0072

**Started:** 2027-01-01, in f4eb571e014f75172ca103ed76606cc105056c67

## Background

grammar's code has grown in layers, one feature at a time. [DESIGN.md](../DESIGN.md) says what its
parts are and which of them use which. Nobody has yet stood back and asked whether they're still
arranged well.

This is the first of several clean-ups, each kept to a few changes. They go on until one finds
nothing worth doing. Few programs use grammar today, so it's
the best time to change an interface.

**Done when:** a long run of the sweep finds no difference from Raku that isn't listed; the chosen
changes are made, with every search giving the same results and no benchmark slower; no test is weaker;
the tests, DESIGN.md and the other documents describe the new arrangement; and programs that use
grammar work on it, with their output the same. Everything that a change affects is made good before
the next one starts, or the change is undone.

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
  Are they deprecated or removed? Removed, on 2026-12-31, as recommended. jdc-lab calls one of them,
  twice, and the compiler points to each call. Iain asked that this record, and not only the CHANGELOG,
  says in detail what changed and what a program has to do about it, as a program may take this up long
  after it was made, and across several releases. "Taking it up", below, is for whoever does that.
- [x] **D5.** How is it tried on a real program before it's released? On a branch of jdc-lab, on
  2026-12-31, as recommended:
  1. **Before this starts,** the branch changes only the version of grammar, to the latest release. The
     tests are run and the whole output compared, which separates what that release changes from what
     this does.
  2. **Before this is released,** the branch is moved to the new code by following "Taking it up" and
     nothing else. If more is needed than the calls renamed, work stops, and the names are deprecated
     instead of removed.
  3. **jdc-lab's `TODO.md` has a task** that names the branch, what changed, what was checked and what's
     left.

- [x] **D6.** What's checked before the code is moved? Everything grammar shares with Raku, in one sweep,
  on 2026-12-31. Iain asked why wash-ups were finding faults that had been in every release. Each wash-up
  looks at what changed since the last tag, and most cases compared with Raku were written by hand, so
  nobody had looked at the older syntax as a whole. He decided that the sweep is part of this clean-up,
  and that 2026-0078 is mended and released before it, as the clean-up moves the code it's in and
  stands alone.
  1. **A test makes grammars** from all the syntax the two share, and compares the whole match: what
     matched, the captures and their order. It grows from `TestRandomRatchetMatchesRaku`. Iain added the
     pairs on 2027-01-01, after the wash-up [2026-0079](2026-0079-wash-up-since-v0.15.0.md): 720 random
     grammars had agreed with Raku, and none had a name in front of a repeat with `%%`, where the fault was.
     - **The list of syntax** comes from Rakudo's own grammar for regexes and the reference's tables, and not
       from what its author thinks of. What grammar doesn't support is on it, and marked so.
     - **Every pair:** each piece of syntax is put with each other one, in each place it can go: as what's
       repeated, as the separator, in brackets and after a name. Each is tried in a `token`, a `rule` and a
       `regex`, with spaces and without.
     - **Random grammars** then put three pieces or more together.
     - **The texts are made from the grammar,** so that most of them match, with some that nearly do.
     - **It counts** how often each piece, and each pair, was in a grammar that matched, and fails if one
       never was, unless it's listed with why it can't be.
     - **Each batch has a time limit,** as some grammars make Rakudo loop for ever.
  2. **Every difference is mended, or is a row** in "Differences from Raku", as D9 says. The
     test leaves out what the rows cover, each with why.
     These are known already, from the review in [2026-0079](2026-0079-wash-up-since-v0.15.0.md). All but the
     last are in v0.15.0 and before.
     - In a `rule`, a space before a `:` counts in Raku as one before a quantifier does.
       `rule { $<z>=<u> : <u> }` on "a a" makes `z` "a " in Raku, and "a" in grammar.
     - `+!` gives text back in Raku, even in a `token`, so `token { a+! a }` matches "aa" there.
     - A separator's captures with `?`: for `<alpha>? %% <s>`, Raku has an empty list of `s`, and grammar
       has no `s`.
     - A possessive repeat with a separator or a count is printed in a form that can't be read back, such as
       `<u>+ % ',':`. This is change 3's to mend.
     - A call with three names, which only Go can make, is printed with a repeat as
       `$<k>=[ $<z>=<q=p> ]+`, which makes `k` one text and not a list. v0.15.0 printed it in brackets of its
       own. This is change 3's too.
  3. **It ends** when a long run finds nothing that isn't listed. A sample of it stays in the tests,
     for CI. All of it is run after each of the changes below, and before each release.

- [x] **D7.** What must be true when it's finished? Nothing works less well than before, and everything
  that a change affects is made good and whole again. Iain set this on 2026-12-31. For each of the five
  changes, before the next one starts:
  - **Tests:** the whole suite and the sweep pass. No test is removed or loosened to make a change fit,
    unless what it tested is gone, and then the commit says so. Bugs put in on purpose are still caught.
  - **Results and speed:** every search gives the same matches, captures and errors as the release before,
    but for the messages that change 3 is meant to alter. No benchmark is slower.
  - **Documents:** the README, guide, reference, MAINTAINING, CLAUDE.md, the comments and the examples name
    files, functions and behaviour as they now are. Every link works. Finished change records are left
    as they were, as they say what was true then.
  - **Design:** DESIGN.md is reread as well as rewritten from the code, and each of its decisions still
    holds, or is changed with Iain.
  - **Programs that use grammar:** each is moved to the new code, builds, passes its own tests and gives the
    same output, before the release. What it has to change is written down, for it and in this record.

  A change that can't meet all of these is undone, and the record says why.

- [x] **D8.** In a `rule`, should a name in front of a repeat with a separator make the space before the `%`
  mean nothing, as in Raku? No, on 2027-01-01, as recommended, and Iain asked that the documents say
  plainly that we think Raku is wrong. The wash-up [2026-0079](2026-0079-wash-up-since-v0.15.0.md) found
  the difference, which is in every release. `rule { <u>+ % ',' <u> }` matches "1,2 3" in both, as the
  space before the `%` allows one after the list. `rule { $<z>=<u>+ % ',' <u> }` matches it in grammar and not in
  Raku. But Raku does match it when the same name is written `<z=u>+ % ',' <u>`, so it doesn't agree with
  itself. Doing as it does would stop an ordinary list with something after it from matching, and nothing
  would say so. It's a row in "Differences from Raku", and "Spaces in rules" and the guide say it too.

- [x] **D9.** What's done with a difference that the sweep finds? Iain set this on 2027-01-01. Rakudo 2025.11
  is right, unless Claude judges that it's wrong, so for the sweep, a new difference isn't brought to Iain first.
  1. **Where Rakudo is right,** grammar is changed to do the same. If that alters what a grammar matches,
     the CHANGELOG's Upgrading and "Taking it up", below, say so. D7 compares results with the release
     before, and these changes are the exception to it.
  2. **Where Rakudo is wrong,** grammar keeps its own behaviour, and the documents say plainly that Rakudo is
     wrong, and why, with a command that shows it. They say so in "Differences from Raku", and also wherever
     the reference and the guide explain that piece of syntax, as that's where a reader will be looking.
     "It's easier not to" isn't a reason to call Rakudo wrong.
  3. **There are plenty of tests.** Each difference gets cases of its own, written by hand and compared with
     Rakudo, as well as the sweep's: in `rakuCases` if it's mended, and in `rakuDifferences` if it's kept.
  4. **The reference covers all of Raku's syntax for grammars.** Each piece on D6's list has a place there. What
     grammar supports is explained, and what it doesn't is named, with what to write instead. A test
     compares the reference with the list, so that neither can fall behind.
- [x] **D10.** What's done where Rakudo is right, and doing the same costs more than it gives? Settled as
  recommended, on 2027-01-01. What counts is whether anyone is given a wrong answer without knowing.
  1. **A built-in class that an extension redefines is mended,** as the extension's rule was ignored in silence.
  2. **Passing on a capture made more than once, or from outside a `( … )`, is an idea,** 2027-0001. It's an error
     when the grammar compiles, so nobody is misled, and it can be allowed later without breaking anything.
  3. **`\r\n` stays two characters, and a letter with no single character of its own stays several.** Raku's
     strings count each as one, and Go's don't. `from` and `to` have to count as Go does, or a program
     that cuts text by them would cut it in the wrong place.

  Claude reads this as covering the rows already in "Differences from Raku" too. Each is judged again in the
  same way. Where Rakudo turns out to be right and copying it would be costly, such as making every `rule`
  slower, Iain is asked. Syntax that grammar doesn't support is documented by the sweep, and not built.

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
it, would have to say which kind it wants. jdc-lab calls
`AssertionNative` twice, and would call `Assertion`.

## What happened

### The sweep (D6 and D9), 2027-01-01

**The list of syntax** comes from Rakudo itself. Its own grammar for a regex can be asked, as a program runs,
for the name of each thing it takes, and it has 76. `rakuSyntax`, in `sweep_syntax_test.go`, has an example of
each, and a test fails if Rakudo has one that isn't there. What grammar doesn't support is marked, with what to
write instead, which is run in Rakudo beside what it replaces. The reference's table is made from it.

**The sweep** has 70 or so pieces, each put with each other one in nearly forty arrangements. That makes 144,666
grammars, and 96,000 more were put together at random. Each is tried as a `token`, a `rule` and a `regex`, with spaces
and without, on up to seven texts made from it. All of it takes about 40 minutes.

**What it found, where Raku is right.** Each of these is mended, and was in every release before this one:

- A repeat with a `!`, such as `a+!`, gives text back in Raku even in a `token`. Here the `!` did nothing there.
- What's in a frugal repeat, or one with a `!`, isn't kept in a `token`. Here it was.
- A pattern list in a `regex` can give back some of what it matched. Here it never did.
- A word list straight after a `||` goes in the list's order. Here the longest phrase won.
- The captures of a separator after `%%` are a list even with a `?`.
- `{}` has no space of its own in a `rule`, and a space before a `:` belongs to what's before it.
- In `a ~ bc d`, the closer is one letter.
- Some syntax wasn't known here: counts that leave out an end, `:0i` and `:i(0)`, comments inside a line, and an
  operator before the first branch at some levels.
- Some mistakes that Raku refuses were accepted. `<[a-z]>` matched an "a", a "-" or a "z".

**What it found, where Raku is wrong.** Each is a new row in "Differences from Raku", with a command that shows it,
and is said where the reference explains that syntax:

- A lookaround with a name in front never matches, or never ends.
- `$` with another mark and then a letter after it is taken for a variable.
- `<-[]>` matches nothing.
- A pattern list keeps the case rule that it was first used with.
- A `regex` with two pattern lists goes back into the last only.
- In a lookbehind, `<[a..c] - [b]>` loses its second part, and `^^` and `$$` match after the last line ending.

**The rows that were there already** were judged again. Two now say why Raku is wrong, and not only that it
differs:

- A repeat in a `rule` gives back in Raku where a space follows it. A `rule` is a `token` with `<.ws>` where its
  spaces are, and written that way it doesn't.
- A word list isn't part of a branch's prefix in Raku. Raku's own design has a list match as its items would if they
  were written out.

One row went, as it's an error now: `{ … }` in double quotes, which was text here and is code in Raku.

**What was left,** as Raku is right and copying it would cost more, is settled in D10. One of the three was
mended: a class such as `<+alpha>` now calls an extension's own `alpha`, whenever the extension is compiled. The
parent's rule is read again, once, for the extension, with calls in place of the tests, so a grammar
that nobody extends in that way matches with the same code as before.

**What the sweep missed, and a trial found.** jdc-lab and its whole output were tried on the finished code before
it was committed, and its programs stopped as they started. One of its patterns has `<[\-\ ]>`, where the `\` makes the
space a character of the set. The work on the sweep had made a `\` before a space an error everywhere, as
Raku refuses it outside a set, and no piece of the sweep had one inside. The pieces have few characters, so
`TestEveryCharacterMatchesRaku` was added: it tries every character of a keyboard, as itself and after a `\`, in
18 places. It found smaller faults too, which were mended to match Raku: a range can start or end at `\t`, `\r` or `\e`, and a letter
that means nothing after a `\`, such as the "g" of `<[\g]>`, is itself in a set.

**Against v0.16.0,** jdc-lab's whole output over 29,597 ads is the same, and its tests pass. The benchmarks take
0.7 percent longer over all, which is within what one run differs from another, and allocate the same. The sweep was
run again, all of it, on the finished code.

**A false start:** in Raku, a `|` beside a `&&` with no brackets round it can give way in a `token`. The sweep
found it, and it was copied, before "Differences from Raku" turned out to have a row about it already. That row
says that brackets which only group shouldn't change what matches, which is still our view, so the copy was taken out.

## Taking it up

What a program that uses grammar has to change, for someone who has only this page. It's a draft until
the changes are made. It's then checked by changing jdc-lab, following only what's here, and
comparing its whole output with the release before.

**The sweep** changed how some grammars match, and has some refused that weren't. All of them did something other
than Raku does in every release before this one. Most grammars have none of these. To find out, build the
program with this version and run its tests: one that's refused gives an error, from `Compile`, or a panic, from
`MustCompile`, that says what to write. Then search its grammars for each of the first column, as nothing will
say that these have changed.

| Look for | It did | It does | To keep what it did |
|---|---|---|---|
| a word list straight after a `\|\|`: `\|\| @units` | took the longest phrase | takes the one that was added to the list first | `\|\| [ @units ]` |
| `<@name>` in a `regex` | kept the longest match | can match less, if what follows needs it to | `<@name>:` |
| `+!`, `*!`, `?!` or `**!` in a `token` or a `rule` | kept all it took | gives back what's needed | leave out the `!` |
| `+?`, `*?`, `??` or `**?` of a choice, or of a call to a `regex`, in a `token` or a `rule` | kept each item's first match | can try another | a `:` after the item, in brackets: `[ [ a \|\| ab ]: ]+?` |
| `{}` with a space after it and none before, in a `rule` | matched spaces there | doesn't | put the space before it |
| a name in front, and a space before a `:`, in a `rule`: `$<z>=<u> : x` | left the space out of `z` | has it in `z` | `$<z>=<u>: x` |
| `<u>? %% <v>`, and code that reads `v` | gave one match, or none | gives a list, which may be empty | read `v.0` |
| `token alpha`, or `digit`, `alnum`, `upper`, `lower`, `space` or `punct`, in an extension, and `<+alpha>` in a class of the grammar it extends | the class tested for the built-in one | calls the extension's | give the extension's rule another name |
| `a ~ bc d`, with more than one letter after the `~` | took "bc" as the closer | takes "b", and then "c" is what goes between | `a ~ 'bc' d` |

These are refused now:

| Written | It did | Write instead |
|---|---|---|
| `<[a-z]>` | matched "a", "-" or "z" | `<[a..z]>`, or `<[a \- z]>` |
| `<[z..a]>` | matched nothing | `<[a..z]>` |
| `<[\d..z]>` | took the two ends as if there were no `..` | `<[\d z]>` |
| `[ ]`, or `a \| ` with nothing after the `\|` | matched no text | `<?>` |
| `<x = name>`, `<name >`, `$<x >=` | ignored the space | the same with no space |
| `"{a}"`, `"@a[0]"` | matched that text | `"\{a}"`, `"\@a[0]"`, or single quotes |
| `a\ b`, but not `<[\ ]>` | matched a space | `a ' ' b` |
| `&b` | was the same as `& b` | `& b` |
| `a ** 1 .. 2` | never matched what it says | `a ** 1..2` |
| `@list:<name>`, `$var:<name>` | was the same as with a space after the `:` | put a space there |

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
- **The new names don't take a native function in any release before this one,** so the version and these names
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
