# grammar: reference

What each part of [grammar](../README.md) does, feature by feature: how it
behaves, where it follows Raku and where it doesn't, how it's tested, and
what it doesn't do yet. For tasks, a recipe for every function and
method, and Raku beside Go, see the [how-to guide](HOWTO.md).

- [What you might assume](#what-you-might-assume)
- [Writing a grammar](#writing-a-grammar)
- [Word lists](#word-lists)
- [Pattern lists](#pattern-lists)
- [Roles](#roles)
- [The match](#the-match)
- [Parsing](#parsing)
- [Errors](#errors)
- [Rules as EBNF: `EBNF`](#rules-as-ebnf-ebnf)
- [Railroad diagrams: `DiagramText` and `DiagramSVG`](#railroad-diagrams-diagramtext-and-diagramsvg)
- [From EBNF: `FromEBNF`](#from-ebnf-fromebnf)
- [Differences from Raku](#differences-from-raku)
- [Testing against Raku](#testing-against-raku)
- [Gaps and possible additions](#gaps-and-possible-additions)

## What you might assume

If you know regular expressions, a grammar looks familiar, and mostly it
is. The rows below are where it isn't, and they catch nearly everyone
once. They're Raku's ways, not grammar's own: each behaves the same in
Rakudo, Raku's compiler, which `TestAssumptionsMatchRaku` checks.

| You might expect | What happens | For what you expected |
|---|---|---|
| `token TOP { \d+ 5 }` matches "125", as a regex would | A `token` never backtracks: `\d+` takes "125", gives none of it back, and there's nothing left for `5`, so it doesn't match. That's what keeps tokens fast, and easy to follow | Write a `regex`, which backtracks: `regex TOP { \d+ 5 }` matches "125". Or say exactly what you mean, as `\d ** 2 5` does |
| `a \| ab` tries `a` first, as in a regex | `\|` tries the alternative that could match the most text first, so `a \| ab` matches "ab" | `\|\|` tries the alternatives in order and takes the first that matches. In a token it keeps it, so `token { a \|\| ab }` matches only the "a" of "ab" |
| In a `rule`, `\|` compares whole phrases | A space ends what it compares, so `rule { sales assistant \| sales assistant manager }` compares only "sales", finds a tie, and tries the first one written first | Quote each phrase, `'sales assistant manager'`, or write the longer first. See [One thing or another, or both](#one-thing-or-another-or-both) |
| A space in a pattern matches a space | In a `token` or a `regex`, spaces in the pattern mean nothing, so `token { a b }` matches "ab", not "a b". Rakudo warns about it | Use a `rule`, in which each space in the pattern matches any whitespace in the text (see [Spaces in rules](#spaces-in-rules)), or match it: `\s`, `' '` or `'a b'` |
| `Parse` finds the pattern in the text | `Parse` must match the whole text, as Raku's `.parse` does, and `Subparse` from its start: a `'£' \d+` grammar doesn't `Parse` "£45 pa" | `Find` and `FindAll` search the text, as a regex search does: `Find` finds "£45" in "Salary £45 pa" |
| A capture is one match | A capture that can match more than once, `<x>*`, `<x>+` or `<x>` written twice, is always an array, even of one match, or none. `<x>?` is one match, or missing | Read an array capture with `At("x").AV()`, or `To`, which fills a slice field from it |
| `<alias=name>` captures only as `alias` | It captures under both names, `alias` and `name` | `<alias=.name>` captures only as `alias` |
| `'e'` matches the e of "é" typed as e plus an accent | Text is read in NFC, so e followed by a combining accent becomes the one character é, which `'e'` doesn't match. `from` and `to` count characters of the text as read, not bytes | Write the accented letter: a grammar's literals are read in NFC too. See [Accented letters](#accented-letters-text-is-read-in-nfc) |
| A check that rejects "224 hours" rejects the figure | In a search, `Find` and `FindAll` try the next position, so a [code assertion](#code-assertions) rejecting 224 leaves them to find "24 hours" inside it | A left boundary: `<!after \d> \d+` can't start inside a number |
| `.` stops at the end of a line | `.` matches any character, a newline included | `\N` matches any character but a line's ending, `\r\n` included |
| A literal ignores case, as the word lists do | `'Ab'` matches only "Ab". Word lists ignore case only with `FoldCase` | `:i` ignores case for the rest of the rule or group: `token { :i 'Ab' }` matches "ab" |

## Writing a grammar

A grammar is a set of named rules, each saying what it matches, that call
one another. You write one in Raku's syntax and compile it with
`Compile`, or build it from Go functions, and either way you get the same
grammar. The tables below give each piece both ways: "In Raku's syntax"
is what goes in the text you compile, and "In Go" the function that
builds the same thing.

If grammars are new to you, the guide's [tour](HOWTO.md#the-tour) builds
one a step at a time. If you know regexes, read [What you might
assume](#what-you-might-assume) first.

### Rules

A rule has a name and a body, in braces: `token amount { \d+ }` is a rule
called `amount`, which matches one or more digits. The word in front says
what kind of rule it is. The kinds differ in two ways: whether spaces in
the body match spaces in the text, and whether the rule backtracks, which
means giving back some of what one part matched so that the next can
match.

| In Raku's syntax | In Go | Is |
|---|---|---|
| `token name { … }` | `g.Token(name, node)` | A rule that never backtracks: each part keeps its first match. Use this unless you need one of the others. |
| `regex name { … }` | `g.Regex(name, node)` | A rule that backtracks, as a regex does in Perl and most languages. |
| `rule name { … }` | `g.Token`, with `Silent("ws")` where the spaces go | A token in which spaces match spaces in the text. See [Spaces in rules](#spaces-in-rules). |
| `proto token p {*}` | `g.Proto("p")` | A family of rules, called variants, that other grammars can add to. See [Protos](#protos). |
| `token p:sym<x> { … }` | `g.Token("p:sym<x>", node)` | A variant of the proto `p`. Inside it, `<sym>`, or `Sym()`, matches `x`. |

The guide's [Giving back: tokens and
regexes](HOWTO.md#giving-back-tokens-and-regexes) shows what backtracking
changes.

Rules live in a grammar, or in a role, which is a set of rules for
grammars to share:

| In Raku's syntax | In Go | Is |
|---|---|---|
| `grammar A { … }` | `grammar.New("A")` | A grammar. |
| `grammar B is A { … }` | `a.Extend("B")` | A grammar with A's rules as well as its own. Where both have a rule of the same name, B's is used, even when it's one of A's rules that calls it. |
| `grammar C is A is B { … }` | `a.Extend("C", b)` | A grammar with the rules of both. See [Several parents](#several-parents). |
| `role R { … }` | `grammar.NewRole("R")` | A role. See [Roles](#roles). |
| `grammar B does R { … }` | `b.Does(r)` | A grammar that takes R's rules as its own. |

A match starts at the rule called `TOP`, or at the one you name with
`grammar.Rule("name")`.

A rule, a grammar or a role ends its line, as in Raku: after its `}`
comes a new line, a `;` or another `}`. So `token a { x }; token b { y }`
compiles, and without the `;` it doesn't. Spaces and a `#` comment may
follow the `}` too.

One source can declare several grammars and roles, and `Compile` returns
the last. It can name anything declared earlier in it, and anything you
pass to `Compile`. What you can pass is a `Use`: a grammar to extend, a
role to take in, a [word list](#word-lists), a [pattern
list](#pattern-lists) or an [assertion](#code-assertions). Here, a second
grammar extends the first, and uses a word list:

<!-- recipe: ExampleCompile_uses -->
```go
pay := grammar.MustCompile(`
grammar Pay {
    token TOP    { <amount> }
    token amount { '£' \d+ }
}`)
units := grammar.NewWordList("units").Add("hour").Add("day")
rate := grammar.MustCompile(`
grammar Rate is Pay {
    token TOP { <amount> ' per ' @units }
}`, pay, units)
fmt.Println(rate.Find("From £450 per day").At("~"))
```

```
£450 per day
```

<details>
<summary>The whole program</summary>

```go
package main

import (
	"fmt"

	"github.com/nukopian/grammar"
)

// A grammar's source can name what's declared earlier in it, and what's
// passed to Compile: here, the grammar Pay after is, and the word list
// units after @.
func main() {
	pay := grammar.MustCompile(`
grammar Pay {
    token TOP    { <amount> }
    token amount { '£' \d+ }
}`)
	units := grammar.NewWordList("units").Add("hour").Add("day")
	rate := grammar.MustCompile(`
grammar Rate is Pay {
    token TOP { <amount> ' per ' @units }
}`, pay, units)
	fmt.Println(rate.Find("From £450 per day").At("~"))
}
```

</details>

### Inside a rule

A rule's body is a pattern, made of the pieces below, one after another.
Letters, digits and `_` in it match themselves, and any other character
that's to match itself is quoted or escaped: `a-b` is an error, and
`a '-' b` matches "a-b". Outside a `rule`, spaces between the pieces mean
nothing, and nor does a `#` comment, so lay a body out however it reads
best. A comment can also end before its line does: ``#`( … )`` is one, with
any kind of bracket, and two or more of it if you like, as in ``#`[[ … ]]``.

Everything that Raku's own grammar of a rule takes is either below or under
[Raku syntax that isn't here](#raku-syntax-that-isnt-here), which says what to
write instead. A mistake is an error when the grammar compiles, as it is in
Raku: an empty `[ ]`, say, or a branch with nothing in it. For no text at all,
write `<?>` or `''`.

In the tables, `x` and `y` stand for any piece. The guide's [Every piece
of the syntax in Go](HOWTO.md#every-piece-of-the-syntax-in-go) runs much
of this both ways.

#### Text and characters

The simplest pieces match text as it's written, or one character of a
kind. The guide's [Sets of characters](HOWTO.md#sets-of-characters)
finds prices with them.

| In Raku's syntax | In Go | Matches |
|---|---|---|
| `'£'`, `"a\tb"`, `abc` | `Lit("£")` | that text. In double quotes, `\n`, `\t` and `\r` are a new line, a tab and a carriage return, `\x41` or `\x[41, 42]` is the characters with those numbers, `\0`, `\a`, `\b`, `\e` and `\f` are as in Raku, and `$name` is a [variable](#rule-parameters): write `\$` for a dollar sign, and `\{` for a `{`, which starts code in Raku |
| `\-`, `\[` | `Lit("-")` | that punctuation character |
| `\x41`, `\x[41, 42]` | `Lit("A")` | the characters with those numbers, in hexadecimal, for one that's hard to read or to type. A set takes them too, as in `<[\x[2010]..\x[2015]]>`, and `\X41` is any character but that one. Each is read in NFC, as the text is, so `\x[212A]`, the Kelvin sign, is a K, but for the ends of a range. `:i` makes no difference to one, unless it's an end of a range, as in Raku |
| `.` | `AnyChar` | any character, a new line included |
| `\d` `\w` `\s` | `Digit`, `Word`, `Space` | a digit, a word character (a letter, a digit or `_`) and whitespace, in any script |
| `\h` `\v` `\t` | `Class(…)` | a space or tab within a line, a character that ends a line or a page, and a tab |
| `\n` | `First(Lit("\r\n"), Class(…))` | a line's ending: any that `\v` matches, with `\r\n` taken whole |
| `\D` `\W` `\S` `\N` … | `Class(…)` | any character but one of those |
| `<[a..z 0..9 _]>` | `Class(func(rune) bool)` | one character from the set |
| `<-[aeiou]>` | `Class(…)` | one character that isn't in the set |
| `<[a..z] - [aeiou]>`, `<+alpha +[-]>` | `Class(…)` | one from a set less another, or from either of two; a rule's name can stand for a set, whether it's built in, as `alpha` is, or yours |
| `<:Lu>`, `<:!Lu>` | `Class(…)` | a character with a Unicode property, or without it |

`Class` takes a Go function that says yes or no to a character, so
`Class(unicode.IsUpper)` matches a capital.

A rule can stand for a set, so that a set worth naming can be combined
with others. It's called, but not captured. The last two letters of a
postcode are any but six:

<!-- recipe: ExampleCompile_ruleInClass -->
```go
g := grammar.MustCompile(`
grammar Postcode {
    token TOP    { <:Lu> ** 1..2 \d ** 1..2 ' ' \d <[A..Z] - barred> ** 2 >> }
    token barred { <[CIKMOV]> }
}`)
for _, m := range g.FindAll("Offices at LS1 4DY and M1 2OV.").Items() {
	fmt.Println(m.At("~"))
}
```

```
LS1 4DY
```

<details>
<summary>The whole program</summary>

```go
package main

import (
	"fmt"

	"github.com/nukopian/grammar"
)

// A rule in a character class: the letters a postcode can end with are
// all but six.
func main() {
	g := grammar.MustCompile(`
grammar Postcode {
    token TOP    { <:Lu> ** 1..2 \d ** 1..2 ' ' \d <[A..Z] - barred> ** 2 >> }
    token barred { <[CIKMOV]> }
}`)
	for _, m := range g.FindAll("Offices at LS1 4DY and M1 2OV.").Items() {
		fmt.Println(m.At("~"))
	}
}
```

</details>

What the rule matches is what counts, so one that matches several
characters takes them all after a `+`. After a `-`, it rules out a
character where it would start.

**A rule's name in a class is looked up as a call is.** So where a grammar has its own `alpha`,
`<+alpha>` is that one, and where an extension has, so it is in the rules the extension
inherits, whichever was compiled first. It's as in Raku.

**A set is written much as Raku has it.** A range has `..` in it, so `<[a-z]>` is
an error, as it's likely to be a slip from a regex. A `-` of its own is escaped, or
comes first or last. A range starts and ends at one character, the lower first.
`<-[]>`, a set with nothing left out, is any character. We think that's what it
says, though Rakudo 2025.11 has it match nothing: write `.`, which is the same in both.

#### Unicode properties

A Unicode property picks characters by what Unicode says they are, so a
rule works in any language: `<:Lu>` is any capital letter, `É` and `Ж` as
well as `A`, where `<[A..Z]>` is only the 26. The guide's [Sets of
characters](HOWTO.md#sets-of-characters) uses one for currency signs. A
property is one of these:

- **A general category,** by its short or long name: `<:L>` or
  `<:Letter>`, `<:Lu>` or `<:Uppercase_Letter>`, `<:Nd>` (a decimal
  digit), `<:Pd>` (any dash: hyphen, en dash or em dash), `<:Zs>` (a
  space) and `<:Sc>` (a currency sign), among others.
- **A script:** `<:Latin>`, `<:Cyrillic>` or `<:Han>`, which can also be
  written `<:Script<Latin>>`.
- **A binary property:** `<:White_Space>`, `<:Dash>`, `<:Alpha>`,
  `<:Upper>`, `<:Lower>`, and the others in Go's `unicode.Properties`.

Case, spaces, hyphens and underscores in a name don't matter, so `<:lu>`
and `<:uppercase-letter>` are both `<:Lu>`. `<:!Lu>`, or `<-:Lu>`, is any
character without the property. Properties combine with sets, as in
`<:L + [_]>` and `<[a..z] - :Lu>`. They come from Go's `unicode` tables,
so they're as new as your Go. A property that doesn't exist is an error
when the grammar compiles.

Under `:i`, which ignores case, a set ignores case and a property
doesn't, as in Raku: `:i <[A..Z]>` matches "a", and `:i <:Lu>` doesn't,
as "a" isn't a capital, whatever the rule makes of case. Named classes
are the same: `:i <+upper>` takes only capitals.

#### One thing or another, or both

An alternation matches one of several things, and a conjunction several
things at once. The guide's [Longest or
first](HOWTO.md#longest-or-first) and [Two conditions at
once](HOWTO.md#two-conditions-at-once) show them.

| In Raku's syntax | In Go | Matches |
|---|---|---|
| `x y` | `Seq(x, y)` | x, then y |
| `x \| y` | `Alt(x, y)` | whichever could match more text, if it does, and otherwise the other (see below) |
| `x \|\| y` | `First(x, y)` | x if it matches, and otherwise y |
| `x & y`, `x && y` | `Conj(x, y)` | both x and y, over the same text |
| `[ … ]` | nest the nodes | what's inside, as one piece |

An alternation tries its branches in order of their declarative prefixes,
as Raku does, and takes the first that matches. A branch's prefix is how
far into the text it could match before the first thing in it that takes
more than looking at characters. It goes on through literals, classes,
repeats, groups, calls to rules and code assertions, and ends at `{}`,
`<ws>`, and so at a space in a `rule`, a lookaround, a backreference, a
variable, a `<@name>`, a `&`, and a property such as `<:Lu>`. So
`[ a {} bcd | ab ]` takes "ab" from "abcd": the first branch's prefix is
only "a". Of two prefixes as long, the one that starts with the longer
literal is tried first, so that `[ \w+ | pay ]` takes `pay` from "pay",
and then the one written first.

In a `token`, the first branch that matches is kept. In a `regex`, if what
follows fails, the next is tried. To have your own order, write `||`.

A `token` keeps the branch of a `|` wherever it's written. Rakudo 2025.11 doesn't
when the `|` has no brackets of its own and is beside `&&`, or in the last branch
of `||`: see [Differences from Raku](#differences-from-raku). Give it brackets there,
as in `[ b || [ ab | a ] ]`, and it's kept in both.

The order matters when a branch's prefix ends early:

- **Phrases in a `rule`** are compared by their first words only, as the
  space after each ends the prefix. Of `[ sales assistant | sales
  assistant manager ]`, the first always wins. Quote the phrases, or put
  the longer first, as the guide's [Longest or
  first](HOWTO.md#longest-or-first) shows.
- **A branch that starts with `<!before …>` or a lookbehind** has an empty
  prefix, so it's tried after any that match a character. Put the check
  after some text, or use `||`.
- **A keyword beside a pattern that also matches it** wins if it's as long:
  `[ <word> | manager ]` takes `manager`, and only "managers" is a
  `<word>`.

Four things here aren't quite as Rakudo has them: a word list's phrase
counts in a prefix, a branch Rakudo loses sight of is tried last, an
alternation straight after `~` is like any other, and a literal counts
only in its own prefix. [Differences from Raku](#differences-from-raku)
has when each matters, and how to write a grammar that runs the same in
both.

Every branch of a conjunction starts at the same place and must end at
the same place. So `@titles & [ <:Lu> \S* ]+ % ' '` is a phrase from a
list that's also written in title case. In a `regex`, the branches
backtrack until they agree: `[ \w+ && ab ] c` matches "abc", as `\w+`
gives back the "c". In a `token`, each keeps its first match, so the same
pattern matches nothing. Every branch's captures are kept.

A branch that matches no text, such as a lookahead, can never agree with
one that matches some, so `<w> & <!stop>` never matches. To match a word
that isn't a stopword, look ahead first: `<!stop> <w>`.

`&` binds more tightly than `|`, then comes `&&`, and then `||`: `a | b & c` is
`a | [ b & c ]`, and `a && b | c` is `a && [ b | c ]`. Any of them can come before
the first branch too, where it does nothing, so that branches can be laid out one
to a line. Put a space after an `&`, as Raku reads `&b` as a function's name, and `&b` is an error here. Before anything but a letter the space can be left out here, but [not always in Raku](#differences-from-raku). Raku may try the branches of `&` in any order, and `&&`
goes left to right. It makes no difference here, so both go left to
right.

#### Repeats

A quantifier after a piece says how many of it to match. It takes as many
as it can unless you say otherwise. The guide has recipes for [lists with
separators](HOWTO.md#lists-with-separators), [lists that may end with
one](HOWTO.md#lists-that-may-end-with-a-separator) and [taking as few as
possible](HOWTO.md#as-few-as-possible).

| In Raku's syntax | In Go | Matches |
|---|---|---|
| `x?` | `Opt(x)` | x, or nothing |
| `x*` | `Star(x)` | any number of x, or none |
| `x+` | `Plus(x)` | one x or more |
| `x ** 3` | `Repeat(x, 3, 3)` | exactly three. A capture in a count is always a list, so `<a> ** 0..1` gives a list where `<a>?` doesn't |
| `x ** 2..5` | `Repeat(x, 2, 5)` | from two to five |
| `x ** 2..*` | `Repeat(x, 2, -1)` | two or more |
| `x ** ^4`, `x ** 1^..4`, `x ** 1..^4` | `Repeat(x, 0, 3)`, `Repeat(x, 2, 4)`, `Repeat(x, 1, 3)` | a count with a `^` leaves out the number beside it, and `^4` is `0..^4` |
| `x+ % ','` | `Plus(x).Sep(Lit(","))` | x, with a comma between each and the next |
| `x+ %% ','` | `Plus(x).SepTrailing(Lit(","))` | the same, and a comma at the end if there is one. With `x* %% ','`, where there may be no x, it can be a comma alone |
| `x*?`, `x+?`, `x **? 2..5` | `Star(x).Frugal()` | as few as will do. A count has its `?` before the numbers, and its `:` too |
| `x+!`, `x **! 2..5` | | as many as it can, and then fewer if what follows needs some back, even in a `token` |
| `x+:`, `x:` | `Ratchet(Plus(x), true)` | the same as without the `:`, but never giving any back |

`:` matters only in a `regex`, as a token never gives anything back:
`[ a | ab ]: b` can't match "ab", since `[ a | ab ]` takes both letters
and keeps them.

`!` matters only in a `token` or a `rule`, and is for the one repeat there that has
to give something back: `[ \w+ ' ' ]+! manager` can stop before the last word. The
guide's [Giving back in one place](HOWTO.md#giving-back-in-one-place) uses it. A
repeat with a `!`, or a `?`, doesn't keep what's in it either, as in Raku. So
in `<name>+!`, where `name` is a `regex`, what follows can go back into a `name`
too, and where it's a choice, `[ a || ab ]+!`, another branch can be tried. In brackets,
as in `[ <name> ]+!`, each call is kept. A `:`, as in `[ [ a || ab ]: ]+!`, keeps a choice.

**In a `token`, a repeat without a `!` keeps all it takes, and a `rule` is no
different.** Rakudo 2025.11 forgets that in two places: where a space follows the
repeat in a `rule`, and where it has a `%%`. We think it's wrong there. A `rule`
is a `token` with `<.ws>` where its spaces are, and there `rule { .* 'x' }` matches "a x",
and `token { .* <.ws> 'x' }` doesn't. [Differences from Raku](#differences-from-raku) has how to
write one that's the same in both.

#### Places in the text

Some pieces match a place rather than any text. An anchor matches the
start or end of something. A lookaround checks what's on one side of
where the match has got to, and leaves it unmatched. The guide's [Words
and lines](HOWTO.md#words-and-lines) and [Looking ahead and
behind](HOWTO.md#looking-ahead-and-behind) use both.

| In Raku's syntax | In Go | Matches at |
|---|---|---|
| `^` `$` | `Start`, `End` | the start and the end of the text |
| `^^` `$$` | `LineStart`, `LineEnd` | the start and the end of a line, whichever ending it has. After the text's last one, there's no line, so neither matches |
| `<<` `>>` | `WordStart`, `WordEnd` | the start and the end of a word |
| `<?before x>`, `<!before x>` | `Before(x)`, `NotBefore(x)` | a place with x after it, or without |
| `<?after x>`, `<!after x>` | `After(x)`, `NotAfter(x)` | a place with x before it, or without |
| `<?name>`, `<!name>` | `Before(Silent("name"))`, `NotBefore(Silent("name"))` | a place where the rule `name` would match, or wouldn't |
| `<?>`, `<!>` | | any place, and no place: `$<none>=[ <?> ]` is an empty capture |

To name a lookaround, put it in brackets: `$<z>=[ <!before x> ]`. Without them, as in
`$<z>=<!before x>`, it's the same here, but Rakudo 2025.11 never stops, which is plainly
a fault, and `$<z>=<?name>` never matches there.

Rakudo also takes a `$` with another mark and then a letter straight after it, as in `[$]b` or
`[$|x]`, for a variable, and it never matches. It's the end of the text here. A space after
the `$` makes it so in both.

##### Looking behind

`<?after x>` is true if any stretch of the text that ends where it is matches x,
and `<!after x>` if none does. Two things follow from that:

- **It stops where it is, whatever comes next.** With "per" and "per annum" in a
  list, `<?after @unit>` is true after the "per" of "per annum". So is
  `<?after '£' \d+>` in the middle of a figure. For only the end of one, say
  what mustn't follow: `<?after '£' \d+ <!before \d> >`. An anchor or a lookahead
  in it still sees past the place, as `<!before \d>` does here.
- **It tries every way there is,** as a `regex` does, even in a `token` or a
  `rule`. `token { a+ ab }` never matches "aaab", as the `a+` keeps every "a".
  That's what you want when you say how to read a text, and seldom when you ask
  what's just before, so `<?after a+ ab>` is true after "aaab".

That matters most for `<!after …>`, which is there to stop something: missing one
way to match would let it through without a word. In a `token`, at the end of
each text:

| Text | Lookbehind | In grammar | In Rakudo 2025.11 |
|---|---|---|---|
| "aaab" | `<?after a+ ab>` | yes | yes |
| "ab" | `<?after a? ab>` | yes | yes |
| "aa" | `<?after a a+>` | yes | no |
| "xab" | `<?after x [ b \|\| ab ]>` | yes | no |

Raku gets there another way: it turns the pattern round, and reads it back from
the place. In a `token` each piece still keeps what it takes, only from the other
end, so the last two fail, though their patterns match those texts. grammar
differs there on purpose, and only by finding more: what it misses that Raku
finds is in what a pattern calls, or is told to keep.

Turning things round also trips Raku up in two smaller ways, and we think it's wrong in
both. A set with another taken from it loses the second part, so `<?after <[a..c] - [b]> >` is true
after "b". And `^^` and `$$` are true just after the text's last line ending, where neither
matches anywhere else.

What the pattern calls is as it is anywhere else. A `token` keeps its first match,
so with `token w { a+ }`, `<?after <w> ab>` isn't true after "aaab". It still
stops at the place, though, and that can change what it takes. With
`token t { \d+ [ ' to ' \d+ ]? <?before ' to 5'> | \d+ ' to' }`, `t` takes "40 to"
from "40 to 50", as its first branch takes the lot and then fails. Just after
"40 to", that branch has room for only the "40", and matches there, so
`<?after <t>>` isn't true.

A lookahead written in a lookbehind is as it is anywhere else too: in a `token`,
each piece of it keeps its first match. `<?after '£' <!before \w+ k> >` is true
after the "£" of "£40k", as the `\w+` takes the "k". Finding any way would have it
stop more than it says. For that, start the lookahead with `:!r`, as
`<!before :!r \w+ k>`. A word list, a pattern list or a `Re` in the lookahead still
has its one match, as it has in a `regex`, so write its phrases out:
`[ per | 'per annum' ]`.

To have a piece written straight in the lookbehind keep its match too, end it with a
`:`, as `a+:`. To have all of them do so, start the lookbehind with `:r`.

A word list written straight in it, or a pattern list, finds any of its phrases or
matches, not only the longest. With "per" and "per annum" in the list,
`<?after @unit ' annum'>` is true after "per annum". Write `@unit:` for only the
longest that ends by the place, which is what a list in a `token` that the
pattern calls takes.

A `Re` written straight in it finds any way too. Elsewhere it has one match at a place,
its first, so ``Re(`per|per annum`)`` never gets past "per". After "per annum",
a lookbehind with it is true all the same. Its own assertions, such as `\b` and
`(?=k)`, see past the place: `\d+\b` isn't true in the middle of a number. In a
`token` that the pattern calls, a `Re` keeps its first match that ends by the
place. So does one under `Ratchet(x, true)`.

Inside a `Re`, `(?>…)` still gives nothing back. It takes all it can as far as
the place, or, if the regex has an assertion too, as far as the text lets it.

Its cost is in [Speed](#speed): give a lookbehind a limit if you can.

#### Case, backtracking and spaces

A modifier changes how the rest of its group, or its rule, matches. The
guide's [Spaces that matter](HOWTO.md#spaces-that-matter) uses `:i` and
`:s`, and [Giving back: tokens and
regexes](HOWTO.md#giving-back-tokens-and-regexes) uses `:r`.

| In Raku's syntax | In Go | From there on |
|---|---|---|
| `:i`, `:!i` | `IgnoreCase(x)` | case is ignored, or isn't. `:1i` and `:i(1)` are `:i`, and `:0i` and `:i(0)` are `:!i`; the others can be written like that too |
| `:r`, `:!r` | `Ratchet(x, true)`, `Ratchet(x, false)` | nothing is given back, as in a token, or things are, as in a regex |
| `:s`, `:!s` | `Silent("ws")` where the spaces go | spaces match spaces in the text, as in a `rule`, or don't |

`:!r` in brackets lets one part of a `token` give something back, without making
the whole of it a `regex`: `[ :!r a+ ] a` matches "aa", as what comes after the
brackets can send the token back into them. A token still keeps the first match
of a choice, of each item of a repeat, of a `( … )` and of a call to a `token`, whatever
is in it. So these don't match: `[ :!r ab | a ] b` on "ab", as the brackets are a choice, and
`[ :!r a+ ]? a`, `[ :!r a+ ] ** 2` and `( :!r a+ ) a` on "aa". Put the choice in brackets of its own,
as in `[ :!r [ ab | a ] ] b`, and it's under the `:!r`, so it can give way.

Three things aren't kept, as in Raku. One is the last branch of `||`: `[ b || a+? ] c`
matches "aac", and `[ a+? || b ] c` doesn't. What's in that branch may still be kept, as
a `|` or a `( … )` is. Another is an item of a repeat that takes
as few as it can: `[ :!r a+ ]+? a` matches "aa". The last is a repeat with a `!`; see [Repeats](#repeats).

#### Brackets, lists, regexes and code

These bring in what a pattern can't easily say for itself. The guide has
a recipe for each: [brackets that belong
together](HOWTO.md#brackets-that-belong-together), [word
lists](HOWTO.md#word-lists), [pattern lists](HOWTO.md#pattern-lists),
[regexes you already have](HOWTO.md#regexes-you-already-have) and
[checks only code can make](HOWTO.md#checks-only-code-can-make).

| In Raku's syntax | In Go | Matches |
|---|---|---|
| `'(' ~ ')' x` | `Goal(Lit("("), Lit(")"), x)` | `'(' x ')'`, with the brackets written together. When the `)` is missing, `ParseErr` says which `(` it was for |
| `@name` | `Words(list)` | the longest phrase in a [word list](#word-lists), or, in a branch after a `\|\|`, the first in the list that matches, or, in a [lookbehind](#looking-behind), any of them |
| `{}` | | nothing, and a space after it means nothing either, even in a `rule`. It ends a branch's prefix, and has what's been captured ready to [pass on](#rule-parameters) |
| `<@name>` | | the longest match of any pattern in a [pattern list](#pattern-lists), or, in a [lookbehind](#looking-behind), any match |
| | `Re(pattern)` | a regex in Perl's syntax, as one piece, which keeps its first match but in a [lookbehind](#looking-behind) |
| `<?{ name($/) }>`, `<!{ name($/) }>` | `Assert(name, fn, reads...)`, `AssertNot(name, fn, reads...)` | no text, going on only if a Go function says yes, or no; see [Code assertions](#code-assertions) |
| `<?{ name($/, $max) }>`, `<!{ name($/, $max) }>` | `AssertWith(name, fn, Var("max"))`, `AssertNotWith(name, fn, Var("max"))` | the same, with values for the function as well as the match |

### Spaces in rules

A `rule` is a token whose spaces count: a space in it matches the spaces
in the text, so it reads like the text it matches. In a `token` or a
`regex`, spaces mean nothing, and you spell them out: `per \s+ annum`.
Here's one phrase both ways:

<!-- recipe: ExampleGrammar_Parse_spacesInRules -->
```go
g := grammar.MustCompile(`
grammar Rate {
    rule  TOP     { up to <money> per <unit> }
    token spelled { up \s+ to \s+ <money> \s+ per \s+ <unit> }
    token money   { '£' \d+ }
    token unit    { hour | day }
}`)
for _, text := range []string{"up to £500 per day", "up  to £500 per   day", "upto £500 per day"} {
	fmt.Println(g.Parse(text).Defined(), g.Parse(text, grammar.Rule("spelled")).Defined())
}
```

```
true true
true true
false false
```

<details>
<summary>The whole program</summary>

```go
package main

import (
	"fmt"

	"github.com/nukopian/grammar"
)

// In a rule, a space matches whitespace in the text; a token spells it
// out.
func main() {
	g := grammar.MustCompile(`
grammar Rate {
    rule  TOP     { up to <money> per <unit> }
    token spelled { up \s+ to \s+ <money> \s+ per \s+ <unit> }
    token money   { '£' \d+ }
    token unit    { hour | day }
}`)
	for _, text := range []string{"up to £500 per day", "up  to £500 per   day", "upto £500 per day"} {
		fmt.Println(g.Parse(text).Defined(), g.Parse(text, grammar.Rule("spelled")).Defined())
	}
}
```

</details>

Each space that counts becomes a call to a rule named `ws`, written
`<.ws>`. It matches any amount of whitespace. It matches none at all too,
but not between two words, which is why "upto" fails above. Which spaces
count is as in Raku, but for one case, below the table:

| In a `rule` | Means |
|---|---|
| `a b` | `a <.ws> b`: a space after something counts |
| `rule x { a }`, `[ a`, `\| a` | nothing: a space at the start of a rule, a group or an alternative doesn't count |
| `a }`, `a ]` | `a <.ws>`: a space at the end does, so a rule takes the spaces after it |
| `a+ b` | `a+ <.ws> b` |
| `a + b` | `[ a <.ws> ]+ <.ws> b`: a space before a quantifier is repeated with what's before it |
| `<skill>+ % ','` | the space after a separator is part of it, so "x, y" matches and "x , y" doesn't; write `<skill> + % ','` for both. The space before the `%` comes after the whole list, so "x, y " matches too |
| `'a b'` | "a b", with exactly one space, as quoted text is matched as it's written |
| `^ a` | `^ <.ws> a`, so the text may start with spaces |
| `a : b` | `[ a <.ws> ]: <.ws> b`: a space before a `:` is kept with what's before it |
| `a {} b` | `a <.ws> {} b`: a space after `{}` doesn't count |

**A name makes no difference to any of these.** In
`$<skills>=<skill>+ % ',' <years>`, the space before the `%` still allows one
after the list, as it does with no name. Raku ignores it there, and only there, so it
wants `<years>` straight after the last skill. We think that's a mistake in Raku, and
[Differences from Raku](#differences-from-raku) says why, and how to write a
list that runs the same in both.

You can turn this on for part of a `token` or a `regex` with `:s`, and
off for part of a `rule` with `:!s`. The guide's [Spaces that
matter](HOWTO.md#spaces-that-matter) uses it.

`ws` is a rule like any other, so a grammar can define its own, to skip
comments as well as spaces, say, and every `rule` in it uses that. A
grammar built in Go has no `rule`: put `grammar.Silent("ws")` where the
spaces go.

### Calling rules and capturing

A rule calls another by its name in angle brackets, and what that rule
matched is kept in the match under the name. That's a capture, and it's
how you get the parts of a match out. Brackets capture too. The guide's
[Reading a match](HOWTO.md#reading-a-match) reads some, and [Naming a
capture once](HOWTO.md#naming-a-capture-once) and [Captures by
position](HOWTO.md#captures-by-position) show the other ways to make
them.

| In Raku's syntax | In Go | Captured as |
|---|---|---|
| `<name>` | `Call("name")` | `name` |
| `<.name>` | `Silent("name")` | nothing |
| `<alias=name>` | `Alias("alias", "name")` | both `alias` and `name` |
| `<alias=.name>` | `AliasOnly("alias", "name")` | `alias` only |
| `( … )` | `Capture(x)` | `0`, `1` and on, in order, each with the captures inside it |
| `$<k>=[ … ]`, `$<k>=\d+` | `Named("k", x)` | `k`, the text only |
| `$<k>=<alias=name>` | `Named("k", Alias("alias", "name"))` | `k`, `alias` and `name`, each with the captures inside it |
| `$<k>=( … )` | `Named("k", Capture(x))` | `k`, with the captures inside it |
| `$<k>=<name>` | `Named("k", Call("name"))` | both `k` and `name`, each with the captures inside it |
| `$<k>=[ ( … ) ]` | `Named("k", Seq(Capture(x), Seq()))` | both `k`, the text only, and `0` |
| `$<k>=[ <name> ]` | `Named("k", Seq(Call("name"), Seq()))` | both `k`, the text only, and `name`, with the captures inside it |

There are no spaces inside the `<` and `>` of a call or a name, as Raku reads what
follows one as something else. `<x = name>` and `<name >` are errors.

A call that's given the same name twice, as in `<name=name>` or
`$<name>=<name>`, makes one match of it, and not a list of two. Where the name is a
list anyway, as in `<name=name>+`, the list has each match twice. Both are as in Raku.

A capture can be matched again: `$<k>`, or `Backref("k")`, matches the
text `k` last matched, exactly, and `$0`, or `Backref("0")`, that of the
first `( … )`. If `k` matched more than once, that's the last match and
those before it with nothing between them, as in Raku: all of `<x>+`, but
only the last of `<x>+ % ','`. So `$<q>=<['"]> \w+ $<q>` closes a quotation with the mark
that opened it, as in the guide's [Matching the same text
again](HOWTO.md#matching-the-same-text-again).

**Captures inside a named group** belong to the rule, not to the group,
as in Raku. In `$<title>=[ $<level>=@levels \s+ \w+ ]`, `level` is beside
`title`, so you read `level.~`, and `title.level.~` is undef. To keep it
inside, use round brackets: `$<title>=( … )`.

**A quantifier after a named group** can fall inside the capture or
outside it, and Raku's rule, which grammar follows, depends on the
brackets:

| In Raku's syntax | Captured as |
|---|---|
| `$<k>=[ … ]?`, `$<k>=\d+` | One `k`, always there, as the quantifier is inside the capture. When the group didn't match, `k` is an empty match. |
| `[ $<k>=[ … ] ]?` | `k` only when it matched. |
| `$<k>=( … )*`, `$<k>=<name>+`, `$<k>=<alias=name>+`, `$<k>=@list ** 2`, `$<k>=$<q>+` | A list of `k`, one for each match, as the quantifier repeats the capture. In Go, that's `Star(Named("k", Capture(x)))` and the like. |
| `$<k>=( … )?`, `$<k>=<name>?` | One `k`, or none. |
| any of these with `%%`, as `$<k>=<name>+ %% ','`, or, in a `rule`, with a space before the quantifier, as `$<k>=<name> +` | One `k`, of all the text, always there. `name` still has a list of its matches, and `( … )` has one under its number. For a list of `k`, put it in brackets: `[ $<k>=<name> ]+ %% ','`. |

**A capture is a list when what it's in can match more than once.** That's any repeat but
`?`, and a count, whatever its numbers. What's in a separator goes by the same rule, so in
`<x>? % <s>` neither is a list. After `%%`, `s` always is, even in `<x>? %% <s>`, where it's
an empty one if there was no separator. All of this is as in Raku.

The guide's [A capture that's always
there](HOWTO.md#a-capture-thats-always-there) uses the first.

**Rules that are already there.** Every grammar has Raku's built-in
rules: `<ws>`, `<alpha>` (a letter or `_`), `<digit>`, `<alnum>`,
`<upper>`, `<lower>`, `<space>` and `<punct>`.

### Rule parameters

A rule can take arguments, so that one rule does for text that differs
only in part: a label, a closing mark, an indent. The guide's [A rule that
takes arguments](HOWTO.md#a-rule-that-takes-arguments) has four, and
[Parameters in Go](HOWTO.md#parameters-in-go) builds some in Go.

| In Raku's syntax | In Go | What it is |
|---|---|---|
| `token f($a, $b) { … }` | `Params(x, "$a, $b")` | a rule that takes two arguments |
| `token f($a = 'x') { … }` | `Params(x, "$a = 'x'")` | one with a default. It can use the parameters before it |
| `token f($a?) { … }` | `Params(x, "$a?")` | one that can be left out |
| `$a` | `Var("a")` | the text of the value, whatever characters are in it |
| `"$a: "` | `Seq(Var("a"), Lit(": "))` | the text, with the value in it |
| `<f('x', 2)>`, `<f: 'x', 2>` | `CallWith("f", "x", 2)` | a call with arguments, captured as `f`. The other ways to call a rule, such as `<.f('x')>` and `<a=f('x')>`, take them too |
| `<.f('x')>` | `SilentWith("f", "x")` | the same, not captured |
| `{}` | | nothing: an empty block, which Raku needs before a capture is passed |

**A value** is a string, a number, a variable, or a capture: `$<q>` or
`$0`, whose text is passed. A number's text is as Raku writes it, so
`1.50` is "1.5". Other Raku code is an error. In Go, a value is a string, a
number, `Var("a")`, `Backref("q")`, or a `Seq` of those and `Lit`s, which
are joined.

**A variable follows `:i`,** as text does, though a backreference
doesn't. It takes a quantifier, and `$<k>=$a+` captures a list of `k`, one
for each match. A variable with no value, from a parameter that was left
out, matches nothing, but in a string it's empty.

**A rule sees only its own parameters.** To let a rule it calls have one,
pass it on, or make it [dynamic](#variables). An extension's version of a rule can take different ones, as
long as every call still suits it.

**A capture is ready to pass once some code has run,** in Raku, so
`<q> \w+ {} <close($<q>)>` needs its `{}`. A [code
assertion](#code-assertions) will do instead. Without either, Raku passes
nothing, and the match fails; here, it's an error when the grammar
compiles. Grammars built in Go don't need the block.

**A capture that can be made more than once is passed with a space between its
matches,** as in Raku. That can surprise you: where `<letter>+` matches "ab", what's
passed is "a b". For the text as it was, capture the whole of it, as
`$<word>=[ <letter>+ ]`, and pass `$<word>`. If it's made only once there are no spaces,
and if it's never made it's empty text, which matches anywhere.

**A `( … )` can use what was ready outside it,** until a `{}` or a code assertion runs
inside it. From then on only its own captures can be used there, as in Raku. So
`<q> {} ( \w+ <close($<q>)> )` works, and `<q> {} ( \w+ {} <close($<q>)> )` is an
error: group with `[ … ]` instead, or keep the value in a variable first, as
`:my $q = $<q>;`. A name that's captured both outside the `( … )` and in it is the one in
it, all the way through. A lookaround, such as `<?before … >`, is the same.

**After a `( … )` or a lookaround with a `{}` or a code assertion in it, nothing from
before it is ready,** as that `{}` was for the captures inside. Put another after it:
`<q> {} ( \w+ {} ) {} <close($<q>)>`.

**Protos can't take arguments,** as Raku doesn't pass them on to the
variants. A [dynamic variable](#variables) reaches them.

**`Args` starts a match at a rule that takes arguments,** as Raku's
`:args` does: `g.Find(text, Args("£"))`. Too few or too many panics.

**In failure reports,** a variable is shown with its value: "expected '£'
($currency)".

### Variables

A rule can declare variables of its own, and dynamic ones, which the rules
it calls can use too. The guide's [A value for every
rule](HOWTO.md#a-value-for-every-rule) has some of each, and [Variables in
Go](HOWTO.md#variables-in-go) builds them in Go.

| In Raku's syntax | In Go | What it is |
|---|---|---|
| `:my $x = 'a';` | `My("x", "a")` | declares a variable, which the rest of the rule can use, as `$x` |
| `:my $*CUR = '£';` | `My("*CUR", "£")` | declares a dynamic one, which the rules it calls can use too |
| `:my $x;` | `My("x", nil)` | declares one with no value yet |
| `$*CUR` | `Var("*CUR")` | the text of its value. It goes wherever `$x` does: in a string, a call or a code assertion |
| `token f($*CUR) { … }` | `Params(x, "$*CUR")` | a parameter that's dynamic |
| | `With("CUR", "£")` | gives every rule `$*CUR` for one match, as a `my $*CUR` around Raku's `.parse` does |

A variable's value is what an [argument](#rule-parameters) can be, and it's
matched as a parameter is. A capture needs a `{}` before it here too, as
`:my` doesn't make it ready. `~$<q>` is a capture's text, or an empty
string if it matched nothing, where `$<q>` is then no value.

**A variable belongs to the whole rule,** wherever it's declared. One
declared in a `[ … ]`, a `( … )` or a `<?before …>` is still there after it.
Declare the same one again, and it takes a new value, which for a dynamic
one can use the old: `:my $*IN = "$*IN  ";`. A parameter can't be declared
again.

**Going back undoes a `:my`.** When a branch, or one more of a repeat,
fails after setting a variable, the variable goes back to what it was, as
captures do. Raku's doesn't, which is one of the [differences from
Raku](#differences-from-raku). Here, `Salary` sets `$*PER` in its first
branch only, and `Pay` in both:

<!-- recipe: ExampleGrammar_Parse_variableUndone -->
```go
salary := grammar.MustCompile(`
grammar Salary {
    token TOP { [ '£' :my $*PER = 'year'; <n> k || '£' <n> ] <per> }
    token n   { \d+ }
    token per { ' a ' $*PER }
}`)
pay := grammar.MustCompile(`
grammar Pay {
    token TOP { [ '£' :my $*PER = 'year'; <n> k || '£' :my $*PER = 'day'; <n> ] <per> }
    token n   { \d+ }
    token per { ' a ' $*PER }
}`)
for _, text := range []string{"£45k a year", "£300 a year", "£300 a day"} {
	fmt.Println(text, salary.Parse(text).Defined(), pay.Parse(text).Defined())
}
```

```
£45k a year true true
£300 a year false false
£300 a day false true
```

<details>
<summary>The whole program</summary>

```go
package main

import (
	"fmt"

	"github.com/nukopian/grammar"
)

// A variable set in a branch that fails goes back to what it was, so set
// it in every branch.
func main() {
	salary := grammar.MustCompile(`
grammar Salary {
    token TOP { [ '£' :my $*PER = 'year'; <n> k || '£' <n> ] <per> }
    token n   { \d+ }
    token per { ' a ' $*PER }
}`)
	pay := grammar.MustCompile(`
grammar Pay {
    token TOP { [ '£' :my $*PER = 'year'; <n> k || '£' :my $*PER = 'day'; <n> ] <per> }
    token n   { \d+ }
    token per { ' a ' $*PER }
}`)
	for _, text := range []string{"£45k a year", "£300 a year", "£300 a day"} {
		fmt.Println(text, salary.Parse(text).Defined(), pay.Parse(text).Defined())
	}
}
```

</details>

On "£300 a year", the first branch sets `$*PER` to "year", and then fails,
as there's no `k`. In Raku, `$*PER` is still "year" in the second branch, so
`Salary` matches. Here it has no value again, so `per` fails. That has two
consequences:

- A grammar brought from Raku that relies on what a failed branch left,
  knowingly or not, stops matching those texts.
- A grammar tested only here can match other texts in Raku.

Set the variable in every branch, as `Pay` does, and the two agree. Raku
warns that `$*PER` is declared twice, but runs it.

**`$*CUR` is the nearest one:** the rule's own, or its caller's, or that
rule's caller's, and last the one `With` gave. Once the rule that declared
it has matched, it's gone. A rule that declares one hides its caller's from
its start, so until the `:my`, it has no value, even in the `:my` itself: to
add to the caller's, pass it as an argument.

**One that isn't there is an error,** a `*VariableError`, when a rule comes
to use it. `ParseErr`, `SubparseErr`, `FindErr` and `FindAllErr` return it,
and the others panic with it, as for [a limit](#runaway-matches). It can be
passed on, though, or assigned.

**A code assertion can't read one for itself,** as a Raku `sub` can, so pass
it: `<?{ atMost($/, $*MAX) }>`.

### Code assertions

Some checks only code can make: that a pay range's minimum is no more
than its maximum, or that a year is plausible. A code assertion calls a
Go function of yours in the middle of a match, and the match goes on only
if the function agrees. `<?{ name($/) }>` goes on if it returns true, and
`<!{ name($/) }>` if it returns false. You give the function its name
with `Assertion`, and pass that to `Compile`. The guide's [Checks only
code can make](HOWTO.md#checks-only-code-can-make) checks a pay range,
and here's one in a `regex`:

<!-- recipe: ExampleAssertion_backtracking -->
```go
hourly := grammar.Assertion("hourly", func(m *scalar.SV) bool {
	return m.At("max.~").Int() <= 100
})
g := grammar.MustCompile(`
grammar Rate {
    regex TOP { <min=num> '-' <max=num> <?{ hourly($/) }> }
    regex num { \d+ }
}`, hourly)
fmt.Println(g.Subparse("5-1234").At("~"))
```

```
5-12
```

<details>
<summary>The whole program</summary>

```go
package main

import (
	"fmt"

	"github.com/nukopian/grammar"
	"github.com/nukopian/scalar"
)

// In a regex, an assertion that says no sends the match back to try
// again: max gives back digits until hourly says yes.
func main() {
	hourly := grammar.Assertion("hourly", func(m *scalar.SV) bool {
		return m.At("max.~").Int() <= 100
	})
	g := grammar.MustCompile(`
grammar Rate {
    regex TOP { <min=num> '-' <max=num> <?{ hourly($/) }> }
    regex num { \d+ }
}`, hourly)
	fmt.Println(g.Subparse("5-1234").At("~"))
}
```

</details>

The first `max` it tries is 1234, and `hourly` says no. As a `regex`
backtracks, `\d+` gives back a digit at a time until `max` is 12, and
`hourly` says yes. In a `token`, nothing is given back, so the rule would
fail there.

**What the function is given** is the match so far, as Raku's `$/` is at
that point:

- Its text, `~`, runs from where the rule started to where the assertion
  is, and `from` and `to` are those places.
- It has the captures made so far, each with the `made` value its action
  gave it, if you passed `Actions`. So a check can read
  `min.amount.made`.
- Inside `( … )` it's the group's match, and inside a lookaround the
  lookaround's, without the rule's captures.
- It has no `made` value of its own, as its rule hasn't finished.
- It's read-only. A capture it hasn't got reads as undef, scalar's word
  for no value, and writing to it panics.

**Naming what it reads** makes an assertion cheaper. Each call builds the
match so far, with every capture in it, unless you name the captures the
function reads after it:

<!-- recipe: ExampleAssertion_reads -->
```go
pay := grammar.Assertion("pay", func(m *scalar.SV) bool {
	return len(m.At("cur").AV().Items()) > 0 || m.At("period").Defined()
}, "cur", "period")
g := grammar.MustCompile(`
grammar Pay {
    token TOP    { <cur>* <num> <period>? <?{ pay($/) }> }
    token cur    { '£' }
    token num    { \d+ }
    token period { ' per ' [ hour | day ] }
}`, pay)
for _, m := range g.FindAll("Ref 20417: £450, or 60 per hour").All() {
	fmt.Println(m.At("~"))
}
```

```
£450
60 per hour
```

<details>
<summary>The whole program</summary>

```go
package main

import (
	"fmt"

	"github.com/nukopian/grammar"
	"github.com/nukopian/scalar"
)

// An assertion that names the captures it reads is given only those: a
// list, for one the rule can capture more than once, and undef for one
// that hasn't matched.
func main() {
	pay := grammar.Assertion("pay", func(m *scalar.SV) bool {
		return len(m.At("cur").AV().Items()) > 0 || m.At("period").Defined()
	}, "cur", "period")
	g := grammar.MustCompile(`
grammar Pay {
    token TOP    { <cur>* <num> <period>? <?{ pay($/) }> }
    token cur    { '£' }
    token num    { \d+ }
    token period { ' per ' [ hour | day ] }
}`, pay)
	for _, m := range g.FindAll("Ref 20417: £450, or 60 per hour").All() {
		fmt.Println(m.At("~"))
	}
}
```

</details>

A named capture that hasn't matched reads as undef, or as an empty list
where the rule can capture it more than once. What's inside a named
capture is all there. Reading one you didn't name panics, saying which
assertion it was and what it names, so a function that's changed to read
another capture can't be misled by an undef. On a text full of figures, a
search with a check like this one took 1.10 ms building every capture,
and 0.71 ms naming two; [Engineering](#engineering) has more. A grammar
with no assertions pays nothing for them, but for lookbehinds, which can
be about 1% slower.

**Values** can be passed after the match: `<?{ atMost($/, $max) }>`, with
a function that takes them: `Assertion("atMost", fn)`, whose `fn` is a
`func(m *scalar.SV, args ...*scalar.SV) bool`. They're as they would be for [a rule](#rule-parameters), but a
capture needs no `{}` first. A variable or a capture with no value is
undef.

**A native assertion** is given a [native match](#native-matches), so
nothing is built for it, and it needn't name what it reads. It's made by
`Assertion("pay", fn)` too: the `fn` is a `func(m grammar.Match) bool`, or a
`func(m grammar.Match, args ...string) bool` for one that takes values,
which come as the text each stands for, `""` for none. The search
above took 0.33 ms with one, against 0.71 ms naming two captures
(`BenchmarkAssertNative`, 2026-12-31). It works with any call, and reads
what actions of either form made. The guide's [Native
checks](HOWTO.md#native-checks) has both.

**In a search, a rejected match isn't the end.** `Find` and `FindAll` go
on to the next position, which may be inside the text the check turned
down. With `\d+ <!{ big($/) }> ' hours'` rejecting more than 80, "up to
224 hours" gives "24 hours". Start such a rule with `<!after \d>`, so
that it can't begin inside a number, and it finds nothing there. Raku
does the same, both ways.

**Why check in the grammar,** rather than afterwards? A check in the
grammar stops a wrong match before it's made, and leaves room for a right
one. Afterwards, you can only throw the match away, and with `Outermost`
a long wrong match has already hidden the right one inside it.

**What the function should be.** It's called as the match reaches the
assertion, which may be many times, and on paths the match goes on to
abandon, so it should have no side effects. It runs on the goroutine
that's matching, so if you use a grammar from several at once, so is
your function. A panic in it isn't caught.

**The same grammar runs in Raku,** given a sub of the same name, here
`sub hourly($/) { +$<max> <= 100 }`. Any other code in the braces is an
error when the grammar compiles, and so is a name you didn't pass an
`Assertion` for. See [Differences from Raku](#differences-from-raku).

In a grammar built in Go, `Assert(name, fn, reads...)` and
`AssertNot(name, fn, reads...)` take the function itself. The name is for
failure reports, which show the assertion as `<?{ name($/) }>`. `AssertWith`
and `AssertNotWith` are for a function that takes values, which go after it. All
four take a native function too.

### Grammars built in Go

You can build a grammar from Go functions rather than text, which suits
one that's made by a program, or that needs a piece the syntax hasn't
got, such as `Re`. The guide's [A grammar in
Go](HOWTO.md#a-grammar-in-go) builds the tour's, and [Roles, protos and
extensions in Go](HOWTO.md#roles-protos-and-extensions-in-go) the rest.

`grammar.New("Pay")` starts a grammar, and `Token` and `Regex` add rules
to it. A rule's body is a `Node`, the Go type of every piece in the
tables above, and nodes nest: `Seq(Lit("£"), Plus(Digit))` is
`'£' \d+`. A quantifier, such as `Plus(x)`, is a `Quant`, which is a node
that also has the methods `Sep`, `SepTrailing` and `Frugal`.

`Compile` reports a mistake in a grammar at once. One built in Go is
checked when it's first used, and panics, unless you call its `Check`
method sooner, which returns the error, as the guide's [Finding mistakes
sooner](HOWTO.md#finding-mistakes-sooner) does.

However it was made, `Grammar.Name()` is its name, and `IsRole()` says
whether it's a role, which matters if a source's last declaration might
be one.

## Word lists

A word list holds words and phrases, each with a canonical value, the one
it stands for, so that "SWE" and "Software Developer" can both come back
as "Software Engineer". The grammar says where a job title goes, and the
list says what counts as one, so your synonyms stay out of the grammar.
The guide's [Word lists](HOWTO.md#word-lists) starts with a small one,
and its [Job titles](HOWTO.md#job-titles) has one with most of the
options.

`NewWordList("titles")` makes a list, a `WordList`, called `titles`. Pass
it to `Compile`, and `@titles` in the grammar matches it; in a grammar
built in Go, that's `Words(list)`. `WordList.Name()` gives the name back.

Finish a list before you search with it: adding to one while another goroutine is searching
is a data race. To take in new synonyms as your program runs, build a new list
and swap it in, as the guide's [Changing a word list while a program
runs](HOWTO.md#changing-a-word-list-while-a-program-runs) does.

A list matches the longest of its phrases that the text has at that
point, and keeps it: it never gives part of it back, even in a `regex`. The
one exception is a list written in a [lookbehind](#looking-behind), where any
of its phrases will do.

**In a branch after a `||`, a list goes in the order you added its phrases,** and the
first that the text has is the match. So with "per" added before "per annum",
`[ <amount> || @units ]` takes "per" from "per annum". It's how Raku has it: a `||` says to
try things in order, and that includes what's in the list. It's so
wherever the list is in the branch, as in `|| 'per ' @units`, unless it's beside a `|`, `&`
or `&&`. For the longest, as anywhere else, put the list in brackets,
`[ <amount> || [ @units ] ]`, or write `|`. In a grammar
built in Go, `Words(list)` is the longest wherever it is.

It doesn't look at where words end, so "Java" matches the start of
"JavaScript", unless you give the list [`WholeWords`](#options). Raku's
arrays, which it writes `@titles` too, match in the same way, and
everything below is grammar's own.

### Canonical values

When a rule is only a list, as `token title { @titles }` is, its match
has the phrase's canonical value as its `made` value, as if an action had
made it. If the rule has an action too, the action sees that value, and
can replace it. A named capture that's only a list has one as well, so a
list needn't have a rule of its own.

"Only a list" means that nothing else there matches text. Anchors,
lookarounds and the spaces a `rule` matches can be beside it, but not
`\s*`, nor a second list. A list that can match more than once, as in
`@titles+`, has a value only with nothing beside it, and only when all that it
matched is one phrase:

<!-- recipe: ExampleNewWordList_madeValues -->
```go
levels := grammar.NewWordList("levels", grammar.FoldCase()).Add("Senior", "Snr", "Sr")
for _, body := range []string{
	`@levels`,
	`@levels <!before ':'>`,
	`@levels \s*`,
	`$<level>=@levels \s*`,
} {
	g := grammar.MustCompile(`grammar Level { token TOP { `+body+` } }`, levels)
	m := g.Parse("snr")
	fmt.Printf("%-23s made %-7v level.made %v\n", body, m.At("made").Or("none"), m.At("level.made").Or("none"))
}
```

```
@levels                 made Senior  level.made none
@levels <!before ':'>   made Senior  level.made none
@levels \s*             made none    level.made none
$<level>=@levels \s*    made none    level.made Senior
```

<details>
<summary>The whole program</summary>

```go
package main

import (
	"fmt"

	"github.com/nukopian/grammar"
)

// A list gives a rule its canonical value when nothing else in the rule
// matches text of its own, and a named capture the same.
func main() {
	levels := grammar.NewWordList("levels", grammar.FoldCase()).Add("Senior", "Snr", "Sr")
	for _, body := range []string{
		`@levels`,
		`@levels <!before ':'>`,
		`@levels \s*`,
		`$<level>=@levels \s*`,
	} {
		g := grammar.MustCompile(`grammar Level { token TOP { `+body+` } }`, levels)
		m := g.Parse("snr")
		fmt.Printf("%-23s made %-7v level.made %v\n", body, m.At("made").Or("none"), m.At("level.made").Or("none"))
	}
}
```

</details>

The value is that of what the list matched, not of the whole match, so
spaces a `rule` takes in don't matter. A list that's repeated has a value
when it matched one phrase: `@levels?` does for "Snr", and `@levels+`
doesn't for "SnrSnr".

[`To` and `ToAll`](#into-go-structs-to-toall-and-values) read the value
in place of the text, so a struct gets "Senior" where the posting has
"Snr". The guide's [A title, part by
part](HOWTO.md#a-title-part-by-part) fills one so.

### Adding phrases

You can add phrases a group at a time in Go, or as synonym rules, which
is how a synonym store is likely to have them. The guide's [Rates from a
synonym store](HOWTO.md#rates-from-a-synonym-store) reads rules.

| Method | Adds |
|---|---|
| `Add(canonical, synonyms...)` | the canonical value and its synonyms, all meaning the canonical value |
| `AddAs(value, phrases...)` | the phrases, meaning the value, but not the value itself: `AddAs("2134", "Software engineer")` matches "Software engineer", and not "2134" |
| `AddRule(rule)` | one synonym rule |
| `AddRules(rules)` | a rule from each line |

`Add` and `AddAs` return the list, so calls can be chained. `AddRule` and
`AddRules` return an error for a rule they can't read.

A rule is in the format that the search engines Elasticsearch and Solr
use. Either all its phrases mean the first, or `=>` says what the ones on
its left mean:

<!-- recipe: ExampleWordList_AddRules_values -->
```go
list := grammar.NewWordList("list")
if err := list.AddRules(`
annum, year, yr, pa
hr, ph => Hour
pm => product manager, project manager
`); err != nil {
	fmt.Println(err)
	return
}
for _, phrase := range []string{"annum", "pa", "ph", "Hour", "pm", "product manager"} {
	fmt.Printf("%s: %q\n", phrase, list.Canonical(phrase))
}
```

```
annum: ["annum"]
pa: ["annum"]
ph: ["Hour"]
Hour: ["Hour"]
pm: ["product manager" "project manager"]
product manager: ["product manager"]
```

<details>
<summary>The whole program</summary>

```go
package main

import (
	"fmt"

	"github.com/nukopian/grammar"
)

// A rule's phrases mean its first, or, with =>, each value on the right,
// and each of those is a phrase meaning itself.
func main() {
	list := grammar.NewWordList("list")
	if err := list.AddRules(`
annum, year, yr, pa
hr, ph => Hour
pm => product manager, project manager
`); err != nil {
		fmt.Println(err)
		return
	}
	for _, phrase := range []string{"annum", "pa", "ph", "Hour", "pm", "product manager"} {
		fmt.Printf("%s: %q\n", phrase, list.Canonical(phrase))
	}
}
```

</details>

What's on the right of `=>` is a phrase too, meaning itself, as in
Elasticsearch. That's wrong for a value that names something else in the
text, and the `MapOnly()` option turns it off: with `legal notice, the
legal bit => legal`, a heading "Legal Notice" then means legal, and
"Legal Secretary" doesn't. The guide's [Headings that name something
else](HOWTO.md#headings-that-name-something-else) uses it. Under
`MapOnly`, a rule with nothing before `=>` would add nothing, so it's an
error.

A line in `AddRules` that ends with a comma carries on onto the next, so
a long rule can be wrapped. A blank line, or one that starts with `#`, is
skipped. To have a comma or `=>` in a phrase, put a backslash before it.

`WordLists(map[string]string{…}, options...)` makes several lists at
once, from each one's name and its rules, ready to pass to `Compile`.

### Options

An option changes what counts as a match, for one list wherever it's
used. You give options, each a `ListOption`, to `NewWordList` after the
name. The guide's [Job titles](HOWTO.md#job-titles) shows why postings
need most of them.

| Option | What it does |
|---|---|
| `FoldCase()` | Ignores case. Without it, a list ignores case only under `:i`, as in Raku. |
| `LooseSpacing()` | Takes any run of spaces, hyphens, dashes and underscores for any other, so "front-end" matches "front end". The text has to have one, so "frontend" doesn't match. |
| `JoinedSpacing()` | Lets the text leave a phrase's spacing out, so "front-end" matches "frontend". See [Joined spellings](#joined-spellings). |
| `Plurals()` | Matches each phrase's plural too. See [Plurals](#plurals). |
| `Forms(func(phrase string) []string)` | Matches the other forms of each phrase that your function gives. See [Forms](#forms). |
| `WholeWords()` | Matches a phrase only where it isn't part of a longer word, so "lead" doesn't match "leadership". |
| `ExactAcronyms()` | Keeps acronyms in capitals where case is otherwise ignored, so "IT" doesn't match "it". |
| `MapOnly()` | Doesn't make the values on the right of `=>` phrases. See [Adding phrases](#adding-phrases). |

Here's what each changes, on a list that already ignores case:

<!-- recipe: ExampleListOption_effects -->
```go
ing := func(phrase string) []string { return []string{strings.TrimSuffix(phrase, "e") + "ing"} }
for _, row := range []struct {
	name, phrase, text string
	option             grammar.ListOption
}{
	{"LooseSpacing", "front-end", "front – end", grammar.LooseSpacing()},
	{"JoinedSpacing", "front-end", "Frontend", grammar.JoinedSpacing()},
	{"Plurals", "secretary", "Secretaries", grammar.Plurals()},
	{"Forms", "manage", "Managing", grammar.Forms(ing)},
	{"WholeWords", "lead", "leadership", grammar.WholeWords()},
	{"ExactAcronyms", "IT", "make it work", grammar.ExactAcronyms()},
} {
	found := func(opts ...grammar.ListOption) bool {
		list := grammar.NewWordList("list", opts...).Add(row.phrase)
		g := grammar.MustCompile(`grammar List { token TOP { @list } }`, list)
		return g.Find(row.text).Defined()
	}
	fmt.Printf("%-13s %-11q in %-14q %-5v %v\n", row.name, row.phrase, row.text,
		found(grammar.FoldCase()), found(grammar.FoldCase(), row.option))
}
```

```
LooseSpacing  "front-end" in "front – end"  false true
JoinedSpacing "front-end" in "Frontend"     false true
Plurals       "secretary" in "Secretaries"  false true
Forms         "manage"    in "Managing"     false true
WholeWords    "lead"      in "leadership"   true  false
ExactAcronyms "IT"        in "make it work" true  false
```

<details>
<summary>The whole program</summary>

```go
package main

import (
	"fmt"
	"strings"

	"github.com/nukopian/grammar"
)

// What each option changes: whether a list of one phrase, which already
// ignores case, finds a match in a text without the option and with it.
func main() {
	ing := func(phrase string) []string { return []string{strings.TrimSuffix(phrase, "e") + "ing"} }
	for _, row := range []struct {
		name, phrase, text string
		option             grammar.ListOption
	}{
		{"LooseSpacing", "front-end", "front – end", grammar.LooseSpacing()},
		{"JoinedSpacing", "front-end", "Frontend", grammar.JoinedSpacing()},
		{"Plurals", "secretary", "Secretaries", grammar.Plurals()},
		{"Forms", "manage", "Managing", grammar.Forms(ing)},
		{"WholeWords", "lead", "leadership", grammar.WholeWords()},
		{"ExactAcronyms", "IT", "make it work", grammar.ExactAcronyms()},
	} {
		found := func(opts ...grammar.ListOption) bool {
			list := grammar.NewWordList("list", opts...).Add(row.phrase)
			g := grammar.MustCompile(`grammar List { token TOP { @list } }`, list)
			return g.Find(row.text).Defined()
		}
		fmt.Printf("%-13s %-11q in %-14q %-5v %v\n", row.name, row.phrase, row.text,
			found(grammar.FoldCase()), found(grammar.FoldCase(), row.option))
	}
}
```

</details>

**With `WholeWords`,** the longest phrase that ends where a word does
still wins. A phrase that starts or ends with punctuation needn't have a
word's edge there, so "c++" matches in "c++17". Digits are part of a
word, as in Raku, so "pa" in "£45000pa" isn't a whole one. For a unit
that follows a figure, leave the option off and check only its end:
`@units <!before \w>`.

**With `ExactAcronyms`,** an acronym is a word of two or more capitals,
perhaps with a plural s, such as "NHS" or "PMs". The rest of the phrase
still ignores case, so "NHS trust" matches "NHS Trust", and not "nhs
trust".

#### Joined spellings

Postings write "on site", "on-site" and "onsite" for the same thing.
`LooseSpacing` covers the first two and `JoinedSpacing` the third, so
with both, one phrase covers them all. The guide's [Job
titles](HOWTO.md#job-titles) uses the pair on "frontend":

<!-- recipe: ExampleJoinedSpacing_spellings -->
```go
places := grammar.NewWordList("places",
	grammar.FoldCase(), grammar.LooseSpacing(), grammar.JoinedSpacing()).
	Add("On-site", "on site")
g := grammar.MustCompile(`grammar Place { token TOP { @places } }`, places)
found, err := grammar.ToAll[string](g.FindAll("on site, On-Site, on – site, ONSITE"))
fmt.Printf("%q %v\n", found, err)
```

```
["On-site" "On-site" "On-site" "On-site"] <nil>
```

<details>
<summary>The whole program</summary>

```go
package main

import (
	"fmt"

	"github.com/nukopian/grammar"
)

// With LooseSpacing and JoinedSpacing, one phrase, written spaced, covers
// every way of spacing it.
func main() {
	places := grammar.NewWordList("places",
		grammar.FoldCase(), grammar.LooseSpacing(), grammar.JoinedSpacing()).
		Add("On-site", "on site")
	g := grammar.MustCompile(`grammar Place { token TOP { @places } }`, places)
	found, err := grammar.ToAll[string](g.FindAll("on site, On-Site, on – site, ONSITE"))
	fmt.Printf("%q %v\n", found, err)
}
```

</details>

Write the spaced form in the list. From "on site" it's clear that
"onsite" is the same, but nothing in "onsite" says where a space would
go. Each space can be left out or not, separately, so "full stack web
developer" matches "fullstack web developer" too.

Two words run together can make a different one: "pen is" would match
"penis". A phrase in the list as it's written always beats a joined
reading of another, so where the joined word means something else, add it
as a phrase of its own. `Ambiguous` doesn't report these, so read your
two-word phrases with this in mind before you turn the option on.

Looking for joined spellings costs a little: finding a phrase in a
sentence took 1.86 µs with the option, and 1.63 µs without
(`BenchmarkListJoined` and `BenchmarkListExact`, 2026-12-31).

#### Plurals

Postings use both "Care Assistant" and "Care Assistants". With `Plurals`,
a phrase matches its plural too, meaning the same, as "Developers" does in
the guide's [Job titles](HOWTO.md#job-titles):

<!-- recipe: ExamplePlurals_regular -->
```go
roles := grammar.NewWordList("roles", grammar.FoldCase(), grammar.Plurals()).
	Add("Care Assistant", "carer").Add("Secretary")
g := grammar.MustCompile(`grammar Role { token TOP { @roles } }`, roles)
found, err := grammar.ToAll[string](g.FindAll("care assistants, carers and secretaries"))
fmt.Printf("%q %v\n", found, err)
```

```
["Care Assistant" "Care Assistant" "Secretary"] <nil>
```

<details>
<summary>The whole program</summary>

```go
package main

import (
	"fmt"

	"github.com/nukopian/grammar"
)

// With Plurals, a phrase matches its regular plural, and means the same.
func main() {
	roles := grammar.NewWordList("roles", grammar.FoldCase(), grammar.Plurals()).
		Add("Care Assistant", "carer").Add("Secretary")
	g := grammar.MustCompile(`grammar Role { token TOP { @roles } }`, roles)
	found, err := grammar.ToAll[string](g.FindAll("care assistants, carers and secretaries"))
	fmt.Printf("%q %v\n", found, err)
}
```

</details>

Only the last word changes, by the regular rules of English:

| Last word ends in | Plural | Examples |
|---|---|---|
| s, x, z, ch, sh | -es | coach → coaches, box → boxes |
| a consonant then y | y → -ies | secretary → secretaries |
| any other letter | -s | engineer → engineers, day → days, PM → PMs |
| anything but a letter | none | "level 2", "c++" |

Rules this simple get some words wrong, but harmlessly: "sales" gets
"saleses", which no posting will have. Add irregular plurals, such as
"people", as synonyms. For other forms of a word, such as
"visiting" for "visit", use [`Forms`](#forms).

A phrase you add always beats a plural made from another, whichever came
first. With "new" and "news" both in a list, "news" means news. The
options combine too: with `JoinedSpacing` as well, "front end developer"
matches "frontend developers".

#### Forms

`Forms` takes a function that gives a phrase's other forms, and each
matches too, meaning the same. The guide's [Other forms of a
phrase](HOWTO.md#other-forms-of-a-phrase) has one that gives "visiting
clients" for "visit clients". The rules are the function's, so they can be
for any language.

- **What the function is given:** each phrase you add, synonyms included,
  whole, in NFC, with single spaces, and its case as you wrote it, even
  under `FoldCase`.
- **What it returns:** the phrase's other forms, whole too, or nil. The
  list ignores stray spaces, empty forms and the phrase itself.
- **A phrase you add always beats a form made from another,** whichever
  came first, as with `Plurals`. With "build" and "building" both in a
  list, "building" means building.
- **A form that two phrases share means both,** as "bathing" does for
  "bath" and "bathe". A match gets the first as its canonical value, and
  `Canonical` gives you both.
- **More than one function is fine,** such as one for each language, and
  `Plurals` as well. Each sees only the phrase you added, never a form that
  another made, so a function that wants a form's plural returns it.
- **The forms don't show** in `Phrases`, `Len` or `Ambiguous`. To see what
  a function makes, call it on each of `Phrases()`, which are in lower case
  under `FoldCase`.

The forms are made once, as you add the phrase. The list is bigger for
them, but matching works as it does for any other phrase.

### Reading a list back

A list can tell you what's in it, so a test can check one that comes from
a file or a store before a grammar relies on it, as the guide's [Checking
a word list](HOWTO.md#checking-a-word-list) does.

| Method | Gives |
|---|---|
| `Phrases()` | the phrases, sorted, and in lower case if the list ignores case, but for acronyms `ExactAcronyms` keeps |
| `Len()` | how many there are |
| `Canonical(phrase)` | everything the phrase means, in the order it was added, or nothing if it isn't in the list |
| `Canonicals()` | the canonical values, each once, in the order they were first added |
| `Ambiguous()` | the phrases that mean more than one thing, with what each means |

**A phrase can mean two things,** as "PM" does when it's added for both
product manager and project manager. A match gets the first as its
canonical value. `Canonical` gives you both, so your program can decide
from what's around it, or ask something that can, such as a language
model.

`Canonical` knows the spellings the options allow: with `JoinedSpacing`,
`Canonical("onsite")` is what "on site" means, and with `Plurals`,
`Canonical("PMs")` is what "PM" means, as it does the forms `Forms` made. The others show only what you
added, so a list reads back as you wrote it.

As `Canonicals` keeps the order they were added in, the order of a rules
file can say something: which value wins when a text has phrases of two,
for instance.

### Changing a list

Fill a list before you search with it. The guide's [Rates from a synonym
store](HOWTO.md#rates-from-a-synonym-store) does it all before `Compile`.
A list isn't safe to change while a search is using it, so to refresh one
in a program that's running, make a new list and a new grammar with it.

Between searches it's safe, and the next search sees the new phrases, but
it's slow. Any change to a list, or compiling another grammar, has every
grammar work out again where its matches can start and what they need. With a
list of 4 job titles, that and the search took about 8 µs, where the search
alone takes 1; with 40 it took about 30 µs, with 450, 250, and with 1,000, 530
(2026-12-31; [record](changes/2026-0069-a-quick-phrase-check-for-long-lists.md)).
For a grammar whose own lists haven't changed, it takes up to a third or so less.

A longer list isn't a slower one to match. Its phrases are kept as a
tree that shares their beginnings, so matching follows the text one
character at a time, however many phrases there are.

## Pattern lists

Some families of things are patterns rather than phrases, such as amounts
written `45k`, `45,000` or `45.5k`. A pattern list holds patterns as
data, each written as the body of a `regex` is, and `<@name>` in a grammar
matches them, as Raku's `<@array>` does. The guide's [Pattern
lists](HOWTO.md#pattern-lists) finds working hours with one, and [Regexes
you already have](HOWTO.md#regexes-you-already-have) reads job
references.

`NewPatternList("hours", patterns...)` makes a `PatternList`, or returns
an error that names the first pattern that doesn't compile, where Raku
fails only when it comes to match it. `MustPatternList` panics instead,
which suits a list written in your program. Pass the list to `Compile`,
as you would a word list. `PatternList.Name()` gives its name back.

`<@name>` tries every pattern and takes the longest match, or the first
in the list of any that match as much. If what follows then fails, no other
pattern is tried. In a `token`, that's the end of it. In a `regex`, the pattern that
was chosen can give back some of what it took, as anything else can there: with the
pattern `\d+`, `regex { <@numbers> 0 }` matches "450". Both are as in Raku. Written in
a [lookbehind](#looking-behind), it finds any match of any pattern instead.

Rakudo 2025.11 gets two things wrong with these, and grammar doesn't copy them. In a
`regex`, once a second `<@name>` has been tried, it doesn't go back to the first, so `<@p> <@p> 1b`,
with the patterns `a+` and `1b`, doesn't match "aaa1b". And it keeps each pattern's first compiled form, so one
that was first used under `:i` ignores case from then on, wherever it's used.

**What a pattern can use.** A pattern can call the grammar's rules, such
as `<amount>`, and Raku's, such as `<alpha>`. If the grammar doesn't have
the rule, that's an error when the grammar compiles. A `:i` before
`<@name>` reaches into the patterns. A pattern can't use a word list.

**Spaces in a pattern mean nothing,** even when it's a `rule` that uses
the list: `per annum` matches "perannum". Write `per \s+ annum`, or quote
it, as `'per annum'`.

**Nothing is captured,** by `<@name>` or by what's inside a pattern, as
in Raku. To keep what it matched, name it: `$<period>=<@periods>`.

Word lists and pattern lists are separate so that your synonyms are never
read as patterns by mistake: "C++" is a phrase in one, and an error in
the other.

## Roles

A role is a set of rules for grammars to share. If a pay grammar and a
bonus grammar both need to read money, you can write its rules once, in a
role, and each grammar takes them in with `does`. The guide's [Sharing
rules between grammars](HOWTO.md#sharing-rules-between-grammars) does
just that.

The rules become the grammar's own, as if you had written them there. So
they can call the grammar's rules, and a role can leave some for the
grammar to fill in. Here, the role's `money` calls `amount`, which only
the grammar has:

<!-- recipe: ExampleGrammar_Find_roleCallsBack -->
```go
g := grammar.MustCompile(`
role Pay {
    token money  { '£' <amount> }
    token period { \s* [ per | a | '/' ] \s* <unit> }
    token unit   { annum | week }
}
grammar Salary does Pay {
    token TOP    { <money> <period>? }
    token amount { \d+ [ ',' \d ** 3 ]* }
}`)
m := g.Find("Salary: £30,000 per annum")
fmt.Println(m.At("money.amount.~"), m.At("period.unit.~"))
```

```
30,000 annum
```

<details>
<summary>The whole program</summary>

```go
package main

import (
	"fmt"

	"github.com/nukopian/grammar"
)

// A role's rules can call rules the role doesn't have: Pay's money calls
// amount, which Salary, the grammar that takes Pay in, defines.
func main() {
	g := grammar.MustCompile(`
role Pay {
    token money  { '£' <amount> }
    token period { \s* [ per | a | '/' ] \s* <unit> }
    token unit   { annum | week }
}
grammar Salary does Pay {
    token TOP    { <money> <period>? }
    token amount { \d+ [ ',' \d ** 3 ]* }
}`)
	m := g.Find("Salary: £30,000 per annum")
	fmt.Println(m.At("money.amount.~"), m.At("period.unit.~"))
}
```

</details>

When the same name turns up twice, as in Raku:

- **The grammar's own rule wins** over the role's, and that of a grammar
  extending it wins over both.
- **Two roles with a rule of the same name are an error,** unless the
  grammar has one of its own, which settles it.

A role can take in other roles. If it calls a rule that neither it nor
the grammar has, that's an error when the grammar compiles, not when the
role does.

In a grammar built in Go, `grammar.NewRole("Pay")` starts a role, `Token`
and `Regex` add its rules, and `g.Does(role)` takes it in, before or after
g's own rules are added. The guide's [Roles, protos and extensions in
Go](HOWTO.md#roles-protos-and-extensions-in-go) shows all three.

### Protos

A proto is a rule that other grammars can add to. It's a family of rules
under one name, called variants, each one way of writing the same thing,
such as a pay period. An alternation, `[ annum | hour ]`, does the same
job until another grammar needs one more way: then someone has to edit
it. With a proto, the other grammar adds a variant, and the first stays
as it is. The guide's [Working hours](HOWTO.md#working-hours) starts with
one, and here a grammar extends one:

<!-- recipe: ExampleGrammar_Find_protoExtended -->
```go
pay := grammar.MustCompile(`
grammar Pay {
    token TOP    { '£' $<amount>=[ \d+ ] \s* <period> }
    proto token period {*}
    token period:sym<annum> { :i [ per \s+ annum | 'p.a.' | pa ] }
    token period:sym<hour>  { :i per \s+ hour }
}`)
payUK := grammar.MustCompile(`
grammar PayUK is Pay {
    token period:sym<week> { :i [ per \s+ week | pw ] }
    token period:sym<hour> { :i [ per \s+ hour | ph ] } # replaces Pay's
}`, pay)
for _, text := range []string{"£40000 pa", "£600 pw", "£18 ph"} {
	fmt.Println(text, pay.Find(text).Defined(), payUK.Find(text).Defined())
}
```

```
£40000 pa true true
£600 pw false true
£18 ph false true
```

<details>
<summary>The whole program</summary>

```go
package main

import (
	"fmt"

	"github.com/nukopian/grammar"
)

// An extension adds variants to a proto, and replaces its parent's
// variant of the same name.
func main() {
	pay := grammar.MustCompile(`
grammar Pay {
    token TOP    { '£' $<amount>=[ \d+ ] \s* <period> }
    proto token period {*}
    token period:sym<annum> { :i [ per \s+ annum | 'p.a.' | pa ] }
    token period:sym<hour>  { :i per \s+ hour }
}`)
	payUK := grammar.MustCompile(`
grammar PayUK is Pay {
    token period:sym<week> { :i [ per \s+ week | pw ] }
    token period:sym<hour> { :i [ per \s+ hour | ph ] } # replaces Pay's
}`, pay)
	for _, text := range []string{"£40000 pa", "£600 pw", "£18 ph"} {
		fmt.Println(text, pay.Find(text).Defined(), payUK.Find(text).Defined())
	}
}
```

</details>

`proto token period {*}` declares the family, and each variant is named
for it, with a name of its own after `:sym`. `PayUK` adds `week`. Its
`hour` replaces `Pay`'s, as the names are the same.

A call to a proto keeps the variant it chose: if what follows fails, no
other is tried, even in a `regex`. A variant that's a `regex` itself can
still match another way, if the rule that calls the proto is a `regex`
too.

**Which variant matches.** A call to `<period>` tries the variants that
the grammar has, from its own rules, its parents' and its roles', in the
order an alternation tries its branches: the one with the longest
[declarative prefix](#one-thing-or-another-or-both) first, or the first
declared of any as long. It takes the first that matches, and keeps it,
as in Raku: if what follows fails, no other is tried, even in a `regex`.

**What comes back.** The match is captured as `period`, whichever variant
it was. The variant's action runs, and the proto's own, if you wrote one,
doesn't. In a map of actions, its key is the variant's whole name,
`"period:sym<hour>"`. As a method, it's `PeriodSymHour`. A name that isn't
a word, as in `op:sym<+>`, can only be a key.

**`<sym>`,** inside a variant, matches the text in its angle brackets,
and captures it as `sym`: in `token unit:sym<year> { <sym> s? }`, it
matches "year". It's exact about case, even under `:i`, as in Raku.
Write `:sym«…»` when the text has an angle bracket in it.

In a grammar built in Go, `g.Proto("period")` declares the family, `Token`
and `Regex` add variants by their whole names, and `Sym()` is `<sym>`.

### Several parents

A grammar can extend more than one other, and has the rules of them all.
You write `grammar Pay is Salary is Period { … }`, as the guide's
[Sharing rules between grammars](HOWTO.md#sharing-rules-between-grammars)
does, or `salary.Extend("Pay", period)` in Go.

A rule is looked for in the grammar itself first, with its roles, then in
its parents, in the order you wrote them. When one of them calls a rule,
that's looked for in the same way, starting from the grammar you're
matching with, so its own version is used wherever the call is.

There's one twist, for parents that share a parent. That one comes after
all of them, so what any of them changed is found before what it had to
begin with:

<!-- recipe: ExampleGrammar_Extend_sharedParent -->
```go
g := grammar.MustCompile(`
grammar Pay {
    token TOP  { '£' \d+ <each> <unit> }
    token each { ' per ' }
    token unit { year }
}
grammar Weekly is Pay { token each { ' a ' | ' per ' } }
grammar Hourly is Pay { token unit { hour } }
grammar Both is Weekly is Hourly { }`)
for _, text := range []string{"£18 a hour", "£18 per year"} {
	fmt.Println(text, g.Parse(text).Defined())
}
```

```
£18 a hour true
£18 per year false
```

<details>
<summary>The whole program</summary>

```go
package main

import (
	"fmt"

	"github.com/nukopian/grammar"
)

// Where parents share a parent of their own, each comes before it: Weekly
// inherits Pay's unit, but Hourly's own is found first, though Weekly is
// written first.
func main() {
	g := grammar.MustCompile(`
grammar Pay {
    token TOP  { '£' \d+ <each> <unit> }
    token each { ' per ' }
    token unit { year }
}
grammar Weekly is Pay { token each { ' a ' | ' per ' } }
grammar Hourly is Pay { token unit { hour } }
grammar Both is Weekly is Hourly { }`)
	for _, text := range []string{"£18 a hour", "£18 per year"} {
		fmt.Println(text, g.Parse(text).Defined())
	}
}
```

</details>

`Both` has `Weekly`'s `each` and `Hourly`'s `unit`. This order is called
C3, and Raku's classes use it too. An order that contradicts the
parents' own, such as `is Pay is Weekly` where `Weekly` extends `Pay`, is
an error, and so is naming a parent twice, or a role with `is`.

**A role or a parent?** Use a role for rules that need others to complete
them, or that you bring together from several places: a clash of names is
an error, so you find out. Use a parent for a grammar that works on its
own. Between two parents a clash is settled by their order, without a
word. A parent has to be complete here, as each grammar is checked when
it's compiled, though Raku would let one call a rule that only its
extensions have.

## The match

A match is what `Parse`, `Find` and the rest give you when the text
matches: the text, where it was, and the captures inside it, each of them
a match too. It's a hash, a set of values looked up by name, in
[scalar](https://github.com/nukopian/scalar)'s data, so you read it with
scalar's methods. The guide's [Reading a
match](HOWTO.md#reading-a-match) is the place to start.

| Key | Holds |
|---|---|
| `~` | the text that matched |
| `from`, `to` | where it starts and ends, in characters |
| `made` | the value the rule's action returned, or its word list's canonical value, if it has either |
| a capture's name | that capture's match, or a list of them |
| `0`, `1` and on | captures by position, from `( … )` |

As the first four are the match's own, a capture can't be called `from`,
`to` or `made`: that's an error when the grammar compiles.

**One match or a list?** A capture that could match more than once is
always a list, even when it matched once, and an empty one when it didn't
match at all. That's any capture under `*`, `+` or `**`, and any name used
twice in a rule. Any other is one match, or isn't there. The grammar
decides, not the text, as in Raku, so your program can count on the shape:

<!-- recipe: ExampleGrammar_Parse_whatAMatchHolds -->
```go
g := grammar.MustCompile(`
grammar Pay {
    token TOP  { <num> <unit>? <tag>* }
    token num  { \d+ }
    token unit { ' per ' [ hour | day ] }
    token tag  { ' ' <:Lu>+ }
}`)
m := g.Parse("45")
fmt.Println(m.Dump())
fmt.Println(m.At("num.~"), m.At("unit.~").Or("no unit"))
```

```
{
  from => 0,
  num => {
    from => 0,
    to => 2,
    "~" => 45,
  },
  tag => [],
  to => 2,
  "~" => 45,
}
45 no unit
```

<details>
<summary>The whole program</summary>

```go
package main

import (
	"fmt"

	"github.com/nukopian/grammar"
)

// What a match holds: num matched once, tag can match more than once, so
// it's a list, though it matched nothing, and unit, which didn't match,
// isn't there.
func main() {
	g := grammar.MustCompile(`
grammar Pay {
    token TOP  { <num> <unit>? <tag>* }
    token num  { \d+ }
    token unit { ' per ' [ hour | day ] }
    token tag  { ' ' <:Lu>+ }
}`)
	m := g.Parse("45")
	fmt.Println(m.Dump())
	fmt.Println(m.At("num.~"), m.At("unit.~").Or("no unit"))
}
```

</details>

**Two names for one match.** `<min=money>` captures under `min` and
`money`. Both are the same match, not copies, and its action runs once.

**Reading never changes a match.** A capture that isn't there reads as
undef, scalar's word for no value, and stays missing afterwards, from
`Exists` and from the match's JSON too. That's Raku's way. Other scalar
data makes what's missing as you read through it, as Perl does, and each
match has that turned off, with scalar's `Autovivify(false)`, inside an
action or a code assertion as well as in the result. You can
write into a match, but there's little need: `Values` and `To` make new
values from it.

### Reading the text: `~`

A capture is a whole match, so to get its text, add `.~` to its path:
`m.At("unit")` is the match, and `m.At("unit.~")` its text, such as
"week". The guide's [Reading a match](HOWTO.md#reading-a-match) does it
throughout.

It's an easy thing to leave off. `m.At("unit").Str()` is then the hash as
a string, such as `HASH(0xc000124030)`, as in Perl. A list needs an index
before it: `m.At("money.0.~")` is the first one's text. If the capture
isn't there, `m.At("unit.~")` is undef, so `Or` and `Defined` work on it
as they do on anything.

The name is Raku's, where `~` turns a value into a string, and `~$<unit>`
is the unit's text. No capture can clash with it, as a rule can't be
called `~`.

### Captures in order: `Caps` and `Chunks`

A match keeps each name's captures in order, but not the order of
different names. In "Senior Engineer (Remote, Contract)", you can see
that there's an arrangement and a contract, but not which came first.
`grammar.Caps(m)` gives the captures in the order the text has them, as
Raku's `.caps` does, and the guide's [Captures in
order](HOWTO.md#captures-in-order) prints a title's.

`grammar.Chunks(m)` gives the text between them too, under `~`, as Raku's
`.chunks` does. Put together, the chunks are the whole text, unless one
capture is inside another, which suits marking up the parts of a title,
or seeing what a grammar left out.

A [native match](#native-matches) has both as methods, `m.Caps()` and
`m.Chunks()`.

Both go by where a capture starts, then by where it ends:

- A capture that matched several times comes once for each, in its own
  place, so a repeat's captures are interleaved.
- A match with two names comes under both.
- Captures at the very same place come in order of name. In Raku, their
  order changes from one run to the next.
- Captures inside a longer one, as in `$<k>=[ … ]`, come beside it, each
  in its own place. `Chunks` gives the text between them too, though the
  longer one already has it, as in Raku.

### Checking paths: `CheckPath`

A capture's name spelt wrong reads as undef, just as one that didn't
match does, so `m.At("min.amont")` fails without a word. `CheckPath` takes
a path and says whether any text could give it a value, and if not, what's
wrong with it. It needs only the grammar, not a match. Raku has nothing
like it.

It's meant for tests. Put the paths your program reads in a list, and
check each, and a typo fails a test, as does a capture that has moved.
The guide's [Paths that can't match](HOWTO.md#paths-that-cant-match)
shows what it says of a typo. It says when a list needs an index, too:

<!-- recipe: ExampleGrammar_CheckPath_lists -->
```go
g := grammar.MustCompile(`
grammar Range {
    token TOP   { <money> '-' <money> }
    token money { '£' <num> }
    token num   { \d+ }
}`)
fmt.Println(g.CheckPath("money[0].num.~"))
fmt.Println(g.CheckPath("money.num.~"))
```

```
<nil>
grammar Range: path "money.num.~": money is a list of matches, as it can capture more than once: index it, as money[0]
```

<details>
<summary>The whole program</summary>

```go
package main

import (
	"fmt"

	"github.com/nukopian/grammar"
)

// A capture that can match more than once is a list, so a path into it
// needs an index: CheckPath says so.
func main() {
	g := grammar.MustCompile(`
grammar Range {
    token TOP   { <money> '-' <money> }
    token money { '£' <num> }
    token num   { \d+ }
}`)
	fmt.Println(g.CheckPath("money[0].num.~"))
	fmt.Println(g.CheckPath("money.num.~"))
}
```

</details>

A path starts at `TOP`, or at the rule you name with `Rule(name)`. A nil
error means that some text could give it a value, not that every text
does: an optional capture may still be missing. A few steps are special:

- `~`, `from` and `to` have nothing inside them.
- `made` can be anything an action returns, so any steps after it pass.
- A capture inside `$<k>=[ … ]` is beside `k`, not in it, and the error
  gives the path that reads it.
- A proto's capture may be any of its variants, so a step that one of
  them has will pass.

A path that isn't written properly is an error from `scalar.CheckPath`.

### Native matches

`ParseNative` gives the same match as `Parse`, as a `Match`: plain Go
values, read from the places in the text that the grammar found. Nothing is
built until you read it, so it's much quicker. The guide's [Plain Go
values, sooner](HOWTO.md#plain-go-values-sooner) reads pay that way.

| Scalar | Native |
|---|---|
| `g.Parse(text)` | `g.ParseNative(text)` |
| `g.Subparse(text)` | `g.SubparseNative(text)` |
| `g.Find(text)` | `g.FindNative(text)` |
| `g.FindAll(text)` | `g.FindAllNative(text)`, a `[]Match` |
| `g.ParseErr(text)` | `g.ParseErrNative(text)` |
| `g.SubparseErr(text)` | `g.SubparseErrNative(text)` |
| `g.FindErr(text)` | `g.FindErrNative(text)` |
| `g.FindAllErr(text)` | `g.FindAllErrNative(text)`, a `[]Match` |
| `g.Split(text)` | `g.SplitNative(text)`, a `[]string` |

They take the same [options](#options), match exactly as the others do, and
give the same [errors](#errors). The guide's [Native calls that say
why](HOWTO.md#native-calls-that-say-why) has the last five. When nothing
matches, `FindAllNative` and `FindAllErrNative` give nil.

**A grammar can be declared native,** with `Native()`, and its own calls then
give native matches: on a `*NativeGrammar`, `Parse` is `ParseNative`, and so on
through the table. The guide's [Declaring a grammar
native](HOWTO.md#declaring-a-grammar-native) does it, and lists what to look for
in the code that reads the matches.

| An ordinary grammar's | Gives | A native grammar's | Gives |
|---|---|---|---|
| `Grammar.Parse`, `Grammar.Subparse`, `Grammar.Find` | scalar data | `NativeGrammar.Parse`, `NativeGrammar.Subparse`, `NativeGrammar.Find` | a `Match` |
| `Grammar.FindAll` | an array of scalar data | `NativeGrammar.FindAll` | a `[]Match` |
| `Grammar.ParseErr`, `Grammar.SubparseErr`, `Grammar.FindErr`, `Grammar.FindAllErr` | the same, and an error | `NativeGrammar.ParseErr`, `NativeGrammar.SubparseErr`, `NativeGrammar.FindErr`, `NativeGrammar.FindAllErr` | the same, and an error |
| `Grammar.Split` | an array | `NativeGrammar.Split` | a `[]string` |

The calls that say which match they give work on both, and give the same from
either: `ParseNative` and the others above, and `ParseScalar`,
`SubparseScalar`, `FindScalar`, `FindAllScalar`, `ParseErrScalar`,
`SubparseErrScalar`, `FindErrScalar`, `FindAllErrScalar` and `SplitScalar`.

- **It's the same grammar,** not a copy, with its rules. It's inside the native
  one, as `Hours.Grammar`, for a function that takes a `*Grammar`.
- **Everything else is the grammar's own:** `Name`, `Check`, `CheckPath` and
  `EBNF`. `Compile` takes either, for another grammar to extend.
- **`Native` goes last.** `Token`, `Regex`, `Proto`, `Does` and `Extend` give an
  ordinary grammar, whichever kind they're called on.
- **It decides what the calls give,** and not what your functions are given. An
  [action](#actions) or a [code assertion](#code-assertions) takes scalar data
  or a `Match` by how it's written, and either kind works with either grammar.

| Method | Gives | In scalar data |
|---|---|---|
| `Match.Defined` | whether there was a match | `m.Defined()` |
| `Match.Text`, `Match.String` | the text that matched | `m.At("~")` |
| `Match.From`, `Match.To` | where it starts and ends, in characters | `m.At("from")`, `m.At("to")` |
| `Match.At` | what a path ends at, as scalar data | `m.At("min.num.~")` |
| `Match.TextOr` | the text, or a default if there's no match; a match of no text gives `""`, not the default | `m.At("num.~").Or("none")` |
| `Match.Get` | a capture, or the first, if it matched more than once | `m.At("num")` |
| `Match.All` | every match of a capture | `m.At("num")`, as an array |
| `Match.Caps` | the captures in the text's order | `grammar.Caps(m)` |
| `Match.Chunks` | the captures, with the text between them, each a `Match`, under `~` | `grammar.Chunks(m)` |
| `Match.Made` | what the match's action returned, or a word list's canonical value | `m.At("made")` |
| `Match.Scalar` | the match as scalar data | |
| `Match.MarshalText` | its text, for JSON | |

- **No match** is a `Match` too, the zero one. Reading it gives nothing, and
  never panics, so `m.Get("max").Get("amount").Text()` is empty if there's
  no `max`. A misspelt name reads the same way, as it does with `At`.
- **`At` reads what scalar's `At` reads,** and gives the same data: a capture,
  a list, an element such as `skill[-1]`, a match's `~`, `from`, `to` and
  `made`, and on into what an action made. A step that isn't there gives undef,
  a malformed path panics, and [`CheckPath`](#checking-paths-checkpath) holds
  for both. The guide's [A path, or a
  default](HOWTO.md#a-path-or-a-default) uses it.
- **`At` makes only what the path ends at,** each time you ask, so writing to it
  changes nothing in the match, unless it's data that an action
  [shares](#actions). A piece of text takes about 105 ns, where `Get`
  takes 40. Parsing pay and reading four pieces by path takes 2.4 µs, against
  5.4 µs with `Parse` (`BenchmarkMatchAt`, 2026-12-31).
- **What a scalar action writes to the match it's given** is in what `Parse`
  gives, and not in a native match, whether `At`, `To` or `ToNative` reads it or
  `Scalar` builds it. Return a value from the action instead, as `made` is the
  same in both.
- **`Get` and `All` panic for `~`, `from`, `to` and `made`,** as no capture can
  be called any of them. The message names the method to use.
- **`Made` is an `any`,** holding what the action returned, untouched. In
  scalar data it becomes a scalar.
- **A `Match` in other data is its text:** as JSON, and as scalar data,
  where a native action given to `Parse` returns one of its captures. One
  that isn't there makes nothing.
- **`Scalar` builds the match afresh** at each call, with copies of what the
  actions returned, and without running one again.
- **A `Match` is read-only,** so several goroutines can read one. It keeps
  the whole text it came from in memory while you hold it.

**Into structs:** `ToNative[T](m)` and `ToAllNative[T](matches)` do for
native matches what [`To` and
`ToAll`](#into-go-structs-to-toall-and-values) do for scalar ones, with the
same results and the same errors, in about an eighth of the time
(`BenchmarkToNative`, 2026-12-28). The guide's [Structs,
sooner](HOWTO.md#structs-sooner) has both. They differ in two ways. One is what a
scalar action wrote to its match, as above. The other is a type with an
`UnmarshalText` method, where the match has captures and no made value:
`To` gives an error, and `ToNative` gives the type the match's text. A type
that has `UnmarshalJSON` too, as `time.Time` has, is tried with the captures
as JSON first, as `To` does, and with the text if it refuses those. A
`Match` field, or a `[]Match`, keeps the capture itself, to be read later.

[Actions](#actions) and [code assertions](#code-assertions) can be native
too, and [Speed](#speed) has what it all saves.

### Accented letters: text is read in NFC

An accented letter can be typed in two ways that look the same: as one
character, `é`, or as an `e` and a separate accent. Text copied from PDFs,
some editors and Mac file names often has the second. grammar reads both
as the first, so either matches either:

<!-- recipe: ExampleGrammar_Find_accents -->
```go
g := grammar.MustCompile(`grammar Place { token TOP { café } }`)
m := g.Find("Our cafe\u0301 is open")
fmt.Println(m.At("~").Str() == "café", m.At("from"), m.At("to"))
```

```
true 4 8
```

<details>
<summary>The whole program</summary>

```go
package main

import (
	"fmt"

	"github.com/nukopian/grammar"
)

// An é typed as e and an accent matches the é in the grammar, and counts
// as one character.
func main() {
	g := grammar.MustCompile(`grammar Place { token TOP { café } }`)
	m := g.Find("Our cafe\u0301 is open")
	fmt.Println(m.At("~").Str() == "café", m.At("from"), m.At("to"))
}
```

</details>

The single-character form is called NFC, one of Unicode's standard forms.
All that you give a grammar is read in it: the text you search, and the
grammar's own literals, sets, regexes and word lists. So `.` and `<:L>`
take an accented letter whole, as they do in Raku.

**Positions are of the text in NFC.** So are a match's `~`, a failure's
column and the pieces `Split` gives. Nearly all text is in NFC already,
and then there's no difference. If yours may not be, and you mean to cut
the original up by `from` and `to`, put it in NFC first, with
`golang.org/x/text/unicode/norm`. They count characters and not bytes, so
cut a `[]rune` and not a string.

**A few letters have no single character,** such as q with a tilde over
it. Raku still reads one as a unit, and here it's two characters. See
[Differences from Raku](#differences-from-raku).

**Ignoring case** has one wrinkle. Some accented capitals have no single
character though their small letters do, such as Y with a ring above. A
word list that ignores case matches them however they're typed. A literal
under `:i` doesn't, which is also among the differences.

**Bytes that aren't UTF-8** are read as `�`, U+FFFD, in the text and in
phrases alike.

Checking whether text is in NFC takes about 0.7 ns a byte
(`BenchmarkNFC`), and plain English skips it, along with `£` and the
accented letters of Western Europe.

## Parsing

Once a grammar is compiled, you run it over text, and which method you
use depends on where the match has to be. `Parse` wants the whole text to
match, `Subparse` its start, and `Find` and `FindAll` look anywhere in it.
The guide's [Reading a match](HOWTO.md#reading-a-match) shows the
difference, and [Parse, subparse and
match](HOWTO.md#parse-subparse-and-match) puts them beside Raku's.

| Method | Gives | When nothing matches |
|---|---|---|
| `g.Parse(text)` | the match, if it's the whole text | undef |
| `g.Subparse(text)` | the match from the start of the text, wherever it ends | undef |
| `g.Find(text)` | the first match anywhere | undef |
| `g.FindAll(text)` | every match, from left to right, none overlapping | an empty list |
| `g.Split(text)` | the text between matches, with each match's text in its place | a list of the whole text |

Undef is scalar's word for no value. `Defined()` on it is false, and you
can read through it safely, as [When text doesn't
match](#when-text-doesnt-match) shows. `ParseErr`, `SubparseErr`,
`FindErr` and `FindAllErr` do the same jobs and also say why nothing
matched. They're under [Errors](#errors).

`Split` keeps what it splits at, as Raku's `split` does with `:v`, so
splitting "a, b" at `', '` gives "a", ", " and "b". The guide's [Cutting
a description into
sections](HOWTO.md#cutting-a-description-into-sections) uses it.

You can use one grammar from several goroutines at once.

### Options

An `Option` after the text changes how one call matches. The guide's
[Starting somewhere else](HOWTO.md#starting-somewhere-else) and
[Overlapping matches](HOWTO.md#overlapping-matches) show most of them.

| Option | What it does |
|---|---|
| `Rule("name")` | Starts at that rule rather than `TOP`. A name the grammar hasn't got panics. |
| `Args("£", 2)` | Gives the rule the match starts at its arguments. See [Rule parameters](#rule-parameters). |
| `With("CUR", "£")` | Gives every rule the variable `$*CUR`. See [Variables](#variables). |
| `Pos(n)` | Starts n characters into the text. |
| `Actions(a)` | Turns matches into values. See [Actions](#actions). |
| `Overlap()` | Has `FindAll` find matches that overlap. |
| `Outermost()` | The same, less any match that's inside another. |
| `Exhaustive()` | Has `FindAll` find every way of matching from each place. |
| `MaxSteps(n)`, `MaxDepth(n)` | Give up sooner, or later, than the program's limits. See [Runaway matches](#runaway-matches). |
| `Trace(w)` | Writes each rule to `w` as it's tried. See [Watching a parse](#watching-a-parse-trace). |

**`Pos`** is Raku's `:pos`. `Parse` and `Subparse` match from there, and
the others search from there. It isn't the same as cutting the start off
the text, as what's before is still there to be looked at: a lookbehind
sees it, and `<<` won't match in the middle of a word. The match's
positions are those of the whole text.

**`Overlap`** is Raku's `:ov`. `FindAll` usually goes on from the end of
each match, so it can't find one that starts inside another. In "in this
role you will need", a list with "in this role you will" and "you will
need" finds only the first. With `Overlap`, `FindAll` gives a match from
each place that one can start, the one `Find` would give there. That
suits sorting texts by the phrases in them, where each phrase counts.

**`Outermost`** is for when a phrase inside a longer one shouldn't count.
In a program that sorts postings by their headings, the "profile" in
"Company Profile" outvoted "company profile" itself. `Outermost` drops any match that lies
wholly inside another, so "profile" goes, and "you will need", which
reaches past the end of the phrase before it, stays. It does what
`Overlap` does as well, so you needn't give both. Raku has nothing like
it.

**`Exhaustive`** is Raku's `:ex`. `Overlap` gives one match from each
place, the first that the grammar finds. `Exhaustive` gives them all, in
the order they're tried: with `regex { a+ }`, "aaa" gives "aaa", "aa" and
"a" from the start, then "aa" and "a", then "a". The guide's [Every way of
matching](HOWTO.md#every-way-of-matching) uses it.

- Two ways of matching the same text are two matches, as in Raku, and
  their captures may differ.
- A `token` never gives anything back, unless `:!r` lets it, so it matches in one way from each
  place, and `Exhaustive` finds what `Overlap` does. Give the parts that
  can vary a `regex`.
- A `Re` gives one match from each place, as its engine gives no more.
- An action runs once for each capture, though several matches may share
  it.
- `Outermost` asks for the opposite, so giving both panics.

There can be a great many ways: `[ a | a ]+` doubles them with each
letter. Every match is kept, so each counts towards the step limit by its
size, ten steps or more, and a search that finds far too many stops there.
On 6,000 letters, `.*` stopped at about 0.9 GB, on 2026-12-29. Keep the
texts short, or raise the [limit](#runaway-matches) with `MaxSteps` if you have the memory.

Only `FindAll`, `FindAllErr` and their [native forms](#native-matches) take
any notice of those three.

### Into Go structs: `To`, `ToAll` and `Values`

`grammar.To[T](m)` fills a Go struct, or any other type, from a match.
Name your captures as you name your fields, and there's nothing else to
write. The guide's [Plain data, and
structs](HOWTO.md#plain-data-and-structs) fills one from a job title.

It works in two steps. First, `grammar.Values(m)` reduces the match to
plain data, each capture to the first of these that it has:

1. its `made` value, from an action or a word list;
2. a hash of its own captures, each reduced in the same way;
3. its text.

Then scalar's `To` fills the type. Names match whatever their case, as
with `encoding/json`. Where a name can't be a field's, such as `0` or
`pay-range`, give the field a tag: `` `json:"pay-range"` ``. A capture
that isn't there leaves its field at zero.

So you need an action only where a value isn't its text, such as a
number. `Values` is useful by itself too, for data to read with `At`.

`grammar.ToAll[T](matches)` does it for all that `FindAll` found, and
gives a `[]T`. A word list's canonical values come back as plain strings
from `ToAll[string]`, as in the guide's [Job
titles](HOWTO.md#job-titles). Raku's nearest is `@matches».made`.

**When there's no match,** `To` returns the error `grammar.ErrNoMatch`,
so you can't mistake a failed parse for an empty struct. `ToAll` returns
an empty slice and no error, as finding nothing is an answer. When a
value doesn't fit its field, the error says where, and `ToAll`'s starts
with the match's index, as in `[1]`.

**For a [native match](#native-matches),** `To` and `ToAll` work as they are,
and do what `ToNative` and `ToAllNative` do, which take nothing else. The struct
is the one you'd get from scalar data, sooner. Go works out which kind of match
it's given, so a bare `nil` won't do. To keep `To[Pay]` in a variable, say which:
`To[Pay, *scalar.SV]`.

### Actions

An action is a Go function that says what a rule's match is worth: 45000
for "45k", say. What it returns is the match's `made` value, which `To`
reads in place of the text. The guide's [Actions as
methods](HOWTO.md#actions-as-methods) turns a pay range into numbers.

You give a grammar's actions to `Actions` in one of two ways, and each
action takes the match and returns any value:

- **A type with a method for each rule,** `func(m *scalar.SV) any`. The
  method has the rule's name with a capital: `amount` calls `Amount`,
  and `pay-range` or `pay_range` calls `PayRange`.
- **A map** from a rule's name to its function,
  `map[string]func(*scalar.SV) any`. A map of any other type panics.

**A native action** takes a `Match` instead, `func(m grammar.Match) any`,
as a method or in a `map[string]func(grammar.Match) any`. It's much
quicker, as its match needn't be built as scalar data, and is best with
the [native calls](#native-matches). Either kind works with any call, and
one type's methods can be of both kinds, reading what each other made. A
scalar action given to `ParseNative` has scalar data built for it alone.

A rule without an action is left alone. In an action, `m.At("~")` is the
rule's text, and `m.At("num.made")` what `num`'s own action made, as
actions run from the innermost rule out.

They run once the whole match has succeeded, and once for each match in
it, so none runs for something tried and given up. Raku runs each as its
rule matches: see [Differences from Raku](#differences-from-raku). There's
one exception. A [code assertion](#code-assertions) needs the `made`
values of what it reads, so those actions run when it reads them.

**A match has its own copy of the scalar data an action returns.** So you
can return a hash or array you keep, such as a table you look things up in,
from as many goroutines as you like, as long as nothing changes it at the
time. Parsing never writes to it, and a change you make to a match's `made`
doesn't reach it.

Copying a small hash costs next to nothing, and one of 1,000 keys about
35 µs each time. If you return a big one, make it read-only once, before
you parse, with `table.Autovivify(false).Lock()`. It's then shared with the
match, not copied, however big it is. Do both: what has autovivification
off is shared, and without the lock, even reading it from several goroutines
is a data race, as listing a hash's keys keeps their order for next time.

The [native calls](#native-matches) copy nothing: `Made` gives you exactly
what the action returned, so lock a table you share that way too.

### Speed

Most grammars are quick enough without any thought: a pay range parses in
about 5 µs, and a 4 KB posting is searched for pay in about 17.5 µs. When
one isn't, it's usually for one of the reasons here. The guide's [Runaway
matches](HOWTO.md#runaway-matches) deals with the worst of them.

- **Compile a grammar once,** in a package-level variable, and not each
  time you use it.
- **Use the [native calls](#native-matches)** if you don't need scalar
  data. Building it is most of the work of parsing a short text: with
  `ParseNative`, native actions and `ToNative`, pay is parsed into a struct
  in 2.4 µs, where `Parse` and `To` take 8.6. Finding pay in that posting
  gains less, a little under half, as most of its time goes on the search.
- **Start with something distinctive.** `Find` and `FindAll` work out
  which characters a match can start with, and skip every place that has
  another. A pay grammar that starts with `£` tries two places in that
  posting. With the skipping turned off, the search took 216 µs. A
  grammar of common words gains least.
- **Or have something every match needs.** A pay grammar whose `£` is
  optional can start almost anywhere, but every match has a digit in it,
  so a text without one is turned down at once. The same goes for the
  phrases of a word list. Searching a posting's lines for such a grammar
  took 284 µs, and 443 µs without this.
- **Anchor with `^`** what can only be at the start of the text, and only
  that place is tried. `^^` doesn't have the same effect.
- **Use a `token`, not a `regex`,** wherever you can. A `regex` that
  nearly matches can try a great many ways before it gives up. See
  [Runaway matches](#runaway-matches).
- **Give a lookbehind a limit.** `<?after x>` looks for places where x
  could have started. If x has a longest length, as `'£'` and
  `\s ** 0..3` do, it looks back no further than that, and with `\s*` or
  `\s+` it may look much further. End it with something rare, if you can: it
  looks no further where the character just before can't be its last. At
  every place in a 4 KB text, `<?after '£'>` took 0.16 ms in all, and
  `<?after <[.!?:]> \s+>` 2.4 ms.
- **Start a slow lookbehind with `:r`,** if each piece of it can keep its first
  match. Otherwise it tries every way before it fails, and most lookbehinds fail
  at most places. In a posting, `<?after '(' \w+ [ \s \w+ ]* >` took four times as
  long without it, and `<!after @hedge \s* >` half as long again.
- **Put what follows a `Re` in a lookbehind into the `Re`,** if it's a class or
  a rule. A `Re` alone, or with nothing but other `Re`s and literals beside it,
  is asked once at each place. Beside anything else, it's asked for each way it
  can match, from each place it could start.
- **Expect less where grammar can't see in.** A grammar that can match
  nothing at all, or starts with a `Re` that can, skips nothing. A `Re`
  that can't is skipped to by the regex itself, and is nearly as quick.

None of the skipping changes what's found, only how soon. Tests compare
the results with it and without.

These are the benchmarks behind the figures, medians of eight runs on an
Apple M2 with Go 1.26, on 2027-01-02:

| Benchmark | Does | Takes |
|---|---|---|
| `BenchmarkParse` | parses "£45,000 - £55,000 per annum" | 5.1 µs |
| `BenchmarkFindAll` | finds the pay in a 4 KB posting | 17.9 µs |
| `BenchmarkFindRe` | the same, with a grammar that's one `Re` | 17.6 µs |
| `BenchmarkFindProse` | searches a posting's 120 lines for pay, `£` optional | 286 µs |
| `BenchmarkFindLines` | searches a posting's lines for pay, hours and patterns | 0.37 ms |
| `BenchmarkFindPhrases` | searches 2,000 different lines for phrases, one in six holding any | 1.5 ms, 0.75 µs a line |
| `BenchmarkLookbehind` | tries a lookbehind throughout a 4 KB text, with a limit and without | 0.15 ms, 2.4 ms |
| `BenchmarkActions` | parses pay with actions that return text, a scalar hash, and hashes inside one | 5.6 µs, 6.1 µs, 7.2 µs |
| | the same, with an action that returns a table of 1,000 keys, and one that's read-only, so shared | 43 µs, 5.5 µs |

**Against a parser generator:** which is quicker depends on the job, and on
how each is used. On 2027-01-02, with Participle v2.1.4, parsing pay into a
struct, and finding it at the end of a 4 KB posting, took:

| | Parsing | Allocations | Finding | Allocations |
|---|---|---|---|---|
| Participle, its lexer made of regexes | 5.6 µs | 91 | 11.4 µs | 141 |
| Participle, its lexer generated | 3.3 µs | 82 | 5.4 µs | 117 |
| grammar, `Parse` and `To` | 8.5 µs | 142 | 22.0 µs | 281 |
| grammar, `ParseNative` and `ToNative` | 2.3 µs | 30 | 12.2 µs | 44 |

Most of grammar's time in the first parse goes on building the match as
scalar data, and then reading that into the struct, which a [native
match](#native-matches) doesn't do. In the finding, most of what's left is
reading the posting. On a query language, the kind of text Participle is
for, a native match takes 19.4 µs, against Participle's 29.8 µs, or 16.9 µs
with its generated lexer. That lexer comes from an experimental command,
and the guide says what it asks of you.
The guide's [A grammar or a parser
generator?](HOWTO.md#a-grammar-or-a-parser-generator) has the program,
the query's too, and when each is the better choice. The benchmarks are
beside them, in `testdata/howto/participle` and `testdata/howto/query`.

How the matcher does all this, what each change to it gained, and the
tests that hold it to the same results are in [How the matcher is
fast](MAINTAINING.md#how-the-matcher-is-fast), for anyone changing it.

## Errors

When a grammar doesn't match, there are four things to ask, and a call
for each:

| Question | Call |
|---|---|
| Did it match? | `Defined()` on what `Parse` or `Find` gave you |
| Why didn't this text match? | `ParseErr`, or `SubparseErr` |
| Why was nothing found in it? | `FindErr`, or `FindAllErr` |
| How did the parse get there? | the `Trace` option |

A text that doesn't match is ordinary, so it never panics. A mistake in
the grammar does, and so does a match that runs away, unless you use a
call that returns an error.

### When text doesn't match

`Parse`, `Subparse` and `Find` give you undef when the text doesn't
match. You can read through it as if it were a match, and give a default
with `Or`, so you needn't check first:

<!-- recipe: ExampleGrammar_Find_noMatch -->
```go
g := grammar.MustCompile(`
grammar Pay {
    token TOP { '£' <num> }
    token num { \d+ }
}`)
m := g.Find("Salary negotiable")
fmt.Println(m.At("num.~").Or("none"))
fmt.Println(m.Defined())
```

```
none
false
```

<details>
<summary>The whole program</summary>

```go
package main

import (
	"fmt"

	"github.com/nukopian/grammar"
)

// Reading through a match that failed gives undef, and leaves the match
// undef.
func main() {
	g := grammar.MustCompile(`
grammar Pay {
    token TOP { '£' <num> }
    token num { \d+ }
}`)
	m := g.Find("Salary negotiable")
	fmt.Println(m.At("num.~").Or("none"))
	fmt.Println(m.Defined())
}
```

</details>

The result is still undef afterwards, as in Raku. Reading through any
other undef in scalar would turn it into a hash, as in Perl, so grammar
locks this one, with scalar's `Lock`. Writing into it panics, as there's
nothing there to write to.

`ParseErr` gives you the same match, and an error when there isn't one:
where the grammar got furthest, and what it expected there. Everything
before that place matched something, so it's usually where the mistake
is. The guide's [Where it failed](HOWTO.md#where-it-failed) shows what it
says about pay written three ways.

**What it expected** is written as the grammar writes it:

- **A rule** that couldn't start there is given by name, as `<money>`.
- **Anything else** is given as itself: `'annum'`, `\d`, `<[a..z]>`,
  `@units`, or `end of text`. A bare word is one piece, so a misspelt
  word is reported whole, not by its first wrong letter.
- **A lookaround** is given as what it looked for, `'b'` for
  `<?before b>`, and `not 'b'` for `<!before b>`. How far it got inside
  isn't reported.
- **A repeat that stops,** such as `\s*`, isn't reported, as it's free to.
- **Under `:i`,** what's expected is followed by "(ignoring case)".
- **A space that's missing** is given as `space`: `rule TOP { up to <n> }`
  expects one at column 3 of "upto 5". If the grammar has a `ws` of its
  own, it's `<ws>`.

A closing bracket written as `'(' ~ ')'` is reported with the bracket it
was to close, which is where the mistake is, rather than the end of the
text, where it was noticed:

<!-- recipe: ExampleGrammar_ParseErr_missingBracket -->
```go
g := grammar.MustCompile(`
grammar Title {
    token TOP  { <name> [ '(' ~ ')' [ <tag>+ % ', ' ] ]? }
    token name { [ \w+ ' ' ]+ }
    token tag  { \w+ }
}`)
_, err := g.ParseErr("Senior Engineer (Remote, FTC")
fmt.Println(err)
```

```
grammar Title: line 1, column 29: expected ', ' or ')' to close '(' from line 1, column 17, found end of text
```

<details>
<summary>The whole program</summary>

```go
package main

import (
	"fmt"

	"github.com/nukopian/grammar"
)

// A bracket that's never closed is reported with where it opened.
func main() {
	g := grammar.MustCompile(`
grammar Title {
    token TOP  { <name> [ '(' ~ ')' [ <tag>+ % ', ' ] ]? }
    token name { [ \w+ ' ' ]+ }
    token tag  { \w+ }
}`)
	_, err := g.ParseErr("Senior Engineer (Remote, FTC")
	fmt.Println(err)
}
```

</details>

The error is a `*ParseError`, so a program can act on it, for instance to
count which rules your postings fail at, and see what a grammar is
missing. Its fields:

| Field | What it holds |
|---|---|
| `Grammar` | the grammar's name |
| `Line`, `Column` | where it got furthest, each from 1 |
| `Offset` | the same, in characters from the start of the text |
| `Expected` | what would have matched there, one string for each |
| `Found` | what's there instead, to the end of the line, and at most 20 characters |
| `From` | where the attempt started, in characters |

Text in what was expected is written as a grammar has to write it, so you can
paste it into one: `it's` is `'it\'s'`, and a character you couldn't see is
given by its number, as in `"10\x[200B]km"`, which has a zero-width space in
it.

Working this out means matching the text again, so `ParseErr` is as quick
as `Parse` when the text matches, and slower only when it doesn't. A code
assertion's function may be called again at the same place, and so may an
action whose value it reads, so each should always answer the same.

### Why nothing was found: `FindErr` and `FindAllErr`

With a whole posting, the question is usually why no pay was found
anywhere in it. `FindErr` is `Find`, and `FindAllErr` is `FindAll`, with
a `*ParseError` when they find nothing. Raku has nothing like them. The
guide's [When a search finds
nothing](HOWTO.md#when-a-search-finds-nothing) shows both.

A search tries the grammar at one position after another, and most fail
at once. The error is about the attempt that got furthest past where it
started, or the first of them if several got equally far. The message
ends with where that attempt began, which is `From` in the error:

<!-- recipe: ExampleGrammar_FindErr_furthest -->
```go
g := grammar.MustCompile(`
grammar Range {
    token TOP   { <money> ' - ' <money> }
    token money { '£' \d+ }
}`)
for _, text := range []string{"£45 or £46 - TBC", "£45 or £46", "Salary: competitive"} {
	_, err := g.FindErr(text)
	fmt.Println(err)
}
```

```
grammar Range: line 1, column 14: expected <money>, found "TBC" (trying from line 1, column 8)
grammar Range: line 1, column 4: expected ' - ', found " or £46" (trying from line 1, column 1)
grammar Range: line 1, column 1: expected <money>, found "Salary: competitive" (trying from line 1, column 1)
```

<details>
<summary>The whole program</summary>

```go
package main

import (
	"fmt"

	"github.com/nukopian/grammar"
)

// A search reports the attempt that got furthest past where it started,
// and the first of any that got equally far.
func main() {
	g := grammar.MustCompile(`
grammar Range {
    token TOP   { <money> ' - ' <money> }
    token money { '£' \d+ }
}`)
	for _, text := range []string{"£45 or £46 - TBC", "£45 or £46", "Salary: competitive"} {
		_, err := g.FindErr(text)
		fmt.Println(err)
	}
}
```

</details>

In the first, the attempt from "£46" got as far as the hyphen. In the
second, neither got past its figure, so the first is reported, though
the other stopped further on in the text. In the third, no attempt got
anywhere, so the error is about the first position.

Both take the options that `Find` and `FindAll` do, and return the same
matches. The error costs a second search, made only when the first finds
nothing. A `Trace` shows the first search only.

### Watching a parse: `Trace`

`ParseErr` says where a parse got to. `Trace(w)` shows how: it writes
each rule to `w` as it's tried, indented by how deep it is, then
`* MATCH` with the text it matched, or `* FAIL`. It's written as Raku's
`Grammar::Tracer` writes it. The guide's [Watching a
parse](HOWTO.md#watching-a-parse) shows one and how to read it.

It's an option to every call that matches. `Find`, `FindAll` and `Split`
trace each position they try, leaving out those where no match can start.

Some things to know when you read one:

- **The last line can be `* MATCH` though `Parse` fails.** `TOP` matched,
  but not to the end of the text.
- **Only the grammar's own rules are shown.** Built-in rules, such as
  `<ws>` and `<alpha>`, aren't, unless the grammar defines its own. Nor
  are word lists, pattern lists and `Re`, which aren't rules. Rules
  called in a lookaround are.
- **Each call is shown once.** When a `regex` goes back into a rule to
  match it another way, the rule isn't shown again. Those it calls on the
  way are, at its own depth, and so are the rules after it.
- **`|` and a proto show only the branches they try,** the longest prefix
  first, up to the one that matches. Raku's tracer can
  differ here: see [Differences from Raku](#differences-from-raku).
- **Long matches are cut** to 60 characters, less three for each level of
  depth, so past 20 levels there's no text. It's quoted as Raku quotes a
  string: a tab is `\t`, and a control character `\x[1B]`.

Tracing never changes the result, but it makes a parse much slower, so
keep it for debugging. If `w` returns an error it's ignored, and the
parse goes on.

### Runaway matches

A `regex` goes back and tries another way when what follows doesn't
match, and some have a great many ways. `regex TOP { [ a+ ]+ $ }` tries
every way of sharing a run of a's between its two repeats, so each `a`
more doubles the work. A match can also go too deep: matching recurses
as it goes, and Go ends the whole program when the stack runs out, with
no chance to recover.

So one odd posting can't hang or end your program, each call has two
limits:

| For one call | For every other | What it counts | Default |
|---|---|---|---|
| `MaxSteps(n)` | `grammar.StepLimit` | the matcher's steps, over the whole call | 10 million, about half a second's work on an Apple M2 |
| `MaxDepth(n)` | `grammar.DepthLimit` | how deep the matching goes | 250,000, enough for `.*` to match about 125,000 characters |

`[ a+ ]+ $` reaches the first at 22 a's and a `b`. The guide's [Runaway
matches](HOWTO.md#runaway-matches) reaches both, and has the usual cure:
write a `token`, which never goes back, wherever the grammar doesn't need
to.

**Past a limit,** `Parse`, `Subparse`, `Find`, `FindAll` and `Split`
panic, with a `*StepLimitError` or a `*DepthLimitError`. `ParseErr`,
`SubparseErr`, `FindErr` and `FindAllErr` return it as their error, and
the [native forms](#native-matches) of them all do the same. If you read texts you can't trust, use those, or recover from the panic,
and go on to the next text.

**To find the rule to blame,** read the error, or the panic. Its `Rule`,
`Line` and `Column` say which rule was matching when the limit was
reached, and where it started, as in "gave up after 100000 steps, in
amount from line 1, column 9". Look at that rule first, though the steps
may have been spent anywhere since the match began. For a proto, it's the
variant, such as `amount:sym<range>`.

Keeping track of the rule would slow every match a little, so it's found by
matching again, once a limit is reached. Giving up then takes about twice as
long as it would: a little over a second, at the default limit. Your code assertions
are called again too, in a goroutine of their own. If one of them doesn't answer as it did, the
second match may not reach the limit, and then `Rule` is empty. Actions aren't
run again, except any that an assertion reads the result of.

**What takes a step** is a repeat matching an item, an alternation, a
call to a rule, a lookbehind trying a start, and a list with
`JoinedSpacing` trying a place for a joined spelling. What a search skips
takes none (see [Speed](#speed)). Steps are counted rather than timed, so
a text that reaches the limit reaches it every time, on any machine.

**To change a limit for one call,** give it the option, as in
`g.ParseErr(text, grammar.MaxSteps(100_000))`. Calls in different goroutines can
each have their own, so text from strangers can be held to a lower limit than text
you trust. A call given one of the two uses the variable for the other.

**To change it for the whole program,** set the variable as the program
starts, before anything matches: changing it while another goroutine is matching
is a data race. Calls that are given an option don't use that variable's value.

Either way, zero or less turns it off. Raise the depth only if you raise
Go's own limit too, with `debug.SetMaxStack`:
[MAINTAINING.md](MAINTAINING.md#the-depth-limit) has how much stack a
level takes.

### Mistakes in grammars

`Compile` reads a whole grammar before anything is matched, and returns
an error for the first mistake it finds, with the line and column where
it's a matter of how it's written:

<!-- recipe: ExampleCompile_mistakes -->
```go
for _, body := range []string{
	`token TOP { £ \d+ - £ \d+ }`,
	`token TOP { <amount> }`,
	`token TOP { \d+ ' per ' @units }`,
	`token TOP { <list> }; token list { <list>? ',' \w+ }`,
	`token TOP { ^* \d+ }`,
} {
	_, err := grammar.Compile("grammar Pay { " + body + " }")
	fmt.Println(err)
}
```

```
grammar: line 1, column 27: '£' must be quoted, as '£', or escaped, as \£
grammar Pay: rule TOP calls <amount>, which doesn't exist
grammar: line 1, column 45: no word list @units: pass it to Compile
grammar Pay: rule list is left-recursive: list → list calls itself again before matching any text
grammar: line 1, column 28: ^ matches no text, so it can't be repeated, as Raku says: "Can only quantify a construct that produces a match"
```

<details>
<summary>The whole program</summary>

```go
package main

import (
	"fmt"

	"github.com/nukopian/grammar"
)

// What Compile says of some common mistakes.
func main() {
	for _, body := range []string{
		`token TOP { £ \d+ - £ \d+ }`,
		`token TOP { <amount> }`,
		`token TOP { \d+ ' per ' @units }`,
		`token TOP { <list> }; token list { <list>? ',' \w+ }`,
		`token TOP { ^* \d+ }`,
	} {
		_, err := grammar.Compile("grammar Pay { " + body + " }")
		fmt.Println(err)
	}
}
```

</details>

- **Punctuation and symbols** must be quoted or escaped, as in Raku.
- **A name must exist:** a rule that's called, a list after `@`, and a
  grammar or role after `is` or `does`.
- **A rule mustn't be left-recursive,** calling itself before it has
  matched any text, as it would never stop. Write it with a quantifier
  instead: `token list { <skill>+ % ',' }`. A call after a `Re` counts too if
  the regex could match no text, as ``Re(`\b`)`` does.
- **A call's arguments must suit the rule,** and a variable must be one of
  its rule's parameters, or declared earlier in it. A dynamic one may come
  from a rule that calls this one, so it's looked for [only when it's
  used](#variables).
- **What matches no text can't be repeated:** an anchor, `<?>`, `<!>`, `{}`
  or a code assertion. Raku refuses it too.
- **Each rule and declaration must end its line,** or be followed by `;`
  (see [Rules](#rules)).

`MustCompile` panics instead of returning the error. Use it for a grammar
in a package-level variable, so that a mistake stops the program as it
starts.

A grammar built in Go is checked when it's first used, and a mistake
panics then. `Check` finds the same mistakes when you ask it to, as the
guide's [Finding mistakes sooner](HOWTO.md#finding-mistakes-sooner)
shows.

## Rules as EBNF: `EBNF`

`EBNF` returns a grammar's rules in EBNF, the notation of the W3C's
specifications, such as XML's. Raku has nothing like it. The guide's [Showing a
grammar to others](HOWTO.md#showing-a-grammar-to-others) prints one.

EBNF says which texts may match, and a grammar says more: which way is tried
first, and what a `token` won't give back. So **a text the EBNF allows may
still not match.** The other way round, a text that matches is always one that
the EBNF allows, unless a comment says there's more to it:

| In the grammar | In the EBNF |
|---|---|
| `TOP` | first, then each rule in the order it's first used, those from roles and parents included, then any that `TOP` doesn't lead to |
| a lookaround, an anchor, a code assertion, a backreference, a variable or a `Re` | a comment in its place, as the grammar would write it: `/* <!before \d> */`; the last three stand for some text, which the comment can't show |
| the spaces a `rule` takes between its parts, or any `<.ws>` | left out, with a comment at the start of the rule |
| `:i` | `/* :i */` before what it covers, which has brackets round it if more follows, and the text as it's written |
| a name that EBNF can't have, as a rule or a list made in Go may | one it can: a hyphen for whatever is between its letters and its digits from 0 to 9, so `job titles` is `job-titles`; a `_` before a digit that starts it; and `other` if nothing is left |
| `x ** 3`, `x ** 1..2` | written out if it's short, as `x x x` and `x x?`; otherwise `x+` or `x*`, with the count in a comment |
| `x+ % ','` | `x ( "," x )*` |
| `x & y` | `x`, with `y` in a comment |
| `\d`, `\w`, `<:Lu>` and other large classes | a rule of its own, after the grammar's, with its ASCII characters and a comment that there are others |
| a word list | a rule of its own, with its first 20 phrases, and a comment with how many more there are and what options it has; a pattern list is the same |
| a proto | the choice of its variants; `period:sym<hour>` is named `period.hour` |
| a rule's parameters, and the arguments it's given | a comment |
| captures, their names, and frugal quantifiers | nothing, as they don't change which texts may match |

`TestEBNFMeansTheSame` checks this for the grammars compared with Raku: it
reads what's printed back, with a grammar of the notation, and checks that it
allows every text the grammar matches.

## Railroad diagrams: `DiagramText` and `DiagramSVG`

`DiagramText` draws a grammar's rules with characters, for a terminal, a comment
or anything else in a fixed-width font, and `DiagramSVG` draws them as one
picture, for a web page. Raku has nothing like either. The guide's [Showing a
grammar to others](HOWTO.md#showing-a-grammar-to-others) has one of each.

They draw what [`EBNF`](#rules-as-ebnf-ebnf) prints: the same rules in the same
order, with the same things written out or left out. So, like EBNF, a diagram
says which texts may match, and not which way is tried first.

| In the EBNF | In the diagram |
|---|---|
| `a b` | one after the other along the track |
| `a \| b` | a fork, with a branch for each |
| `a?` | a fork, with a branch that has nothing on it |
| `a+` | a way back underneath, with a `←` |
| `a ( "," a )*` | the same, with `","` on the way back, if what separates them is a single part. Otherwise it's drawn as EBNF writes it |
| `a*` | a fork past the whole of `a+` |
| text, the name of a rule, or a set such as `[0-9]` | as EBNF writes it; in the SVG, each has a shape and a colour of its own |
| a comment for a part of the rule that EBNF can't say, such as a lookaround, a code assertion or a count | a box on the track, in its place, holding the part as the grammar would write it: `┤ <!before \d> ├`. A character in it that can't be seen is given by its number, such as `\x[200B]` |
| the end of the brackets that `:i` is in | a box with `:!i`, if more follows, as a diagram has no brackets: `[ :i a ] b` is drawn as `:i a :!i b` |
| a comment for `& y`, after what else has to match | a box after it. Neither shows how far back it goes, so give `x & y` a rule of its own if that isn't clear |
| a comment that explains, such as "in any case", or a rule's parameters | beside the rule's name |

Each mark means one thing, in the text and in the SVG:

| Mark | What it means |
|---|---|
| a filled disc, `●` | where a rule starts or ends, and nothing else |
| plain track | follow it from left to right |
| `←`, a small arrow in the SVG | the way back of a repeat, the only track that goes from right to left |
| `→` at the end of a row, and another at the start of one below | the rule is too long for the row, and carries on along the second. Nothing is drawn between the two. In a fork or a repeat, both are inside it, and after one, the second is below all of it |
| a curve, in the SVG | where a branch or a way back leaves the track or joins it. It bends the way you're going |

This rule has a repeat, and is too long for its row:

<!-- recipe: ExampleDiagramWidth_marks -->
```go
hours := grammar.MustCompile(`
grammar Hours {
    token TOP { <[0..9]>+ ' to ' <[0..9]>+ ' hours ' [ 'a' | 'per' ] ' week' }
}`)
fmt.Print(hours.DiagramText(grammar.DiagramWidth(44)))
```

```
TOP
●───┬─[0-9]─┬──" to "──┬─[0-9]─┬─→
    └───←───┘          └───←───┘

  →─" hours "──┬─"a"───┬──" week"───●
               └─"per"─┘
```

<details>
<summary>The whole program</summary>

```go
package main

import (
	"fmt"

	"github.com/nukopian/grammar"
)

// A rule that's too long for its row ends it with a →, and carries on after the
// next one. A ← is on the way back of a repeat.
func main() {
	hours := grammar.MustCompile(`
grammar Hours {
    token TOP { <[0..9]>+ ' to ' <[0..9]>+ ' hours ' [ 'a' | 'per' ] ' week' }
}`)
	fmt.Print(hours.DiagramText(grammar.DiagramWidth(44)))
}
```

</details>

Both take options, each a `DiagramOption`. There's one so far:

- **`DiagramWidth(n)`** has a diagram take up to `n` characters across, where
  it's 80 otherwise. A rule that needs more carries on along another line, and
  a `→` shows where. A single part, such as a long phrase, is drawn whole,
  however wide, and brackets inside brackets need a few characters each for their
  track. So a long phrase or deep nesting can make a diagram wider than you asked. The
  SVG's lines break in the same places as the text's, and it shrinks to fit a
  page that's narrower.

A character that takes up two columns, as an emoji does, or those of Chinese and
Japanese, is counted as two. Whether it lines up is up to your font.

The SVG has the class `railroad`, and what's in it has classes of its own, for
your page's styles:

| Class | What it's on |
|---|---|
| `railroad-text`, `railroad-rule`, `railroad-set`, `railroad-part` | a group for each thing on the track: a `rect`, which is its box, and a `text`. `.railroad-rule rect { fill: white }` colours the boxes of rules, and `.railroad-rule text { fill: navy }` the words |
| `railroad-name`, `railroad-note` | the `text` above each track |
| `railroad-track` | the track, which is one `path`, so its colour is its `stroke` |
| `railroad-mark` | the arrows, and the dots at each end, whose colour is their `fill` |

`TestDiagramsSayWhatEBNFDoes` draws the grammars compared with Raku, at four
widths, follows each track as a reader would, and checks that it gives back the
rule that `EBNF` prints.

## From EBNF: `FromEBNF`

`FromEBNF(name, ebnf)` goes the other way: it writes the source of a grammar
from rules in the W3C's EBNF. It gives you text rather than a `*Grammar`, as
EBNF leaves out things that you have to decide, so it's a place to start: edit
it, and `Compile` it. The guide's [Starting from
EBNF](HOWTO.md#starting-from-ebnf) has an example.

Each rule is a `regex`, as it tries every way of matching, which is what EBNF
means. As a `token`, `[a-z]* "a"` would never match, since `[a-z]*` takes the
last "a" and won't give it back. But a `regex` can be slow on a long text, so
change the ones that never need to give back into `token`s. EBNF doesn't say
where spaces may come, either: a `rule` takes them between its parts.

| In the EBNF | In the grammar |
|---|---|
| the first rule | `TOP` calls it, unless there's a rule called `TOP` |
| `[a-z#x2D]`, `[^"]` | `<[a..z \x[2D]]>`, `<-["]>`: a character that's hard to read stays a number |
| `a - b` | `<!before b> a`, if both are always one character. Otherwise it's `a`, which matches more, and a comment says what to leave out |
| `a ::= a "+" b \| b` | `<b> [ '+' <b> ]*`: a rule that starts with itself is a repeat, with a comment, as grammar has no left recursion. One that gets back to itself through another rule isn't changed, and `Compile` names it |
| a name that Raku can't have, or that a match keeps for itself, such as `xml.name`, `a-1` or `from` | `xml-name`, `a_1` and `from_`, each with a comment |
| a rule that's used and not defined | listed at the top. `Compile` refuses it, unless Raku has one of that name, such as `digit` |
| `[http://…]`, a rule that's defined elsewhere | `<!>`, which matches nothing, with a comment that gives the address |
| `/* … */`, `[VC: …]`, `[WFC: …]` | a comment above the rule |
| `[4]`, a rule's number | nothing |

It returns an error for text that isn't in the notation, saying where, and for
a rule that's defined twice.

What `EBNF` prints, `FromEBNF` can read, though what was in a comment is still
only a comment, so it isn't a way to save a grammar.

## Differences from Raku

A grammar that works in Raku usually works here unchanged. This is where
it might not, and when that matters. Some differences are deliberate,
marked "by design" under *Fixable*; the rest could be closed, and
*Effort* is how much work that would be, on the scale in
[the gaps](#gaps-and-possible-additions).

Each row is tested. `rakuDifferences`, in
[differences_raku_test.go](../differences_raku_test.go), has a case for
it, which `TestDifferencesFromRaku` runs in both languages, or which says
why it can't be run in Raku.

Rakudo 2025.11 is taken to be right unless there's a reason to think it isn't, and
then the row says so, and why. Most of the rest are of one kind: something that fails in Raku as
the text is matched, or never matches, is an error here when the grammar compiles.

| Difference | When it matters | What it would take | Fixable | Effort |
|---|---|---|---|---|
| **An `&` needs a space after it only before a letter.** `\w &'a'` matches "a" here. Rakudo 2025.11 refuses `&(` and `&[`, and never matches an `&` straight before a quote, a `\`, an `@`, a `^` or a `:`, with nothing to say so; `&&'a'` is fine in both. We think that Raku is wrong here: `&'a'` can't be the name of a function, and a pattern that quietly never matches is hard to find. | Only for a grammar that's to run in Raku too: put a space after each `&`. | — | by design | — |
| **A grammar that calls a rule it doesn't have is an error,** even if an extension would supply it. Raku allows it, and fails only if the rule is called. | Only for grammars meant to be completed by extensions: write those as roles, which may call rules they don't have. | — | by design | — |
| **`<p:sym<x>>` is an error.** Raku reads it as a call to the proto `<p>`, ignoring the `:sym<x>`, which is never what it looks like. | Only when calling one variant directly: give its rules a name of their own instead. | — | by design | — |
| **A pattern list's bad pattern is an error when the list is made.** Raku fails only when it comes to match it. | Never for patterns that compile. | — | by design | — |
| **An unknown Unicode property is an error.** Raku's `<:Bogus>` matches nothing, silently. | Never for a property that exists. A misspelt one fails when the grammar compiles, rather than making a rule that can never match. | — | by design | — |
| **`Caps` puts captures at the same place in name order.** Raku's `.caps` leaves them in hash order, which changes from run to run. | Never for captures at different places. An alias and its rule's name, or two empty captures at one spot, come in a fixed order here and a varying one in Raku. | — | by design | — |
| **A branch that Raku loses sight of is still tried,** after the rest. Rakudo 2025.11 never tries a branch whose prefix the text doesn't show, and it doesn't always see what a prefix could match: past the first branch of a `\|\|`, past `x* % y`, or where a grammar has an `ident` or `alpha` of its own. So `[ [ x \|\| y ] a \| bc ]` doesn't match "ya" there. And where a repeat with a maximum has a lookahead, a `{}` or a rule's space in it, it can stop with "Invalid to edge 0 in NFA statelist", as on `[ [ a {} ] ** 0..2 b \| c ]`. | A grammar that matches here, and not in Raku. Put a `{}` before such a part, which ends the prefix, and the grammar runs in both. | — | by design | — |
| **A `\|` in a `token` or a `rule` keeps its branch, with or without brackets of its own.** Rakudo 2025.11 keeps it only when the `\|` has brackets to itself, or is all that's in them. Written without them on a side of `&&`, or in the last branch of `\|\|`, it isn't kept: what follows can go back and have another branch tried, or have the branch take more. So `token { [ b \|\| ab \| a ] b }` matches "ab" there, by giving up `ab` for `a`, as does `token { [ \w+? && ab \| a ] b }`. With brackets, as in `[ b \|\| [ ab \| a ] ] b`, it doesn't match there either. To see it, `raku -e 'my token t { [ b \|\| ab \| a ] b }; my token u { [ b \|\| [ ab \| a ] ] b }; say so "ab" ~~ /^ <t> $/; say so "ab" ~~ /^ <u> $/'` prints True, then False. It looks unintended, as brackets that only group are said to change nothing, but we know of no ruling on it. | A grammar that mixes `\|` with `\|\|` or `&&` in the same brackets, where one branch of the `\|` starts as another does, or has a `+?` in it. Raku then matches a text that this doesn't, or takes a different branch of something further out. Give the `\|` brackets of its own, and the grammar does as it does here in both. To have it give way in both, put `:!r` in front as well: `[ b \|\| [ :!r [ ab \| a ] ] ] b`. | Have the parser remember that a `\|` had no brackets, and let the matcher go back into those. Brackets that only group would then change what matches. | by design | 1 |
| **A literal counts only towards a prefix it's in.** Of two prefixes as long, the one that starts with the longer literal is tried first. Rakudo 2025.11 also counts a literal the text matches beyond where the prefix ends, but only when it happens to look at the literal first: in `[ a \| a [ b \d \| {} ] ]` on "abx" it tries the second branch first, for its `b`, and with the inner branches swapped, the first. | Which of two branches as long as each other is tried first, and only where a longer way through one of them starts to match and then fails. | — | by design | — |
| **A word list is part of a branch's prefix,** as long as the phrase it matches, so `[ @short \| @long ]` takes the longer phrase whichever list it's in. In Rakudo 2025.11, an array ends the prefix, so the first list that matches wins, and a branch can be lost: with "a" and "ab" in the list, `[ @l x \| ab ]` doesn't match "abx" in a grammar. Raku's design, [Synopsis 5](https://github.com/Raku/old-design-docs/blob/master/S05-regex.pod), has an array match as if its items were written out with `\|` between them, which is what this does. | Two lists that share a start, in one alternation, with the shorter phrase's first. Put the longer's first, and the grammar runs in both. | — | by design | — |
| **An alternation straight after `~` picks by longest prefix too,** as any other does. Rakudo 2025.11 takes the first branch that matches there, as if it were `\|\|`, so `'(' ~ ')' [ a \| ab ]` doesn't match "(ab)". It does the same in a separator, so `a+ % [ a \| aa ]` doesn't match "aaaa". | An alternation between brackets, as in `'(' ~ ')' [ … ]`, or in a separator, with a shorter branch before a longer. Give it a rule of its own, and the grammar runs in both. | — | by design | — |
| **A quantifier in a `rule` or a `token` never gives anything back.** That's what either kind of rule is for, and Raku's documents say so. Rakudo 2025.11 forgets it in two places: where a space follows the repeat in a `rule`, so that `rule { .* x }` matches "a x", and where the repeat has a `%%`, so that `token { [ a ]+ %% b a }` matches "aba". A choice in brackets with a space after it in a `rule` can give way there too, so `rule { [ a \| "" ] a}` matches "a". We think that Rakudo is wrong, as it disagrees with itself. A `rule` is a `token` with `<.ws>` where its spaces are, and written that way the first doesn't match; nor does the second with `%`. Its compiler puts the mark that says to keep what's matched on the outermost thing it has made, which in these places isn't the repeat, and takes no notice of it there. To see it, `raku -e 'my rule r { .* "x" }; my token t { .* <.ws> "x" }; say so "a x" ~~ /^ <r> $/; say so "a x" ~~ /^ <t> $/'` prints True, then False. | A `rule` with a repeat that can match what comes after it, as in `rule { [ <word> ]+ manager }`: Raku matches "senior sales manager", and this doesn't. Write `+!`, as in `[ <word> ]+! manager`, and it matches in both; or `+:`, and it matches in neither. Or say what the repeat must stop at, `[ <!before manager> <word> ]+ manager`. | — | by design | — |
| **A name in front of a list doesn't change which spaces count in a `rule`.** `rule { <day>+ % ',' <hours> }` matches "Mon, Tue 9-5" in both, as the space before the `%` allows one after the list. Name the list, as `$<days>=<day>+ % ',' <hours>`, and Rakudo 2025.11 ignores that space: it refuses "Mon, Tue 9-5", and wants the hours straight after the last day. We think that Raku is wrong here, and that this is right: a name says what to call the text, not what the text may be, and Raku agrees when the same name is written `<days=day>+ % ',' <hours>`, which does match. To see it, `raku -e 'my token u { \d }; for rx:s/^ <u>+ % "," <u> $/, rx:s/^ $<z>=<u>+ % "," <u> $/, rx:s/^ <z=u>+ % "," <u> $/ { say so "1,2 3" ~~ $_ }'` prints True, False and True. | A `rule`, or `:s`, with `$<name>=` in front of anything repeated with `%` or `%%`, and a space before the `%`. Raku's grammar then accepts a space after the list here, and refuses an item that runs straight on, as in "1,23". For a grammar that runs the same in both, put the list in brackets, `[ $<days>=<day>+ % ',' ] <hours>`, which allows the space, or write `+% ','`, with no space before the `%`, which doesn't. | Copy Raku. An ordinary list with something after it would stop matching, and nothing would say so. | by design | 1 |
| **A frugal list that may be empty matches its first item,** so `a*? % ','` matches "a" and "a,a" whole. Rakudo 2025.11 wants a separator before the first item, so it refuses both, and matches ",a". To see it, `raku -e 'say so ",a" ~~ /^ a*? % "," $/'` prints True. It looks unintended, as `a+? % ','`, which must have an item, doesn't do it. | A repeat with a separator that's frugal and may have no items: `*?`, `??` or `**? 0..3`. Write `[ a+? % ',' ]??`, and the grammar runs in both. | — | by design | — |
| **Actions run after the whole match succeeds,** innermost first, but for the matches a code assertion reads, whose actions run when it reads them, which may be on a path the parse then abandons. Raku runs each as its rule matches, including for every match it later backtracks out of. | Only for actions with side effects, such as counting or logging. | Run actions in `call`'s `finish`, keeping their values on the `mnode`. Running after is easier to reason about, so keep it unless something needs the other. | by design | 2 |
| **A code assertion calls a Go function by name,** `<?{ name($/) }>` or, with values, `<?{ name($/, $max) }>`, passed to `Compile` as an `Assertion`, which is quicker if its function takes a `Match`; Raku runs whatever code is in the braces. Any other code is an error when the grammar compiles. | When a grammar has Raku code in an assertion: move it into a Go function, and into a Raku `sub` of the same name for Raku, and the grammar runs in both. | Running Raku code would need a Raku interpreter. | by design | — |
| **A call with too few arguments, or too many, is an error,** when the grammar compiles. Raku fails only if the rule is called. | Never for calls that suit the rule. | — | by design | — |
| **A capture passed on before it's ready is an error.** Raku passes nothing, and the match fails without a word. That includes one from outside a `( … )` or a lookaround, once a `{}` has run inside it, and one from before such a group that's used after it. | When `{}` is missing before `<close($<q>)>`, or there's one too many inside the `( … )`. | — | by design | — |
| **What a `{}` saw is forgotten when the match goes back past it.** Rakudo 2025.11 still passes on a capture that was given back, if a `{}` or a code assertion had run since it was made. So on "aa", `[ <q> {} x \|\| a ] {} "$<q>"`, with `q` as `\w`, matches there: the first branch captured "a", ran its `{}` and failed, and `$<q>` is still "a", though the finished match has no `q`. And `<q>+ {} "$<q>"`, in a `regex`, doesn't match "aba b" there, as `$<q>` still has all three letters after one's given back. It's plainly a fault, as the finished match is right, and without the first `{}` so is what's passed on. To see it, `raku -e 'grammar G { token TOP { [ <q> {} x \|\| a ] {} "$<q>" }; token q { \w } }; my $m = G.parse("aa"); say so($m), " ", $m<q>.defined'` prints "True False". | A `{}` in a branch, or a repeat, that can fail after it, and a capture from it that's used later. Move the `{}` to after the branch or the repeat, and the grammar runs in both, unless it's a `regex` that gives the capture back later still. | — | by design | — |
| **A capture made more than once in a lookaround can't be used in it,** nor can one that's captured outside it too, as `<q>` in `<?before <q>+ {} '-' "$<q>" >`. It's an error when the grammar compiles. Raku passes the lookaround's own, joined with spaces. | Rarely. Capture all of it once, as `$<all>=[ <q>+ ]`, with a name that's used nowhere else. | Give a lookaround a scope of its own, as a `( … )` has. | yes | 2 |
| **A `regex` that takes arguments, or declares variables, can be backtracked into.** Rakudo 2025.11 calls it again without its arguments, and dies, unless they all have defaults; and it loses the variables' values, so the match fails. | A `regex` that calls another that has variables, and has to try it again. Use a `token` for the one that has them, and the grammar runs in both. | — | by design | — |
| **A `:` after a bracket always keeps what the bracket matched,** so `[ a+ ]: ab` doesn't match "aab". Raku means it to: its design, [Synopsis 5](https://github.com/Raku/old-design-docs/blob/master/S05-regex.pod), says a `:` stops "the preceding atom" from backtracking, and a bracket is one atom. Rakudo 2025.11 matches "aab", which is a fault: it marks the bracket as one not to go back into, but takes no notice of the mark on a plain sequence, only on a repeat, as in `a+:`, on a capture, as in `( a+ ):`, or on alternatives straight inside the bracket. | A `regex` with a `:` after a bracket whose end can vary, and something after it that needs some of it back. Leave the `:` out, and the grammar matches in both; put it on the repeat itself, `[ a+: ]`, and it matches in neither. | Copying the fault would leave a `:` that does nothing, without a word, where someone wrote it to stop a runaway match. | by design | — |
| **A check inside `( … )` sees the group as it is now,** each time `Exhaustive` tries another way. Rakudo 2025.11's `:ex` loses the group's `$/` once it has given a match, and passes the check nothing, so `( \d+ <?{ even($/) }> )` finds "1" in "1234". | A code assertion in a group, with `Exhaustive`. Put it after the group, and have it read `$0`, and Raku finds the same. | — | by design | — |
| **A variable set on a path the match gave up goes back to what it was.** Raku leaves it as the failed path set it, so a later rule can match with a value that no part of the match set. | A `:my` in an alternative, a repeat or a negative lookahead that fails, with the variable read afterwards and not set again. Raku then matches text that this doesn't, or the other way round. [Variables](#variables) has an example, and how to write it to run the same in both. | Change the variable in place, and never put it back. | by design | — |
| **A lookaround with a name in front is still a lookaround,** so `$<z>=<!before b>` is an empty capture where there's no "b". Rakudo 2025.11 never stops on that one, `$<z>=<?name>` never matches there, and `$<z>=<?before a>` makes a capture called `before` as well. It's plainly a fault, as each works with brackets round it. | A name straight in front of a lookaround. Put the lookaround in brackets, `$<z>=[ <!before b> ]`, and the grammar runs in both. | — | by design | — |
| **A `$` is the end of the text whatever comes after it.** Rakudo 2025.11 takes one with another mark and then a letter straight after it, as in `[$]b` or `[$\|x]`, for a variable, which never matches, and says nothing. To see it, `raku -e 'say so "a" ~~ /^ a[$]b? $/; say so "a" ~~ /^ a[$] b? $/'` prints False, then True. | A `$` in brackets with a letter after them, or before a `\|`. Put a space after the `$`, or after the bracket, and the grammar runs in both. | — | by design | — |
| **`<-[]>` is any character,** as it's any but none. In Rakudo 2025.11, it matches nothing, as `<[]>` does, and the two can't both be right. | Hardly ever: write `.`. | — | by design | — |
| **A pattern list ignores case where the grammar says to.** Rakudo 2025.11 keeps what it made of a pattern when it was first used, so one that was first used under `:i` ignores case everywhere, and one that wasn't never does. To see it, `raku -e 'my @p = "a+"; say so "A" ~~ /:i ^ <@p> $/; say so "A" ~~ /^ <@p> $/'` prints True twice. | The same pattern used both with `:i` and without. Write `:i` or `:!i` in the pattern itself, and the grammar runs in both. | — | by design | — |
| **A `regex` can go back into every pattern list in it.** Rakudo 2025.11 goes back into the last one only, so with the patterns `a+` and `1b`, `regex { <@p> <@p> 1b }` doesn't match "aaa1b". With the same written out, as `[ a+ \| 1b ] [ a+ \| 1b ] 1b`, it does. | A `regex` with two pattern lists, or one that's repeated, where an earlier match has to be shorter. | — | by design | — |
| **A few things are taken here that Raku won't compile,** as they can only mean one thing. A `)` needs a space before a `>` or a `>>` in Raku, so it refuses `(a)>>` and `<?before (a)>`. And Rakudo 2025.11's compiler fails, with "QAST::Block with cuid 1 has not appeared", on a `( … )` that's repeated no times, as in `(a) ** 0`, and on one in the separator of a `?`. It also refuses a comment in brackets, ``#`( … )``, straight after a `[`, a `(` or a `\|`. | Only for a grammar that's to run in Raku too: add the space, and put such a comment after what it's about. | — | by design | — |
| **A `\` before a space is always an error,** outside a set, and a `\#` is always a `#`. Raku refuses `a\ b` too, but reads past the `\` and the space in `a \ b`, as it does in the rest of a program, and so takes the `#` of `a \# b` for the start of a comment. It's hard to see which of the two was meant, so there's an error, which says what to write. In a set, as in `<[\-\ ]>`, it's a space in both. | A `\` left over from another language's regex. Write `' '` for a space, and `'#'`, and the grammar runs in both. | — | by design | — |
| **A variable, a word list, a rule or a lookahead in a lookbehind is read forwards.** Rakudo 2025.11 reads a lookbehind by turning round the text before the place and the pattern, but not these, which then match backwards: `<?after <ab>>`, where `token ab { ab }`, isn't true after "ab", and is after "ba". Two smaller things go wrong there for the same reason. A set with another taken from it loses the second part, so `<?after <[a..c] - [b]> >` is true after "b"; and `^^` and `$$` are true after the text's last line ending, where neither matches otherwise. | A lookbehind that holds more than its own characters. Here each matches what it matches anywhere else. | — | by design | — |
| **A lookbehind finds any way its pattern can end there,** as if it were in a `regex`, whatever rule it's in. Rakudo 2025.11 reads it back from the place, and in a `token` each piece keeps what it takes, so `<?after a a+>` isn't true after "aa", which `a a+` matches: the `a+` takes both. A word list or a pattern list written there finds any of its matches too, not only its longest, and a `Re` any of its own. What's called keeps to its own kind here: with `token w { a+ }`, `<?after <w> ab>` isn't true after "aaab", and is in Raku. | A quantifier, a `\|\|` or an optional piece in a `token`'s lookbehind, beside something it could take too. [Looking behind](#looking-behind) has why, and how to have a piece keep its match. | — | by design | — |
| **A `$` in double quotes that starts no variable is text,** as in `"a$"`. Raku won't compile it. | Only for a grammar that's to run in Raku too: write `\$`, which is the same in both. | — | by design | — |
| **A frugal count keeps to its maximum,** so with `d` as `a??`, `<d> **? 0..3 b` doesn't match "aaaab". Rakudo 2025.11 loses count when it goes back into an item. Where the item matched no text, it takes four items, or six, and with `d` as `a?` it can loop for ever. Where it matched some, it can take one item for two, so `regex { [ a+ ] **? 2 }` doesn't match "aa". To see it, `raku -e 'my regex d { a?? }; say so "aaaab" ~~ /^ <d> **? 0..3 b $/'` prints True. It looks unintended, as `** 0..3` keeps count, but we know of no ruling on it. | A frugal count, `**? 0..3`, of something that can match in more than one way. Have the item match in one way only, as `a` or `\d` does, and the grammar runs the same in both. | — | by design | — |
| **A negated escape can be added to a character class,** so `<[b] + [\W]>` matches "b" and "!". Rakudo 2025.11 matches neither: an added `[\W]`, `[\D]`, `[\S]` or `[\X41]` takes nothing, and what's before it is lost too, but for `\X41`. To see it, `raku -e 'say so "b" ~~ /^ <[b] + [\W]> $/'` prints False. It looks unintended, as `<[b \W]>` matches both, but we know of no ruling on it. | A class with `+ [\W]` or the like. Put it all in one set, as in `<[b \W]>`, which is the same in both. | — | by design | — |
| **A set under `:i` has its own characters in it,** so `:i <[ß]>` matches "ß". Rakudo 2025.11 doesn't match it, nor any other character that folds to more than one, such as ŉ or ﬁ, though `:i ß` does. To see it, `raku -e 'say so "ß" ~~ /:i ^ <[ß]> $/'` prints False. That may be intended, as a set matches one character and ß folds to two. | A set with ß in it, under `:i`: German text, mostly. | — | by design | — |
| **A repeat of something that matches no text stops repeating,** so `<?before a>* a`, `<?alpha>+` and `[ ^ ]*` match. Raku loops for ever on each, never returning, though it takes `?` and `** 2` of them. The forms Raku won't compile, a quantifier straight after an anchor, `<?>`, `<!>` or a code assertion, are errors here too. | Never for a grammar that runs in Raku: one that loops there won't have been written. | — | by design | — |
| **Text is read as UTF-8, a rune at a time.** A byte that isn't valid UTF-8 becomes U+FFFD (`�`), as Go's `[]rune(text)` does, so a match's `~` holds `�` where the text held the bad byte. Raku can't hold such text at all: it fails to decode it. | Scraped text with bad bytes in it, when the exact bytes matter. | Clean or decode the text first, or match byte strings as `scalar` does (each byte a character from 0 to 255). | by design | 2 |
| **`\r\n` is two characters,** where Raku reads it as one, so `.`, `\s` and `\v` match half of it, and `from` and `to` count both. A search can find an empty match between the two. `\n`, `\N`, `^^` and `$$` do as Raku's do: each knows it as one line ending. Raku is right by its own lights, as its strings count that way, and Go's don't. Here `from` and `to` count the text's own characters, so that a Go program can cut the text by them, and that's worth more. | Text with Windows line endings, when a pattern counts characters across a line's end: `a . b` doesn't match "a\r\nb". | Match `\n` rather than `.` or `\s`, or replace `\r\n` with `\n` in the text first. | by design | — |
| **A capture can't be called `from`, `to` or `made`,** as a match keeps its own values under those names: it's an error when the grammar compiles. In Raku, they're methods, apart from the captures, so any name will do. | When a rule has one of those names, as `<from> - <to>` might for a range. | Capture under another name: `<start=.from>`. | by design | — |
| **What counts as a letter or a space is what Unicode says,** by the tables in your version of Go. Rakudo 2025.11's are of the same version as Go 1.26's, Unicode 15, but its `\h` takes U+180E, a Mongolian mark that Unicode stopped counting as a space in 2013, and its `\w` takes 21 numbers at the ends of two blocks of Chinese characters that no character has. We think both are mistakes in Raku: its own `<blank>` and `\s` don't take the first. To see it, `raku -e 'say so "\x[180E]" ~~ /\h/; say so "\x[180E]" ~~ /<blank>/'` prints True, then False. | Hardly ever: only for text with those in it. | — | by design | — |
| **Positions count runes, not graphemes,** in NFC. Text is read in NFC, so an accented letter that has a composed form is one character, as in Raku. One that doesn't, such as q with a combining tilde (q̃), is two here, and one grapheme in Raku, so `.` can match half of it. So can a set with such a character in it, typed or by its number: `<[\x[958]]>`, which is two characters in NFC, matches either one alone, and never both. As with `\r\n`, above, Raku is right for its own strings, and positions here have to be ones that Go can use. It would also take another module, and more work on every text, for letters few texts have. | Rare in job postings: languages whose letters have no composed form, and emoji sequences. In place of a set, write the character as text: `[ "\x[958]" \| … ]`. | — | by design | — |
| **A literal under `:i` folds case a character at a time,** so `:i 'ẙ'` doesn't match `Y̊`, a capital with no composed form. Word lists compare such letters decomposed, so they match (see [Accented letters](#accented-letters-text-is-read-in-nfc)). Rakudo 2025.11 agrees that the two are equal under `fc`, but matches only one way round with a literal, and neither way with an array. | Almost never: a handful of letters, such as Y and W with a ring above, J with a caron, and some Greek capitals with accents, none of them in English or most European languages. | Fold literals as word lists do, a decomposed character at a time. It's [roadmap](changes/ROADMAP.md) 2027-0014. | yes | 1 |
| **`Subparse` returns undef when nothing matches,** as `Parse` does. Raku's `.subparse` returns a failed `Match`, which is defined but false: reading it gives `Nil`, and its text is `""`. | Only for Raku code that tests a subparse result with `.defined` rather than by its truth, which grammar's undef agrees with. In Go, one check, `Defined()`, works for every way of finding nothing. | Return a locked `""`, which is defined, false and reads through to undef, but then `Subparse` callers would have to check `Bool()` where every other method's callers check `Defined()`, and `To`, `Values` and `SubparseErr` would need special cases. | by design | — |
| **`Trace` shows what `grammar` tries, not what Raku's `Grammar::Tracer` would.** Both print the rules called in the same form, but `Grammar::Tracer` changes what Raku matches: wrapping a rule stops it being declarative, so `<h> \| <hours>` on "hours" matches "hour" traced and "hours" not. Here, tracing changes nothing. | Only when comparing a trace with Raku's, line for line: the rules a branch calls are the same. | — | by design | — |

### Raku syntax that isn't here

This is what Raku has in a rule and grammar doesn't, with what to write instead. Each is an
error when the grammar compiles, and the message says the same. The list is made from
`rakuSyntax`, in [sweep_syntax_test.go](../sweep_syntax_test.go), which a test compares with the
names in Rakudo's own grammar. What's in the last column is run beside what it replaces.

<!-- unsupported -->

| In Raku | Is | Write instead |
|---|---|---|
| `‘x’` | text in other quotes: also `‚x’`, `“x”`, `„x”` and `｢x｣` | `'x'` or `"x"`; in `'x'`, a backslash is written twice, as it isn't in `｢x｣` |
| `< x y >` | any of some words, the longest first | `[ x \| y ]`, or a [word list](#word-lists) |
| `<( x )>` | where the match is to begin and end, with the rest of the rule looked at and left out | a name for that part, `$<it>=[ x ]`, which you read with `At("it", "~")`; or `<?after …>` and `<?before …>` round it |
| `\c[EM DASH]` | a character by its name, or its number in decimal, and `\C[…]`, any but that one | the character, or its number in hexadecimal, `\x[2014]` or `\X[2014]` |
| `\o101` | a character by its number in octal, and `\O101`, any but that one | its number in hexadecimal, `\x41` or `\X41` |
| `\f` | a form feed, and `\F`, anything else | `\x0C` or `\X0C` |
| `\0` | the character whose number is 0 | `\x00` |
| `<[\b]>` | a backspace in a set | `<[\x08]>` |
| `{ code }` | Raku code, run as the text is matched | [actions](#actions), which run once the whole text has; or `<?{ name($/) }>`, a [code assertion](#code-assertions), which calls a Go function |
| `:our $v = …;` | other declarations: also `:state`, `:constant`, `:let` and `:temp`, and a `:my` of a list, or of several variables | `:my $v = …;` for each |
| `:m` | ignore accents: also `:ignoremark` | each letter it could be, as `<[eé]>` |
| `:dba('a letter')` | what to call this part in an error message: in Rakudo 2025.11, a rule with one never matches | a rule whose name says what it is, as an [error](#when-text-doesnt-match) gives that |
| `x ** { code }` | a count that code works out | the numbers, `x ** 2..5`, with a `<?{ name($/) }>` after it if they depend on the text |
| `x+ % y+` | a separator with a repeat or a name of its own, `x+ % $<s>=y` | brackets, `x+ % [ y+ ]` |
| `x+:?` | another way to write `x+?`, and `x+:!` to write `x+!` | `x+?` or `x+!` |
| `$0=x` | a capture with a number chosen for it | `( x )`, or a name, `$<name>=x` |
| `@<name>=x` | a capture that's a list, however many there are | `$<name>=x ** 1`, as a count gives a list |
| `$v=x` | a variable set to what's matched: in Rakudo 2025.11, a rule with one never matches | a name, `$<v>=x`, which `$<v>` then matches again |
| `<before x>` | a lookaround that's captured too, as an empty text | `<?before x>` |
| `<name=[…]>` | a name for something other than a rule: also `<name=:Lu>`, `<name=@list>` and a second name, `<a=b=rule>` | `$<name>=<[…]>`, and `$<a>=<b=rule>` |
| `<blank>` | a horizontal space | `\h` |
| `<cntrl>` | a control character | `<:Cc>` |
| `<graph>` | a letter, a digit, `_` or punctuation | `<+alnum +punct>` |
| `<print>` | a character that can be seen, or a space | `<-:C>`, which leaves out a few more that can't be seen, such as a soft hyphen |
| `<xdigit>` | a hexadecimal digit | `<[0..9 a..f A..F]>` |
| `<ident>` | a name, as programming languages have them | `<alpha>\w*` |
| `<wb>` | the edge of a word, and `<!wb>`, anywhere else: also `<\|w>` and `<!\|w>` | `[<<\|>>]`, and `<!before <<><!before >>>` |
| `<\|c>` | the edge of a character, which everywhere is | nothing |
| `<ww>` | between two letters of a word | `<?after \w><?before \w>` |
| `<same>` | between two characters that are the same | `(.)$0` for the two |
| `<at(3)>` | a place, by its number | `^.**3` |
| `<?[…]>` | a set looked for ahead, and `<![…]>`: also a property, as `<?:Lu>` | `<?before <[…]>>` and `<!before <[…]>>` |
| `<?.name>` | another way to write `<?name>`: also `<!!name>`, and `<!.name>` and `<?!name>` for `<!name>` | `<?name>` or `<!name>` |
| `<{ code }>` | a pattern that code makes as the text is matched | a [pattern list](#pattern-lists), if it's known before then |
| `<$v>` | a pattern in a variable | a [pattern list](#pattern-lists), if it's known before then; `$v` alone is its text |
| `<::($name)>` | a rule whose name is in a variable | `[ <a> \| <b> ]`, with the rules it could be |
| `<~~>` | the whole of this pattern again | the rule's own name, `<.name>` |
| `"{ code }"` | code in a string: also `"@list[]"` and `"$x.method()"` | a variable, `"$x"` |

<!-- /unsupported -->

Around the rules, a source holds grammars and roles, and those hold rules. These aren't here:

| In Raku | Is | Write instead |
|---|---|---|
| `method`, `submethod`, `has` | a grammar's own methods and attributes | [actions](#actions), or Go functions beside the grammar |
| `multi token x(1) { … }` | rules of one name, chosen by what they're given | one rule, with a [code assertion](#code-assertions) in each branch |
| `my token`, `our token` | where a rule can be seen from | `token`: a grammar's rules are its own |
| `my grammar`, `unit grammar`, `class`, `module`, `use` | the rest of a Raku program | the grammar alone, in braces |
| `grammar G:ver<1>`, `grammar G[…]`, `role R[$x]` | versions and parameters of a whole grammar | the name alone, and a rule's [parameters](#rule-parameters) |
| `is export`, `returns Str` and other traits | instructions to Raku's compiler | nothing |
| `token x($a, :$b, *@c)`, `Int $n` | named, list and typed [parameters](#rule-parameters) | `$b`, in its place: `$b?` if it can be left out, or `$b = 1` |
| `token x:name`, `token x:sym['y']` | other ways to name a variant of a [proto](#protos) | `token x:sym<y>` |
| `my`, `constant` and `sub` beside the rules | variables and code | a `:my` in the rule that `TOP` is, or a Go function |
| `=begin pod`, `=head1` | documentation in the source | `#` comments |

### Additions to Raku

Raku has nothing like these. A grammar that uses none of them isn't
affected: it matches as it would without them.

- **Word lists' canonical values and options.** A rule that's a list has
  a `made` value, alone or beside lookarounds and anchors, where Raku's
  is `Nil`; and a list can take `FoldCase`, `LooseSpacing`,
  `JoinedSpacing`, `Plurals`, `Forms`, `WholeWords`, `ExactAcronyms` and
  `MapOnly`. Without the options, a list matches as Raku's `@list` does.
  The guide's [Job titles](HOWTO.md#job-titles) uses most of them.
- **`Outermost()`:** `Overlap()`'s matches, which are Raku's `:ov`, less
  each one wholly inside another. See [Overlapping
  matches](HOWTO.md#overlapping-matches).
- **Native matches:** `ParseNative` and the calls like it, whose match is
  plain Go values, `Native`, which has a grammar give them from every call, and
  `ToNative` and `ToAllNative`, which fill structs from them. See [Plain Go values,
  sooner](HOWTO.md#plain-go-values-sooner), [Structs,
  sooner](HOWTO.md#structs-sooner) and [Native calls that say
  why](HOWTO.md#native-calls-that-say-why).
- **`ParseErr` and `SubparseErr`:** why a text didn't match, with the place and
  what was expected there, where Raku gives only `Nil`. See [When text doesn't
  match](#when-text-doesnt-match).
- **`MaxSteps` and `MaxDepth`, `StepLimit` and `DepthLimit`:** a match that would run on for ever, or very
  deep, stops with an error that says so, or a panic from a call that returns no
  error. See [Runaway matches](#runaway-matches).
- **`FindErr` and `FindAllErr`:** why a search found nothing. See [When a
  search finds nothing](HOWTO.md#when-a-search-finds-nothing).
- **`CheckPath`:** whether a path can ever be defined in a match, from
  the grammar alone. See [Paths that can't
  match](HOWTO.md#paths-that-cant-match).
- **`EBNF`:** a grammar's rules in EBNF, for people and tools that don't
  read Raku, `DiagramText` and `DiagramSVG`, the same rules drawn as railroad
  diagrams, and `FromEBNF`, a grammar's source from rules in EBNF. See
  [Showing a grammar to others](HOWTO.md#showing-a-grammar-to-others) and
  [Starting from EBNF](HOWTO.md#starting-from-ebnf).
- **A few forms that Raku won't compile,** such as `<?before (a)>`, with no space before the `>`.
  [Differences from Raku](#differences-from-raku) has them.
- **`Re`:** a Perl-style regex, rather than Raku's syntax, for patterns
  you already have. See [Regexes you already
  have](HOWTO.md#regexes-you-already-have).

## Testing against Raku

grammar says it matches as Raku does, so its tests ask Raku. They run the
same grammar on the same text in both, and compare. Where the two differ,
Raku is right, unless the difference is one of [those
listed](#differences-from-raku).

| Test | What it runs in both |
|---|---|
| `TestSweepMatchesRaku` | grammars made from every pair of the pieces of Raku's syntax, in nearly forty arrangements, and from three or more at random. CI runs a sample of a few thousand, and `-sweep all` runs nearly a million and a half |
| `TestThreePiecesMatchRaku` and `TestNestedRepeatsMatchRaku` | grammars of three pieces or more, for whether what's in a repeat is kept: every way of repeating, with each thing that can be round a piece, and each piece that can match in more than one way, 58,590 in all, of which CI runs a share; and brackets in brackets, made at random |
| `TestValuesMatchRaku` | grammars made at random that pass on what they capture, or put it in a string, from repeats, groups and lookarounds |
| `TestRakuSyntaxMatchesRaku` | each piece of syntax that Raku has, and what this page says to write instead of those that aren't here |
| `TestRakuSyntaxIsAllHere` | whether that list is complete, by asking Rakudo what its own grammar of a regex has in it |
| `TestMatchesRaku` | each grammar in `rakuCases` on each of its texts, comparing the whole match: its text, positions, captures and shape |
| `TestCapsMatchRaku` | the same, comparing the captures in order |
| `TestReferenceMatchesRaku` | the examples on this page |
| `TestAssumptionsMatchRaku` | the rows of [What you might assume](#what-you-might-assume) |
| `TestDifferencesFromRaku` | the rows of [Differences from Raku](#differences-from-raku) |
| `TestTourMatchesRaku`, `TestRecipesMatchRaku` | the guide's tour and its recipes |
| `TestSyntaxInGoMatchesRaku` | the guide's table of the syntax in Go |
| `TestRakuParallels` | the guide's Raku programs, against the Go recipes beside them |
| `TestLayoutsMatchRaku` | which ways of laying out rules on a line compile |

They're written against Rakudo 2025.11, and need `raku` on your PATH.
Without it they compare nothing with Raku, so a pass there proves less.

To find out what Raku does with something, ask it, then add the case to
`rakuCases` in [raku_test.go](../raku_test.go). A case with code
assertions has them twice: as Raku `sub`s in its `Raku` field, and as Go
functions in `Checks`. Its actions, if it needs them, are `$*ACTS` in the
first and `Acts` in Go.

```sh
raku -e 'grammar G { token TOP { [ a .*? ] b } }; say G.parse("aaab")'
```

### Fuzz tests

A fuzz test makes up inputs, looking for one that breaks a promise the
package makes. There are seven:

| Test | Checks |
|---|---|
| `FuzzCompile` | `Compile` never panics, however mangled the source |
| `FuzzEBNF` | `EBNF` prints any grammar that compiles, in EBNF that can be read, with every name it uses defined, and `DiagramText` and `DiagramSVG` draw it, saying the same |
| `FuzzFromEBNF` | `FromEBNF` never panics, and the source it writes compiles, unless a rule isn't defined or is left-recursive |
| `FuzzLookbehind` | a lookbehind made of any pieces, with a list, a `Re` or a rule among them, is true just where its pattern matches some stretch of the text that ends there, as a `regex` with no lookbehind says |
| `FuzzMatch` | for grammars built around a fuzzed rule, with a proto, a pattern list, a regex terminal, rules that take arguments or use variables, and code assertions to call: no panics; `Parse` and `ParseErr` agree; a parse matches all of the text; `Find` finds what `FindAll` finds first; skipping start positions changes nothing; rejecting by needs changes nothing, nor `FindErr`'s report; the matcher's fast paths change nothing; naming the assertion's reads changes nothing; `CheckPath` takes every path a match has |
| `FuzzPlainNumbers` | a number `ToNative` reads from text itself is the one scalar reads |
| `FuzzWords` | synonym rules never panic, and every phrase in a list matches itself; with `JoinedSpacing`, run together too, with `Plurals`, its plural, and with `Forms`, each form |

`go test` tries only the inputs they start from, and those that once
failed, which are kept in `testdata/fuzz`. To look for new ones:

```sh
go test -run '^$' -fuzz '^FuzzMatch$' -fuzztime 2m
```

`FuzzMatch` keeps texts short, and shorter still with `:!r`, and leaves out `regex` rules,
whose backtracking can take exponential time by design (see [Runaway
matches](#runaway-matches)). A failure it finds is written to `testdata/fuzz`;
commit it, so it's checked from then on.

## Gaps and possible additions

What grammar doesn't do yet, when you'd need it, and what it would take.
What it does differently from Raku is under [Differences from
Raku](#differences-from-raku), and what's planned, in what order, is in
the [roadmap](changes/ROADMAP.md). "What it would take" is written for someone
who might do the work, so it uses the names in the code, which [Where
things are](MAINTAINING.md#where-things-are) introduces.

**Effort** is a rough guide for someone new to the code:

| Effort | Means |
|---|---|
| 1 | an hour or two |
| 2 | about a day |
| 3 | a few days |
| 4 | a week or two |
| 5 | weeks, or a redesign of part of the matcher |

**Fixable** is *yes*, *partly* (it can be done, but not quite as Raku does
it), or *by design* (it's deliberate; change it only for a good reason).

### Missing Raku features

| Feature | When you'd need it | What it would take | Fixable | Effort |
|---|---|---|---|---|
| **Code blocks that make values**: `{ make … }` | Making values in the grammar itself. A check in code is supported, as a [code assertion](#code-assertions), `<?{ name($/) }>`, and so is an empty `{}`. | Actions do this. Not worth adding unless grammars are written by people who won't write Go. | by design | — |
| **More kinds of parameter and variable**: named (`:$cur`), typed (`Int $n`) and arrays (`@words`), a count from one, `\d ** {$n}`, and assigning in a block, `{ $*CUR = ~$0 }` | Grammars brought from Raku that use them. Plain [parameters](#rule-parameters), with defaults or left out, are supported, as are [variables](#variables): `:my $x`, dynamic ones such as `$*CUR`, and `With`, which sets one from Go. For the last of those missing, a `:my` after the capture usually does. | Each is small beside what's there. Strings, numbers and defaults cover most of what a grammar passes, and a word list covers an array. | yes | 2 |
| **Interpolated patterns**: `<$regex>`, `<{ … }>` | Patterns chosen at run time. A variable, `$name`, matches as text. | Word lists cover literal phrases, pattern lists (`<@name>`) patterns from data, and `Re` regex strings. | partly | 2 |
| **Backtracking control beyond `:`**: `::`, `:::`, `<commit>`, `<cut>` | Taming slow, heavily backtracking `regex` rules. `:` after an atom (`[ a \| ab ]:`, `<w>:`) is supported, as Rakudo supports it. | Rakudo doesn't implement these either (2025.11: `::` and `:::` are "not yet implemented", and `<commit>` and `<cut>` are taken as calls to rules of those names), so there's nothing to check them against, and a grammar using them wouldn't run in Raku; `Compile` rejects `::` and `:::`. They need the matcher to unwind to a marked point, which continuation-passing makes awkward. `:`, tokens and `StepLimit` usually do the job. | partly | 3 |

### Engineering

These are gaps in the package itself, rather than in its Raku:

| Gap | When you'd need it | What it would take | Fixable | Effort |
|---|---|---|---|---|
| **Word lists: no fuzzy matching, or stemming of the text.** (`JoinedSpacing` covers "frontend" against "front end", `Plurals` regular English plurals, and `Forms` any other form a function can make.) | Text with misspellings, or words close in meaning to a phrase but not in the list. Until then, add them as synonyms. | Fuzzy matching belongs elsewhere: compare embeddings for near misses, and send the rest to the LLM (effort 3+). Stemming the text would need it split into words, where lists match by the character, and it matches too much. Tried with a script on the 15,857 uses of headings jdc-lab couldn't place, of 94,073: taking off -s, -ed and -ing would place 433 more, and Porter's stemmer 843, but with "Quality Assurance" read as "qualities", and "Account Management" as "accountabilities". | yes | 3+ |
| **A lookbehind starts from every place it could.** Its pattern is matched forwards, from each place it can start, latest first, unless the character just before can't be its last. | A lookbehind with no longest length, whose last character is common, throughout a long text: `<?after x \w+>`. | Match the pattern backwards from its end, which needs a second `match` for each node, and can't be done for a rule, a list or a `Re` but as now. | yes | 4 |
| **A repeat of nothing that takes text can count for more than in Raku.** Of `[ [ <.ws> ] ** 2 a \| \w ]`, "a" is matched by the first branch, and by the second in Rakudo 2025.11, and so with a `<!before …>` for the `<.ws>`. And of `[ {} \w \w \| [ {} ] ** 1..2 \d ]`, "1a" is matched by the second branch, as "1", and by the first in Rakudo. | An alternation with a branch like it. In 17,506 places of 2,100 grammars made up at random, 50 differ, some of them for this. Put a `{}` before the repeat, or write `\|\|`. | Find which edges Rakudo drops when it tidies the branch's states, in `optimize` in NQP's `NFA.nqp`, and drop them. | yes | 2 |
| **A lookbehind tries every way, though most can't help.** In `<?after '(' \w+ [ \s \w+ ]* >`, a `\w+` that gives a character back is never followed by a space, but each is tried. | Long texts and a lookbehind with several repeats, where starting it with `:r` won't do. It takes from 1.4 to ten times as long as in v0.12.0, which found less. | Work out, for each piece, that what follows can't start with a character it would give back, and have it keep its match. Classes are Go functions, so they'd need to say what they hold. Keeping the failures in a slice, not a map, was tried and gained nothing ([record](changes/2026-0066-wash-up-since-v0.12.0.md)). | partly | 3 |
| **A limited repeat of something that can match nothing is slow where its captures are read.** Its empty matches are kept, as in Raku, and counted rather than each tried, unless a backreference, an argument or a `:my` in the same rule reads what it captures, or a code assertion there, or in a rule that calls it, could. Then `<a> ** 0..12 '!'`, with `a` as `\w* \W?`, reaches `StepLimit` on "Go, Raku and Perl, please". v0.10.2, which kept no empty matches, took 243 thousand steps. | A count with a high maximum, of a rule that can match nothing, beside such an assertion. Have the item match something, and make the repeat optional: `[ <a> ** 1..12 ]?`. | Ask an assertion which captures it reads, as `Assertion`'s names say, and follow only those into the rules it can see. | partly | 2 |
| **A repeat of something that can match nothing, inside another repeat, can take longer to fail than in v0.10.2.** It has more ways to match, as in Raku: an empty item is kept, and `%%` can match a separator alone. `[ <a> ** 0..12 ] ** 0..12 '!'`, with `a` as `a?`, takes 19 thousand steps on eight a's, where it took 2 thousand; and `[ [ a? %% a ]+ ]+ '!'`, which took nearly four times as long for each letter already, takes 800 thousand on six, where it took 35 thousand, and reaches `StepLimit` on eight. Most others take fewer: of 48,000 made-up cases, 6 reach 4 million steps that didn't, and 132 no longer do. | One such repeat inside another, on a text that fails. Have the inner item match something, `[ a+ %% ',' ]+`, or make it a `token`, which doesn't try the rest. | For the first, fill in a repeat's captures only once the rest has matched. For the second, remember where an unlimited repeat failed, as a limited one does. Both change the core of the matcher. | partly | 3 |
| **A repeat that can go back into its items is slow to fail where its captures are read.** In a `token`, a repeat with a `?` or a `!` can have a `regex` it calls match less, as in Raku, and so can any repeat with a `<@name>` in it, or in what it calls, in a `regex`. Each place such a repeat failed from is remembered, and tried once, so `<r>+? c`, with `r` as `a+`, takes `Parse` 29 ms to fail on 1,024 a's. With a minimum, as in `<r> **? 8`, or with a `<@name>` beside an `&&`, the work grows with the minimum too, or with the cube of the length. Where a backreference, an argument or a code assertion reads what the repeat captures, how it got to a place matters, so nothing is remembered, and 20 a's take 0.3 seconds. And an ordinary repeat inside a repeat, in the `regex` that's called, remembers nothing, as in any `regex`: with `r` as `[ a \| aa ]+`, 20 a's take 12 ms, and 1,024 reach `StepLimit`. | One such repeat of a `regex` on a long text that fails. Make what it calls a `token`, or write `[ <r>: ]+?`. | For the first, as for a limited repeat, above: know which captures are read. For the second, remember for every repeat in a `regex`, which would reach `DepthLimit` sooner. | partly | 2 |
| **The Raku-syntax parser is hand-written,** not built with the package's own builder as first planned. | Only if the syntax grows much larger. | Rewrite it as a grammar of Raku regex syntax, with actions building nodes. | yes | 3 |

The rest are about speed, and most aren't worth closing, as measured.
What was tried and reverted is here with its numbers, so that nobody
tries it again without knowing. For what makes a grammar fast or slow,
see [Speed](#speed).

| Gap | When you'd need it | What it would take | Fixable | Effort |
|---|---|---|---|---|
| **A rejected `FindAll` can still allocate.** A search of a text that can't hold a match allocates nothing if you only ask it for `Length`, but reading its empty array with `Items` or `All` makes the array first. | Searching many short texts, most holding no match, as a program reading job postings line by line does: without its checks by hand for a digit before four of its grammars, one makes 9% more allocations (2.21 against 2.03 million, 2026-12-27). | Use [`FindAllNative`](#native-matches), whose empty result is a nil slice and allocates nothing, or ask for `Length` first. For `FindAll` itself, it would take reads of an array, in scalar, that don't keep hold of it. [Roadmap 2026-0027's record](changes/2026-0027-a-rejected-search-allocates-nothing.md) has the rest. | partly | 1–2 |
| **`Find` can't skip positions for some grammars.** It skips positions where no match can start, but only when it can work that out: not for a grammar that can match empty text, or that starts with an `Re` pattern that can, or that uses `\G`, as those could start anywhere. They're tried at every position. | Searching long texts with grammars like those. | A grammar that can match empty text matches everywhere, so there's nothing to skip. An `Re` pattern with `\G` could be asked position by position, as now. A grammar starting with any other `Re` skips by asking regexp2 where the pattern next matches ([roadmap 2026-0010's record](changes/2026-0010-find-skipping-positions-for-regex-terminals.md)), which is exact; working out the pattern's first characters, or taking them as a hint, was considered and rejected, as either could be wrong and silently drop matches. | partly | 1 |
| **The matcher still makes closures for some steps.** Fast paths, behind `fastPaths`, took most away (see [How the matcher is fast](MAINTAINING.md#how-the-matcher-is-fast)): a pay parse went from 12.5 µs and 532 allocations to 9.3 µs and 359 (2026-10-19), to 8.3 µs and 225, with `once` keeping its results in slots on the state and `seq` stepping over atoms in a loop (2026-10-31; roadmap 2026-0009's [record](changes/2026-0009-fewer-closures-in-the-matcher.md)), then to 5.5 µs and 126, with sequences and repeats under ratchet stepping over whatever they commit to, states kept between searches, and more (2026-11-02; roadmap 2026-0025's [record](changes/2026-0025-a-faster-matcher.md)). What's left: outside a token, each step of a sequence over anything but an atom still makes a continuation, as does a repeat of anything but a class or a literal, and a rule call makes its match node and capture as it matches, even where backtracking then throws them away. | Parse speed at high volumes, with `regex` rules. | Making match nodes only for the match that's kept would need captures held some other way until then; not yet looked into. A sequence's continuations can't be made once, as `once`'s are, as each carries the continuation for what follows the sequence, which differs at every call. The fast paths' trade-offs hold for any more: they duplicate what the general engine does, so a later change to an atom (case folding, failure reports) must be made in both; they must step aside for frugal, possessive or separated repeats and items that can match nothing; and they must leave failure reports alone, as the repeat loops do by running only when failures aren't being tracked. `TestFastPathsChangeNothing` and `TestFastPathsKeepLimits` compare both paths, and must cover a new one, with a planted bug to show they'd notice. A lexer was considered instead and rejected: it would make matching cheaper, but cost precise errors, word lists that span spaces, `Find` anywhere in text, and Raku compatibility. | yes | 2 |
| **Building a match's scalar data takes most of a parse.** Profiled after the fast paths (2026-10-19), building the match took 43% of `BenchmarkParse`'s time, scalar's own code 32%, most of it making each match's hash. Now that matching is faster (2026-11-02), building takes about two thirds of the time, and nine tenths of the allocations: each match makes its hash, its map, its value scalars, and another scalar to hold it. On 2026-12-28, matching a pay string took 1.4 µs, building its data 3.5 µs, and filling a struct from that another 3.9 µs. In jdc-lab, where most lines hold nothing to find, scalar's part was about an eighth of the time. | Parse speed at high volumes. | Kept: scalar's `HV.Set` stores a new key without first making a placeholder (scalar v0.5.1), which took a parse from 9.30 to 9.13 µs, 8 allocations fewer. Kept: scalar v0.6.4's `Hash` makes a hash's value scalars in one allocation, rather than one each, which took a parse from 5.5 to 5.0 µs and 126 to 86 allocations (2026-11-02). Tried and reverted: making each match's hash in one `scalar.Hash` call with every key, so the map is sized once, made a parse slower, 9.13 to 9.58 µs and 21 allocations more, as building the list costs more than the growing it saves; and building through the builder's memo only the matches with two names, which every result makes and fills, made no difference (2026-11-02). Not pursued: building scalar values only when they're read. It would need a new kind of scalar value in scalar's core, honoured by every way of reading one; it could save most of a parse where results are hardly read, as in the benchmark, but little in real use, where `To` reads every field. A compact match, kept as positions and built into values only when read, with `To` filling a struct from the positions, was roadmap idea 2026-0031, dropped on 2026-12-13. Kept, beside today's matches and not in place of them: [native matches](#native-matches), read from the positions, which with native actions and [`ToNative`](#native-matches) took pay into a struct from 8.4 µs to 2.3 ([record](changes/2026-0045-native-matches-and-actions.md)). What's left is for those who stay with `Parse` and `To`, which still build it all: a native match's [`At`](#native-matches) builds only what a path ends at. | partly | 3 |
| **A code assertion builds the match so far at each call,** as scalar data: its own hash and text, and every capture, or those its `Assertion` names. On a text of figures, mostly not pay, a pay grammar checking for a currency or a period with `<?{ pay($/) }>` searched in 1.85 ms building every capture (`BenchmarkAssert`), 1.44 ms naming the two it reads (`BenchmarkAssertReads`), and 1.14 ms with the same check made on its matches afterwards (2026-11-02). On 2026-12-28 the first two took 1.07 ms and 0.70. With actions, the match is also copied, as the result shares its captures, to stay read-only. | Grammars whose assertions are reached at many positions, at high volumes. | Kept: no copy when the parse has no actions, which took the search from 2.3 ms to 1.87 ms; and naming the captures read, which took it to 1.44 ms, −22% time, −20% bytes and −26% allocations ([roadmap 2026-0024's record](changes/2026-0024-building-only-what-a-code-assertion-reads.md)). Tried and reverted: each capture a lazy value from scalar (a `Lazy` tried on a branch, and dropped from scalar as this paid better), built when it's read, which needs nothing named but saved only 13% time, 9% bytes and 10% allocations (against 23%, 22% and 28% on the same scalar, before the wash-up gave the named match its undef `made`), as each lazy capture makes three allocations of its own, nearly what a small capture costs to build; it would also have made every read in scalar check for a lazy value. Kept: a [native assertion](#code-assertions), for which nothing is built, and which took a like search from 0.69 ms, naming two captures, to 0.32 ms ([roadmap 2026-0048's record](changes/2026-0048-native-code-assertions.md)). What's left, for a scalar one, is the match's own hash and text, made at each call, which the function may not read. | partly | 2 |
| **A search reads the whole text before it looks for a start.** It makes the text into runes, and checks it's in NFC, unless a quick look at the text first shows that it can't hold a match. | Searching long texts for something rare, at high volumes: it's about 7 of the 12 µs that a native search for pay in a 4 KB posting takes (2026-12-28), and most of what it allocates. Searching a line at a time, it's little: 1.5 percent of the time of a program that reads postings (2026-12-31). | Where every match must start with one of a few characters, look for them in the string before making runes. Lookbehinds, anchors, word boundaries, regexes and positions all read the runes, so it's risky, and it helps fewer grammars than skipping to the next start did ([roadmap 2026-0051's record](changes/2026-0051-a-search-skips-to-its-next-start.md)). It's [roadmap](changes/ROADMAP.md) idea 2026-0052. | partly | 4 |
| **Each match's text is a copy.** A match's `~` is rebuilt from the runes of the text, rather than being a slice of the original string. | Never, as measured. | Tried and measured, then reverted: sharing the original string (when it's valid UTF-8, with a cursor from rune positions to byte offsets) saved about 1% of allocations, made a parse no faster, and made `FindAll` on a 4 KB posting 20% slower, through checking the whole text was UTF-8 and walking the cursor to each match. Copying a match's few characters was always cheap, and storing text in a scalar allocates either way. | no | — |
| **No memoisation.** A rule may be tried at the same position more than once. | Rarely, as measured (2026-10-16): of 37,400 token calls across three programs reading titles, pay and other facts from postings, 18 were repeats at the same position, and `BenchmarkParse` and `BenchmarkFindAll` have none. Only `regex` rules that backtrack heavily through tokens repeat much, and `StepLimit` bounds those. | Cache each token's result by rule and position in `state` (a token has at most one result there), skipped while failures are tracked, as when `ParseErr` matches a text again to say why it failed, since every failure must be recorded. Not worth it for these grammars: it would add a map lookup to every call to save almost none. Worth reconsidering, perhaps as an option, for a grammar whose profile shows repeats. | yes | 2 |
| **`extendable` is worked out at every step.** | Never, as measured (2026-10-16): profiling `BenchmarkParse`, it's under 1% of the samples, and about 2% of the parse's own time, so a cache could save no more. | A cache would need a map lookup per step, as `seq` is a slice with nowhere to keep one, which costs about what working it out does. Not worth doing; the allocations in the row above are where a parse's time goes. | no | — |

### Handing a grammar on

grammar is for getting rules working quickly on messy text. Once yours
have settled, you might want to hand them on to another tool, as `To`
hands loose data on to typed Go. So far, only [`EBNF`](#rules-as-ebnf-ebnf)
does that, for people and tools that read the notation, and
[diagrams](#railroad-diagrams-diagramtext-and-diagramsvg), for people who don't.

The first row works for any grammar. The other three are steps towards
[Participle](https://github.com/alecthomas/participle), each building on
the one before. Participle can't do everything a Raku grammar can, so
rather than translate any grammar and mark what was lost, they define the
part that carries over first, as a phrasebook, then a Raku-like dialect
that accepts only that part, then a generator for it. The subset is
then decided before you write a rule, not discovered afterwards. Raku
already divides a grammar the way Participle needs: a `token`, which
never skips whitespace in the text, becomes part of Participle's lexer,
and a `rule`, where whitespace in the pattern matches whitespace in the
text, becomes one of its grammar rules, which skip whitespace between
tokens.

| Gap | When you'd need it | What it would take | Fixable | Effort |
|---|---|---|---|---|
| **`FromEBNF` reads only the W3C's EBNF.** ISO's, the RFCs' ABNF, and those of Go's specification and other parser generators each write the same few things their own way. | Starting from a specification that uses another, such as an RFC. | A reader for each. `fromebnf.go` keeps reading apart from writing, with a small tree between them that takes counts such as ABNF's `2*4`, so the writer stays as it is, and an option chooses the reader. ABNF's text ignores case, which the tree would need to say. It isn't planned: if it's taken up, it should be looked at as a whole first, and not one notation at a time. | yes | 1 each |
| **No phrasebook from Raku to Participle.** | Raku programmers curious about Participle, and anyone choosing between the two. It's also the specification for the dialect (next row). | A page like `scalar`'s Perl phrasebook: each construct in Raku grammar syntax, the same thing as Participle structs and tags, and what Participle can't do. That covers backreferences, lookbehind and frugal quantifiers, as Participle works on tokens rather than characters, and word lists' canonical values, as it captures only the text. Every row runs as a test, the Raku form through `grammar` and the Participle form through Participle, on the same inputs, so the page can't drift from either. There's a start: the guide has [pay](HOWTO.md#a-grammar-or-a-parser-generator) and a query language written both ways, as tested programs, but they compare whole grammars, not each construct. | yes | 2 |
| **No Participle dialect.** There's no way to write a Participle grammar in a Raku-like syntax. | Describing a Participle grammar the Raku way: readable rules, with Participle's typed output at the end. | A restricted mode of the Raku-syntax parser that accepts exactly what the phrasebook covers. Anything else fails when the grammar compiles, saying why, such as "backreferences need the text, and Participle works on tokens". A `token` becomes a lexer rule, so in the dialect it must be a regular pattern, with no calls to rules and no captures; a `rule` becomes a grammar rule, with whitespace skipped between tokens. The same grammar still runs in `grammar` itself, which the generator (next row) relies on. | yes | 2–3 |
| **No generator for Participle.** | Graduating a dialect grammar: when a typed syntax tree, structure checked when the code compiles, and Participle's error messages and ecosystem are worth more than Raku compatibility. | Generate Go source with `go generate`, as Participle's grammars are struct tags and must exist when the code compiles: structs with their tags, and a lexer from the tokens. Word lists become lexer tokens or literal alternatives, and their canonical values a generated lookup map. It's a starting point you own and edit, not one kept in step with the grammar. As the dialect has already refused what can't translate, the output is complete, with nothing to mark as missing. Prove it as the Raku tests prove `grammar`: run the grammar and the generated parser on the same inputs, and compare. | yes | 3 |

