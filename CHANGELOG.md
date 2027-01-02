# Changes

What changed in each release of grammar, newest first. Each release's
entry is taken from its signed tag message. Versions follow
[semantic versioning](https://semver.org): before v1, a breaking change
bumps the minor version.

Work collects under Unreleased on the `develop` branch, and becomes a
release's entry when `main` is moved to it and tagged
([docs/MAINTAINING.md](docs/MAINTAINING.md) has the steps).

**Moving to a newer version?** Each release ends with Upgrading: what in it
can affect a program that uses grammar, and what to do. Read each one between
your version and the new one. Its lines open with one of three things:

- **Won't compile:** the Go, or the grammar, is refused until you change it.
  `go build` doesn't see a grammar, so run your program or its tests: `Compile`
  gives the error, and `MustCompile` panics with it.
- **Behaves differently:** it still compiles, so nothing tells you. These
  need looking for.
- **Slower:** the same result, for more work.

Those for v0.7.0 to v0.11.0 were added after their tags, on 2026-12-29, with
each form run on every release from v0.6.1. Older releases have none.

## Unreleased

- **`MaxSteps(n)` and `MaxDepth(n)` set the limits on a match for one call.** Until now the only way was `StepLimit` and `DepthLimit`, which
  are for the whole program, and changing one while another goroutine was matching was a data race. Now text from
  strangers can be held to a lower limit than text you trust, in the same program at the same time. The variables are still what a call
  uses when it isn't given an option (roadmap 2027-0008;
  [record](docs/changes/2027-0008-limits-that-belong-to-a-call.md)).

- **A panic at a limit says where it was reached.** When `Parse`, `Find` or another call that returns no error gave up at a limit, the
  panic named only the grammar. It now names the rule that was being matched and its place in the text, as the errors from
  `ParseErr` and `FindErr` do: "gave up after 100000 steps, in amount from line 1, column 9". So does the panic for a
  `$*CUR` that isn't there. A match that doesn't give up costs no more than before (roadmap 2027-0013;
  [record](docs/changes/2027-0013-a-limits-panic-says-where.md)).

- **Any capture can be passed to a rule, or put in a string.** Two kinds were errors when the grammar compiled, though Raku takes both. One that
  can be made more than once, as in `<q>+`, now gives its matches with a space between them: where `<q>+` matched "ab" a letter
  at a time, `"$<q>"` is "a b". And a `( … )` can use what was captured outside it, as in `<q> {} ( \w+ <close($<q>)> )`,
  until a `{}` runs inside it. The reference says [when a capture is ready](docs/REFERENCE.md#rule-parameters) (roadmap 2027-0001;
  [record](docs/changes/2027-0001-passing-on-any-capture.md)).

- **The guide shows how to change a word list while a program runs,** in [a recipe](docs/HOWTO.md#changing-a-word-list-while-a-program-runs). A list can't be added to while a
  search is using it, so the recipe builds a new list and grammar, and swaps them in for the old ones in one step (roadmap 2027-0012;
  [record](docs/changes/2027-0012-changing-a-word-list-while-running.md)).

- **`FindErr` could end the program after a very deep match.** When a search reached the limit on depth, `FindErr` and `FindAllErr` searched again to say where, on a stack that was
  already deep. In a program that had raised `DepthLimit` far enough, the two together could pass Go's own limit, which nothing can recover from.
  The second search has a stack of its own now.
- **Most searches are a little faster,** by 1.3 percent on average over the benchmarks, and up to 5 percent.

### Upgrading

- **Won't compile:** a grammar that uses a capture after a `( … )` or a lookaround that has a `{}` or a code assertion in it, where the
  capture was made before, as in `<q> {} ( \w+ {} ) <close($<q>)>`. Raku passes nothing there, so a grammar that matched here
  didn't in Raku. Put another `{}` after it: `<q> {} ( \w+ {} ) {} <close($<q>)>` matches as it did, in every version. Grammars built in Go
  aren't affected.
- **Won't compile:** a grammar that uses a capture inside a lookaround that makes it, where it can be made more than once or is made outside too, as in
  `<?before <q>+ {} '-' "$<q>" >`. Before, it was whichever was made last, where Raku has all the lookaround's own. Capture
  what you need once, with a name that's used nowhere else: `<?before $<all>=[ <q>+ ] {} '-' "$<all>" >`.
- **Slower:** a call that panics at a limit takes about twice as long to do it, as it matches again to find the place. At the default limit that's a
  little over a second, where v0.18.1 took 0.6 seconds. Your code assertions are called again too, from another goroutine. To give up
  sooner, give the call a lower limit with `MaxSteps`. `ParseErr` gives up sooner than it did.
- **Behaves differently:** the text of these panics has the place in it, as above, and their `Rule`, `Offset`, `Line` and `Column` are no
  longer empty. Look for code that compares the message, and use the error's type and its `Limit` instead. The rule that `ParseErr` or
  `FindErr` names can also differ from v0.18.1's, as it's now exactly where the match gave up. A traced match can name a built-in
  rule, such as `ws`, where it named the rule that called it.

## v0.18.1 (2027-01-02)

Some searches are faster, and the code that matches no longer depends on the code that makes it quick

- **A search for a grammar that can only start with an `Re` is faster.** It no longer looks at each character for another
  way to start. That saves most where the regex itself is quick, and little where it's slow or matches all through the text. Finding the pay in a 4 KB posting with a grammar that's one `Re` took 20.7 µs in
  v0.18.0, and takes 17.6 µs now (roadmap 2027-0007;
  [record](docs/changes/2027-0007-matching-without-the-speed-ups.md)).
- **The first search after a grammar is made or changed is faster,** most where the grammar has many literals, and level where it has
  hardly any. That search works out what the ones after it use. For a small
  grammar for pay it took 18.7 µs in v0.18.0, and takes 15.7 µs now. For a choice of 300 literals it took 2.4 ms, and takes 0.84 ms
  (roadmap 2027-0007).
- **A text that can't hold a match is turned away sooner.** Where a grammar needs a digit, a line of 53 characters without one took
  57 ns in v0.18.0, and takes 49 ns now. A text that isn't all ASCII can gain more: 5 KB of French took 19.5 µs, and takes 11.6 µs (roadmap 2027-0007).

### Upgrading

Nothing to do.

## v0.18.0 (2027-01-01)

Five functions for code assertions, not twelve, and what grammar writes can be read back

The code has been rearranged so that it's easier to follow and to change. What a grammar matches is the same as in v0.17.1, and
so is the time it takes, but for one case under Upgrading.

- **What an error message shows can be pasted into a grammar.** Text that has a quote in it is now written `'it\'s'`,
  where v0.17.1 wrote `'it's'`, which isn't a string. A character that can't be seen is given by its number, as in
  `"10\x[200B]km"`, where v0.17.1 printed the character itself, so nothing showed that it was there. The comments in
  an EBNF and the boxes in a railroad diagram are written in the same way (roadmap 2026-0072;
  [record](docs/changes/2026-0072-a-first-clean-up.md)).
- **What an EBNF's comments and a diagram show can be read back too.** Several things were written wrongly. A repeat
  that never gives back, with a separator or a count, was written `<u>+ % ',':`, which can't be read, and is now
  `<u>+: % ','`. A string with a variable in it ran the variable and the text after it together, so that `$x` and then
  `s` was written `"$xs"`. A lookaround at the end of another ended in `>>`, which is the end of a word. And some
  brackets were left out where they matter: round a word list after a `||`, a separator with a name, an anchor that's
  repeated, the item of some frugal repeats, and a repeated call with three names, which only Go can make (roadmap
  2026-0072).
- **A character class is shown on one line, without any comments in it,** in an error message, an EBNF and a diagram.
  A combining mark, such as an accent, is given by its number there, and in text in quotes, unless it's on a letter.
  Classes that differ only in their spacing now share one rule in an EBNF (roadmap 2026-0072).
- **`FromEBNF` writes a tab or a new line inside longer text as `\t` or `\n`,** where v0.17.1 wrote its number, and a
  combining mark on a letter as it is. With no letter before it, it's the mark that's written by its number. The
  grammar it writes means the same (roadmap 2026-0072).
- **A word list with a `:` or a `?` after it keeps its canonical value with something beside it.** `@titles <!before
  ':'>` had the phrase's canonical value as its `made` value, and `@titles: <!before ':'>` and `@titles? <!before
  ':'>` matched the same text and had none, with nothing to say so. All three have it now. So does `rule title {
  @titles? }`, where what's beside the list is the spaces that a `rule` matches (roadmap 2026-0072).
- **Seven names for code assertions are gone, as the ones that are left do their work.** `Assertion`, `Assert` and
  `AssertNot` now take a function that's given a `Match` as well as one given a `*scalar.SV`, and so do `AssertWith`
  and `AssertNotWith`. `Assertion` takes one that's given values too. Which kind it is comes from the function itself,
  so there's one name to learn where there were up to four. Each is also checked when it's made: a nil function, and
  the names of captures given with a function that has no use for them, now panic there and say what's wrong. So the
  error for an assertion that's given values, when its function takes only the match, now says to give
  `grammar.Assertion` a function that takes them (roadmap 2026-0072).

### Upgrading

- **Won't compile:** `AssertionWith`, `AssertionNative` and `AssertionWithNative` are now `Assertion`. `AssertNative`,
  `AssertNotNative`, `AssertWithNative` and `AssertNotWithNative` lose the `Native` from their names. The arguments
  stay as they are, and the compiler finds every call. There's no old name to keep, so change them in the commit that
  changes the version. [The record](docs/changes/2026-0072-a-first-clean-up.md#taking-it-up) has a table of the names.
- **Won't compile:** the five that are left need to know which kind of function they're given. One that's kept in a
  variable without its type, as in `mk := grammar.Assertion`, is refused with "without instantiation", and one that's
  given a generic function without its type with "cannot infer F". Say the kind, as in
  `grammar.Assertion[func(*scalar.SV) bool]`. A bare `nil` is refused too, and needs a function in its place.
- **Behaves differently:** a nil function, such as a variable that's not been set, now panics as the assertion is
  made, and not when a match first asks it. If the assertion is itself a package's variable, the program stops as it
  starts. Look for a function that's given by a variable, and set it first.
- **Behaves differently:** a rule or a named capture that's a word list with a `:`, a `?` or a count such as `** 1`
  after it or its brackets, and something beside it that matches no text of its own, now has a `made` value. That's a
  lookaround, an anchor, or the spaces of a `rule`, so `rule title { @titles? }` is one. So `To` fills a string from
  it with the canonical value, "permanent", where v0.17.1 gave the text, "perm". Look for a list written `@titles:`,
  `@titles?` or `[ @titles … ]?`, in a `rule` or with a lookaround or an anchor beside it. To have the text, as
  before, read `~`, or put an empty string beside the list, as in `@titles? '' <!before ':'>`.
- **Slower:** the same rules take a little longer, as they now note where the list matched. `rule title { @titles? }`
  takes about 0.2 microseconds more for each title than it did in v0.17.1. That's what `@titles <!before ':'>`, which
  always had the value, has always taken. If you don't need the value, an empty string beside the list saves the time
  too.
- **Behaves differently:** an error's message, and `Expected` in a `ParseError`, write some text differently, as
  above. If a test or a program compares a whole message that has a quote, a backslash, a new line, an unseen
  character or a combining mark by itself in what was expected, or a character class written with extra space or a
  comment, save it again. The same goes for an EBNF, a diagram or the output of `FromEBNF` that you keep.

## v0.17.1 (2027-01-01)

Each mark in a railroad diagram means one thing, so a long rule is easier to follow

- **Each mark in a railroad diagram means one thing.** A rule that's too long for its row now ends it with a `→`, and carries
  on after another `→` at the start of a row below. Before, a line ran back to the left with the same `←` that a repeat has, so
  it was hard to tell one from the other in a long rule. In the SVG, track curves where it forks and joins, the way that it's
  followed, and a repeat's arrow is smaller. The reference
  [lists the marks](docs/REFERENCE.md#railroad-diagrams-diagramtext-and-diagramsvg) (roadmap 2027-0002;
  [record](docs/changes/2027-0002-one-visual-language-for-diagrams.md)).

### Upgrading

- **Behaves differently:** `DiagramText` and `DiagramSVG` draw some rules differently, as above. Nothing in your code has to
  change, but if you keep a diagram, in a document or in a test that compares one, draw it again.

## v0.17.0 (2027-01-01)

Every pair of the pieces of Raku's syntax matches as Raku does, or is listed as a difference

Some grammars match differently from v0.16.0, and some are now refused, so read Upgrading, below, before taking this up.

- **Every pair of the pieces of Raku's syntax has been compared with Raku.** A new test makes grammars from
  them, in nearly forty arrangements, and from three or more at random: nearly a million and a half grammars.
  Each is matched here and in Rakudo 2025.11, on texts made from it. What differed is mended, as the entries
  below say, or, where we think Raku is wrong, is a row in
  [Differences from Raku](docs/REFERENCE.md#differences-from-raku) that says why (roadmap 2026-0072;
  [record](docs/changes/2027-0003-every-pair-of-raku-syntax.md)).
- **`x+!`, `x*!`, `x?!` and `x **! 2..5` give back,** as in Raku, even in a `token`. They take as many as they
  can, and then fewer if what follows needs some. In v0.16.0 and before, the `!` was accepted and did nothing
  in a `token`. The guide has [a recipe](docs/HOWTO.md#giving-back-in-one-place).
- **A word list in a branch of `||` goes in its own order,** as in Raku: the first of its phrases that the
  text has is the match, and not the longest. That's any branch after the first, and a list anywhere in it
  that isn't in brackets or beside a `|`, `&` or `&&`.
- **A `<@name>` in a `regex` can give back,** as in Raku. The pattern that was chosen can match less, if what
  follows needs it to.
- **A frugal repeat doesn't keep what's in it,** as in Raku, so in a `token`, `[ a || ab ]+? c` matches "abc". What's in brackets of its own there is kept: `[ [ a || ab ] ]+? c`
  doesn't match it.
- **A `token`'s list can start with an empty item,** as in Raku, so `[ a?? ]* % ',' b` matches ",b". In v0.15.0 and
  v0.16.0 it stopped at the empty item, and never looked for the separator.
- **A class calls an extension's own version of a built-in rule,** as in Raku, even if the extension is compiled
  later. With `token alpha` in the extension, `<+alpha>` in its parent is that one. It was the built-in one.
- **Counts can leave out an end,** as in `x ** ^4` and `x ** 1^..4`, and can be in hexadecimal. **`:0i`, `:1i`,
  `:i(0)` and `:i(1)`** work, as do **comments inside a line,** ``#`( … )``, and an operator before the first
  branch at any level, as in `[ & a & b ]`.
- **Spaces and letters are read as Raku reads them** in three places: after `{}`, before a `:`, and in
  `'(' ~ ab c`. Upgrading, below, has each.
- **What Raku refuses is an error here too,** where it's likely to be a slip: `<[a-z]>`, an empty branch or
  `[ ]`, a space inside a call's `<` and `>`, `"{ code }"` in a string, and a few more.
- **The reference covers all of Raku's syntax.** A new section,
  [Raku syntax that isn't here](docs/REFERENCE.md#raku-syntax-that-isnt-here), names each piece that grammar
  doesn't support, with what to write instead, and each now has an error that says the same. A test asks
  Rakudo what its syntax is, so none can be missed.

These differences were in every release before this one, but for the empty first item, which v0.11.0 to v0.14.0 had right. The record's
[Taking it up](docs/changes/2027-0003-every-pair-of-raku-syntax.md#taking-it-up) says how to find each in a program.

### Upgrading

- **Behaves differently:** a word list in a branch after a `||`, as in `[ x || @units ]` or
  `[ x || 'per ' $<u>=@units ]`, takes the phrase that was added first, where it took the longest. Look for an `@`
  anywhere after a `||`. One in brackets, or beside a `|`, `&` or `&&`, still takes the longest, so for that write
  `[ x || [ @units ] ]`.
- **Behaves differently:** `<@name>` in a `regex` can match less than the longest it could, so a `regex` may
  match where it didn't. To keep the longest, write `<@name>:`.
- **Behaves differently:** in a `token` or a `rule`, a repeat with a `!`, and what's in one with a `?`, can give
  back, so it may match where it didn't. It can also stop a match: in `token { [ a?! aa ]* aa }`, the first part
  now takes all of "aa", and the `*` keeps it. Look for `+!`, `*!`, `?!` and `**!`, and take the `!` out to keep what
  they take. For a repeat with a `?`, put a `:` after what's in it, as in `[ [ a || ab ]: ]+?`.
- **Behaves differently:** in a `rule`, a space after `{}` no longer matches spaces in the text, so `a {} b`
  still does, for the space before the `{}`, and `a{} b` doesn't. And with a name in front, a space before a
  `:`, as in `$<z>=<u> : x`, is now part of what `z` matches. Write `$<z>=<u>: x`.
- **Behaves differently:** after `<u>? %% <v>`, `v` is always a list, and is there even when it's empty. It was
  one match, or nothing. Read it as `v.0`.
- **Behaves differently:** where an extension has its own `alpha`, `digit`, `alnum`, `upper`, `lower`, `space` or
  `punct`, a class in the grammar it extends, such as `<+alpha>`, calls it. To keep the built-in one, give the
  extension's rule another name.
- **Behaves differently:** in `a ~ bc d`, the closer is only the `b`, and was "bc". Write `a ~ 'bc' d`.
- **Behaves differently:** in a `token` or a `rule`, a list whose first item matches no text, as
  `[ a?? ]* % ','` can, goes on to the separator, so it may match more than it did. For a list that has to start
  with something, make its item match something.
- **Slower:** in a `token` or a `rule`, a repeat with a `?` or a `!`, of a choice, of a call to a `regex` or of a
  `<@name>`; and in a `regex`, a repeat with a `<@name>` in it, or in a `regex` it calls, where the text doesn't match. They now try every place that each item could end, as Raku does.
  With `r` as `regex { a+ }`, `Parse` takes 29 ms to fail on 1,024 a's with `token { <r>+? c }`, and took a hundredth of a
  millisecond in v0.16.0. After a `.*?` it reaches `StepLimit` there. Where a backreference or a code assertion
  reads what the repeat captures, or a `regex` that's called has a repeat inside a repeat, as `[ a | aa ]+` is
  there, 20 a's take up to 0.3 seconds. Look for `+?`, `*?`, `??`, `**?` and the same with a `!`, after a `]` or a `>`,
  and for `<@`. Make the rule that's called a `token`, or write `[ <r>: ]+?`, `[ [ a || ab ]: ]+?` or `[ <@name>: ]+`, and
  it's as quick as it was, and matches as it did. With a `<@name>` beside an `&&`, as in `[ \w+ && <@name> ]+`, the time grows with
  the cube of the length: 48 a's take 2 ms, and about 240 reach `StepLimit`, where v0.16.0 took the square. With an `a+` there,
  it already took at least as long. Such a repeat also reaches `DepthLimit` sooner on a text that
  does match: at 83,000 items where it was 125,000.
- **Won't compile:** in a set, a range with a `-`, one with its ends the wrong way round, and one that starts or
  ends with a class, as `<[a-z]>`, `<[z..a]>` and `<[\d..z]>`. They matched a `-`, or never
  matched. Write `<[a..z]>`, or `<[a \- z]>` for the three characters.
- **Won't compile:** an empty `[ ]`, or a branch with nothing in it, as `a | `. Write `<?>` for no text. An empty branch
  after a `|` never matched, and `<?>` there does, so to keep what it did, take the branch out.
- **Won't compile:** a space inside a call or a name, as `<x = name>`, `<name >` and `$<x >=`. Take it out.
- **Won't compile:** in double quotes, a `{`, and a name with a subscript, as `"@a[0]"`. They were text, and are
  code in Raku. Put a `\` before the `{` or the `@`, or use single quotes.
- **Won't compile:** `\` before a space, outside a set, which was a space: write `' '`. In a set, as in `<[\-\ ]>`, it still is. `&b`, which was `& b`. `a ** 1 .. 2`,
  which never matched: write `1..2`. And `@list:<name>` and `$var:<name>`:
  write `[@list]:<name>` and `[$var]:<name>`.

## v0.16.0 (2027-01-01)

Names in front of a call capture as Raku's do

- **`$<z>=<q=p>` gives `z` the whole match,** as in Raku, with p's captures and its made value, such as a
  word list's canonical one. `<q=p>` calls the rule `p` and names its match `q` as well, and `$<z>=` gives
  it a third name. In v0.15.0 and before, `z` had the text only. With a quantifier, as in `$<z>=<q=p>+`,
  `z` is now a list of matches, where it was one match of all the text (roadmap 2026-0078;
  [record](docs/changes/2026-0078-a-second-name-on-a-call.md)).
- **A call that's given the same name twice makes one match of it,** as in Raku. In v0.15.0 and before,
  `<p=p>` and `$<p>=<p>` made `p` a list that held the same match twice. Where `p` is a list anyway, as in
  `<p=p>+`, it still has each match twice, as it does in Raku (roadmap 2026-0078).
- **`$<z>=<p>+ %% ','` makes `z` all of the text,** as in Raku, and so does a space before the quantifier in
  a `rule`, as in `$<z>=<p> +`. `p` still has the list of matches. In v0.15.0 and before, `z` had the list
  too. The same goes for `$<z>=( … )`, `$<z>=@list` and `$<z>=$0` in place of the call (roadmap 2026-0079;
  [record](docs/changes/2026-0079-wash-up-since-v0.15.0.md)).
- **The documents say where a space counts here and not in Raku,** which is no change to what grammar
  does. In a `rule`, `$<days>=<day>+ % ',' <hours>` matches "Mon, Tue 9-5", and in Raku it doesn't, though it
  does without the name. We think that Raku is wrong, and
  [Differences from Raku](docs/REFERENCE.md#differences-from-raku) says why (roadmap 2026-0079).

### Upgrading

- **Won't compile:** a grammar that passes `$<z>` to a rule, or puts it in a string, where `z` is a name
  in front of `<q=p>` with a quantifier, as in `$<z>=<q=p>+ {} <r($<z>)>`. `z` is a list now, and a list
  can't be passed. Put the call and its quantifier in brackets: `$<z>=[<q=p>+]`. The
  [record](docs/changes/2026-0078-a-second-name-on-a-call.md#taking-it-up) has this and the rest in full.
- **Behaves differently:** in a grammar with `$<z>=<q=p>` or `$<z>=<q=.p>`, `z` has p's captures and its
  made value. A string filled from `z` gets the canonical "year", where it got the text that was matched,
  "yr", and nothing says so. If `p` has captures, a string can't be filled from `z`, and it's an error.
  Look for `>=<` with an `=` before the next `>`, and in Go for `Named(` round `Alias(`, `AliasOnly(` or
  another `Named(`. To keep what it did, put the call in brackets: `$<z>=[<q=p>]`. In a `rule`, leave no
  space inside the brackets, as here, or `z` takes in the space after the call.
- **Behaves differently:** with a quantifier straight after it, as in `$<z>=<q=p>+`, `z` is a list, where it
  was one match. With `?`, `z` is missing if `p` didn't match, where it was an empty match. `$<z>` later in
  the grammar can then match something else, or nothing. To keep what it did, put the quantifier in the
  brackets too: `$<z>=[<q=p>+]`.
- **Behaves differently:** `<p=p>`, `$<p>=<p>`, `$<z>=<z=p>` and `$<p>=<q=p>` make one match of the name
  that's given twice, where they made a list of two. Read it as `At("p")`, where it was `At("p[0]")`. Where
  the name is a list for another reason, such as a `+`, nothing has changed.
- **Behaves differently:** `z` is one match, of all the text, where it was a list, in `$<z>=<p>+ %% ','`, and
  in a `rule` with a space before the quantifier, as in `$<z>=<p> +`. The same goes for `$<z>=( … )`,
  `$<z>=@list` and `$<z>=$0` in place of `$<z>=<p>`. Look for `$<` with `%%` later in the rule, or with a
  space before a `+`, `*`, `?` or `**`. To keep the list, put the name in brackets with what it names, and
  the quantifier straight after: `[$<z>=<p>]+ %% ','`, and, for a space before the quantifier in a `rule`,
  `[ $<z>=<p> ]+`. The spaces inside those brackets count.
- **Behaves differently:** in the same two forms with `?`, `z` was never a list, and it now has the text only.
  A string filled from `z` in `rule { $<z>=<p> ? … }` gets "yr ", with the space after it, where it got the
  canonical "year", and nothing says so. If `p` doesn't match, `z` is an empty match, where it was missing.
  To keep what it did, write `[ $<z>=<p> ]?`.
- **Behaves differently:** in the same two forms, what's in `$<z>=( … )` is captured under a number too, so the
  numbers of the `( … )` after it go up by one. Change `$0` and the like later in the grammar, as well as
  in the code that reads the match. One that now means a list can't be passed to a rule, as in `<r($0)>`,
  and the grammar won't compile. The same brackets keep the old numbers.

## v0.15.0 (2026-12-31)

A token gives something back where Raku's does, and names on brackets capture as Raku's do

- **`:!r` in brackets lets a token give something back,** as in Raku. A token keeps the first way
  that each of its parts matches, and `:!r` turns that off up to the end of its brackets. In `token
  TOP { [ :!r a+ ] a }`, what comes after the brackets can now send the token back into them, so it
  matches "aa". In v0.14.0 and before, it didn't match, and nothing said why. `&` now lets a repeat
  that takes as little as it can, such as `a+?`, take more, so `[ a+? & \w+? ] b` matches "aab". For
  this change, grammars that use neither take the same steps as before (roadmap 2026-0075;
  [record](docs/changes/2026-0075-a-token-goes-back-into-brackets.md)).
- **`$<x>=[ (a) ]` makes both its captures,** as in Raku: `$<x>`, what the brackets match, and `$0`,
  what the parentheses do. In v0.14.0 and before, it made only `$<x>`, if there was nothing else in
  the brackets, and the captures after it took the wrong numbers (roadmap 2026-0076).
- **`$<x>=[ <p> ]` names the text only,** as in Raku. `p` still has its own captures, and in v0.14.0
  and before, `x` had them as well. `$<x>=<p>`, with no brackets, gives them to both, as it did
  (roadmap 2026-0077; [record](docs/changes/2026-0077-wash-up-since-v0.14.0.md)).
- **A token can go back to the last branch of `||`,** as in Raku. A token commits to the branches
  before the last, and not to the last itself, so in `[ b || a+? ] c` the `a+?` can take more when
  the `c` isn't there yet. That matches "aac" now, and didn't in v0.14.0 and before (roadmap
  2026-0077; [record](docs/changes/2026-0077-wash-up-since-v0.14.0.md)).
- **A repeat in a token keeps each item once it has matched,** as in Raku. In v0.14.0 and before, a
  repeat that needed two items or more could go back into one that ended in something like `\w+?`,
  and have it take more so that the next could match. So `[ \w+? ] ** 2 % ','` matched "ab,c". In
  Raku, and now here, the first item is "a", which no comma follows, so it doesn't match (roadmap
  2026-0077).

### Upgrading

- **Behaves differently:** a grammar with `$<x>=[ ( … ) ]`, where the parentheses are all that's in
  the brackets, has one more numbered capture. Look for `=[` with a `(` just after it, with or
  without spaces or another `[` between them. The numbers of the `( … )` after it go up by one, in
  the grammar and in the code that reads the match, so `$0` becomes `$1`. Anything captured inside
  the parentheses moves from `x` to the new number, so `At("x.lo")` gives nothing, and it's
  `At("0.lo")` instead. To keep what it did, take the brackets away: `$<x>=( … )`.
- **Behaves differently:** a grammar with `$<x>=[ <p> ]`, where the call to `p` is all that's in the
  brackets, no longer has p's captures in `x`, or its made value, such as a word list's canonical
  one. `At("x.amount")` and `At("x.made")` give nothing. A string filled from `x` gets the text that
  was matched, "yr", where it got the canonical "year", and nothing says so. A struct filled from
  `x` is an error. Look for `=[` with a `<` just after it, with or without spaces or another `[`
  between them. Read `p` instead, as `At("p.amount")`. `CheckPath` says when a path such as
  "x.amount" or "x.made" can't be there. To keep what it did, take the brackets away: `$<x>=<p>`, or
  `$<x>=<.p>` for `$<x>=[ <.p> ]`.
- **Behaves differently:** a `token` or a `rule` with `:!r` inside brackets, or on one side of `&`,
  can match a text that it didn't, or divide a text among its captures in another way. It can also
  stop matching one, where a branch of `||` that used to fail now matches first, or a `<!before … >`
  now finds what it looks for. Look for `:!r` in your grammars, other than at the start of a rule,
  and `Ratchet(` with `false` in your Go. To keep what they did, move what's in the brackets to a
  token of its own, as `token some { :!r a+ }`, and call it with `<.some>`, as a token never goes
  back into a call to another.
- **Behaves differently:** the same goes for a `token` or a `rule` that has a `+?`, `*?` or `??` on
  one side of `&`, or in the last branch of `||`. To keep what it did, move that side, or that
  branch, to a token of its own.
- **Behaves differently:** a repeat in a `token` or a `rule` that must have two items or more can
  stop matching a text, if its item or its separator has a `+?`, `*?` or `??` in it. If it was in a
  branch of `||`, a later branch can then match instead. Look for `** 2`, or a higher number. To
  keep what it did, put the repeat in brackets with `:!r`, as `[ :!r [ \w+? ] ** 2 % ',' ]`.
- **Slower:** a part of a `token` under `:!r` in brackets can be tried in many ways before it fails,
  as in a `regex`. A frugal repeat of one is the worst: `[ :!r a+ ] **? 26` on 25 a's took 30 steps
  in v0.14.0, and now reaches `StepLimit`. Leave the `:!r` out where nothing after it needs
  something back.

## v0.14.0 (2026-12-31)

A grammar can draw its own rules as railroad diagrams

- **A grammar can draw its own rules as railroad diagrams.** A railroad diagram shows a rule
  as a track to follow from left to right, where a fork is a choice and a way back is a
  repeat, so someone who reads neither Raku nor EBNF can check what a rule allows.
  `DiagramText` draws with characters, for a terminal or a comment, and `DiagramSVG` draws a
  picture for a web page. Both draw the rules that `EBNF` prints. They keep to 80 characters
  across where they can, or to what `DiagramWidth` says, and a longer rule carries on along
  another line. The guide's [Showing a grammar to others](docs/HOWTO.md#showing-a-grammar-to-others) has one of
  each (roadmap 2026-0056; [record](docs/changes/2026-0056-railroad-diagrams.md)).
- **The race detector now runs in two ways when grammar itself is tested.** On every change,
  it runs for the tests that use several goroutines. Every Monday, and before each release,
  it runs for all of them. Until now, all of them ran with it on every change, which took up
  to 21 minutes. Nothing in the package has changed (roadmap 2026-0071;
  [record](docs/changes/2026-0071-quicker-race-tests-in-ci.md)).
- **`EBNF` shows where `:i` stops.** `:i` ignores case up to the end of its brackets, and
  `EBNF` puts it in a comment before what it covers. For `(:i a) b`, that was
  `/* :i */ "a" "b"`, as if it covered both. It's now `( /* :i */ "a" ) "b"`. Brackets are
  added wherever more follows what `:i` or `:!i` covers, and in a comment such as
  `/* <?before [ :i 'a' ] | 'b'> */`, where they'd also gone from a choice inside another.
- **`EBNF` prints names that can be read.** A rule or a word list made in Go can have any name,
  such as `job titles`, which EBNF can't have. It's now printed as one that EBNF can have, here
  `job-titles`. A name with a `[` in it, in a rule longer than a line, made `EBNF` run for ever, and no longer does.

### Upgrading

- **Behaves differently:** `EBNF` prints more brackets than it did in a grammar that uses `:i`
  or `:!i` for part of a rule, and in a comment that has a choice inside another choice or
  beside `&`. It also changes a name that EBNF can't have. If you keep its output
  to compare with, look for `EBNF(` in your code, read the difference and save the new output.
  Matching is the same.

## v0.13.2 (2026-12-31)

A long list of phrases is looked for at once too, as a short one is

Before a search, grammar works out which phrases a match must hold one of, and skips a
text that holds none of them. v0.13.1 made that check quick for up to about 300 different
words, with a table that looks for them all at once. This release extends it to longer
lists. The times below are for searching one line of a job posting, on an Apple M2.

- **Searching for a long list of phrases is quicker,** where the list has between about
  300 and 1,500 different words. A search for 1,000 job titles takes 18 percent less time
  than in v0.13.1, and a search for 1,000 places takes 65 percent less. With 500 to 800
  job titles, the old check took longer than it saved, and made a search up to 38 percent
  slower than having no check. That no longer happens (roadmap 2026-0069;
  [record](docs/changes/2026-0069-a-quick-phrase-check-for-long-lists.md)).
- **So is a search that mixes phrases whose case matters with phrases whose case
  doesn't,** such as `@w | :i 'zebra'`. It takes up to 87 percent less time.
- **So is a search for many long phrases.** With 100 sentences to look for, a line that
  holds none of them took 0.94 µs in v0.13.1, and takes 0.17 µs now.
- **The first search with a list of a few hundred job titles is quicker,** and so is the
  first search after the list changes, as that's when the table is made. With 300 titles
  it took 0.57 ms in v0.13.1, and takes 0.18 ms now. The table is also kept when something
  else changes, such as another grammar being compiled.
- **Rules in the same grammar share a table when they need the same phrases.** 300 rules
  that all use one list of 250 job titles kept 24 MB of tables in v0.13.1, and keep 0.3 MB
  now.
- **A program can use more memory, if it has many rules that need different phrases.** A
  table can now be up to 1 MB, where v0.13.1's limit was 128 KB, and only rules that need
  exactly the same phrases share one. 300 rules that each need the same 1,000 words, and
  one more word of their own, kept 11 MB in v0.13.1, and keep about 200 MB now. A rule
  keeps its table until it's next searched for after a change.

### Upgrading

- **Slower:** the first search with thousands of phrases, or with about 1,000 long ones,
  and the first search after any list or grammar changes. Some lists are too long for a
  table, and grammar now has to start building one to find that out. That can make the
  first search up to five times as long as in v0.13.1. With 5,000 places it took 1.6 ms,
  and takes 3.0 ms now. With 20,000 ids of 36 letters it took 6 ms, and takes 17 ms now.
  With 50,000 dictionary words it took 7 ms, and takes 34 ms now. This happens once for
  each rule you search for, and later searches aren't affected. To avoid paying it again,
  compile your grammars and fill your lists before you search.
- **Slower:** searching a text that holds the start of a long phrase, but not the whole
  phrase. The check now looks only for a phrase's first 32 letters, or its first 16 or 8
  if there are hundreds of long phrases, so it no longer skips such a text. The search then
  takes two to three times as long as in v0.13.1. For example, when looking for one URL,
  a line with a different URL from the same site took 0.2 µs, and takes 0.6 µs now. When
  looking for 300 made-up sentences, a line of a job posting took 1.6 µs, and takes 2.3 µs
  now.

## v0.13.1 (2026-12-31)

A text that holds none of the phrases a match needs is turned away sooner

- **A text that can't hold a match is skipped sooner,** where every match must hold one of
  several phrases, such as the phrases of a word list. grammar now looks for all of them at
  once, with a table, so checking a text for 300 phrases takes about as long as checking it
  for 4. jdc-lab's sieve, which checks the lines of job postings for 46 such sets of
  phrases, takes 8 percent less time than on v0.13.0. Each rule you search for keeps a
  table of its own: about 1 KB for 4 phrases, about 11 KB for 40, and never more than 128
  KB. A set of phrases that would need a larger table, which can happen from about 300
  different words, is looked for one phrase at a time, as before (roadmap 2026-0067;
  [record](docs/changes/2026-0067-turn-away-a-line-sooner.md)).

### Upgrading

- **Slower:** the first search for a rule, where every match must hold one of some phrases,
  as that's when its table is made. It can take half as long again as in v0.13.0, which is
  about 10 µs more with 40 phrases. After about 50 searches that find nothing, the table
  has saved more time than it took. The table is made again after any grammar is compiled,
  or any list changes. So compile your grammars before you search, and add everything to a
  list at once.
- **Slower:** searching a long text for five or fewer phrases, when it holds none of them.
  It can take up to about 70 percent longer than in v0.13.0. Searching 4,000 characters for
  `:i 'visa'` took 5.2 µs, and takes 7.7 µs now. For a single line the difference is at most
  about 30 ns. If the case of some of the phrases matters and the case of others doesn't,
  it can take twice as long.

## v0.13.0 (2026-12-31)

Lookbehinds that stop where they look back from, and find any way to match there

- **A lookbehind stops at the place it looks back from,** as Raku's does. A word
  list, a `token`, an alternation or a repeat in one could run past it, where
  the text went on to match more, and then didn't match. With "per" and "per
  annum" in a list, `<?after @unit>` is now true after the "per" of "per annum",
  where `<!after @unit>` let through what it should stop. A `Re` stops there
  too, while its own `\b` and `(?=…)` still see past it (roadmap 2026-0057;
  [record](docs/changes/2026-0057-a-lookbehind-that-stops-at-its-place.md)).
- **A lookbehind finds any way its pattern can end there,** in a `token` as in a
  `regex`. `<?after a+ ab>` is true after "aaab", as in Raku, where the `a+` kept
  every "a" and it never matched. A word list, a pattern list or a `Re` written
  in one finds any of its matches too, not only its longest or its first, so
  `<?after @unit ' annum'>` and ``After(Re(`per|per annum`))`` are both true
  after "per annum". It finds some that Raku misses, such as `<?after a a+>`
  after "aa", so that `<!after …>` stops what it says it does. A lookahead in one,
  and a rule that it calls, still match as they do anywhere else, so in a `token`
  each piece keeps its first match: [Looking
  behind](docs/REFERENCE.md#looking-behind) has why (roadmap 2026-0057).
- **An alternation reads a backreference or a variable in a branch as Raku does.**
  With `[ [ $<q>=<['"]> $<q> ] ** 0..3 b | c ]`, "b" didn't match, though it does in
  Raku: the branch was left out unless the text had one of the repeat. And
  `[ [ a $v ]? {} . . | \w \w ]` took the first branch, where Raku takes the
  second. `$<a>=[<alpha>]` is read as Raku reads it too, so that what follows it
  counts. The first is in every release since v0.9.0, and the second since v0.8.0
  (wash-up 2026-0066;
  [record](docs/changes/2026-0066-wash-up-since-v0.12.0.md)).
- **A branch that starts with a repeat that can be left out is tried without it,**
  where the repeat has a maximum and a space, a lookahead or a `{}` in it, as in
  `rule { [ x | [ about ] ** 0..2 \d+ ] }`. That didn't match "5" in any release
  since v0.9.0. Rakudo 2025.11 stops with an error on it (wash-up 2026-0066).
- **`FromEBNF` writes a grammar that compiles where a link is repeated,** as in
  `a ::= "b" [http://…]?`. It wrote `<!>?`, which can't be repeated (wash-up
  2026-0066).
- **A lookbehind with no longest length can take a sixth of the time,** as it's
  not tried where the character just before can't be its last.

### Upgrading

- **Behaves differently:** `<?after …>` or `<!after …>`, or `After` or
  `NotAfter` in Go, with a word list, a rule, an alternation, a `Re`, or a repeat
  such as the `\d+` of `'£' \d+` in it. It can be true, or for `<!after …>`
  false, part of the way through what its pattern would match:
  `<?after '£' \d+>` in a `token` is true after the "£1" of "£123", where it was
  true only after the whole. To ask for the end of it, say what mustn't follow,
  as `<?after '£' \d+ <!before \d> >`, which does the same on either version. Now
  and then it goes the other way, for a `token` or a `rule` that's called: a branch
  or an optional piece that used to run past the place, and fail, stops there and
  matches, and the lookbehind isn't true where the rule itself ends, or a `<!after …>`
  is. [Looking behind](docs/REFERENCE.md#looking-behind) has an example.
- **Behaves differently:** a lookbehind with a repeat, an optional piece, a word
  list, a pattern list or a `||` beside something else, as in `<!after \w+ \d>`,
  which never stopped anything and now does, or with a `Re` that can match in
  more than one way, even alone. To have each piece keep its match as before,
  start it with `:r`, as `<!after :r \w+ \d>`, or write `After(Ratchet(…, true))`
  in Go. For one piece, end it with a `:`, as `<!after \w+: \d>`.
- **Behaves differently:** a lookbehind with a `Re` that repeats a repeat, as
  `(?:\w+ ?)+` does, beside other pieces. It can take so many ways to fail that it
  runs past `scalar.RegexTimeout`, which panics, where it kept its first match.
  Write `(?>(?:\w+ ?)+)`, which gives nothing back.
- **Behaves differently:** an alternation with a branch that has a backreference, a
  variable or a `$<name>=[<alpha>]` in it, or that starts with a repeat with a
  maximum, such as `[ … ] ** 0..3`, and has a lookahead, a `{}` or, in a `rule`, a
  space in the repeat. The branch can now be tried where it was left out, or before
  or after another that it wasn't. So the alternation can match where it didn't,
  or match more and leave what follows it with nothing. To choose the order, write
  `||`.
- **Slower:** a lookbehind that has any of those pieces and mostly fails, as it
  tries every way first. At every place in a posting, `<!after @h \s*>` took twice
  as long, `<?after '(' \w+ [ \s \w+ ]*>` four and a half times and the slowest
  measured ten, and one that was near `StepLimit` or `DepthLimit` can reach it:
  `<?after x [ \w+ ' '? ]*>` now reaches it 90,000 characters after the "x", where it
  matched. Starting it with `:r` brings back what it did, and most of the speed.
  For a `Re` and then a class or a rule, put what follows into the regex, as
  ``After(Re(`[^.]*\d\s`))``.

## v0.12.0 (2026-12-30)

Grammars declared native, native matches read by path, and native calls that say why

- **A grammar can be declared native,** by ending its declaration with
  `Native()`. Its `Parse`, `Find` and the rest then give native matches, without
  saying so at every call. A call that wants a particular kind can say so on
  either kind of grammar: `ParseScalar` and eight others join `ParseNative` and
  the rest. `To` and `ToAll` take either kind of match, and a grammar that isn't
  declared native gives scalar data, as before. The guide has [what to look
  for](docs/HOWTO.md#declaring-a-grammar-native) when you declare one that's in
  use (roadmap 2026-0061;
  [record](docs/changes/2026-0061-a-grammar-says-which-match-it-gives.md)).
- **A native match can be read by path.** `At` takes the paths that it takes on
  what `Parse` gives, such as `m.At("max.amount.~")`, and gives the same scalar
  data, made only for what the path ends at. `TextOr` is a native match's text,
  or a default if there's none. Parsing pay and reading four pieces by path
  takes less than half the time it does with `Parse` (roadmap 2026-0062;
  [record](docs/changes/2026-0062-a-native-match-read-by-path.md)).
- **Native calls that say why.** `ParseErrNative`, `SubparseErrNative`,
  `FindErrNative` and `FindAllErrNative` give the same errors as `ParseErr` and
  the rest, with a native match when there is one, which for a line of pay takes
  about a quarter of the time. `SplitNative` gives `Split`'s pieces as strings.
  Until now a program that wanted a reason had to go back to the scalar calls
  (roadmap 2026-0063;
  [record](docs/changes/2026-0063-native-calls-that-say-why.md)).
- Docs: what a scalar action writes to the match it's given is in what `Parse`
  gives, and has never been in a native match. `Actions` and the
  [reference](docs/REFERENCE.md#native-matches) now say so.
- Docs: grammar and Participle were measured again. Pay takes what it did, and a
  query language up to 8 percent longer than in v0.10.2, since v0.11.0, so
  Participle with its generated lexer is now ahead there by up to a fifth
  ([guide](docs/HOWTO.md#what-the-query-shows)).
- Docs: a [design page](docs/DESIGN.md) has grammar's parts, a diagram of what
  depends on what, and what's been decided and why, including where grammar
  doesn't follow Rakudo. A test writes the diagram from the code, and fails when
  anything on the page is no longer so (roadmap 2026-0059;
  [record](docs/changes/2026-0059-a-design-page-that-cant-go-out-of-date.md)).
- Docs: the design page draws [a parse](docs/DESIGN.md#how-a-parse-goes), from
  one that a test watches, and [the main concepts](docs/DESIGN.md#the-main-concepts),
  from their Go types (roadmap 2026-0060;
  [record](docs/changes/2026-0060-a-parse-and-the-main-concepts-drawn.md)).
- Docs: the roadmap is now
  [docs/changes/ROADMAP.md](docs/changes/ROADMAP.md), beside the change records,
  and its items go by priority, in High, Medium and Low lanes, rather than in
  Next and Later. A test, `TestRoadmap`, holds it to the rules.

### Upgrading

- **Won't compile:** `To` and `ToAll` where Go can't tell which kind of match
  they're for. Look for a bare `nil`, as in `To[Pay](nil)`, and for one that's
  kept without being called, as in `read := grammar.To[Pay]`. Write
  `To[Pay]((*scalar.SV)(nil))`, and `grammar.To[Pay, *scalar.SV]`, or
  `ToAll[Pay, *scalar.AV]`. A call with a match needs nothing, nor
  does one given to a function, as in `apply(grammar.To[Pay])`. One kept
  in a variable whose type is written out compiles as it is, but staticcheck
  0.8.2 crashes on it, so write the whole of it there too.
- **Behaves differently:** `Get` and `All` on a native match, given `"~"`,
  `"from"`, `"to"` or `"made"`, now panic. They gave no match, as no capture can
  be called any of those, so code that has one never read what it meant to. Look
  for `Get("made")` and the like on what `ParseNative` and the other native calls
  give, and on what a native action or assertion is given: write `Made()`,
  `Text()`, `From()` or `To()` instead, or read it by path, as in
  `m.At("made")`. On what `Parse` gives, nothing has changed.

## v0.11.0 (2026-12-29)

Grammars to and from EBNF, every way of matching, and repeats that follow Raku

- **`FindAll` can find every way of matching,** not only the first from each
  place, with the option `Exhaustive`, as Raku's `:ex` does: with
  `regex { a+ }`, "aaa" gives "aaa", "aa" and "a" from the start, then "aa"
  and "a", then "a". `FindAllNative` and `FindAllErr` take it too. There can
  be a great many, and each is kept, so each counts towards `StepLimit` by its
  size (roadmap 2026-0054;
  [record](docs/changes/2026-0054-every-way-a-pattern-can-match.md)).
- **A character can be written by its number,** `\x41` or `\x[41]`, in a rule
  and in a set, such as `<[\x[2010]..\x[2015]]>`, as in Raku. It was an error
  outside double quotes.
- **`FromEBNF` writes a grammar's source from rules in EBNF,** as the W3C's
  specifications write them, for someone who knows EBNF and not grammar. It's
  a place to start, to edit: rules copied from XML's specification become a
  grammar that compiles, with a comment wherever something changed or
  couldn't be carried over (roadmap 2026-0055;
  [record](docs/changes/2026-0055-start-a-grammar-from-ebnf.md)).
- **`EBNF` prints a grammar's rules in EBNF,** the notation of the W3C's
  specifications, to show to someone who doesn't read Raku, or to give to a
  tool that draws railroad diagrams. What EBNF can't say, such as a lookbehind
  or a backreference, is in a comment, so nothing is left out without a word
  (roadmap 2026-0053;
  [record](docs/changes/2026-0053-print-a-grammar-as-ebnf.md)).
- **A repeat with a separator, in a `rule`, takes the spaces after it,** as
  in Raku. `rule { <skill>+ % ',' }` didn't match "Go, Raku " whole, nor
  `<skill>+ % ',' ';'` "Go, Raku ;", as the space before the `%` was
  ignored. **A grammar can match more text:** in a search, the match now ends
  after the spaces. Without a space before the `%`, as in `<skill>+% ','`, it
  doesn't take them, as in Raku.
- **A limited repeat keeps an empty match,** as in Raku. Where `a` can match
  no text, `<a>?` on "" now gives an `a` that's empty, where it gave none, and
  so do `<a> ** 0..2`, `(b*)?` and the first of `<a>* % ','`. **A capture can
  be there that wasn't:** it's defined, so an `Or` after it does nothing.
  `<a>*` and `<a>+` still stop at an empty match, where Raku loops for ever.
- **Which texts such a repeat matches can change,** both ways, as in Raku.
  **Some match that didn't:** an empty item can have a separator after it, so
  `<b> ** 0..3 % ','`, with `b` as `b?`, matches ",b", and
  `[ [ b ] ** 0..40 ] ** 0..5 % <a>`, with `a` as `a*`, matches "a". **A few no
  longer do:** `token { [ \w?? ]? }` doesn't match "a", as the empty match it
  prefers is kept, and a token doesn't go back for another.
- **How long such a repeat takes to fail has changed.** Its empty matches are
  counted, not each tried, and it remembers where it failed. Most with a limit
  fail sooner than in v0.10.2: `<w> ** 0..20 '!'`, with `w` as `\w* \W?`, takes
  under 4 thousand steps on "Go, Raku and Perl, please", where it took 3
  million. **Three kinds are slower,** and can reach `StepLimit` where they
  didn't: a repeat whose captures a backreference or a code assertion could
  read, some repeats inside another, and `%%` after an item that can be empty,
  inside a repeat, as in `[ [ a? %% a ]+ ]+`. [The
  reference](docs/REFERENCE.md#engineering) has the numbers, and what to write
  instead ([record](docs/changes/2026-0058-wash-up-since-v0.10.2.md)).
- **Three things about repeats now follow Raku:**
  - `a* %% ','` matches a separator alone, as do `a? %% ','` and
    `a ** 0..3 %% ','`. **A grammar can match more text.**
  - A count's captures are a list, however few it allows. **`<a> ** 0..1` and
    `<a> ** 1` now give a list,** where they gave one capture, as `<a>?` still
    does. So does `Repeat(n, 0, 1)`, where `Opt(n)` doesn't.
  - A frugal count is written `a **? 0..2`, and a possessive one `a **: 0..2`.
    **`a ** 0..2?` is an error,** as in Raku, which gives the new spelling.
- **A lookbehind misses nothing after one item:** `<?after x a? %% [ ','+ ]>`
  took the separator for no wider than the item, so it could fail to look back
  far enough.
- **`ExactAcronyms` no longer lets spacing be left out.** With `FoldCase`, or
  under `:i`, a list with it matched as if it had `JoinedSpacing` too, so
  "on call" matched "oncall", and `Canonical` said the same. It has done since
  v0.1.0. **A list can match less text:** give it `JoinedSpacing` if you want
  that. `Find` could also miss such a match that `Parse` made.
- **With both, `Canonical` knows an acronym run into a word,** as "NHSTrust" for
  "NHS trust", which the list matched without a canonical value.
- **A `#` comment ends wherever Raku says a line does,** at a carriage return, a
  vertical tab, a form feed, or Unicode's own line endings, as well as at a new
  line. What came after one of those was taken as more of the comment, without
  a word.
- **`$0` or `$<x>` after a repeated capture matches as Raku's does:** the last
  match and those before it with nothing between them, not the last alone.
  **A grammar can match different text:** `<x>+ '-' $<x>` now matches "ab-ab",
  and no longer "ab-b". `<x>+ % ',' '-' $<x>` still matches "a,b-b", as the
  commas come between, and a backreference to a capture made once is as it was.
- **Four differences from Rakudo 2025.11 are listed,** where it does something
  that grammar doesn't copy: `a*? % ','` doesn't match "a" there, and matches
  ",a"; a frugal count can take more than its maximum; `<[b] + [\W]>` matches
  neither "b" nor "!"; and `:i <[ß]>` doesn't match "ß". Most look unintended,
  and [the reference](docs/REFERENCE.md#differences-from-raku) shows how to
  see each.
- **Two more differences from Raku are listed,** which were there all along:
  - **A lookbehind can miss what's just before it,** where the text goes on to
    match more. With "per" and "per annum" in a list, `<?after @unit>` isn't true
    after the "per" of "per annum", so `<!after @unit>` is (roadmap 2026-0057
    would close it).
  - `[ a+ ]: ab` doesn't match "aab", as a `:` after a bracket keeps what the
    bracket matched, as Raku's design says. Rakudo can still go back into it.

### Upgrading

- **Won't compile:** a frugal count written `a ** 0..2?`. Write `a **? 0..2`.
- **Behaves differently:** a capture counted with `**` is a list, even with a
  maximum of 1, so `m.At("a.~")` on `<a> ** 0..1` finds nothing. Write `<a>?`,
  or in Go `Opt(n)` for `Repeat(n, 0, 1)`, for a single one.
- **Behaves differently:** `<a>?`, or another limited repeat, of a rule that can
  match nothing. Its capture is there, and empty, where there was none, so
  `Defined` is true. Have the rule match something, as `a+` for `a*`, to keep
  it out. A frugal item in a token, as `[ \w?? ]?`, can stop matching: write
  `[ \w? ]?`.
- **Behaves differently:** in a `rule`, `<s>+ % ','`, with a space before the
  `%`, takes the spaces after the list. To leave them, take out that space:
  `<s>+% ','`.
- **Behaves differently:** `a* %% ','`, and any `%%` whose repeat may have no
  items, matches a separator alone. To refuse it, write `[ a+ %% ',' ]?`.
- **Behaves differently:** a backreference to a repeated capture, as in
  `<x>+ '-' $<x>`, matches all of them, not the last. For the last alone,
  capture it by itself: `regex { <x>* <last=x> '-' $<last> }`.
- **Behaves differently:** a list with `ExactAcronyms` and `FoldCase` no longer
  matches "oncall" for "on call". Add `JoinedSpacing()` if you relied on it.
- **Behaves differently:** a `#` comment ends at any line ending, a lone
  carriage return included, so what follows it is now part of the grammar.
- **Slower:** some repeats of an item that can match nothing, on a text that
  fails, and they can reach `StepLimit`: one whose captures a backreference or
  a code assertion reads, one inside another, and one with `%%` inside another
  repeat. Have the item match something.

## v0.10.2 (2026-12-28)

Searching is quicker where a match can start in few places

- **`Find`, `FindAll` and `Split` are quicker where a match can start in few
  places,** as they now go straight to the next one instead of asking at each
  character. Finding pay in a 4 KB posting takes 36% less time, or 44% less
  as a native match filling a struct, and 47% less for a grammar that's one
  `Re`. A grammar that can start almost anywhere gains little. What's found is
  the same (roadmap 2026-0051;
  [record](docs/changes/2026-0051-a-search-skips-to-its-next-start.md)).
- **The guide compares grammar with Participle on a query language too,** the
  kind of text Participle is for, and both comparisons now measure Participle
  with its experimental generated lexer. That corrects a claim: a native
  match parses pay about 1.4 times as fast as Participle at its quickest, not
  more than twice. Finding pay took four times as long, not twice, and with
  the quicker search takes a little over twice.
  On the query, Participle at its quickest is ahead by a little (roadmap
  2026-0050;
  [record](docs/changes/2026-0050-structured-parsing-against-participle.md)).
- **The guide warns of three traps where it teaches what they concern:** a
  bare word after `%`, `<in=value>` capturing under `value` as well, and the
  names `from`, `to` and `made` (roadmap 2026-0050).

### Upgrading

Nothing to do.

## v0.10.1 (2026-12-28)

Parsing leaves an action's own data alone, and reading in an action adds nothing to the match

- **An action that reads a capture that isn't there no longer adds it to
  the match.** With pay of "£1", an action that read `m.At("max.num.~")`
  left the result saying there was a `max`, in its JSON too. The reference
  has always said that reading never changes a match, as in Raku, and now it
  doesn't in an action either (roadmap 2026-0049;
  [record](docs/changes/2026-0049-parsing-leaves-an-actions-data-alone.md)).
- **Parsing no longer writes to the scalar data an action returns.** `Parse`
  and the others turned autovivification off in it, so a table an action
  kept was changed, and was a data race when goroutines shared it; and one
  action's read under another's `made` could add keys to it. A match has its
  own copy now, so a change to `made` doesn't reach the action's data. It
  costs 2% of a small parse for a scalar hash, and 6% for hashes inside one.
  A table of 1,000 keys took 37 µs a parse, not 14: make it read-only once,
  with `Autovivify(false).Lock()`, and it's shared, not copied, at 4.9 µs.
  A Go map of 1,000 keys, which is made into scalar data at each parse, took
  77 µs, not 57. Everything else is as quick as it was (roadmap 2026-0049).
- **`Match` has `Chunks`,** the captures of a native match with the text
  between them, as the function `Chunks` gives for a scalar one.
- grammar needs scalar v0.6.8, for its `Quieted`.

### Upgrading

- **Behaves differently:** a match has its own copy of the scalar data an
  action returns, so changing `made` in one no longer changes the action's own.
  Keep a reference to the action's data if you mean to change it.
- **Behaves differently:** reading a missing capture in an action adds nothing
  to the match, so its JSON can lose empty keys it had.
- **Slower:** an action that returns a large scalar table at each parse, as it's
  copied. Make the table read-only once, with `Autovivify(false).Lock()`, and
  it's shared.

## v0.10.0 (2026-12-28)

Matches as plain Go values, and structs from them, in about a quarter of the time

- **Structs from native matches.** `ToNative` and `ToAllNative` fill a
  struct, or any other type, from a `Match` as `To` and `ToAll` do from
  scalar data, with the same values and errors, in about an eighth of the
  time. A type with an `UnmarshalText` method is given the match's text
  even where the match has captures, which `To` refuses, so a type that
  reads "£45k" itself needs no action, and a `Match` field keeps the
  capture. Parsing pay into a struct takes
  2.3 µs that way, against 8.4 with `Parse` and `To`, and Participle's 5.6
  (roadmap 2026-0046;
  [record](docs/changes/2026-0046-structs-from-a-native-match.md)).
- **Native code assertions.** `AssertionNative` and `AssertionWithNative`
  make a check whose function is given a `Match`, so nothing is built for
  it, and `AssertNative` and the three beside it do in a grammar built in
  Go. A search whose check is reached at every figure took 0.32 ms, against
  0.69 with `Assertion` naming what it reads, and jdc-lab's reading of
  facts was about a tenth quicker with its two checks made native. Either
  kind works with any call and any actions (roadmap 2026-0048;
  [record](docs/changes/2026-0048-native-code-assertions.md)).
- **Native matches, much quicker to get.** `ParseNative`, `SubparseNative`,
  `FindNative` and `FindAllNative` give the same matches as `Parse` and the
  rest, as a `Match`: plain Go values, read with `Get`, `All`, `Caps`,
  `Text`, `From`, `To` and `Made`, and turned into scalar data by `Scalar`
  only when you ask. In other data, such as JSON, one is its text.
  `Actions` takes native actions too, `func(grammar.Match) any`, and either
  kind works with any call. Parsing pay into a struct, filled by hand, takes
  2.0 µs that way, against 8.4 with `Parse` and `To`, and Participle's 5.5.
  `Parse` and the others give what they did (roadmap 2026-0045;
  [record](docs/changes/2026-0045-native-matches-and-actions.md)).
- **`ParseErr` and `SubparseErr` are as quick as `Parse` when the text
  matches,** about twice as quick as they were: parsing pay took 5.1 µs,
  not 9.7, and 85 allocations, not 223. They track failures only once
  there is one, by matching the text again, so a text that doesn't match
  takes about a fifth longer, and one that reaches `StepLimit` about half
  as long again. A code assertion's function may be called again at the
  same place, and so may an action whose value it reads. The matches and errors are the same, but for one: where `Parse`
  matches a text without trying a branch that would reach `StepLimit` or
  `DepthLimit`, `ParseErr` tried it and gave the limit's error, and now
  gives the match (roadmap 2026-0047;
  [record](docs/changes/2026-0047-parseerr-tracks-lazily.md)).
- **`Actions` panics if it's given a map of another type,** such as a
  `map[string]any`, saying what it takes. It ran no actions, without a word,
  so every value came back as plain text. A map type with a name of its own,
  which was ignored too, works (found in the wash-up).

### Upgrading

- **Behaves differently:** `Actions` panics if it's given a map of the wrong
  type, such as `map[string]any`, whose actions never ran. Give it a
  `map[string]func(*scalar.SV) any`.
- **Behaves differently:** `ParseErr` can call a code assertion's function twice
  at the same place when a text fails. One that counts its calls, or changes
  something, will show it.
- **Behaves differently:** `ParseErr` can give a match where it gave a limit's
  error, as `Parse` does.
- **Slower:** `ParseErr` on a text that doesn't match, by about a fifth.

## v0.9.0 (2026-12-28)

Alternations try their branches in Raku's order, and word lists match other forms

- **`|` and protos try their branches in Raku's order,** by longest
  declarative prefix, and take the first that matches, where they took the
  one whose match was longest. **A grammar can match differently:** where a
  branch goes on past something that ends its prefix, such as a lookahead,
  `<ws>` or `{}`, as `[ a {} bcd | ab ]` does, which takes "ab" from "abcd"
  now. And of two branches that match as much, one that starts with a
  longer literal wins, so `[ \w+ | pay ]` takes `pay`. **Look first at
  phrases in a `rule`,** as a space ends the prefix too: of
  `[ sales assistant | sales assistant manager ]`, the first always wins
  now. Quote the phrases, or put the longer first. The guide's [Longest or
  first](docs/HOWTO.md#longest-or-first) and the reference say when the
  order matters. `Trace` shows only the branches tried (roadmap 2026-0020
  and 2026-0022;
  [record](docs/changes/2026-0020-each-branchs-declarative-prefix.md)).
- **Long alternations and protos are faster,** as an automaton finds the
  order, and only the branch that matches is matched: 20 words that start
  alike are found 2.4 times as fast, and 100, nearly 8 times. Alternations
  inside one another in a `regex` no longer double the work at each level
  (roadmap 2026-0021;
  [record](docs/changes/2026-0020-each-branchs-declarative-prefix.md)).
- **Word lists can match other forms of their phrases:** `Forms` takes a
  function that gives them, so "visiting clients" is found, and means
  "visit clients", with only the latter in the list. The rules are the
  function's, so they can be for any language. The guide's [Other forms of a
  phrase](docs/HOWTO.md#other-forms-of-a-phrase) has one to start from
  (roadmap 2026-0011;
  [record](docs/changes/2026-0011-forms-of-a-word.md)).
- **A `regex` that a proto chose can match another way,** as in Raku, when
  what follows fails and the caller is a `regex` too. It kept its first
  match, so a grammar that matches in Raku could fail here.
- **A search with a short lookbehind can take a third less time,** as it
  looked up what it knew of the lookbehind at every position.
- **Another difference from Raku is listed,** which was there all along:
  Rakudo lets a repeat with a space after it in a `rule` give back what it
  matched. The guide's [Where grammar
  differs](docs/HOWTO.md#where-grammar-differs) now has the differences
  that can make a grammar match differently, and how to write one that runs
  the same in both.

### Upgrading

- **Behaves differently:** `|` takes the first branch that matches in Raku's
  order, not the longest match. Look first for phrases in a `rule`:
  `[ sales assistant | sales assistant manager ]` finds only "sales assistant"
  in "sales assistant manager". Quote each phrase, or put the longer first.
  Look too for branches with a lookahead, `<ws>` or `{}` inside.
- **Behaves differently:** a `regex` that a proto chose can match another way
  when what follows fails, so a grammar can match a text it didn't.

## v0.8.0 (2026-12-27)

Rules can take arguments and declare variables, as in Raku

- **A rule can take arguments,** as in Raku: `token field($label, $sep =
  ':') { … }`, called as `<field('Salary')>`. One rule then does for every
  labelled field, or a list nested by its indentation. A capture can be
  passed, after a `{}`, as Raku needs. `Args` gives them to the rule a
  match starts at, `AssertionWith` to a code assertion's function, and
  `Params`, `Var`, `CallWith`, `SilentWith`, `AssertWith` and
  `AssertNotWith` do the same for a grammar built in Go (roadmap
  2026-0043; [record](docs/changes/2026-0043-rule-parameters.md)).
- **A rule can declare variables,** as in Raku: `:my $sep = ', ';`, and
  dynamic ones, `:my $*CUR = '£';`, which every rule it calls can use too,
  the variants of a proto included. `With("CUR", "£")` gives a grammar one
  from Go, a parameter can be dynamic, and `My` declares one in a grammar
  built in Go. Using one that isn't there is a `*VariableError`, which
  `ParseErr` and the like return, and `Parse` and the others panic with.
  `~$<q>` passes a capture's text, or an empty string. Unlike Raku's, a
  `:my` in a branch that fails is undone, so a grammar from Raku that relies
  on what one left [matches differently](docs/REFERENCE.md#variables)
  (roadmap 2026-0044;
  [record](docs/changes/2026-0044-dynamic-variables.md)).
- **A `$` before a name is a variable,** as in Raku, in a rule and in
  double quotes. This can stop a grammar compiling: `"$k"`, `"$*k"` and
  `"$5"` were text, and need `"\$k"` or single quotes now. `token TOP { $c }`, which
  could never match, is an error too.
- In double quotes, a `\` before punctuation gives the punctuation, as in
  Raku: `"\$"` was `\$`.
- In double quotes, `\r`, `\x41`, `\x[41, 42]`, `\0`, `\a`, `\b`, `\e` and
  `\f` are the characters they are in Raku. They were a backslash and a
  letter, so `"\r\n"` never matched a Windows line ending, and nothing said
  why. Any other letter after a `\` is an error, as in Raku: this can stop
  a grammar compiling, where `"\d"` needs to be `"\\d"` or in single quotes.
- `$<k>=$<q>+` and `$<k>=$0+` capture each match under `k`, as Raku does.
  They captured the whole run once.

### Upgrading

- **Won't compile:** a `$` before a name in double quotes, as in `"$k"`, which
  was text. Write `"\$k"`, or `'$k'`.
- **Won't compile:** a `\` before most letters in double quotes, as in `"\d"`.
  Write `"\\d"`, or `'\d'`.
- **Behaves differently:** `"\r"`, `"\x41"`, `"\0"`, `"\a"`, `"\b"`, `"\e"`,
  `"\f"` and `"\$"`, in double quotes, are the characters Raku has, not a
  backslash and what follows. For those, use single quotes.
- **Behaves differently:** `$<k>=$<q>+` gives a list, one for each. For the whole
  run as one, write `$<k>=[ $<q>+ ]`.

## v0.7.0 (2026-12-27)

Lines end where Raku's do, and character classes can use your own rules

- **Lines end where Raku's do,** for `\n`, `\N`, `^^` and `$$`: at `\r\n`,
  taken whole, at a lone `\r`, and at the rarer endings such as U+2028.
  So text with Windows line endings now works: `$$` matches before
  `\r\n`, and `\N+` stops there. This can change what an existing grammar
  matches: `\n` takes more than it did, and `$$` no longer matches at the
  end of a text whose last character is a line ending, as in Raku (roadmap
  2026-0041; [record](docs/changes/2026-0041-line-endings-as-raku-has-them.md)).
- **A character class can use your own rules,** as `<+vowel +[0..9]>` and
  `<[a..z] - vowel>` do, as in Raku. They were an error. A grammar with its
  own `alpha` has it used in `<+alpha>` too, where the built-in one was
  (roadmap 2026-0042;
  [record](docs/changes/2026-0042-rules-in-character-classes.md)).
- `FindErr` and `FindAllErr` say which rule was matching, and where, when
  they reach `StepLimit` or `DepthLimit`, as `ParseErr` does.
- `ParseErr`, and the others that say why, report a space that's missing.
  For "upto 5", `rule TOP { up to <n> }` gives "line 1, column 3: expected
  space", where it gave "line 1, column 1: expected something else".
- The error for a rule with more than one capture called `from`, `to` or
  `made` names the same one every time. Which it named changed from run
  to run.
- `Find` and `FindAll` allocate nothing for a text that can't hold a match,
  if you only ask whether there is one, whichever options you give. Text
  that isn't ASCII is turned away early too. Searching lines of prose for a
  list's phrases takes 12% less time (roadmap 2026-0027;
  [record](docs/changes/2026-0027-a-rejected-search-allocates-nothing.md)).
- Docs: every code block in the reference is now tested: an example that
  runs, shown with its output and whole program, or a link to the how-to's
  recipe. Each row of "Differences from Raku" is run in both languages,
  but three that can't be run in Raku, which say why. What grammar only
  adds to Raku has a list of its own, "Additions to Raku". The reference
  named two examples that had gone, and now links to recipes instead
  (roadmap 2026-0039; [record](docs/changes/2026-0039-the-reference-as-the-map.md)).
- Docs: the reference's "Writing a grammar" is rewritten, each part
  opening with what it's for, its long table split by what the pieces
  do, and each linked to the how-to's recipes (roadmap 2026-0040).
- Docs: the reference's "Word lists" and "Pattern lists" are rewritten
  too, with tested examples of when a rule gets a list's canonical value
  and of what each option changes. It no longer says that
  `JoinedSpacing` costs nothing measurable: finding a phrase in a
  sentence takes about 11% longer with it (roadmap 2026-0040).
- Docs: the reference's "Roles" and "The match" are rewritten, with tested
  examples of what a match holds, how parents that share a parent are
  looked up, and accented letters. "Differences from Raku" lists one more
  that was missing: a capture can't be called `from`, `to` or `made`
  (roadmap 2026-0040).
- Docs: the reference's "Parsing" is rewritten, with the options in a
  table. "Speed" says what makes a grammar fast or slow, with figures
  measured again; how each speed-up was made has moved to
  [MAINTAINING.md](docs/MAINTAINING.md#how-the-matcher-is-fast) (roadmap
  2026-0040).
- Docs: the reference's "Errors" is rewritten, with tested examples of a
  bracket that's never closed, which attempt a search reports and common
  mistakes in grammars. It no longer says that a failed lookaround isn't
  reported, or that the default `StepLimit` is about a second's work:
  it's about half that (roadmap 2026-0040).
- Docs: the rest of the reference is rewritten: each row of "What you
  might assume" is now checked in Raku as well as here, "Testing against
  Raku" says which test runs what, and the gaps keep speed in a table of
  its own (roadmap 2026-0040;
  [record](docs/changes/2026-0039-the-reference-as-the-map.md)).

### Upgrading

- **Behaves differently:** on text with Windows line endings, `\n` takes `\r\n`
  whole, and `\N+` and `$$` stop before it, where they left the `\r` in the
  match. Take out code that trimmed it.
- **Behaves differently:** `$$` no longer matches after a line ending that ends
  the text. Write `[ $$ | $ ]` for both.
- **Behaves differently:** `<+alpha>` uses the grammar's own `alpha`, if it has
  one, rather than the built-in. Rename yours to keep the built-in.
- **Behaves differently:** `ParseErr`'s messages, where a space is missing: they
  say so, at the place it's missing from.

## v0.6.1 (2026-12-13)

The how-to shows Go's `Longest()` beside a grammar's `|`; no code changed

- The how-to's "The longest alternative" shows Go's `Longest()` beside
  a grammar's `|`, and says why they differ: `Longest()` switches the
  whole regex, where a grammar chooses at each alternation.

## v0.6.0 (2026-12-13)

The how-to becomes the one guide, every example in it tested, and a rule must end its line, as in Raku

- **Changed:** a rule, proto, grammar or role must end its line, or be
  followed by `;` or `}`, as in Raku: `token a { x } token b { y }` on
  one line was accepted and is now a compile error, "put a new line or ;
  after the } that ends rule a". Raku refuses it, so a grammar written
  that way wouldn't run there. Add a `;` or a new line.
  `TestLayoutsMatchRaku` checks grammar takes and refuses the same
  layouts as Raku.
- A `#` inside a character class is the character, as in Raku, rather
  than the start of a comment: `<[+#]>` matches a plus or a hash, where
  it was an error ("unterminated character class"), and `<[ a # b ]>`
  matches a, b or a hash, where it matched only a. A grammar for skills
  couldn't match "C#". Found writing the guide's recipes.
- Docs: the how-to has "Building blocks", nineteen recipes that show
  each piece of the grammar syntax on a job a regex does badly, from `|`
  taking the longest alternative to code assertions. Each runs as a
  test, and its grammars run in Raku too, by `TestRecipesMatchRaku`,
  but for one word list that goes beyond Raku. They replace the old
  "Checks only code can make" recipe. "Getting values out" follows,
  five recipes for reading a match with `At` and `Or`, actions as
  methods, `Values`, `To` and `ToAll` into structs, and `Caps` and
  `Chunks` for captures in order (roadmap 2026-0034;
  [record](docs/changes/2026-0033-a-tested-tour.md)). "Real postings"
  follows, seven recipes for job titles, checking a word list, rates
  from a synonym store, working hours with a proto, sections, and rules
  shared between grammars with roles and `is`. They replace three of
  the old hand-checked recipes, and with them the guide shows every
  piece of the grammar syntax. "When a grammar
  won't match" and "Grammars built in Go" follow, replacing the last of
  the old recipes: `ParseErr`, `FindErr`, `CheckPath` and `Trace` on the
  tour's pay grammar, then grammars built with `New`, checked with
  `Check`, with roles, protos and `Extend`, and a table of every piece
  of the syntax in Go, each row checked against its text in grammar and
  in Raku. "Speed and limits" ends it, with runaway matches and their
  limits, overlapping matches, starting at another rule or place, and
  regexes you already have; and "Headings that name something else"
  joins real postings, for `MapOnly`. Every exported name is now called
  in a recipe, and every piece of the syntax shown (roadmap 2026-0035;
  [record](docs/changes/2026-0033-a-tested-tour.md)). "Coming from
  Raku" follows: Raku's parse, subparse and match, actions, lists,
  synonyms, caps, split, overlaps, `:rule` and `:pos`, each a Raku
  program beside the Go that does the same, run in Rakudo by
  `TestRakuParallels`, which checks the two print the same; and where
  grammar differs, linked to the reference. "A regex or a grammar?"
  ends the guide, now tested: six jobs done with Go's `regexp` and with a
  grammar, printing both, from a job reference, where the regex is the
  better tool, to pay, where the regex quietly matches half a range that
  `ParseErr` explains. The guide replaces the examples document,
  `docs/EXAMPLES.md`, and the phrasebook, `docs/RAKU.md`, which are
  gone: every function and method is called in a recipe, each recipe is
  a package example on pkg.go.dev, and the README's title example is
  [A title, part by part](docs/HOWTO.md#a-title-part-by-part)
  (roadmap 2026-0036; [record](docs/changes/2026-0033-a-tested-tour.md)).
- Docs: the how-to's "A grammar or a parser generator?" does the tour's
  pay with Participle and with grammar, both printing the same results,
  both finding pay in a posting, and both failing at the same column on
  a broken range, with what each does best. The program is run by a
  test, in a module of its own so Participle is never a dependency of
  grammar, and benchmarks beside it measure the two: Participle is about
  two and a half times as fast at both, as the README said, now measured
  here (roadmap 2026-0038;
  [record](docs/changes/2026-0038-a-grammar-or-a-parser-generator.md)).
- Docs: each recipe in the how-to ends with its whole program, folded
  away, ready to save as `main.go` and run: the imports it uses, and
  any constant or type it shares with other recipes, built by a test.
  Before, a reader new to Go had to work out the imports, and find
  `payGrammar`'s or `RangeActions`' declaration hundreds of lines away.
  The guide also no longer assumes you know Raku, Perl or Elasticsearch,
  and explains undef, `$/`, `S`'s flags, struct tags and `defer` where
  they first appear (found in the wash-up).
- Docs: the how-to opens with a first program, set up from scratch with
  its Go explained, then a guided tour that builds a pay grammar a step
  at a time, for readers new to Raku's grammars, or to Go, as well as to
  grammar. Every program, step and output runs as a test, the steps in
  grammar and in Raku, so the guide can't say a grammar prints what it
  doesn't. It's the first of four parts that make the how-to the one
  guide, in place of the examples and the phrasebook (roadmap
  2026-0033; [record](docs/changes/2026-0033-a-tested-tour.md)).

## v0.5.6 (2026-12-12)

A search skips a line holding none of the words a match needs, and tries an anchored grammar only at the start

- A search for a grammar whose every match starts with `^` tries only
  the start of the text, rather than every position its first
  characters allow, failing at `^` at each but the first: searching
  lines of prose for one takes 27% less time, and jdc-lab's sieve,
  which reads each line's opening so, 7.5% less (roadmap 2026-0032;
  [record](docs/changes/2026-0032-anchored-search.md)).
- `Find` and `FindAll` reject a text that holds none of the words every
  match needs, as well as none of the characters: a literal itself, a
  word list each of its phrases' longest words. A word list's needs of
  characters, its phrases' first letters, are in almost every line of
  prose, so a search for one tried almost every position of almost
  every line. Searching lines of prose for a list of phrases takes 84%
  less time, and jdc-lab's sieve, which asks each line about its cues
  so, 22% less (roadmap 2026-0026;
  [record](docs/changes/2026-0026-phrase-needs.md)).
- `scripts/readme-pdf.sh` refuses an output that isn't a `.pdf`: a
  document named there by mistake, as in `readme-pdf.sh ROADMAP.md
  docs/REFERENCE.md`, was written over with a PDF.
- Docs: roadmap items and change records are named by an id, the year
  and a serial, such as 2026-0023, rather than a bare number, as in the
  maintainer's other projects. Items 1 to 27 kept their numbers as
  serials, so "roadmap 23" in older commits is 2026-0023, and the
  records were renamed to their ids. Items that must wait for others
  say so with **Depends on:**, and a record's open questions are
  numbered D1, D2 and on.

## v0.5.5 (2026-11-09)

A search rejects a line that can't hold a match, without trying the grammar in it

- `Find`, `FindAll` and `Split` reject a text that can't hold a match
  without trying the grammar in it. They work out a set of characters
  every match holds one of, such as a digit for pay, and try no position
  after the last of them in the text. A 100-character line of prose costs
  a pay grammar 0.34 µs, where it cost 2.6 µs, and searching each line
  of a posting for pay is 38% faster. A word list's set is weak, its
  phrases' first letters, so a check by hand for a phrase's first word
  still pays (roadmap 2026-0023;
  [record](docs/changes/2026-0023-rejecting-a-text-that-cant-hold-a-match.md)).
- A phrase added to a word list after a search is found by the searches
  after it. `Find` and the rest kept what they'd worked out from the
  list for skipping positions, its phrases' first letters, so
  `Find("a temp role")` found nothing once "temp" was added after a
  search for "perm", though `Parse("temp")` matched it.

## v0.5.4 (2026-11-08)

The README shows grammar at work first

- The README opens with the title example, straight after the problem
  it solves, where it used to come 70 lines down, after the story of
  how grammar came about. Its Status section says grammar is made for
  its author's work and shared as is: issues are welcome, pull requests
  aren't, and the contributing guide says why. The Acknowledgements are
  shorter, and still say who did what. No code changed.

## v0.5.3 (2026-11-03)

Searching one grammar for several rules in turn takes half the time it did

- A grammar searched for several rules in turn, with `Rule`, keeps each
  rule's starts, the characters a match can start with, until a grammar
  changes; it kept only the last rule's, so searching for a second rule
  worked the first's out again at its next search. Searching each line
  of a rota for four rules in turn takes 55% less time, with 42% fewer
  allocations, and jdc-lab's reading of an ad's headings half the time.
  Results are unchanged.
  ([record](docs/changes/2026-0030-keep-each-rules-starts.md))

## v0.5.2 (2026-11-02)

A faster matcher: a pay parse in 5.0 µs, from 8.4 µs, with 86 allocations rather than 225

- Faster matching: a pay parse takes 5.5 µs, from 8.4 µs, with 44% fewer
  allocations; searching each line of a posting for facts takes a third
  of the time it did, with 84% fewer allocations; and jdc-lab's own
  searches of postings take half the time. Under ratchet, sequences and
  repeats step over what they commit to in a loop, without closures;
  outside it, a greedy repeat of a class or a literal, such as `\s+`,
  gives back what it took without matching it again; an alternation
  skips a branch that can't start with the next character; `Find`
  checks the next character against a table; and the state a search
  used is kept for the grammar's next, with the rules it looked up.
  Results are unchanged. A call can count fewer steps against
  `StepLimit` than it did, as skipped branches take none.
  (roadmap 2026-0025; [record](docs/changes/2026-0025-a-faster-matcher.md))
- Faster still with scalar v0.6.4, which makes a hash's values, and an
  array's, in one allocation: a pay parse takes 5.0 µs, from 5.5 µs, with
  86 allocations rather than 126, and searches are 5 to 10% faster, with
  a quarter fewer allocations. Build: needs scalar v0.6.5, up from v0.6.3
  (v0.6.5 changes only scalar's documents).

## v0.5.1 (2026-11-02)

Code assertions that name the captures they read, so only those are built

- A code assertion can name the captures its function reads, after it:
  `grammar.Assertion("pay", fn, "cur", "period")`, and `Assert` and
  `AssertNot` the same. Only those are built for the match so far, with
  its text and position, which took a pay search over a text of figures
  from 1.85 ms to 1.44 ms, with 26% fewer allocations. Reading a capture
  that isn't named panics, saying which assertion and what it names.
  Assertions that don't name any are as they were.
  (roadmap 2026-0024; [record](docs/changes/2026-0024-building-only-what-a-code-assertion-reads.md))

## v0.5.0 (2026-11-02)

Code assertions: checks only code can make, in the middle of a parse

Breaking change: a quantifier straight after an anchor, `<?>`, `<!>` or
a code assertion is now a compile error, as in Raku (below), so a
grammar with `^*` or `<?>?` in it needs changing. Needs scalar v0.6.3.

- Code assertions: `<?{ name($/) }>` and `<!{ name($/) }>` call a Go
  function, passed to `Compile` as `grammar.Assertion(name, fn)`, with
  the match so far, and the match goes on only if it says yes (or no);
  `Assert` and `AssertNot` are the same in the builder. A check only code
  can make, such as a pay range running upwards, is made mid-parse: in a
  `regex`, a failing check backtracks, so "5-1234" with `max` at most 100
  subparses as "5-12", as in Raku. The match so far is Raku's `$/`, from
  the rule's start, with its captures and their actions' made values,
  read-only. A grammar written so runs unchanged in Raku, given a
  `sub name($/)`; other Raku code in the braces is a compile error.
  Grammars without assertions cost what they did, with the same
  allocations, but for lookbehinds, about 1% slower; each assertion
  builds the match so far, which on a text of figures made a pay search
  1.6 times as long as checking afterwards.
  (roadmap 2026-0003; [record](docs/changes/2026-0003-code-assertions.md))
- Breaking, as Raku is: a quantifier straight after an anchor, `<?>`,
  `<!>` or a code assertion, as in `^*` or `<?>?`, is a compile error,
  "matches no text, so it can't be repeated", as Rakudo's "Can only
  quantify a construct that produces a match" is. They compiled before,
  and repeated nothing. Lookarounds and `<?name>` may still be
  quantified, as in Raku; a repeat of one stops when it matches nothing,
  where Raku loops for ever, now among the Differences from Raku.
- Build: needs scalar v0.6.3, up from v0.6.2. Nothing changes for
  grammar's matching: scalar is now under the Artistic License 2.0, as
  grammar is, so the two share one licence, and the LICENSE and README
  say so.

## v0.4.4 (2026-11-01)

Why a search found nothing, and searches with Re that skip ahead

No breaking change: two new methods and a new `ParseError` field. Needs
scalar v0.6.2.

- `FindErr` and `FindAllErr` say why a search found nothing, as
  `ParseErr` says why a parse failed: of the attempts at each position,
  the one that got furthest past where it started, what it expected
  there, and where it started (`ParseError.From`, which from `ParseErr`
  is where its parse started: `Pos`, or 0). For a posting with
  "Salary: £ TBC", that's `expected <amount>, found "TBC…" (trying from
  line 1, column 9)`, where before the only way to find out was to cut
  out the likely span and run `ParseErr` on it. Attempts that fail at
  once never crowd out one that got somewhere. The report is made only
  when nothing is found, so `Find` and `FindAll` cost what they did.
  Raku has nothing like it.
  (roadmap 2026-0004; [record](docs/changes/2026-0004-failure-reports-from-find-and-findall.md))
- `Find`, `FindAll` and `Split` skip positions for a grammar that starts
  with `Re`, as they do for others: they ask regexp2 where the pattern
  next matches, and skip every position before it. Searching a 4 KB
  posting with `Re(£\d[\d,]*(?:k\b)?)` takes 40 µs, not 440 µs, with 113
  allocations, not 17,218, and finds the same. A pattern that can match
  empty text, or uses `\G`, still skips nothing. Searches with grammars
  that don't start with `Re` cost about 3% more on long texts, for the
  check at each position.
  (roadmap 2026-0010; [record](docs/changes/2026-0010-find-skipping-positions-for-regex-terminals.md))
- Build: needs scalar v0.6.2, up from v0.6.1. Nothing changes for
  grammar: scalar's new `Linear` regex engine is chosen only if a
  program asks for it, and its fix to `S` with `g` doesn't touch
  matching. A program that sets `scalar.DefaultEngine` gets the faster
  engine for its own regexes; a grammar's `Re` terminals stay on
  regexp2 either way.

## v0.4.3 (2026-10-31)

A matcher that allocates far less, measured on jdc-lab's fact grammars

- The matcher allocates far less: committing to a rule's body or a
  branch's first match reuses a slot on the match's state rather than
  making a closure each time, and a sequence steps over literals,
  classes and anchors in a loop. jdc-lab's fact grammars, searching
  each line of 2,000 job ads, run 39% faster with 74% fewer
  allocations, every fact unchanged; a pay parse takes 8.3 µs rather
  than 10.5 µs. No match, failure report or limit changes, which tests
  check with the fast paths on and off (roadmap 2026-0009;
  [record](docs/changes/2026-0009-fewer-closures-in-the-matcher.md)).

## v0.4.2 (2026-10-31)

A trace of a parse, as Raku's Grammar::Tracer prints one

- `Trace(w)` writes a trace of a parse to `w`, in the style of Raku's
  `Grammar::Tracer`: each rule as it's entered, indented by depth, then
  `* MATCH` and the text it matched, or `* FAIL`. It works with every
  way of matching, `Find` and `FindAll` tracing each position they try,
  changes no result, and costs nothing measurable when it's off. So a
  grammar that won't match can be watched, rather than guessed at from
  where `ParseErr` says it got furthest (roadmap 2026-0001;
  [record](docs/changes/2026-0001-a-trace-of-a-parse.md)).
- Traced, `Parse`, `Find` and the rest say where a `StepLimitError` or
  `DepthLimitError` was reached, the rule and its place, as `ParseErr`
  does; untraced, they still leave the place empty, as knowing it costs
  every match.
- The roadmap gives each item a size, as a T-shirt size and story
  points, splits those bigger than L (ideas 6 and 7, now 17 to 22), and
  puts the cheap and most useful first: failure reports from `Find`,
  code assertions and a picture of a grammar are next.

## v0.4.1 (2026-10-30)

A word list's value for a rule with lookarounds beside the list

- A word list beside lookarounds and anchors in a rule gives the rule its
  canonical value as `made`, as a rule that's only the list does:
  `token pattern { @patterns <!before ':'> }` gets "temp to perm" for
  "Temp to Perm". Before, adding the lookahead left `made` empty, with
  nothing to say why. A `rule`'s whitespace after the list no longer
  loses the value either: `rule title { @titles }` had none, as its
  match took in the space after. `$<k>=[ @list <!before ':'> ]` works
  the same way, and `CheckPath` accepts `k.made` for it
  ([record](docs/changes/2026-0029-list-value-beside-lookarounds.md)).
- A roadmap item's change record is named with "r" and its number after
  the date, as `docs/changes/2026-10-27-r16-match-paths-checked-against-the-grammar.md`,
  so a search for `r16` finds it.

## v0.4.0 (2026-10-27)

Match paths checked against the grammar, and named quantified captures as in Raku

Breaking change: `$<k>=( … )`, `$<k>=<name>`, `$<k>=@list` and
`$<k>=<@list>` with a quantifier after them now capture as Raku does
(below), so a grammar that read `k`'s text, or the positional numbers
after it, needs changing. Needs scalar v0.6.1.

- The CHANGELOG and change records no longer get PDFs: they're read as
  Markdown, on GitHub or in an editor. `scripts/readme-pdf.sh` builds
  the other documents' PDFs, and refuses these.
- The reference says where a capture inside `$<k>=[ … ]` goes: to the
  enclosing rule, beside `k`, as in Raku, so `$<level>=@levels` inside
  `$<title>=[ … ]` is read as `level.made`, not `title.level.made`.
  `ExampleNamed_captureInside` shows it, and a Raku case checks it
  (roadmap 2026-0015).
- `CheckPath`, which says whether a path, such as `m.At("per.weak")`,
  can ever be defined in a match of the grammar, and if not, which step
  can't be there and what could: `rule per has no capture "weak" (it
  has: day, week)`. A misspelt capture otherwise reads undef, as one
  that didn't match does, so it fails silently. For a capture read from
  inside `$<k>=[ … ]`, it gives the path that reads it. Needs scalar
  v0.6.1, for its path parser (roadmap 2026-0016;
  [record](docs/changes/2026-0016-match-paths-checked-against-the-grammar.md)).
- Fixed: `$<k>=` before a `( … )`, a rule, a word list or a pattern
  list, with a quantifier after it, names each match, as in Raku. So
  `$<e>=( a (\d) )?` is a match with captures of its own, `e.0`, or
  missing; `$<e>=<d>*` is a list of `d`'s matches; and a `( … )` after
  them is numbered from `0`. Before, the quantifier went inside the
  capture, as it does for `$<k>=[ … ]?`, so `e` was text only, and the
  group inside it took a positional number from the rule. A grammar
  that read those numbers, or `e`'s text, needs changing
  ([record](docs/changes/2026-0028-named-quantified-groups.md)).
- Fixed: `Chunks` gives the text between captures that lie inside
  another, as Raku's `.chunks` does: for `$<e>=[ a (\d) ]*` on "a1a2",
  `e`, `0`, the "a" between, then `0` again. Before, that text was left
  out.

## v0.3.2 (2026-10-27)

Every phrase in a text, with Overlap and Outermost

No breaking change: two new options for `FindAll`. Needs scalar v0.6.0,
as before.

- An `Overlap()` option for `FindAll`, as Raku's `:ov`: a match from
  each position where one starts, each the match `Find` would find
  there, not only those after the last match's end. In "In this role
  you will need", a list with "in this role you will" and "you will
  need" finds both, so text can be classified by every phrase in it. A
  phrase wholly inside a longer one is found too; `Outermost()`, below,
  drops those. The phrasebook has it beside Raku's `:ov` and plain Go
  (roadmap 2026-0013;
  [record](docs/changes/2026-0013-every-phrase-overlaps-included.md)).
- An `Outermost()` option for `FindAll`: `Overlap()`'s matches, less
  each one wholly inside another, so "you will need" in "in this role
  you will need" counts, but "profile" in "Company Profile" doesn't
  outweigh the "company profile" it's part of. It implies `Overlap()`.
  Raku has no such adverb (roadmap 2026-0014;
  [record](docs/changes/2026-0014-overlapping-matches-without-nested.md)).

## v0.3.1 (2026-10-26)

Rules whose values aren't phrases, with MapOnly

No breaking change: a new list option. Needs scalar v0.6.0, as before.

- A `MapOnly()` list option: under it, a synonym rule written
  `phrases => values` adds the phrases meaning the values, as `AddAs`
  does, without making the values phrases too. So a rules file can map
  "legal notice, the legal bit => legal" without "Legal Secretary"
  becoming a legal section. Without it, nothing changes, and
  `AddRule`'s doc now says that the values are phrases too (roadmap 2026-0012;
  [record](docs/changes/2026-0012-rules-whose-canonical-isnt-a-phrase.md)).

## v0.3.0 (2026-10-26)

On scalar v0.6.0

Breaking, as scalar v0.6.0 is: grammar's matching and API don't change,
but some values its matches hand back print or count differently.

- Build: needs scalar v0.6.0, up from v0.5.9. grammar's matching doesn't
  change, but the scalar values it hands back do, as scalar's
  [v0.6.0 notes](https://github.com/nukopian/scalar/releases/tag/v0.6.0)
  say: a matched number too long for a `float64`, such as a big id or a
  long decimal, keeps its digits when written back; a whole number
  beyond `int64` prints as an integer; `%` and `++` follow Perl further
  (`"007"++` is `"008"`); and `To` fills `*big.Rat` and the like from a
  number.

## v0.2.4 (2026-10-26)

Limit errors from ParseErr say where they stopped

No breaking change: two errors gain fields. Needs scalar v0.5.9, as
before.

- From `ParseErr` and `SubparseErr`, `StepLimitError` and
  `DepthLimitError` say where they stopped: the rule that was matching,
  or a proto's variant, and the line and column where its match started,
  as in "gave up after 100000 steps, in amount from line 1, column 9",
  with new `Rule`, `Offset`, `Line` and `Column` fields. From `Parse`,
  `Find` and the rest, the place is empty and the message as before, as
  knowing it would cost every match a few per cent (roadmap 2026-0002;
  [record](docs/changes/2026-0002-limit-errors-that-say-where.md)).
- Docs: each planned change keeps a record in
  [docs/changes/](docs/changes/README.md), opened when work starts: the
  plan as it was written, then what happened, with changes from the
  plan, measurements, and what was tried and reverted. The CHANGELOG
  links to it.
- Docs: the [roadmap](docs/changes/ROADMAP.md)'s Later items (4 to 11) are now ideas:
  might be done, or never, rather than meant to be done. Code
  assertions (3) move from Next to Later.

## v0.2.3 (2026-10-26)

Documentation only: a numbered roadmap, with Ideas

No change in behaviour or in the API: no Go code changed. Needs scalar
v0.5.9, as before.

- Docs: the [roadmap](docs/changes/ROADMAP.md) numbers its items, and has a fourth
  group, Ideas, after Later, for what might be done, or never, kept so
  it isn't lost. A number stays with its item as it moves between
  groups and is never used again, so an item can be named by number, in
  pruning and in the CHANGELOG ("(roadmap 7)"). Later now means meant
  to be done, but not yet planned. Wash-ups prune the ideas.

## v0.2.2 (2026-10-26)

On scalar v0.5.9

No change in behaviour or in the API. Needs scalar v0.5.9.

- Build: needs scalar v0.5.9, up from v0.5.7. grammar's behaviour doesn't
  change, but code of yours that calls scalar's `S` with a replacement
  string such as `"$1"` runs about 1.6 times as fast, can use `$+` and
  `$+{name}`, and gets nothing for a group that doesn't exist, as in Perl.

## v0.2.1 (2026-10-25)

Documentation only: a roadmap

No change in behaviour or in the API: no Go code changed. Needs scalar
v0.5.7, as before.

- Docs: a [roadmap](docs/changes/ROADMAP.md) says what grammar means to do next, and
  why: what's being worked on (at most three items, and none yet), what's
  decided (a parse trace, limit errors that say where, and code
  assertions), and ideas worth keeping. The README and the reference's
  gaps link to it.

## v0.2.0 (2026-10-25)

Reading a match changes nothing, as in Raku

A breaking change, hence v0.2.0: writing into a no-match now panics, and
code that relied on a read leaving an empty capture in a match will find
it missing. Two new functions come from grammar's first use in jdc-lab:
`ToAll`, `To` for `FindAll`, and `WordList.Canonicals`. Needs scalar
v0.5.7.

- New: `WordList.Canonicals()` gives a list's canonical values, each once,
  in the order they were first added, by `Add`, `AddAs`, `AddRule` or
  `AddRules`. A rules file's order can then be used as data, such as
  which value wins when a text has phrases of two, without reading the
  file a second time: `Phrases()` is sorted, and nothing gave the values.
- New: `ToAll[T]`, `To` for `FindAll`, reduces each match and gives a
  `[]T` in the order found, so a word list's canonical values come back as
  Go strings: `grammar.ToAll[string](g.FindAll(text))`. Before, a caller
  ranged over `FindAll(...).Items()` and read `m.At("made").String()`
  from each match.
- Changed: the undef that `Parse`, `Subparse`, `Find`, `ParseErr` and
  `SubparseErr` return for no match is locked, so reading it stays undef,
  as in Raku. Before, reading through it with `At` autovivified it into a
  hash. `m.At("made")` and then `m.Defined()` reported a match, and
  `m.String()` gave `HASH(0x…)`. Writing into a no-match now panics
  (`scalar: Not a HASH reference`). `Find` has an example showing it.
- Changed: reading a match creates nothing, as in Raku. Each match has
  scalar's new `Autovivify(false)`, so a capture it hasn't got, such as
  `At("period.~")`, reads as undef and isn't added: `AtOK`, `Exists` and
  the match's JSON no longer find an empty `period` after the read. This
  needs scalar v0.5.7, which go.mod now asks for.
- Docs: "Differences from Raku" says that `Subparse` returns undef when
  nothing matches, where Raku's `.subparse` returns a failed `Match`
  that's defined but false.

## v0.1.6 (2026-10-22)

A weekly vulnerability scan, and a Security section in the README

None of the changes is to the code or the API.

- Security: govulncheck also runs every Monday on `main`, the latest
  release, so a vulnerability published after it is found, not only at
  the next push. GitHub's Dependabot alerts, secret scanning and push
  protection are on. The README has a Security section saying what's
  checked and how often, and how to report a vulnerability.
- The release steps check every check run on the commit before pushing
  `main`, and say what to do about a check stuck "in progress" or a
  `main` refused after its tag went up, both of which happened at
  grammar v0.1.5.

## v0.1.5 (2026-10-22)

The CI badge shows main's status

None of the changes is to the code or the API.

- The README's CI badge names `main`, so it shows the latest release's
  status: without a branch, GitHub's badge said "no status".

## v0.1.4 (2026-10-22)

Planned work goes in TODO.md on develop

None of the changes is to the code or the API.

- Planned work for a later session is listed in a `TODO.md` on
  `develop`, checked at the start of each session, and gone before a
  release, so it never reaches `main`. CLAUDE.md has the rules, and the
  release steps check for it.

## v0.1.3 (2026-10-22)

grammar's own maintainer's guide

None of the changes is to the code or the API.

- Docs: [docs/MAINTAINING.md](docs/MAINTAINING.md), grammar's own
  maintainer's guide, in place of pointing to scalar's. It adds what's
  particular to grammar: testing against the tagged scalar with
  `GOWORK=off`, checking the Raku tests ran, taking up a new scalar, and
  comparing job-meta's output before and after a release.

## v0.1.2 (2026-10-20)

A folded phrase matches however its accents are spelt

None of the changes is to the API, and the docs are split and extended
as scalar's are.

- Fix: a word list that ignores case, with FoldCase or under `:i`,
  matches a phrase however its accents are spelt. A few capitals with an
  accent have no composed form where their lower case does: Y with a ring
  above is `Y` and U+030A, and in lower case it's `ẙ`, one character. The
  list held the folded phrase out of NFC, so Phrases listed a phrase
  Canonical couldn't find, and `ẙ` didn't match `Y̊`. Found by FuzzWords;
  no change in speed. A literal under `:i` still folds a character at a
  time, as the reference's differences say.
- Docs, split and extended as scalar's are: the reference and examples
  move to `docs/`; a how-to guide (`docs/HOWTO.md`); a phrasebook from
  Raku to grammar to plain Go (`docs/RAKU.md`), whose every row
  TestMappingMatchesRaku runs in all three; "What you might assume", for
  readers who know regexes; Differences from Raku as a section of its
  own; and the README gains Install, What's in it, When not to use it and
  Status, with v0.1.1's speed figures. It links
  [The process](https://github.com/nukopian/scalar/blob/main/docs/PROCESS.md),
  the essay on how grammar and scalar were made.
- CI scans the whole history for secrets with gitleaks on every push, and
  fetches scalar publicly: the deploy key is gone.
- This change log, and a `develop` branch for work: `main` is the latest
  release, and moves only at the next.
- The repository is public, from 2026-10-20.

## v0.1.1 (2026-10-19)

Two fast paths in the matcher. None of the changes is to the API.

- Inside a token, an atom that can match only one way (a literal, class,
  anchor, regex or backreference) is matched without the closure that
  committing to a first match needs, and a greedy repeat of a class or
  literal runs as a plain loop. A pay parse goes from 12.5 to 9.3 µs and
  from 532 to 359 allocations; FindAll on a posting is 8% faster. Both
  sit behind fastPaths, with tests comparing every result, failure report
  and step count, also under tight StepLimit and DepthLimit, and
  FuzzMatch checks them too.
- Requires scalar v0.5.1, whose HV.Set makes no placeholder for a new
  key: 351 allocations per pay parse.
- The README's gaps record the experiments: what was kept, what was tried
  and reverted, and what wasn't pursued, with their numbers. A
  git-ignored go.work joins ../scalar for local work.

## v0.1.0 (2026-10-19)

grammar as a project of its own: Raku-style grammars, synonym word lists
and roles for Go, extracted from job-meta with its history (54 commits
from 15 October). It requires scalar v0.5.0 and Go 1.25 or later. CI tests
Go 1.25 and the newest on Linux, with the Raku differential tests run
against Rakudo 2025.11, as well as macOS, Windows and fuzzing.
