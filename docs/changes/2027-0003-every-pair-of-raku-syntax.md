# 2027-0003. Every pair of Raku's syntax, compared with Raku

**Status:** shipped in v0.17.0

**Decisions:** made in [2026-0072](2026-0072-a-first-clean-up.md#decisions), which this was the first part of. D6 is what
the sweep covers, D8 is a name in front of a list in a `rule`, D9 is what's done with a difference, and D10 is what's done where
copying Raku costs more than it gives.

**Origin:** roadmap 2026-0072, and split from it on 2027-01-01, to be released first

**Started:** 2027-01-01, in f4eb571e014f75172ca103ed76606cc105056c67

**Finished:** 2027-01-01

## Background

grammar brings Raku's grammars to Go, and is meant to match as Raku does. Rakudo is the compiler that Raku programs
run on, and version 2025.11 is the one grammar is compared with. Until now, most of the cases compared were written by
hand, each for a change being made at the time. So the checks before each release kept finding
differences that had been there from the start. Nobody had compared the whole of the syntax.

The sweep does that. It's a test that makes grammars from every pair of the pieces of Raku's syntax, and others
at random, and compares what each matches, here and in Rakudo.

## The plan

It's D6 and D9 of [2026-0072](2026-0072-a-first-clean-up.md#decisions), as they stood when the work started. It was done when
a long run found no difference that wasn't mended, or explained in "Differences from Raku".

## What happened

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
- A word list in a branch after a `||` goes in the list's order. Here the longest phrase won.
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

**What was left,** as Raku is right and copying it would cost more, is settled in D10 of 2026-0072. One of the three was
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

**The sweep** changed how some grammars match, and has some refused that weren't. All of them did something other
than Raku does in every release before this one. Most grammars have none of these. To find out, build the
program with this version and run its tests: one that's refused gives an error, from `Compile`, or a panic, from
`MustCompile`, that says what to write. Then search its grammars for each of the first column, as nothing will
say that these have changed.

| Look for | It did | It does | To keep what it did |
|---|---|---|---|
| a word list anywhere in a branch after a `\|\|`, but not in brackets or beside a `\|`, `&` or `&&`: `\|\| @units`, `\|\| 'per ' $<u>=@units` | took the longest phrase | takes the one that was added to the list first | `\|\| [ @units ]` |
| `<@name>` in a `regex` | kept the longest match | can match less, if what follows needs it to | `<@name>:` |
| `+!`, `*!`, `?!` or `**!` in a `token` or a `rule` | kept all it took | gives back what's needed, so a match can be found, or lost: `[ a?! aa ]* aa` no longer matches "aa", as the first part takes all of it | leave out the `!` |
| `+?`, `*?`, `??` or `**?` of a choice, or of a call to a `regex`, in a `token` or a `rule` | kept each item's first match | can try another | a `:` after the item, in brackets: `[ [ a \|\| ab ]: ]+?` |
| a list whose first item can match no text, in a `token` or a `rule`: `[ a?? ]* % ','` | stopped at the empty item | goes on to the separator, so it matches "," | make the item match something |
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
| `[ ]`, or `a \| ` with nothing after the `\|` | matched no text after a `\|\|` or in brackets, and never matched after a `\|` | `<?>`, or take out a branch that never matched |
| `<x = name>`, `<name >`, `$<x >=` | ignored the space | the same with no space |
| `"{a}"`, `"@a[0]"` | matched that text | `"\{a}"`, `"\@a[0]"`, or single quotes |
| `a\ b`, but not `<[\ ]>` | matched a space | `a' 'b`, as a `rule` counts the spaces in `a ' ' b` |
| `&b` | was the same as `& b` | `& b` |
| `a ** 1 .. 2` | never matched what it says | `a ** 1..2` |
| `@list:<name>`, `$var:<name>` | was the list or the variable, and then a call | `[@list]:<name>`, `[$var]:<name>` |

These take longer to fail than they did in v0.16.0, as they try what Raku tries: a repeat with a `?` or a `!`, of a choice, of a
call to a `regex` or of a `<@name>`, in a `token` or a `rule`; and any repeat with a `<@name>` in it, or in a `regex` it calls, in
a `regex`. Searching for `+?`, `*?`, `??`, `**?` and the same with a `!`, after a `]` or a `>`, and for `<@`, finds them. Making
what's called a `token`, or writing `[ <r>: ]+?`, gives the speed and the matches of v0.16.0.
The [wash-up's record](2027-0004-wash-up-since-v0.16.0.md) has the times.
