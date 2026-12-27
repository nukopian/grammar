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
- [Differences from Raku](#differences-from-raku)
- [Testing against Raku](#testing-against-raku)
- [Gaps and possible additions](#gaps-and-possible-additions)

## What you might assume

Most people come to grammars knowing regular expressions, and a grammar
looks like one. It behaves like Raku's, which differs from a regex in ways
that catch nearly everyone once. Each row below behaves the same in
`grammar` and in Rakudo:

| You might expect | What happens | For what you expected |
|---|---|---|
| `token TOP { \d+ 5 }` matches "125", as a regex would | A `token` never backtracks: `\d+` takes "125", gives none of it back, and there's nothing left for `5`, so it doesn't match. That's what keeps tokens fast and predictable | Write a `regex`, which backtracks: `regex TOP { \d+ 5 }` matches "125". Or say exactly what you mean, as `\d ** 2 5` does |
| `a \| ab` tries `a` first, as in a regex | `\|` takes the alternative that matches the most text, so `a \| ab` matches "ab" | `\|\|` tries the alternatives in order and takes the first that matches. In a token it keeps it, so `token { a \|\| ab }` matches only the "a" of "ab" |
| A space in a pattern matches a space | In a `token` or a `regex`, spaces in the pattern mean nothing, so `token { a b }` matches "ab", not "a b". Rakudo warns about it | Use a `rule`, in which each space in the pattern matches any whitespace in the text (see [Spaces in rules](#spaces-in-rules)), or match it: `\s`, `' '` or `'a b'` |
| `Parse` finds the pattern in the text | `Parse` must match the whole text, as Raku's `.parse` does, and `Subparse` from its start: a `'£' \d+` grammar doesn't `Parse` "£45 pa" | `Find` and `FindAll` search the text, as a regex search does: `Find` finds "£45" in "Salary £45 pa" |
| A capture is one match | A capture that can match more than once, `<x>*`, `<x>+` or `<x>` written twice, is always an array, even of one match, or none. `<x>?` is one match, or missing | Read an array capture with `At("x").AV()`, or `To`, which fills a slice field from it |
| `<alias=name>` captures only as `alias` | It captures under both names, `alias` and `name` | `<alias=.name>` captures only as `alias` |
| `'e'` matches the e of "é" typed as e plus an accent | Text is read in NFC, so e followed by a combining accent becomes the one character é, which `'e'` doesn't match. `from` and `to` count characters of the text as read, not bytes | Write the accented letter: a grammar's literals are read in NFC too. See [Accented letters](#accented-letters-text-is-read-in-nfc) |
| A check that rejects "224 hours" rejects the figure | In a search, `Find` and `FindAll` try the next position, so a [code assertion](#code-assertions) rejecting 224 leaves them to find "24 hours" inside it | A left boundary: `<!after \d> \d+` can't start inside a number |
| `.` stops at the end of a line | `.` matches any character, a newline included | `\N` matches any character but a newline |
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
best.

In the tables, `x` and `y` stand for any piece. The guide's [Every piece
of the syntax in Go](HOWTO.md#every-piece-of-the-syntax-in-go) runs much
of this both ways.

#### Text and characters

The simplest pieces match text as it's written, or one character of a
kind. The guide's [Sets of characters](HOWTO.md#sets-of-characters)
finds prices with them.

| In Raku's syntax | In Go | Matches |
|---|---|---|
| `'£'`, `"a\tb"`, `abc` | `Lit("£")` | that text |
| `\-`, `\[` | `Lit("-")` | that punctuation character |
| `.` | `AnyChar` | any character, a new line included |
| `\d` `\w` `\s` | `Digit`, `Word`, `Space` | a digit, a word character (a letter, a digit or `_`) and whitespace, in any script |
| `\h` `\v` `\n` `\t` | `Class(…)` | a space or tab within a line, a character that ends a line or a page, a new line (`\n` only, where [Raku's takes more](#differences-from-raku)), and a tab |
| `\D` `\W` `\S` `\N` … | `Class(…)` | any character but one of those |
| `<[a..z 0..9 _]>` | `Class(func(rune) bool)` | one character from the set |
| `<-[aeiou]>` | `Class(…)` | one character that isn't in the set |
| `<[a..z] - [aeiou]>`, `<+alpha +[-]>` | `Class(…)` | one from a set less another, or from either of two; a built-in rule such as `alpha` can be one of them, though not a rule of your own |
| `<:Lu>`, `<:!Lu>` | `Class(…)` | a character with a Unicode property, or without it |

`Class` takes a Go function that says yes or no to a character, so
`Class(unicode.IsUpper)` matches a capital.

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
| `x \| y` | `Alt(x, y)` | whichever of the two matches more text, and the first if they match the same |
| `x \|\| y` | `First(x, y)` | x if it matches, and otherwise y |
| `x & y`, `x && y` | `Conj(x, y)` | both x and y, over the same text |
| `[ … ]` | nest the nodes | what's inside, as one piece |

Every branch of a conjunction starts at the same place and must end at
the same place. So `@titles & [ <:Lu> \S* ]+ % ' '` is a phrase from a
list that's also written in title case. In a `regex`, the branches
backtrack until they agree: `[ \w+ && ab ] c` matches "abc", as `\w+`
gives back the "c". In a `token`, each keeps its first match, so the same
pattern matches nothing. Every branch's captures are kept.

A branch that matches no text, such as a lookahead, can never agree with
one that matches some, so `<w> & <!stop>` never matches. To match a word
that isn't a stopword, look ahead first: `<!stop> <w>`.

`&` binds more tightly than `|`, and `&&` than `||`: `a | b & c` is
`a | [ b & c ]`. Raku may try the branches of `&` in any order, and `&&`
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
| `x ** 3` | `Repeat(x, 3, 3)` | exactly three |
| `x ** 2..5` | `Repeat(x, 2, 5)` | from two to five |
| `x ** 2..*` | `Repeat(x, 2, -1)` | two or more |
| `x+ % ','` | `Plus(x).Sep(Lit(","))` | x, with a comma between each and the next |
| `x+ %% ','` | `Plus(x).SepTrailing(Lit(","))` | the same, and a comma at the end if there is one |
| `x*?`, `x+?` | `Star(x).Frugal()` | as few as will do |
| `x+:`, `x:` | `Ratchet(Plus(x), true)` | the same as without the `:`, but never giving any back |

`:` matters only in a `regex`, as a token never gives anything back:
`[ a | ab ]: b` can't match "ab", since `[ a | ab ]` takes both letters
and keeps them.

#### Places in the text

Some pieces match a place rather than any text. An anchor matches the
start or end of something. A lookaround checks what's on one side of
where the match has got to, and leaves it unmatched. The guide's [Words
and lines](HOWTO.md#words-and-lines) and [Looking ahead and
behind](HOWTO.md#looking-ahead-and-behind) use both.

| In Raku's syntax | In Go | Matches at |
|---|---|---|
| `^` `$` | `Start`, `End` | the start and the end of the text |
| `^^` `$$` | `LineStart`, `LineEnd` | the start and the end of a line |
| `<<` `>>` | `WordStart`, `WordEnd` | the start and the end of a word |
| `<?before x>`, `<!before x>` | `Before(x)`, `NotBefore(x)` | a place with x after it, or without |
| `<?after x>`, `<!after x>` | `After(x)`, `NotAfter(x)` | a place with x before it, or without |
| `<?name>`, `<!name>` | `Before(Silent("name"))`, `NotBefore(Silent("name"))` | a place where the rule `name` would match, or wouldn't |
| `<?>`, `<!>` | | any place, and no place: `$<none>=[ <?> ]` is an empty capture |

#### Case, backtracking and spaces

A modifier changes how the rest of its group, or its rule, matches. The
guide's [Spaces that matter](HOWTO.md#spaces-that-matter) uses `:i` and
`:s`, and [Giving back: tokens and
regexes](HOWTO.md#giving-back-tokens-and-regexes) uses `:r`.

| In Raku's syntax | In Go | From there on |
|---|---|---|
| `:i` | `IgnoreCase(x)` | case is ignored |
| `:r`, `:!r` | `Ratchet(x, true)`, `Ratchet(x, false)` | nothing is given back, as in a token, or things are, as in a regex |
| `:s`, `:!s` | `Silent("ws")` where the spaces go | spaces match spaces in the text, as in a `rule`, or don't |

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
| `@name` | `Words(list)` | the longest phrase in a [word list](#word-lists) |
| `<@name>` | | the longest match of any pattern in a [pattern list](#pattern-lists) |
| | `Re(pattern)` | a regex in Perl's syntax, as one piece |
| `<?{ name($/) }>`, `<!{ name($/) }>` | `Assert(name, fn, reads...)`, `AssertNot(name, fn, reads...)` | no text, going on only if a Go function says yes, or no; see [Code assertions](#code-assertions) |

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
count is exactly as in Raku:

| In a `rule` | Means |
|---|---|
| `a b` | `a <.ws> b`: a space after something counts |
| `rule x { a }`, `[ a`, `\| a` | nothing: a space at the start of a rule, a group or an alternative doesn't count |
| `a }`, `a ]` | `a <.ws>`: a space at the end does, so a rule takes the spaces after it |
| `a+ b` | `a+ <.ws> b` |
| `a + b` | `[ a <.ws> ]+ <.ws> b`: a space before a quantifier is repeated with what's before it |
| `<skill>+ % ','` | the space after a separator is part of it, so "x, y" matches and "x , y" doesn't; write `<skill> + % ','` for both |
| `'a b'` | "a b", with exactly one space, as quoted text is matched as it's written |
| `^ a` | `^ <.ws> a`, so the text may start with spaces |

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
| `$<k>=( … )` | `Named("k", Capture(x))` | `k`, with the captures inside it |

A capture can be matched again: `$<k>`, or `Backref("k")`, matches the
text `k` last matched, exactly, and `$0`, or `Backref("0")`, that of the
first `( … )`. So `$<q>=<['"]> \w+ $<q>` closes a quotation with the mark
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
| `$<k>=( … )*`, `$<k>=<name>+`, `$<k>=@list ** 2` | A list of `k`, one for each match, as the quantifier repeats the capture. In Go, that's `Star(Named("k", Capture(x)))` and the like. |
| `$<k>=( … )?`, `$<k>=<name>?` | One `k`, or none. |

The guide's [A capture that's always
there](HOWTO.md#a-capture-thats-always-there) uses the first.

**Rules that are already there.** Every grammar has Raku's built-in
rules: `<ws>`, `<alpha>` (a letter or `_`), `<digit>`, `<alnum>`,
`<upper>`, `<lower>`, `<space>` and `<punct>`.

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
search with a check like this one took 1.85 ms building every capture,
and 1.44 ms naming two; [Engineering](#engineering) has more. A grammar
with no assertions pays nothing for them, but for lookbehinds, which can
be about 1% slower.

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
failure reports, which show the assertion as `<?{ name($/) }>`.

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

A list matches the longest of its phrases that the text has at that
point, and keeps it: it never gives part of it back, even in a `regex`.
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
`\s*`, nor a second list:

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
| `WholeWords()` | Matches a phrase only where it isn't part of a longer word, so "lead" doesn't match "leadership". |
| `ExactAcronyms()` | Keeps acronyms in capitals where case is otherwise ignored, so "IT" doesn't match "it". |
| `MapOnly()` | Doesn't make the values on the right of `=>` phrases. See [Adding phrases](#adding-phrases). |

Here's what each changes, on a list that already ignores case:

<!-- recipe: ExampleListOption_effects -->
```go
for _, row := range []struct {
	name, phrase, text string
	option             grammar.ListOption
}{
	{"LooseSpacing", "front-end", "front – end", grammar.LooseSpacing()},
	{"JoinedSpacing", "front-end", "Frontend", grammar.JoinedSpacing()},
	{"Plurals", "secretary", "Secretaries", grammar.Plurals()},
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
WholeWords    "lead"      in "leadership"   true  false
ExactAcronyms "IT"        in "make it work" true  false
```

<details>
<summary>The whole program</summary>

```go
package main

import (
	"fmt"

	"github.com/nukopian/grammar"
)

// What each option changes: whether a list of one phrase, which already
// ignores case, finds a match in a text without the option and with it.
func main() {
	for _, row := range []struct {
		name, phrase, text string
		option             grammar.ListOption
	}{
		{"LooseSpacing", "front-end", "front – end", grammar.LooseSpacing()},
		{"JoinedSpacing", "front-end", "Frontend", grammar.JoinedSpacing()},
		{"Plurals", "secretary", "Secretaries", grammar.Plurals()},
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
sentence took 1.86 µs with the option, and 1.67 µs without
(`BenchmarkListJoined` and `BenchmarkListExact`, 2026-12-27).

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
"people", as synonyms. Other forms of a word, such as "visiting" for
"visit", aren't made.

A phrase you add always beats a plural made from another, whichever came
first. With "new" and "news" both in a list, "news" means news. The
options combine too: with `JoinedSpacing` as well, "front end developer"
matches "frontend developers".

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
`Canonical("PMs")` is what "PM" means. The others show only what you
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
it's slow. Any change to a list has every grammar work out again where
its matches can start and what they need. That took about 30 µs for a
small grammar, against 2 µs for the search itself
([record](changes/2026-0023-rejecting-a-text-that-cant-hold-a-match.md)).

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
in the list of any that match as much. Then it keeps it, as in Raku: if
what follows fails, no other pattern is tried, even in a `regex`.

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

**Which variant matches.** A call to `<period>` tries every variant that
the grammar has, from its own rules, its parents' and its roles', and
takes the one that matches the most text, or the first declared of any
that match as much. Then it keeps it, as in Raku: if what follows fails,
no other is tried, even in a `regex`.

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
match has that turned off, with scalar's `Autovivify(false)`. You can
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

Checking whether text is in NFC takes about 1.2 ns a byte
(`BenchmarkNFC`), and plain English skips it, along with `£` and the
accented letters of Western Europe.

## Parsing

A compiled grammar runs over text with these: `Parse` and `Subparse`
match from the start of the text, `Find`, `FindAll` and `Split` search
it, and `ParseErr` and `SubparseErr` say why a parse failed.

| Method | Does |
|---|---|
| `g.Parse(text)` | match all of text, as Raku's `.parse` |
| `g.Subparse(text)` | match from the start of text, not necessarily to the end |
| `g.Find(text)` | the first match anywhere in text |
| `g.FindAll(text)` | every match in text, left to right, not overlapping unless given `Overlap()` or `Outermost()` |
| `g.Split(text)` | the text between matches, with each match's text in place, as Raku's `split` with `:v` does |
| `g.ParseErr(text)`, `g.SubparseErr(text)` | as `Parse` and `Subparse`, with a `*ParseError` saying why when the text doesn't match |

Each returns undef (or an empty array) when nothing matches. The undef is
read-only, so reading through it leaves it undef (see
[When text doesn't match](#when-text-doesnt-match)).
Each takes
options: `grammar.Rule("name")` to start somewhere other than `TOP`,
`grammar.Pos(n)` to start n characters in, `grammar.Actions(a)`, and
for `FindAll`, `grammar.Overlap()` and `grammar.Outermost()`.

**Starting part-way in.** `Pos(n)` is Raku's `:pos`: `Parse` and
`Subparse` match from there (`Parse` still to the end), and `Find`,
`FindAll` and `Split` search from there. Unlike matching a slice of the
text, what's before is still there: a lookbehind sees it, and `<<` won't
match in the middle of a word. The match's positions are the whole
text's. [job-meta](https://github.com/nukopian/job-meta)'s occupation
coder uses it to try a word list at each word of a job title.

**Overlapping matches.** `FindAll` goes on from the end of each match,
so a match that starts inside another is never found: in "In this role
you will need", a list with "in this role you will" and "you will need"
gives only the first. `Overlap()` is Raku's `:ov` (`:overlap`): a match
from each position where one starts, each the match `Find` would find
there, so at most one per position. For a word list, that's every phrase
in the text, except a shorter phrase starting where a longer one does,
as a list is one atom. That's for classifying text by the phrases in
it, where each one counts.

The guide's [Overlapping matches](HOWTO.md#overlapping-matches) shows
both options.

A phrase wholly inside a longer one is found too, as it starts at a
position of its own: with "role" in the list as well, it's found from 8,
inside "In this role you will". That may not be what you want: tried on
jdc-lab's section headings, "profile" inside "Company Profile" outvoted
"company profile". `Outermost()` keeps only the matches that aren't
inside another: "you will need", which reaches past the end of "in this
role you will", stays, but "role" and "profile" go. It implies
`Overlap()`, so it's the one option to give. An empty match at another's
end is inside it. Raku has no such adverb; it's written in Raku as
`:ov`, then a `grep` dropping each match whose `.from` and `.to` lie
within a longer one's.

The other methods ignore it: Raku's `.parse`, `.subparse` and `.split`
take no `:ov`, and `Find`'s first match is the same either way. Raku's
`:ex` (`:exhaustive`), every way of matching at each position, isn't
here; see [the gaps](#missing-raku-features).

### Into Go structs: `To`, `ToAll` and `Values`

`grammar.To[T](m)` fills a struct from a match.

The guide's [Plain data, and structs](HOWTO.md#plain-data-and-structs)
fills one from a job title.

It reduces the match with `grammar.Values`, which turns each match, at
every level, into:

1. its `made` value, if an action made one (a word list's rule makes its
   canonical value);
2. otherwise, if it has captures, a hash of them, each reduced the same way;
3. otherwise its text.

Then `scalar.To` fills the struct, matching capture names to field names
ignoring case, as `encoding/json` does. Use a json tag for a name that
can't match a field, such as a positional capture (`json:"0"`) or a rule
called `pay-range`. A capture that didn't match leaves its field at its
zero value. When the text didn't match at all, `To` returns
`grammar.ErrNoMatch`, so a failed parse isn't mistaken for an empty struct.

So the usual pattern is: let the grammar's capture names be your field
names, give an action only to rules whose value isn't their text (a number,
say), and call `To`. `Values` on its own gives the reduced match as
`scalar` data, for reading with `At`.

`grammar.ToAll[T](matches)` is `To` for `FindAll`: it reduces each match
the same way and gives a `[]T`, in the order found. A word list's
canonical values come back as Go strings, with no scalar in sight.

The guide's [Every match into a
slice](HOWTO.md#every-match-into-a-slice) fills structs, and its [Job
titles](HOWTO.md#job-titles) strings.

Finding nothing gives an empty slice, not `ErrNoMatch`, as no match is
an answer for a search. An error names the match by its index, such as
`[1]`. Raku's nearest is `@matches».made`.

### Actions

`grammar.Actions(a)` calls a's method for each rule that matched, named
after the rule: `amount` calls `Amount`, and `pay-range` or `pay_range`
calls `PayRange`. The method takes the match and returns its made value.

The method's type is `func(m *scalar.SV) any`, and the guide's [Actions
as methods](HOWTO.md#actions-as-methods) has some.

Inside an action, `m.At("~")` is the text the rule matched, and
`m.At("num.~")` the text of its `<num>`; `m.At("num.made")` is what `<num>`'s
own action returned.

A `map[string]func(*scalar.SV) any`, keyed by rule name, works too. Actions
run innermost first, so a rule's action can read the made values of the
rules it called. Rules without an action are left alone.

Actions run when the match is built, once the parse is over, except for
the matches a [code assertion](#code-assertions) reads, whose actions run
when it reads them, so that it sees their made values. Either way, each
match's action runs once.

### Speed

`Find` and `FindAll` work out, from the grammar, every character a match
could start with, and skip positions where none does. A pay grammar can
only start at a `£`, so a search for pay in a 4 KB posting skips almost
everything, and takes about 28 µs (`BenchmarkFindAll`); trying the grammar
at every position took 1.6 ms. The characters are kept as a table of the
ASCII ones as well, worked out once, so most positions are a lookup
(`startsTable`; `TestStartsTableChangesNothing` checks the table says
what the starts do). The starts are worked out once for each rule searched
for, and kept until a grammar changes, so a program that searches one
grammar for several rules in turn, with `Rule`, works each rule's out
once. Until 2026-11-03 only the last rule's were kept, and searching
each line of a rota for four rules in turn (`BenchmarkFindRules`) took
737 µs; it took 335 µs, with 42% fewer allocations, and with needs
(below), 310 µs. A grammar of
common words, which can start almost anywhere, gains less: about twice as fast. A grammar that starts
with `Re` asks regexp2 where the pattern next matches, and skips every
position before it: searching that posting for `Re(£\d[\d,]*(?:k\b)?)`
takes about 40 µs (`BenchmarkFindRe`), where trying it at every position
took 440 µs. Where the start can't be worked out, as for a grammar that
can match empty text, or an `Re` pattern that can, or that uses `\G`,
nothing is skipped. The results are the same either way:
`TestStartsChangeNothing` checks that on every Raku case, and
`TestReStartsChangeNothing` on grammars starting with `Re`.

Skipping starts can't help a grammar that can start almost anywhere,
such as pay with an optional currency sign and a space before the
figure, which can start at every space. So `Find`, `FindAll` and `Split`
also work out a set of characters every match holds at least one of, its
needs: a digit, for that pay grammar. A sequence needs what its rarest
item needs, guessed by how many ASCII characters each set holds; an
alternation needs what all its branches do together; a repeat that may
match nothing, a lookaround, a backreference, a regex terminal (`Re`) and
a code assertion need nothing. No match can start after the last needed
character in the text, so no position after it is tried, and a text
with none is rejected without trying the grammar at all. `Find` and
`FindAll` check an ASCII text as it is, before reading it into runes in
NFC, and any other text after, as NFC can compose a needed character from
others. A 100-character line of prose with no digit costs about 0.34 µs,
where it cost 2.6 µs; searching each line of a posting for pay
(`BenchmarkFindProse`) is 38% faster, most of what's left being the
lines that hold pay, and searching a rota's lines for clock times
(`BenchmarkFindRules`) 7%. jdc-lab searches each line of 2,000 ads for facts,
and checks by hand first for a digit, before its pay, hours, postcode
and figure grammars: with needs, those checks still save 2% of its time
(466 against 477 ms) and 17% of its allocations (1.92 against 2.30
million, 2026-11-09), as a rejected search still allocates (see
[the gaps](#gaps-and-possible-additions)). The needs
are kept with the starts, and the results are the same either way
(`skipNeeds`): `TestNeedsChangeNothing` checks every search, and
`FindErr`'s report, on every Raku case, each also with its digits, its
letters, its punctuation or its spaces taken out.

A word list's needs of characters are weak, the first letters of its
phrases, in every case under `FoldCase`, which most lines of prose
hold. So `Find` and `FindAll` also work out phrase needs: strings every
match holds one of. A literal needs itself; a word list, for each of
its phrases, plurals included, the phrase's longest word, which every
way of writing it holds, however its spacing is written; a sequence
needs its best item's, guessed by its shortest string; an alternation
and a pattern list all their branches'. A text that holds a needed
character is checked for them too, in one pass, before it's read into
runes; as only ASCII text is answered for, a phrase with a character
that isn't ASCII adds nothing, and a literal that isn't, under `:i`,
needs nothing, as `ſ` matches "s". A rule with more than 512 phrase
needs, as a list of that many phrases each with a word of its own has,
has none, as checking a text for so many isn't worth it. Searching lines of prose for a list
of phrases and a pattern list, most lines holding neither
(`BenchmarkFindPhrases`), takes 84% less time, with 70% fewer
allocations, and jdc-lab's sieve, which asks each line about its cues
so, 22% less, where 98% of those searches found nothing
([roadmap 2026-0026's record](changes/2026-0026-phrase-needs.md)).
`TestPhrasesChangeNothing` checks lists with each option that changes
how a phrase is written, and `TestNeedsChangeNothing`, which turns both
kinds of needs off, every Raku case (`skipPhrases` turns off these
alone).

An alternation, `|`, skips the same way: a branch that can't start with
the next character isn't tried. For `token TOP { <pay> | <hours> |
<pattern> }`, most positions rule out two of the three. Each branch's
starts are worked out as the grammar's are, once for the alternation, and
kept, so this took searching each line of a posting for facts
(`BenchmarkFindLines`) 27% faster, and a pay parse 8%. A skipped branch
takes no steps, so a call can count fewer against `StepLimit` than with
skipping off (`skipBranches`); `TestBranchSkipsChangeNothing` checks
that every result and failure report is the same either way, and that
the steps are never more.

A grammar whose every match starts with `^`, as one reading a line's
opening past any bullet does, can start with almost any character, so
its starts skip little. `Find`, `FindAll` and `Split` work out, with the
starts, whether every match starts with `^`, and if so try only the
start of the text: searching lines of prose for such a grammar
(`BenchmarkFindAnchored`) takes 27% less time. `^^` isn't worked out, as
trying only the start of each line cost searches that skip most
positions 5%, wherever the check was made ([roadmap 2026-0032's
record](changes/2026-0032-anchored-search.md)).
`TestAnchorsChangeNothing` checks that the results are the same either
way.

A lookbehind, `<?after …>`, matches its pattern ending where it is, so it
tries starts before that, latest first. It narrows them the same way:
only as far back as its pattern can reach, when that's bounded (`'£'`,
`\d ** 1..3`, a rule that matches a fixed length, a word list without
`LooseSpacing`, as far as its longest phrase), and only where its
pattern can start (`<[.!?:]> \s+` only at punctuation). Before, it tried
every start back to the beginning of the text, so `FindAll` took time in
proportion to the square of the text's length. On a 4 KB text
(`BenchmarkLookbehind`), `<?after '£'> \d+` went from 137 ms to under
1 ms, and the sections grammar's `<?after <[.!?:]> \s+> What` from
425 ms to 40 ms. Unbounded patterns still try every start they could
begin at, so they stay slower: `<!after @hedges \s*>`, unbounded, took
job-meta's hours package past `StepLimit` on a 37 KB text; with
`\s ** 0..3` it takes 66 ms. `TestLookbehindChangesNothing` and `FuzzMatch` check that
the narrowing changes no results.

The matcher has fast paths, which skip machinery that can't change the
result. Inside a token, committing to an atom that can match only one
way, a literal, a class, an anchor, a regex or a backreference, needs no
closure to catch its first match, so the atom is matched directly; and a
greedy repeat of a class or a literal, such as `\d+` or `\s*`, takes as
many as it can and never gives one back, so it runs as a plain loop
rather than through closures and recursion. Together they took a pay
parse from 12.5 µs to 9.3 µs, and a third of its allocations
(`BenchmarkParse`), and `FindAll` on a posting 8%. Two more (2026-10-31)
cut what the matcher allocates. Committing to a rule's body or a branch's
first match keeps the result in a slot on the match's state, reused from
one call to the next, instead of a new closure each time; and a sequence
steps over a run of literals, classes and anchors in a loop. Together
they took a pay parse from 10.5 µs to 8.3 µs, and searching each line of
a posting for facts, as jdc-lab does (`BenchmarkFindLines`), from
1.87 ms to 1.13 ms, with two thirds fewer allocations. The loops take the
same steps and reach the same depths as before, so `StepLimit` and
`DepthLimit` are reached at the same point. All sit behind a switch,
`fastPaths`:
`TestFastPathsChangeNothing` compares every result, failure report and
step count with them on and off, over every Raku case,
`TestFastPathsKeepLimits` does the same under tight limits, and
`FuzzMatch` checks them too.

A third round (2026-11-02) took a pay parse from 8.4 µs to 5.5 µs, with
44% fewer allocations, and `BenchmarkFindLines` from 1.14 ms to
0.39 ms, with 84% fewer; jdc-lab's own searches of postings took half
the time they did. Inside a token, a sequence steps over anything it
commits to in its loop, rules and groups as well as atoms, and a greedy
repeat of anything that commits, such as `[ ',' \d ** 3 ]*`, runs as a
loop. Outside a token, a greedy repeat of a class or a literal, such as
`\s+` in a `regex`, takes as many as it can in a loop, then gives them
back one at a time, longest first, without matching any again: that
took the sections grammar's `<?after <[.!?:]> \s+> What` from 37 ms to
14 ms. A capture and its match are one allocation. And a search keeps
its state for the grammar's next, in a `sync.Pool`, with the slots and
the rules it has looked up, each by a number its name is given, rather
than through the grammar and its parents at every call; so searching
many short texts, as jdc-lab does line by line, sets them up once. These
are behind `fastPaths` too, and take the same steps;
`TestStatesShared` searches one grammar from several goroutines at once,
some stopped by `StepLimit`, and CI runs it with the race detector.
[Roadmap 2026-0025's record](changes/2026-0025-a-faster-matcher.md) has
each change's numbers, and what was tried and reverted. scalar v0.6.4 then
made a match's hash values in one allocation, which took a pay parse
to 5.0 µs, with 86 allocations rather than 126.

Against Participle, a parser generator, on the same job: pay parsed
into a struct, through actions and `To`, and found in a long posting.
The guide's [A grammar or a parser generator?](HOWTO.md#a-grammar-or-a-parser-generator)
has the program, and its folder, `testdata/howto/participle`, the
benchmarks beside it. On an Apple M2, with Go 1.26 and Participle
v2.1.4, six runs each (2026-12-13): parsing "£45k – £55,000 per annum"
took 12.3 µs with grammar and 5.5 µs with Participle, with 267
allocations against 91; finding the pay at the end of a 4 KB posting
took 30.3 µs against 11.3 µs. That's about two and a half times as
fast, on both. Most of grammar's extra time is building the match as
scalar data, which a bare match (`BenchmarkParse`, 5.0 µs) leaves out,
and then reading it into a struct. Participle's search is the program's
own, trying only at each `£`; giving the parser 100 bytes after each,
rather than the rest of the posting, made no difference.

## Errors

### When text doesn't match

`Parse` returns undef when text doesn't match, as do `Subparse` and
`Find`. Reading through it gives undef, so
`Pay.Parse("negotiable").At("min.~").Or("none")` gives "none", and the
result stays undef, as it does in Raku:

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

That's because the undef is locked with scalar's `Lock`. Any other undef
in scalar would autovivify into a hash when read through, as in Perl, and
`Defined()` would then report a match. Writing into it panics
(`scalar: Not a HASH reference`); there's nothing to write to.

`ParseErr` returns the same, plus an error saying where the grammar got
furthest and what it expected there.

For "£45k - 55,000" and the guide's pay grammar, that's `line 1, column
8: expected <money>, found "55,000"`; [Where it
failed](HOWTO.md#where-it-failed) shows more.

That point is usually where the mistake is, as everything before it
matched something. A bare word in a rule is matched as one literal, so a
misspelt word is reported whole: `expected 'annum', 'year', 'hour' or
'day'`. What's expected is written as the grammar writes it: a
rule that couldn't start there by name (`<money>`), and otherwise the
pieces that could have come next (`'k'`, `\d`, `<[a..z]>`, `@units`, `end
of text`). A few failures are left out as no news: those inside
lookarounds and `<ws>`, and a class repeat such as `\s*` stopping, as it's
free to.

A closing bracket written with goal matching, `'(' ~ ')' <qualifiers>`,
is reported with the bracket it was for, and where that was: a title
such as "Senior Engineer (Remote, FTC" fails with `expected ', ' or ')'
to close '(' from line 1, column 17`, which points at the cause, not just
the end of the text. Goal matching is otherwise just `'(' <qualifiers>
')'`: as in Raku, a missing closer fails like anything else, so another
branch can still match. In a `rule`, each part keeps the space written
after it, so `rule TOP { '(' ~ ')' <w> }` matches "( ab )".

The error is a `*ParseError`, whose fields (`Line`, `Column`, `Offset`,
`Expected`, `Found`, and `From`, where the parse started) give the same
facts for a program to use: logging
which rule postings fail at, for instance, to see what a grammar is
missing. Working the report out costs a little, so `Parse` doesn't; use
`ParseErr` when you want to know why.

### Why nothing was found: `FindErr` and `FindAllErr`

`FindErr` is `Find`, and `FindAllErr` is `FindAll`, with a `*ParseError`
when nothing at all is found: the question with a posting is usually why
pay wasn't found anywhere in it, not why one string didn't parse. Raku
has nothing like them.

The guide's [When a search finds
nothing](HOWTO.md#when-a-search-finds-nothing) shows both.

A search tries the grammar at each position in turn, and the report is
`ParseErr`'s for one of those attempts: the one that got furthest past
where it started, the earlier of any that got equally far. `From` is
where it started, which the message gives after the rest. Two things
that might seem simpler would mislead:

- **The furthest place in the text,** as `ParseErr` reports, would
  favour attempts that started late. In "£45 - x, £46 - y", the attempt
  at "£46" stops further on in the text, but the one at "£45" got as
  far, and is reported, as the first.
- **Every attempt's failures together** would merge attempts that happen
  to stop at the same place: one expecting `<period>` after
  "£45k - £55k", another expecting `<sep>` after "£55k", into
  `expected <period> or <sep>`.

Most positions fail at once, on the grammar's first character, and,
having got nowhere, they're never reported over one that got somewhere.
Where no position could start a match at all, such as "Salary:
competitive" for `Pay`, the report is from an attempt at the first
position (or `Pos`): `expected <money>`. The report tries the positions
a text's [needs](#speed) rule out too, so a text rejected by them still
gets the report from the attempt that got furthest.

Both take the options `Find` and `FindAll` do, and return the same
matches. Running out of steps or depth is an error, as from `ParseErr`.
The report costs a second search, with failures tracked, so it's made
only when nothing was found, and costs nothing when something is; `Find`
and `FindAll` never make it. A `Trace` shows the first search only.

### Watching a parse: `Trace`

`ParseErr` says where a parse got furthest. To see how it got there,
`Trace(w)` writes each rule to `w` as it's entered, indented by depth,
then `* MATCH` and the text it matched, or `* FAIL`, in the style of
Raku's `Grammar::Tracer`.

The guide's [Watching a parse](HOWTO.md#watching-a-parse) shows a trace.

A rule's result is printed at its caller's depth, so the rules it
called sit between its name and its result. Every way of matching takes it:
`Parse`, `Subparse`, `ParseErr`, `SubparseErr`, and `Find`, `FindAll`
and `Split`, which trace each position they try, leaving out those
where no match can start. As in `Grammar::Tracer`:

- **Each call is traced once.** When matching backtracks into a rule
  that has matched, to try another way, nothing more is printed for it.
  The rules it calls as it tries again are traced beside it, at its own
  depth, and the rules after it are traced again as they're retried.
- **The last line is TOP's,** which can be `* MATCH` though `Parse`
  fails: TOP matched, but not to the end of the text.
- **Built-in rules aren't traced,** such as `<ws>`, which every `rule`
  calls between its parts, and `<alpha>`, unless the grammar defines its
  own. Word lists, pattern lists and `Re` aren't rules, so they aren't
  traced either. Rules called in lookarounds are.
- **The text is cut** to 60 characters, less three for each level of
  depth, and quoted as Raku quotes a string, so a tab is `\t` and a
  control character `\x[1B]`. Past 20 levels there's no room for it.

It shows what `grammar` does, which isn't always what Raku's tracer
shows (see [Differences from Raku](#differences-from-raku)): `|` and a
proto try every branch to find the longest, so each is traced, and in
a `regex` the winner is matched, and traced, again.

Tracing changes no result, which `FuzzMatch` checks, and each rule it
opens is closed, once. A match that runs past `StepLimit` or
`DepthLimit` while traced stops with the rule it was in still open, at
the end of the trace, and the error names it, as `ParseErr`'s does (see
[Runaway matches](#runaway-matches)). Without it, it costs a check per rule call, too
little to measure (see the [record](changes/2026-0001-a-trace-of-a-parse.md)).
With it, a parse is much slower, so it's for debugging, not for
production. What `w` returns is ignored, so a failing writer doesn't
stop the parse.

### Runaway matches

A `regex` rule backtracks, so a badly written one can take a very long time
on a text it nearly matches. `regex TOP { [ a+ ]+ $ }` tries every way of
sharing the a's out between the repeats before giving up, so each extra
`a` doubles the time: 30 of them, then a `b`, would take minutes. To stop
one odd posting from hanging a whole run, every call counts the matcher's
steps (a repeat taking an item, an alternation, a rule call, a lookbehind
trying a start), and gives up past `grammar.StepLimit`: 10 million by
default, about a second. `Find`, `FindAll` and `Split` count across every
position they try, so the limit is for the whole call. Only what's tried
counts: positions a search skips, a text rejected by its needs, and
alternation branches that can't start with the next character, take no
steps (see [Speed](#speed)).

Past the limit, `Parse`, `Subparse`, `Find`, `FindAll` and `Split` panic
with a `*StepLimitError`, as a `scalar` regex panics past
`scalar.RegexTimeout`; `ParseErr` and `SubparseErr` return it as their
error. A program reading texts it can't trust can recover it and go on to
the next text, as the guide's [Runaway
matches](HOWTO.md#runaway-matches) does. Steps are counted rather
than timed, so a text that runs out runs out every time, on any machine.

A word list with `JoinedSpacing` counts too: its search for a joined
spelling counts a step for each place it tries, as a phrase with a long
run of spacing (a few thousand tabs, which the fuzzer found) can take
seconds otherwise.

The job-posting grammars in this repository take at most a few hundred
thousand steps a call; counting costs nothing measurable
(`BenchmarkFindAll`). Set `StepLimit` at startup, before matching; zero
or less means no limit.

A match can also go too deep. Matching recurses as it goes, a level or so
for each item matched, so a long enough match runs out of stack, such as
`a*` over a million a's, or `'' ** 2111111`, which the fuzzer found. Go
ends the program when a goroutine's stack passes its limit (1 GB on
64-bit systems), and nothing can recover from that. So every call also
counts how deep it is, and past `grammar.DepthLimit` it panics with a
`*DepthLimitError`, which can be recovered, and which `ParseErr` and
`SubparseErr` return, as for `StepLimit`.

From `ParseErr` and `SubparseErr`, both errors also say where: the rule
that was matching when the limit was reached, and the line and column
where that rule's match started, as in "gave up after 100000 steps, in
amount from line 1, column 9". For a proto, it's the variant, such as
`amount:sym<range>`. That's the rule to look at first, though the steps
may have been spent anywhere since the match began. The other calls
say where too while they're traced with `Trace`, from the trace's own
stack of rules, which leaves out built-in rules such as `<ws>`. Untraced,
they leave `Rule` empty and the place 0, as knowing it costs every match
a little; when one stops at a limit, run the same text through
`ParseErr`, or with `Trace`, to see where.

The default, 250,000 levels, comes from measuring how much stack a level
takes, by running grammars of different shapes until they ran out:

| Shape | Stack a level |
|---|---|
| `token TOP { a* }`, and `'' ** n` | 572 bytes |
| `token TOP { a <TOP>? }` (a rule calling itself) | 685 bytes |
| `regex TOP { [ <x> [ <y> \| <z> ] <.ws> ]* }` | 633 bytes |
| `regex TOP { [ ( ( ( ( 'a' ) ) ) ) ]* }` (nested captures) | 585 bytes |
| `regex TOP { [ 'a' 'b' 'c' 'd' 'e' 'f' 'g' 'h' ]* }` | 1,047 bytes |

Every node that recurses into another counts a level, so no shape can
take much more than the largest of these, and 250,000 levels stay within
a quarter of the stack. That still lets `.*` match about 125,000
characters; the longest paragraph `grammarsections` sees is about 2,000.
A program that raises Go's limit with `debug.SetMaxStack` can raise
`DepthLimit` in proportion. Counting costs nothing measurable either.

### Mistakes in grammars

`Compile` returns an error for bad syntax, with the line and column,
including a rule or declaration that doesn't end its line (see
[Rules](#rules)), for a
call to a rule that doesn't exist, for a name it can't find (a grammar or
role after `is` or `does`, or a word list after `@`), and for a
left-recursive rule: one that can call itself again before matching any
text, such as `token list { <list>? ',' <item> }`, which would recurse for
ever. Write such rules with a quantifier instead: `token list { <item>+ %
',' }`. A call after a `Re` that can match no text counts too, as with
`Re("(?=x)")` or ``Re(`\b`)``, though neither matches an empty string on
its own: `Check` asks whether the regex could match empty text anywhere,
by leaving its assertions out. As in Raku, a quantifier on an anchor,
`<?>`, `<!>` or a code assertion is an error, as each matches no text:
`^*`, `<?>?` and `<?{ name($/) }>+` don't compile. `MustCompile` panics
where `Compile` returns an error; use it
for grammars in package-level variables, so a bad one fails as the program
starts. Grammars built in Go are checked when they're first used, and
panic, as a bad regex does in `scalar`.

## Differences from Raku

Where `grammar` behaves differently from Rakudo, on purpose or not yet,
with when each matters. *Fixable* and *Effort* are as in the
[gaps](#gaps-and-possible-additions). Each row has a case in
`rakuDifferences`, in [differences_raku_test.go](../differences_raku_test.go),
which `TestDifferencesFromRaku` runs in both, checking that each still
does what the row says, or which says why it can't be run in Raku.

| Difference | When it matters | What it would take | Fixable | Effort |
|---|---|---|---|---|
| **A grammar that calls a rule it doesn't have is an error,** even if an extension would supply it. Raku allows it, and fails only if the rule is called. | Only for grammars meant to be completed by extensions: write those as roles, which may call rules they don't have. | — | by design | — |
| **`<p:sym<x>>` is an error.** Raku reads it as a call to the proto `<p>`, ignoring the `:sym<x>`, which is never what it looks like. | Only when calling one variant directly: give its rules a name of their own instead. | — | by design | — |
| **A pattern list's bad pattern is an error when the list is made.** Raku fails only when it comes to match it. | Never for patterns that compile. | — | by design | — |
| **An unknown Unicode property is an error.** Raku's `<:Bogus>` matches nothing, silently. | Never for a property that exists. A misspelt one fails when the grammar compiles, rather than making a rule that can never match. | — | by design | — |
| **`Caps` puts captures at the same place in name order.** Raku's `.caps` leaves them in hash order, which changes from run to run. | Never for captures at different places. An alias and its rule's name, or two empty captures at one spot, come in a fixed order here and a varying one in Raku. | — | by design | — |
| **`\|`, and a call to a proto, pick the branch whose first match is longest,** and of equal ones, the first. Raku picks by the longest declarative prefix, roughly the part of each branch before anything that could backtrack. | Rarely: they agree on ordinary alternations of words and phrases. They can differ when branches share a start and something after it decides. | True longest-token matching (above). | yes | 5 |
| **Actions run after the whole match succeeds,** innermost first, but for the matches a code assertion reads, whose actions run when it reads them, which may be on a path the parse then abandons. Raku runs each as its rule matches, including for every match it later backtracks out of. | Only for actions with side effects, such as counting or logging. | Run actions in `call`'s `finish`, keeping their values on the `mnode`. Running after is easier to reason about, so keep it unless something needs the other. | by design | 2 |
| **A code assertion calls a Go function by name,** `<?{ name($/) }>`, passed to `Compile` as an `Assertion`; Raku runs whatever code is in the braces. Any other code is an error when the grammar compiles. | When a grammar has Raku code in an assertion: move it into a Go function, and into a Raku `sub` of the same name for Raku, and the grammar runs in both. | Running Raku code would need a Raku interpreter. | by design | — |
| **A repeat of something that matches no text stops repeating,** so `<?before a>* a`, `<?alpha>+` and `[ ^ ]*` match. Raku loops for ever on each, never returning, though it takes `?` and `** 2` of them. The forms Raku won't compile, a quantifier straight after an anchor, `<?>`, `<!>` or a code assertion, are errors here too. | Never for a grammar that runs in Raku: one that loops there won't have been written. | — | by design | — |
| **Text is read as UTF-8, a rune at a time.** A byte that isn't valid UTF-8 becomes U+FFFD (`�`), as Go's `[]rune(text)` does, so a match's `~` holds `�` where the text held the bad byte. Raku can't hold such text at all: it fails to decode it. | Scraped text with bad bytes in it, when the exact bytes matter. | Clean or decode the text first, or match byte strings as `scalar` does (each byte a character from 0 to 255). | by design | 2 |
| **A line ends only at `\n`,** for `\n`, `\N`, `^^` and `$$`. In Raku, it ends at any vertical whitespace, `\r` included, and `\r\n` is one character. | Text with Windows line endings: `$$` doesn't match before `\r\n`, and `\N+` takes in the `\r`. | Replace `\r\n` with `\n` in the text first. To match as Raku does, the text would be read with `\r\n` as one character, as graphemes would need (next row). | yes | 2 |
| **A character class takes only built-in rules,** such as `<+alpha>`; a rule of your own in one, as `<+vowel>`, is an error when the grammar compiles. Raku takes any rule. | When a set of characters has a name of its own and is combined with others. | Write the characters in the set, or use an alternation or a lookahead: `[ <vowel> \| <[0..9]> ]`, `<!vowel> \w`. To support it, a class would call the rule at each character. | yes | 2 |
| **A capture can't be called `from`, `to` or `made`,** as a match keeps its own values under those names: it's an error when the grammar compiles. In Raku, they're methods, apart from the captures, so any name will do. | When a rule has one of those names, as `<from> - <to>` might for a range. | Capture under another name: `<start=.from>`. | by design | — |
| **Positions count runes, not graphemes,** in NFC. Text is read in NFC, so an accented letter that has a composed form is one character, as in Raku. One that doesn't, such as q with a combining tilde (q̃), is two here, and one grapheme in Raku, so `.` can match half of it. | Rare in job postings: languages whose letters have no composed form, and emoji sequences. | Segment the input with `rivo/uniseg` and match on graphemes. | yes | 3 |
| **A literal under `:i` folds case a character at a time,** so `:i 'ẙ'` doesn't match `Y̊`, a capital with no composed form. Word lists compare such letters decomposed, so they match (see [Accented letters](#accented-letters-text-is-read-in-nfc)). Rakudo 2025.11 agrees that the two are equal under `fc`, but matches only one way round with a literal, and neither way with an array. | Almost never: a handful of letters, such as Y and W with a ring above, J with a caron, and some Greek capitals with accents, none of them in English or most European languages. | Fold literals as word lists do, a decomposed character at a time. | yes | 1 |
| **`Subparse` returns undef when nothing matches,** as `Parse` does. Raku's `.subparse` returns a failed `Match`, which is defined but false: reading it gives `Nil`, and its text is `""`. | Only for Raku code that tests a subparse result with `.defined` rather than by its truth, which grammar's undef agrees with. In Go, one check, `Defined()`, works for every way of finding nothing. | Return a locked `""`, which is defined, false and reads through to undef, but then `Subparse` callers would have to check `Bool()` where every other method's callers check `Defined()`, and `To`, `Values` and `SubparseErr` would need special cases. | by design | — |
| **`Trace` shows what `grammar` tries, not what Raku's `Grammar::Tracer` would.** Both print the rules called in the same form, but for `\|` and protos, `grammar` matches every branch to find the longest, so each is traced, where Raku's tracer shows the branches it tried in order. `Grammar::Tracer` also changes what Raku matches: wrapping a rule stops it being declarative, so `<h> \| <hours>` on "hours" matches "hour" traced and "hours" not. | Only when comparing a trace with Raku's, line for line: the rules a branch calls are the same. | — | by design | — |

### Additions to Raku

Raku has nothing like these. A grammar that uses none of them isn't
affected: it matches as it would without them.

- **Word lists' canonical values and options.** A rule that's a list has
  a `made` value, alone or beside lookarounds and anchors, where Raku's
  is `Nil`; and a list can take `FoldCase`, `LooseSpacing`,
  `JoinedSpacing`, `Plurals`, `WholeWords`, `ExactAcronyms` and
  `MapOnly`. Without the options, a list matches as Raku's `@list` does.
  The guide's [Job titles](HOWTO.md#job-titles) uses most of them.
- **`Outermost()`:** `Overlap()`'s matches, which are Raku's `:ov`, less
  each one wholly inside another. See [Overlapping
  matches](HOWTO.md#overlapping-matches).
- **`FindErr` and `FindAllErr`:** why a search found nothing. See [When a
  search finds nothing](HOWTO.md#when-a-search-finds-nothing).
- **`CheckPath`:** whether a path can ever be defined in a match, from
  the grammar alone. See [Paths that can't
  match](HOWTO.md#paths-that-cant-match).
- **`Re`:** a Perl-style regex, rather than Raku's syntax, for patterns
  you already have. See [Regexes you already
  have](HOWTO.md#regexes-you-already-have).

## Testing against Raku

`TestMatchesRaku` compiles each grammar in `rakuCases` here and in Raku,
parses each input with both, and compares the two match trees: the same
text, positions, captures and shape. It needs `raku` on the PATH, and is
skipped without it. A case with code assertions has them twice: as Raku
`sub`s in its `Raku` field, run before the grammar is declared, and as Go
functions in `Checks`; its actions, if it needs them, are `$*ACTS` there
and `Acts` here.

The examples on this page and in the guide are run in Raku too, by
`TestReferenceMatchesRaku` and `TestRecipesMatchRaku`, and the
differences by `TestDifferencesFromRaku`.

When the Go and Raku results differ, Raku is right, unless the difference is
one of those listed under
[Differences from Raku](#differences-from-raku).

To find out what Raku does with something, ask it directly, then add the
case to `rakuCases`:

```sh
raku -e 'grammar G { token TOP { [ a .*? ] b } }; say G.parse("aaab")'
```

### Fuzz tests

Three fuzz tests look for inputs that break promises the package makes,
whatever the grammar or text:

| Test | Checks |
|---|---|
| `FuzzCompile` | `Compile` never panics, however mangled the source |
| `FuzzMatch` | for grammars built around a fuzzed rule, with a proto, a pattern list, a regex terminal and a code assertion to call: no panics; `Parse` and `ParseErr` agree; a parse matches all of the text; `Find` finds what `FindAll` finds first; skipping start positions changes nothing; rejecting by needs changes nothing, nor `FindErr`'s report; the matcher's fast paths change nothing; naming the assertion's reads changes nothing; `CheckPath` takes every path a match has |
| `FuzzWords` | synonym rules never panic, and every phrase in a list matches itself; with `JoinedSpacing`, run together too, and with `Plurals`, its plural |

`go test` runs them on their seeds and on the inputs that once failed, kept
in `testdata/fuzz`. To search for new failures:

```sh
go test -run '^$' -fuzz '^FuzzMatch$' -fuzztime 2m
```

`FuzzMatch` keeps texts short and leaves out `regex` rules and `:!r`,
whose backtracking can take exponential time by design (see [Runaway
matches](#runaway-matches)). A failure it finds is written to `testdata/fuzz`;
commit it, so it's checked from then on.

## Gaps and possible additions

What this package doesn't do yet, and what it would take. Where it
behaves differently from Raku has its own section,
[Differences from Raku](#differences-from-raku). Each entry says when you'd need it, so
that it's clear which to do first when the need comes up. Which are
planned, and in what order, is in the [roadmap](../ROADMAP.md).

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

### Where things are

Before changing anything, it helps to know how the package is put together:

- **[node.go](../node.go)** has the matcher: one type per kind of node, each
  with a `match` method. Matching is continuation-passing: a node calls
  `k` for each way it can match, and returning false means "try another
  way", which is all backtracking is. `step` is where a token's ratchet
  happens: it commits to a node's first match, except where `extendable`
  says a frugal quantifier inside may still need to take more.
- **[grammar.go](../grammar.go)** has grammars, roles, rule lookup (by name,
  when called, so overriding works), the capture scopes worked out from
  each rule (`newScope`: which captures are arrays), turning matches into
  scalar data (`build`), and actions.
- **[assert.go](../assert.go)** has code assertions, and the match so far
  they're given (`sofar`), built from the scope's captures since the
  mark `start` put on its capture list where it started. Only a rule,
  group or lookaround with an assertion in it (`hasCode`) has one, so
  other grammars run as they did; where a scope starts isn't in `env`,
  as every field of `env` is passed in a register at every step. An
  assertion that names the captures it reads is given `only` those,
  which `namedReads` switches off for tests to compare.
- **[syntax.go](../syntax.go)** is the Raku-syntax parser: hand-written
  recursive descent that produces the same nodes as the Go builder.
- **[words.go](../words.go)** has word lists: a trie for exact phrases and one
  for case-folded phrases.
- **[raku_test.go](../raku_test.go)** compares match trees with Raku's. Any
  change to how matching behaves should start with a case there, and Raku
  saying what's right.

### Missing Raku features

| Feature | When you'd need it | What it would take | Fixable | Effort |
|---|---|---|---|---|
| **Code blocks**: `{ make … }` | Making values in the grammar itself. | Actions do this. Not worth adding unless grammars are written by people who won't write Go. | by design | — |
| **True longest-token matching** for `\|` | When `Alt`'s approximation (below) gives a different answer from Raku, which the Raku tests will show; and to speed up large alternations and protos. | Work out each branch's declarative prefix (the part before anything that could backtrack or run code), build an automaton (NFA, then DFA) from the prefixes, and try branches in order of how much of the text their prefix matches. This is what Rakudo does in NQP. A first step is in: an alternation skips a branch that can't start with the next character, from its starts, kept on the alternation for each grammar that uses it (`skipBranches`; [roadmap 2026-0025's record](changes/2026-0025-a-faster-matcher.md)), which is where an automaton would be kept too. A proto's variants aren't skipped yet. | yes | 5 |
| **Exhaustive matching**: `:ex` | Every way a pattern can match at each position, not only the first, as `Overlap` gives: "aaaa" with `regex { a+ }` gives "aaaa", "aaa", "aa" and "a" from the start. For a word list, or a token, which never gives anything back, Raku's `:ex` is the same as `:ov`, so word lists don't need it. | A `FindAll` option whose continuation records each match and returns false, so the matcher tries every other way; the state's failure tracking and step counting must cope with matches that are then thrown back. The Raku tests would need `:ex` cases. | yes | 2 |
| **Rule parameters and dynamic variables**: `token amount($cur)`, `$*CURRENCY` | Parsing that depends on context, such as a currency that changes how amounts read. | Arguments in the syntax and on `call`, and a stack of dynamic variables in `state`, visible to called rules. Inheritance and roles usually do the job more simply. | yes | 3 |
| **Interpolation**: `$var`, `<$regex>`, `<{ … }>` | Patterns chosen at run time. Backreferences, `$<name>` and `$0`, are supported. | Word lists cover literal phrases, pattern lists (`<@name>`) patterns from data, and `Re` regex strings. Variables would come with rule parameters (below). | partly | 2 |
| **Backtracking control beyond `:`**: `::`, `:::`, `<commit>`, `<cut>` | Taming slow, heavily backtracking `regex` rules. `:` after an atom (`[ a \| ab ]:`, `<w>:`) is supported, as Rakudo supports it. | Rakudo doesn't implement these either (2025.11: `::` and `:::` are "not yet implemented", and `<commit>` and `<cut>` are taken as calls to rules of those names), so there's nothing to check them against, and a grammar using them wouldn't run in Raku; `Compile` rejects `::` and `:::`. They need the matcher to unwind to a marked point, which continuation-passing makes awkward. `:`, tokens and `StepLimit` usually do the job. | partly | 3 |

### Engineering

| Gap | When you'd need it | What it would take | Fixable | Effort |
|---|---|---|---|---|
| **A rejected search still allocates.** `Find` and `FindAll` reject a text that can't hold a match before reading it (see [Speed](#speed)), but still allocate: `FindAll` its empty array, and a call with options, such as `Outermost`, those. Text that isn't ASCII isn't rejected at all. | Searching many short texts, most holding no match, as jdc-lab does line by line: without its checks by hand for a digit, before four of its grammars, it makes 20% more allocations, 25% more bytes, and takes 2.4% longer (2.30 against 1.92 million allocations, 478 against 466 ms, 2026-11-09). | Profile a rejected search's allocations first. Then, perhaps, a shared empty result, if scalar can make one that can't be changed; options prepared without allocating; and, for text that isn't ASCII, a check of its needs that NFC can't defeat. Roadmap 2026-0027. | yes | 1–2 |
| **`Find` can't skip positions for some grammars.** It skips positions where no match can start, but only when it can work that out: not for a grammar that can match empty text, or that starts with an `Re` pattern that can, or that uses `\G`, as those could start anywhere. Such grammars search at about the old speed. | Searching long texts with grammars like those. | A grammar that can match empty text matches everywhere, so there's nothing to skip. An `Re` pattern with `\G` could be asked position by position, as now. A grammar starting with any other `Re` skips by asking regexp2 where the pattern next matches ([roadmap 2026-0010's record](changes/2026-0010-find-skipping-positions-for-regex-terminals.md)), which is exact; working out the pattern's first characters, or taking them as a hint, was considered and rejected, as either could be wrong and silently drop matches. That costs `BenchmarkFindAll`, whose grammar has no `Re`, about 3% (1.4 µs on 4 KB), for the check at each position. | partly | 1 |
| **The matcher still makes closures for some steps.** Fast paths, behind `fastPaths`, took most away (see [Speed](#speed)): a pay parse went from 12.5 µs and 532 allocations to 9.3 µs and 359 (2026-10-19), to 8.3 µs and 225, with `once` keeping its results in slots on the state and `seq` stepping over atoms in a loop (2026-10-31; roadmap 2026-0009's [record](changes/2026-0009-fewer-closures-in-the-matcher.md)), then to 5.5 µs and 126, with sequences and repeats under ratchet stepping over whatever they commit to, states kept between searches, and more (2026-11-02; roadmap 2026-0025's [record](changes/2026-0025-a-faster-matcher.md)). What's left: outside a token, each step of a sequence over anything but an atom still makes a continuation, as does a repeat of anything but a class or a literal, and a rule call makes its match node and capture as it matches, even where backtracking then throws them away. | Parse speed at high volumes, with `regex` rules. | Making match nodes only for the match that's kept would need captures held some other way until then; not yet looked into. A sequence's continuations can't be made once, as `once`'s are, as each carries the continuation for what follows the sequence, which differs at every call. The fast paths' trade-offs hold for any more: they duplicate what the general engine does, so a later change to an atom (case folding, failure reports) must be made in both; they must step aside for frugal, possessive or separated repeats and items that can match nothing; and they must leave failure reports alone, as the repeat loops do by running only when failures aren't being tracked. `TestFastPathsChangeNothing` and `TestFastPathsKeepLimits` compare both paths, and must cover a new one, with a planted bug to show they'd notice. A lexer was considered instead and rejected: it would make matching cheaper, but cost precise errors, word lists that span spaces, `Find` anywhere in text, and Raku compatibility. | yes | 2 |
| **Building a match's scalar data takes most of a parse.** Profiled after the fast paths (2026-10-19), building the match took 43% of `BenchmarkParse`'s time, scalar's own code 32%, most of it making each match's hash. Now that matching is faster (2026-11-02), building takes about two thirds of the time, and nine tenths of the allocations: each match makes its hash, its map, its value scalars, and another scalar to hold it. | Parse speed at high volumes. | Kept: scalar's `HV.Set` stores a new key without first making a placeholder (scalar v0.5.1), which took a parse from 9.30 to 9.13 µs, 8 allocations fewer. Kept: scalar v0.6.4's `Hash` makes a hash's value scalars in one allocation, rather than one each, which took a parse from 5.5 to 5.0 µs and 126 to 86 allocations (2026-11-02). Tried and reverted: making each match's hash in one `scalar.Hash` call with every key, so the map is sized once, made a parse slower, 9.13 to 9.58 µs and 21 allocations more, as building the list costs more than the growing it saves; and building through the builder's memo only the matches with two names, which every result makes and fills, made no difference (2026-11-02). Not pursued: building scalar values only when they're read. It would need a new kind of scalar value in scalar's core, honoured by every way of reading one; it could save most of a parse where results are hardly read, as in the benchmark, but little in real use, where `To` reads every field. A compact match, kept as positions and built into values only when read, with `To` filling a struct from the positions, is roadmap idea 2026-0031. | partly | 3 |
| **A code assertion builds the match so far at each call,** as scalar data: its own hash and text, and every capture, or those its `Assertion` names. On a text of figures, mostly not pay, a pay grammar checking for a currency or a period with `<?{ pay($/) }>` searched in 1.85 ms building every capture (`BenchmarkAssert`), 1.44 ms naming the two it reads (`BenchmarkAssertReads`), and 1.14 ms with the same check made on its matches afterwards (2026-11-02). With actions, the match is also copied, as the result shares its captures, to stay read-only. | Grammars whose assertions are reached at many positions, at high volumes. | Kept: no copy when the parse has no actions, which took the search from 2.3 ms to 1.87 ms; and naming the captures read, which took it to 1.44 ms, −22% time, −20% bytes and −26% allocations ([roadmap 2026-0024's record](changes/2026-0024-building-only-what-a-code-assertion-reads.md)). Tried and reverted: each capture a lazy value from scalar (a `Lazy` tried on a branch, and dropped from scalar as this paid better), built when it's read, which needs nothing named but saved only 13% time, 9% bytes and 10% allocations (against 23%, 22% and 28% on the same scalar, before the wash-up gave the named match its undef `made`), as each lazy capture makes three allocations of its own, nearly what a small capture costs to build; it would also have made every read in scalar check for a lazy value. What's left is the match's own hash and text, made at each call, which the function may not read. | partly | 2 |
| **Each match's text is a copy.** A match's `~` is rebuilt from the runes of the text, rather than being a slice of the original string. | Never, as measured. | Tried and measured, then reverted: sharing the original string (when it's valid UTF-8, with a cursor from rune positions to byte offsets) saved about 1% of allocations, made a parse no faster, and made `FindAll` on a 4 KB posting 20% slower, through checking the whole text was UTF-8 and walking the cursor to each match. Copying a match's few characters was always cheap, and storing text in a scalar allocates either way. | no | — |
| **No memoisation.** A rule may be tried at the same position more than once. | Rarely, as measured (2026-10-16): of 37,400 token calls across titleeval, payeval and grammarrules, 18 were repeats at the same position, and `BenchmarkParse` and `BenchmarkFindAll` have none. Only `regex` rules that backtrack heavily through tokens repeat much, and `StepLimit` bounds those. | Cache each token's result by rule and position in `state` (a token has at most one result there), skipped under `ParseErr`, which must record every failure. Not worth it for these grammars: it would add a map lookup to every call to save almost none. Worth reconsidering, perhaps as an option, for a grammar whose profile shows repeats. | yes | 2 |
| **Nested alternations in a `regex` double their work at each level.** `\|` matches each branch to measure it, then matches the winner again for real. In a `token` the second match is skipped, as the first is final. | Deeply nested alternations inside `regex` rules, which are rare. | Part of true longest-token matching (above), which decides from prefixes without matching branches in full. | yes | 5 |
| **`extendable` is worked out at every step.** | Never, as measured (2026-10-16): profiling `BenchmarkParse`, it's under 1% of the samples, and about 2% of the parse's own time, so a cache could save no more. | A cache would need a map lookup per step, as `seq` is a slice with nowhere to keep one, which costs about what working it out does. Not worth doing; the allocations in the row above are where a parse's time goes. | no | — |
| **Word lists: no stemming or fuzzy matching.** (`JoinedSpacing` covers "frontend" against "front end", and `Plurals` regular plurals.) | Synonym data that doesn't list every form of a word: "visiting" for "visit". | Stemming could follow `Plurals`, making forms in `Add`, but English stems are irregular enough to need a real stemmer, such as Porter's (effort 2–3). Fuzzy matching belongs elsewhere: compare embeddings for near misses, and send the rest to the LLM (effort 3+). | yes | 2–3 |
| **Word lists can't change while in use.** | Refreshing synonyms in a long-running service. | Build a new list and grammar, and swap them in with an `atomic.Pointer`. Needs no change here. | yes | 1 |
| **The Raku-syntax parser is hand-written,** not built with the package's own builder as first planned. | Only if the syntax grows much larger. | Rewrite it as a grammar of Raku regex syntax, with actions building nodes. | yes | 3 |
| **Untraced, only `ParseErr`'s limit errors say where.** From `Parse`, `Find` and the rest, a `StepLimitError` or `DepthLimitError` names the grammar and the limit, not the rule that was running or the place in the text, unless they're traced with `Trace`; `ParseErr` and `SubparseErr` name both, from the failure tracker's stack of rules. | Finding the rule that backtracks badly in a long run of `Find` or `FindAll`, without running the text again through `ParseErr` or with `Trace`. | Keep the innermost rule in `state` for every match: set it in `call.match`, and put the caller's back around the continuation and on return, as the tracker does. Tried and reverted (2026-10-26): it cost `BenchmarkParse` 2.3%, `BenchmarkFindAll` 1.2% and `BenchmarkLookbehind` 4.5–6.2%, with a deferred restore or explicit ones alike, for an error that's rarely seen. Done instead while tracing ([roadmap 2026-0001's record](changes/2026-0001-a-trace-of-a-parse.md)), which keeps its own stack. [Roadmap 2026-0002's record](changes/2026-0002-limit-errors-that-say-where.md) has the measurements. | yes | 1 |

### Handing a grammar on

`grammar` is for getting rules working quickly on messy text. Once a
grammar has settled, it could hand on to other tools, as `scalar` hands
loose data on to typed Go with `To`.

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
| **No picture of a grammar.** There's no way to print a grammar as EBNF, the standard notation, or to draw it as a railroad diagram. | Documenting, reviewing or learning a grammar: a diagram of the pay grammar beside its rules shows at a glance what the rules take a while to read. | Walk the rules and print EBNF, with a note wherever a Raku feature has no EBNF form: backreferences, lookbehind, word lists, a token's ratchet. Draw the diagrams from the EBNF with an existing tool rather than writing one; check which before relying on it (Participle's repository may have one). | yes | 1–2 |
| **No phrasebook from Raku to Participle.** | Raku programmers curious about Participle, and anyone choosing between the two. It's also the specification for the dialect (next row). | A page like `scalar`'s Perl phrasebook: each construct in Raku grammar syntax, the same thing as Participle structs and tags, and what Participle can't do. That covers backreferences, lookbehind and frugal quantifiers, as Participle works on tokens rather than characters, and word lists' canonical values, as it captures only the text. Every row runs as a test, the Raku form through `grammar` and the Participle form through Participle, on the same inputs, so the page can't drift from either. | yes | 2 |
| **No Participle dialect.** There's no way to write a Participle grammar in a Raku-like syntax. | Describing a Participle grammar the Raku way: readable rules, with Participle's typed output at the end. | A restricted mode of the Raku-syntax parser that accepts exactly what the phrasebook covers. Anything else fails when the grammar compiles, saying why, such as "backreferences need the text, and Participle works on tokens". A `token` becomes a lexer rule, so in the dialect it must be a regular pattern, with no calls to rules and no captures; a `rule` becomes a grammar rule, with whitespace skipped between tokens. The same grammar still runs in `grammar` itself, which the generator (next row) relies on. | yes | 2–3 |
| **No generator for Participle.** | Graduating a dialect grammar: when a typed syntax tree, structure checked when the code compiles, and Participle's error messages and ecosystem are worth more than Raku compatibility. | Generate Go source with `go generate`, as Participle's grammars are struct tags and must exist when the code compiles: structs with their tags, and a lexer from the tokens. Word lists become lexer tokens or literal alternatives, and their canonical values a generated lookup map. It's a starting point you own and edit, not one kept in step with the grammar. As the dialect has already refused what can't translate, the output is complete, with nothing to mark as missing. Prove it as the Raku tests prove `grammar`: run the grammar and the generated parser on the same inputs, and compare. | yes | 3 |

