# 2026-0072. A first clean-up of how the code is organised

**Status:** shipped in v0.18.0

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
D11 settled: each change has an independent review and a wash-up of its own, before the next one starts.

**Origin:** roadmap 2026-0072

**Started:** 2027-01-01, in f4eb571e014f75172ca103ed76606cc105056c67, with the sweep, which became [2027-0003](2027-0003-every-pair-of-raku-syntax.md)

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

- [x] **D11.** When is the work reviewed? After each of the five changes, and not only at the end. Iain asked for this
  on 2027-01-01. Each change is made alone. Then the suite, the whole sweep, the benchmarks and the programs that use
  grammar are run, and a session of Claude's that didn't write the change reviews it, until a review asks for nothing.
  What's found is mended and written up under What happened, and only then does the next change start.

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

**The sweep was released on its own first,** in v0.17.0, as Iain decided on 2027-01-01. It changed what some grammars
match, and the five changes to the code are to change nothing. Released together, nobody could tell which of the two
had moved a program's output. Apart, each of the five can be compared with v0.17.0, and has to give the same. The
sweep is [2027-0003](2027-0003-every-pair-of-raku-syntax.md), with what it found and how to take it up. Its
decisions, D6, D8, D9 and D10, are here, where they were made.

### Change 1: the two largest files

**What was done:** `node.go` had 3,272 lines in v0.17.1, and has about 1,550. Repeats are in `quant.go`, calls to
rules in `call.go`, and `Re` in `re.go`. `grammar.go` had 1,807 lines, and has about 710. The calls that parse and
search are in `calls.go`, the limits and errors in `errors.go`, and the code that builds a result in `build.go`.
`native.go` is gone, as all that it had is in `calls.go`.

**How it's known that nothing else changed:** a script moved the code, and another compared each of the package's 982
declarations, with the comment above it, before and after. All are the same, word for word.

**Changes from the plan:**

- **What works out which captures are lists stayed in `grammar.go`.** It was to go to `build.go`, with the code that
  builds a result. But `patterns.go`, which has the lists of patterns, and the nodes use it too, so the Lists part
  would have come to depend on Results, which it didn't before.
- **The list of tangled files got longer.** `design_test.go` lists the files that each depend, directly or not, on all
  the others in the list, and its rule is that the list only gets shorter. It had 17 files, and has 21: `lines.go`
  left it, and five new files joined. Splitting a file that's in it gives files that are in it too, as the code is the
  same. The comment there and DESIGN.md's rule say so. Claude decided this while Iain was away, for him to confirm.

**What uses what:** between the parts, two arrows changed. Results no longer uses Searching, and EBNF now uses
Results, as `FromEBNF` looks at the names that a match keeps for itself.

**What the review found:** a second session, which hadn't made the change, compared the code with v0.17.1 by a script
of its own, and found no difference in what the package does. It found five faults in the comments, the documents and
where things were put, all mended:

- **F1. Two headings were over the wrong code.** "Capture scopes" was above the actions, and "Actions" above the
  built-in rules. The script that moved the code took a heading to belong to what came before it. The comparison
  couldn't see this, as it looks at each declaration and its own comment, and a heading belongs to neither.
- **F2. The new comment that describes the ways to match a repeat was wrong.** It left one out, `backtrack`, and said
  that `counting` is for fewer repeats than it is. It was written from the names of the functions, and not from the
  code that chooses between them. No test reads a comment.
- **F3. `VariableError` was left in `vars.go`.** It's an error that the calls give, so it's now in `errors.go` with
  the others.
- **F4. The list of tangled files grew by more than it had to,** to 23. `errors.go` and `lines.go` needed the rest
  only for `VariableError` and `isVSpace`, which says whether a character ends a line. With `isVSpace` in `lines.go`,
  neither file is in the list, which has 21.
- **F5. DESIGN.md still said that no file may join the list,** when some had. Its rule
  now says when one may.

The same session then checked these mends, and asked for three changes of wording, which were made.

**Checks:** the whole suite, the whole sweep of Raku's syntax, and every case of three pieces passed. Two programs
that use grammar passed their tests, and gave the same output as with v0.17.1. The benchmarks take the same time as in
v0.17.1, within the noise, with the same memory and the same number of steps.

### Change 2: reading Raku's syntax

**What was done:** a new file, `readvars.go`, has the code that reads a rule's parameters, a call's arguments and
`:my` from a grammar's source. It was in `params.go` and `vars.go`, which keep the rest: making these from Go,
checking them as a rule is added, and what they do as it matches. The `Use` interface, which is what a grammar's source can refer to by name, is in `grammar.go`.

**What it gives:** the Syntax part uses the Matcher part, and the Matcher part no longer uses it. DESIGN.md has this
as a new rule, "Nothing that matches needs Raku's syntax", and `TestDesignRules` fails if a part other than Lists or
EBNF uses the Syntax part. `TestDesignChecksNotice` plants such a use, and shows that the test notices it.

**How it's known that nothing else changed:** as for change 1, each of the 982 declarations was compared with the one
in change 1, and all are the same.

**Changes from the plan:**

- **`Params` moved too.** It's the function that gives a rule built in Go its parameters, and it takes them as Raku
  writes them, such as `"$label, $sep = ':'"`. So it reads Raku's syntax, and the plan didn't mention it.
- **The test holds more than was asked.** The plan was for the Matcher part alone. None of the Grammar, Searching,
  Results and Trace parts used the Syntax part either, so the rule covers them as well.
- **The list of tangled files has 22,** one more than after change 1, as `readvars.go` is a piece of two that were in
  it.

**What the review found:** a second session compared the declarations by a script of its own, and planted eight kinds of
use of the Syntax part in the files of other parts. The code was right, and the test noticed every one. It found three
sentences that weren't true, all mended:

- **F6. DESIGN.md said that EBNF uses the Syntax part because it writes a grammar and compiles it.** It never compiles
  what it writes. It uses the Syntax part for a grammar of its own, which reads the EBNF.
- **F7. DESIGN.md said that the Syntax part has no more to do once the nodes are made.** A character class keeps a
  function that the Syntax part made, and calls it for each character.
- **F8. This record said that `params.go` and `vars.go` were left with only what happens as a rule matches.** They also
  make these nodes from Go, and check them.

No test reads a sentence. All three were written from what the change was for, without looking at each use.

**Checks:** the same as for change 1, all passed: the whole suite, the whole sweep, every case of three
pieces, two programs that use grammar, and the benchmarks.

### Change 3: one place that writes Raku's syntax

**What was done:** a new file, `quote.go`, writes text as Raku's syntax has it, and is the only one that decides which
characters have to be escaped. Error messages, the values that a rule is given, the comments in an EBNF, diagrams,
traces and what `FromEBNF` writes all use it. Before, each had its own way, and no two agreed. What writes a whole
piece of a grammar, such as a repeat or a call, is in `raku.go`. It was in `ebnf.go`.

**What a program can see:** an error message writes `'it\'s'` and `"10\x[200B]km"`, where v0.17.1 wrote `'it's'` and
printed the unseen character itself. A character class in a message is on one line, with an unseen character by its
number.

**Faults found and mended on the way:**

- **F9. A possessive repeat with a separator or a count was written in a form that can't be read,** such as `<u>+ %
  ',':`. It's now `<u>+: % ','`, and a count is `<u> **: 2..3`, which is where Raku has the colon. This was in the
  plan, from the sweep.
- **F10. A repeat of a call with three names gave the first name all of the text, and not a list.** It now has
  brackets round it. This was in the plan too. Only a grammar built in Go can have such a call.
- **F11. A string ran a variable and the text after it together.** The value made of `$x` and then `s` was written
  `"$xs"`, which is another variable. The `s` is now written by its number. Nothing had caught it, as no test had read
  a string back.
- **F12. A combining mark, such as an accent on its own, joined what was before it.** After a quote, it made one
  character with the quote, which Raku then doesn't read as a quote. It's now written by its number there.
- **F13. A lookaround at the end of another was written with `>>`,** as in `<!before <?before 'b'>>`, which is read as
  the end of a word. It now has a space between the two. `TestRulesReadBack` found it. It was mended for a lookaround
  that's the last of several things, and the test in change 4 then showed that a lookaround with a name, or used as a
  separator, had been missed. Those take three pieces of syntax together, and the test took two at a time.
- **F14. A frugal repeat lost the brackets round its item when they mattered.** `[ $<q>=(a) ]+? %% ','` was written
  without them, and the name is then for all of the text. `TestRulesReadBack` found this too.
- **F20. Brackets round a word list after a `||` were left out, and they matter there.** In Raku, as in grammar, `[ b
  || @l ]` takes the first phrase in the list that matches, in the order they were added, and `[ b || [ @l ] ]` takes
  the longest. Both were written `'b' || @l`. The second now keeps its brackets. `TestRulesReadBack` found it once
  each pair of pieces was put inside a third.
- **F22. A named capture with a `:my` in it lost the brackets round it,** as a separator, inside another name, and in
  some repeats, where F14 and F18 had been mended for one without. The tree has one more node round it then, which
  what decides on brackets didn't look past. Now all of it does. The third piece showed this too.

**Changes from the plan:**

- **There are two files, and not one.** Every error message needs text quoted, but only an EBNF and a diagram need a
  whole piece of a grammar. In one file, the code that matches would have come to depend on both. `quote.go` uses
  nothing else in the package, so the list of tangled files is no longer than it was.
- **A trace still prints what a rule matched as Raku's own tracer does,** in double quotes, with a zero-width space as
  it is. A trace is meant to be the same as Raku's, and a test compares them. It shares the code, and asks for less.
- **A single unseen character is `"\x[200B]"` in an error message, and `\x[200B]` in what `FromEBNF` writes.** Both
  can be read. The quotes are needed where the text is an argument, and `FromEBNF` has always written the number
  alone.
- **`FromEBNF` writes some text differently, and it means the same.** A tab in longer text is `\t`, where v0.17.1
  wrote `\x[9]`, a new line is `\n`, and a combining mark on a letter is as it is, so that text in Hindi can be read.
  One with no letter before it is written by its number, and so are the nine characters in F17. One line of
  `TestFromEBNF` was changed for it.

**How it's tested:** `TestQuotedTextReadsBack` takes 18,980 texts of up to three characters, made from every character
that needs care, and writes each as a literal, as an argument, and after a variable and a capture. grammar has to read
each as the same text. `TestQuotedTextMatchesRaku` has Rakudo read them too: the 2,814 of one or two characters each
time, and all of them with the sweep. `TestRepeatsReadBack` writes each kind of repeat, and compares what it matches
with what it does once it's read back. `TestRulesReadBack` does the same for a rule put together from any two pieces
of Raku's syntax, of the 144,666 pairs that the sweep has: one in forty each time, and all of them with the sweep.
Each is then put inside a third piece, one after another of 19, such as a lookahead, a capture, a separator or a
branch of a choice. All of them passed, with 6.9 million texts compared.

**What the review found:** a second session wrote out 1,839 grammars of its own and had each read back, and asked
Rakudo about every character there is. Matching and traces were the same as before. It found five faults in what's
written, and each was mended for everything of its kind:

- **F15. `TestFromEBNF` failed,** as above. Only the tests that seemed to be about the change had been run before the
  review.
- **F16. A character class with a comment between its parts was put on one line, comment and all,** so the comment
  took in the rest of the class. This was new. A class is now shown without its comments.
- **F17. Nine characters that aren't combining marks join what's before them as well,** such as the skin tones of
  emoji. So do marks after an unseen character in a class. F12 had been mended for marks alone, by looking at what
  Unicode calls a mark, and not by asking Rakudo which characters join.
- **F18. A separator with a name was written without its brackets,** and grammar doesn't read it so. The tests had
  only a comma for a separator.
- **F19. Two places still printed an unseen character:** a backslash before one, and the pattern of a `Re`.

**A second review looked at what had been mended,** and found three more. Each is mended for everything of its kind:

- **F23. Some classes that v0.17.1 took were refused.** In `<[\x[41] #`(]>`, the `#` is a character in the class, as
  in Raku. F16's mend read a class a second time to leave its comments out, and took the `]` after `41` for the end,
  so the `#` started a comment. Now what reads the class the first time notes where its comments are, and nothing is
  read twice. `TestClassesReadBack` makes 39,304 classes, from any three of 34 pieces, and reads back each that's a
  class: one in seven of them each time, and all of them with the sweep.
- **F24. A possessive repeat was a third place that F13 had missed.** The test now has a possessive repeat among the
  things that each pair is put in.
- **F25. A class with U+0345 in it, under `:i`, didn't mean the same once it was pasted,** as `:i` doesn't apply to a
  character given by its number. It's the only unseen or joining character that has another case, and it's now shown
  as it is.

**A third review, of those three mends, found nothing wrong with the code.** It did find that a class in Hindi, such
as `<[कि]>`, was shown with its vowel sign by number. That's mended, so that a mark on a letter is left as it is in a
class too, as it is in quotes.

**What the benchmarks found:** they were run last, when the computer had nothing else to do.

- **F27. `ParseErr` took twice as long to say why a parse failed,** 12.0 µs, where v0.17.1 took 5.5, and used 40 KB of
  memory, where v0.17.1 used 7. Each text that it might quote was being escaped by a `strings.Replacer` made for it alone,
  which builds a table every time. It now goes through the characters itself, and takes what v0.17.1 takes. No review had
  found it. The benchmarks that are usually run don't include a failed parse, and it showed only when all 48 were run.

Four smaller things that the first review noticed were mended with them, all older than this change: an anchor that's
repeated lost its brackets, a value made of several pieces of text after a variable could still run into its name, a
value inside another was written with quotes inside quotes, and the tests didn't notice `+!` written as `+?`. Two were
left, as nothing that can be written in Raku's syntax gives them: a call from Go with `nil` for an argument, and one
with a number as large as 1e300.

### Change 4: every kind of node is considered

**What was done:** a new test, `TestEveryKindIsConsidered`, in `kinds_test.go`, finds every switch on the kind of a
node in the package's source. There are 57. Each has to have a case for every kind, or a row in the test that names
the kinds it leaves out and says why that's right for them. DESIGN.md has it as a rule. The test plants a new kind, a
new switch in three forms, and a switch with a case taken out, and shows that it notices each.

**What reading them all found:**

- **F21. A word list lost its canonical value when it had a `:` or a `?` after it, and something beside it.** A rule
  that's only a list, such as `token title { @titles }`, gets the value that the list gives the phrase. It keeps it
  with a lookaround beside the list, as in `@titles <!before ':'>`, but `@titles: <!before ':'>` and `@titles?
  <!before ':'>` matched and had no value. Two functions decide this, one for a list alone and one for a list with
  something beside it, and only the first had a case for those two kinds of node. It's mended, and
  `TestWordsBesideZeroWidth` has ten more cases.
- **A case for `<sym>` that could never be reached was taken out** of `captures`, as `<sym>` is replaced by its text
  when a rule is added.

Of the two that change 3 added, one was wrong, and its findings say how. The rest are right as they are. Some are
slower than they could be for a kind they leave out, and the rows say so.

**Changes from the plan:**

- **There are 57 places, and not 45,** as the plan had counted by hand. Two of them are new in change 3.
- **A question about one kind, such as whether a node is a repeat, has no row.** There are about 50 of those. Each
  asks about the one kind it's for, and a new kind can't change the answer.
- **The results aren't all the same as v0.17.1's,** because of F21. It was mended and not left, as it gave no sign,
  and the plan hoped to find such a mistake.

**What the review found:** a second session read the 56 rows against the code, and ran 137,592 searches with word
lists of 38 forms, each with every kind of thing beside it, on v0.17.1 and on this. Nothing had moved but the values
that F21 is about. It found:

- **F26. F21's mend gave a value to a list that had matched nothing.** With `@s? <!before ':'>` in a `rule`, the
  spaces can match when the list doesn't. The value was then looked up from them, and a list with a phrase that's only
  a space gave it. Now there's no value when the list was left out.
- **One reason in the table was false.** It said that a word list always matches some text. A `JoinedSpacing` list
  with a phrase that's all spacing, such as "-", can match none. So a rule that calls itself straight after such a
  list isn't reported as calling itself for ever, and stops at `DepthLimit`. It was left so, with the reason put
  right, as to report it would refuse grammars that work with ordinary text.
- **Two forms of switch weren't seen:** one in a function that a variable holds, and one that asks `any(n)`. The test
  now sees both, and found one of the second: what turns a value passed from Go into text. It refuses every kind that
  it doesn't know, and says so, so it's right.
- **Four faults that it planted in F21's mend weren't noticed.** `TestWordsBesideZeroWidth` has more cases for them.
- **`@titles? % ' '` had a value by itself, and none with a lookaround beside it.** A separator can't match when
  there's at most one of a thing, so it now has one with both.

### Change 5: five functions for code assertions

**What was done:** `Assertion`, `Assert`, `AssertNot`, `AssertWith` and `AssertNotWith` each take every kind of
function that fits, and the other seven names are gone. The kinds are listed once, in the types of those five, so a
function of any other kind doesn't compile. A program's own type of function, such as `type check func(grammar.Match)
bool`, is taken as the kind it's made from. In a grammar, one struct holds the function whichever it is, where the
same four fields had been written out twice.

**Changes from the plan:**

- **A nil function is refused when the assertion is made,** with its name. In v0.17.1 it was accepted, and the program
  stopped at the first match that asked it.
- **Naming captures for a function that has no use for them is refused too.** `Assertion` can be given the names of
  the captures its function reads, so that only those are built for it. Nothing is built for a function that takes a
  `Match`, and one that takes values had nowhere to name any. As one name now takes all four kinds, a program could
  give names where they'd do nothing, and it's told so.
- **The test that draws the design page reads a struct that's inside another.** Without that, two arrows from a code
  assertion would have gone from the page, though what they show is still true.

**How it's tested:** `TestAssertionKinds` has each of the five with each kind it takes, a program's own types among
them, and the two things that are refused. The tests and recipes that used the seven names use the five, and expect
what they did before.

**The trial on jdc-lab, as D5 asks:** a copy of it was changed by following Taking it up and nothing else. The
compiler named both of its calls to `AssertionNative`, and so did the search. Each lost the `Native`, and nothing else
changed. Its output for 29,597 adverts was the same as with v0.16.0, which it's on, and its tests passed.

**What the review found:** one program, written with the old names and with the new, printed the same 2,804 lines but
for one message that had been reworded. No code had to change. Taking it up and the CHANGELOG had left out two things
that worked in v0.17.1, a nil function that's never asked and a bare `nil`, and both have them now.

**All five changes together are as quick as v0.17.1.** Every benchmark was run on both, with nothing else running. None
was slower, once F27 was mended, and each uses as much memory as it did.

## Taking it up

What a program that uses grammar has to change, for someone who has only this page. It was
checked by changing a copy of jdc-lab, following only what's here, and comparing its whole output
with what it was before.

**Changes 1 and 2** need nothing. They move code, and no name or behaviour that a program can see is different.

**Change 3** needs nothing, unless a program compares the whole text of an error message, an EBNF, a
diagram, or what `FromEBNF` writes. Text in it is then written as a grammar has to write it:
`'it\'s'` for `'it's'`, and `"10\x[200B]km"` for text with a character that can't be seen. A
character class is on one line, without its comments. `FromEBNF` writes a tab in longer text as
`\t`. Save the new text, or look for a part of it that has none of these. A trace is as it was.

**Change 4** needs a look at any word list with a `:`, a `?` or a count such as `** 1` after it or
after its brackets, and something beside it that matches no text of its own. That's a lookaround or
an anchor, as in `@titles? <!before ':'>`, or the spaces that a `rule` matches, as in `rule title {
@titles? }`. A rule or a named capture that's only that now has the list's canonical value as its
`made` value, as it has without the `?`. So `To` fills a string from it with "permanent", where
v0.17.1 gave "perm", the text. To have the text, read `~`, or put an empty string beside the list,
as in `@titles? '' <!before ':'>`. Such a rule takes about 0.2 microseconds more for each match than in
v0.17.1, and the empty string saves that too.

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

- **A program that keeps one of the five in a variable without its type,** as in `mk := grammar.Assertion`, has
  to say which kind of function it takes, as Go can no longer tell: the compiler says "without instantiation".
  So does one that gives a generic function without its type, where it says "cannot infer F". Write the kind, as
  in `grammar.Assertion[func(*scalar.SV) bool]`. A bare `nil` is refused too, and needs a function in its place.
- **A nil function panics when the assertion is made,** and not when a match first asks it. If the assertion is a
  package's variable, the program stops as it starts. Look for a function that's given by a variable, and set it
  first.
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
