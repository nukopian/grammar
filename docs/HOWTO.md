# grammar: a guided tour

This guide teaches you to pull facts out of messy text with
[grammar](../README.md), starting from nothing. You don't need to know
Raku, whose grammars grammar brings to Go, or to have written a parser
before. Nor do you need to know Go well: the guide explains its Go as it
goes, so if you've written a little code in any language, you have all
you need.

It starts with your first program, set up from scratch, then a tour:
one grammar, for the pay in a job posting, built a step at a time, so
you can see what each piece adds. Recipes follow, for
the jobs you'll meet once you start, then a word on when a regex would
serve you better.

Every program and grammar in the tour, the building blocks and getting
values out, and every line of output under them, runs as a test each time grammar changes,
and each grammar is run in Raku too, to check it matches as Raku does.
If the guide says a grammar prints something, it does. The older
recipes after those are being brought up to the same
standard; until then they're checked by hand.

- [Why a grammar?](#why-a-grammar)
- [Your first program](#your-first-program)
  - [Setting up](#setting-up)
  - [The program](#the-program)
- [The tour](#the-tour)
  - [What you'll run](#what-youll-run)
  - [Step 1: the digits](#step-1-the-digits)
  - [Step 2: a pound sign, and a rule of its own](#step-2-a-pound-sign-and-a-rule-of-its-own)
  - [Step 3: commas and pence](#step-3-commas-and-pence)
  - [Step 4: thousands, written k](#step-4-thousands-written-k)
  - [Step 5: ranges](#step-5-ranges)
  - [Step 6: per annum, per hour](#step-6-per-annum-per-hour)
  - [Step 7: from text to numbers](#step-7-from-text-to-numbers)
  - [Where you've got to](#where-youve-got-to)
- [Building blocks](#building-blocks)
  - [Longest or first](#longest-or-first)
  - [Sets of characters](#sets-of-characters)
  - [Lists with separators](#lists-with-separators)
  - [Lists that may end with a separator](#lists-that-may-end-with-a-separator)
  - [Repeats, and the start and end of the text](#repeats-and-the-start-and-end-of-the-text)
  - [Words and lines](#words-and-lines)
  - [Looking ahead and behind](#looking-ahead-and-behind)
  - [Brackets that belong together](#brackets-that-belong-together)
  - [Captures by position](#captures-by-position)
  - [Matching the same text again](#matching-the-same-text-again)
  - [Naming a capture once](#naming-a-capture-once)
  - [A capture that's always there](#a-capture-thats-always-there)
  - [Giving back: tokens and regexes](#giving-back-tokens-and-regexes)
  - [As few as possible](#as-few-as-possible)
  - [Spaces that matter](#spaces-that-matter)
  - [Two conditions at once](#two-conditions-at-once)
  - [Word lists](#word-lists)
  - [Pattern lists](#pattern-lists)
  - [Checks only code can make](#checks-only-code-can-make)
- [Getting values out](#getting-values-out)
  - [Reading a match](#reading-a-match)
  - [Actions as methods](#actions-as-methods)
  - [Plain data, and structs](#plain-data-and-structs)
  - [Every match into a slice](#every-match-into-a-slice)
  - [Captures in order](#captures-in-order)
- [Recipes](#recipes)
  - [Word lists from a synonym store](#word-lists-from-a-synonym-store)
  - [The sections of a description](#the-sections-of-a-description)
  - [Sharing rules between grammars](#sharing-rules-between-grammars)
  - [When a grammar won't match](#when-a-grammar-wont-match)
- [A regex or a grammar?](#a-regex-or-a-grammar)

## Why a grammar?

Here's a line from a job posting:

> We pay £45k – £55,000 per annum, plus a £5k bonus. Weekend shifts:
> £18.50 per hour.

You can read the pay at a glance. A program can't: it sees "£45k" and
"£55,000" written two different ways, a range with a dash between, a
period that's there for one figure and missing for another, and pence on
the last. By the end of the tour, you'll have a grammar that turns that
line into this:

<!-- recipe output: ExampleTo_pay -->
```
"£45k – £55,000 per annum" {Min:45000 Max:55000 Period:per annum}
"£5k"                      {Min:5000 Max:0 Period:}
"£18.50 per hour"          {Min:18.5 Max:0 Period:per hour}
```

That's three figures, each with its minimum, its maximum if it's a
range, and its period, ready for Go code to use.

A regex could find some of it. But each new shape of pay you meet, such
as "k" for thousands, a range, or "up to", makes the regex longer and
harder to read, until nobody dares change it. A grammar breaks the job
into small named rules, such as `money`, `num` and `period`, that you
can read, test and reuse one at a time. Its matches come back as a tree,
with each rule's text under the rule's name, so you never count brackets
to find a capture. And grammar is faithful to Raku, so what you learn
here works there too.

## Your first program

### Setting up

You'll need Go, version 1.25 or later; `go version` tells you which you
have. Make a folder for your program, make it a Go module, which is
Go's name for a project, and fetch grammar into it:

```bash
mkdir pay && cd pay
go mod init example.com/pay
go get github.com/nukopian/grammar
```

`go mod init` names the module; any name will do for a program of your
own. `go get` downloads grammar, and scalar, which it uses, and notes
them in the module's `go.mod` file.

### The program

Save this as `main.go` in the folder:

<!-- program: testdata/howto/first -->
```go
// Your first program with grammar: it finds every sum of money in a line
// from a job posting, and prints each one, with the number in it.
package main

import (
	"fmt"

	"github.com/nukopian/grammar"
)

// pay is the grammar, written between backquotes: Go takes everything
// between them as it stands, backslashes included, so the grammar reads
// exactly as it would in Raku.
const pay = `
grammar Pay {
    token TOP { '£' <num> }
    token num { \d+ }
}`

func main() {
	g := grammar.MustCompile(pay)

	posting := "We pay £45k – £55,000 per annum, plus a £5k bonus. Weekend shifts: £18.50 per hour."
	for _, m := range g.FindAll(posting).All() {
		fmt.Println(m.At("~"), m.At("num.~"))
	}
}
```

Here's what each part does, if Go is new to you:

- **`package main` and `func main()`:** a Go program starts at the
  function `main`, in the package `main`.
- **`import`:** the packages the program uses. `fmt` prints things, and
  `grammar` is grammar.
- **`const pay = …`:** the grammar itself, as text. Between backquotes,
  Go takes everything as it stands, over several lines, with
  backslashes left alone, so `\d` stays `\d`. Always write a grammar
  between backquotes, and it reads exactly as it would in Raku.
- **`grammar.MustCompile(pay)`:** reads the grammar and makes it ready
  to use. If the grammar has a mistake in it, the program stops, with a
  message saying where. That's right for a grammar written into the
  program, which you'll fix before you ship; `grammar.Compile` returns
  the mistake as an error instead, for a grammar that comes from
  somewhere else.
- **`posting := "…"`:** `:=` makes a new variable, here the text to
  search.
- **`for _, m := range g.FindAll(posting).All()`:** `FindAll` finds
  every match in the text, left to right, and the loop takes them one
  at a time, as `m`. (The `_` is each one's place in the list, which
  this program doesn't need.)
- **`m.At("~")` and `m.At("num.~")`:** `At` reads a match by a path of
  names, separated by dots. `~` is the text a match matched, so the
  first is the whole match, and the second the text of the `num` inside
  it.

Run it:

```bash
go run .
```

<!-- program: output -->
```
£45 45
£55 55
£5 5
£18 18
```

It found the four sums of money, but not all of each one: "£55" should
be "£55,000", and "£45" is really £45,000. That's what the tour is for.

## The tour

### What you'll run

Each step of the tour is a grammar. To see what each one finds, you'll
run it with a program much like your first, but one that shows more of
each match: every capture inside it, by name, indented beneath it.
Replace your `main.go` with this:

<!-- program: testdata/howto/tour -->
```go
// The program each step of the tour runs: it finds every match of the
// grammar in a line from a job posting, and shows what each one holds.
package main

import (
	"fmt"
	"slices"

	"github.com/nukopian/grammar"
	"github.com/nukopian/scalar"
)

// pay is the grammar. For each step of the tour, put the step's grammar
// here, between the backquotes, and run the program again.
const pay = `
grammar Pay {
    token TOP { \d+ }
}`

func main() {
	run(pay)
}

const posting = "We pay £45k – £55,000 per annum, plus a £5k bonus. Weekend shifts: £18.50 per hour."

// run finds every match of the grammar in the posting, and shows each.
func run(src string) {
	g := grammar.MustCompile(src)
	for _, m := range g.FindAll(posting).All() {
		show(m, "")
	}
}

// show prints the text a match matched, then each capture inside it,
// by name, indented beneath it.
func show(m *scalar.SV, indent string) {
	fmt.Printf("%q\n", m.At("~").Str())
	var names []string
	for name := range m.HV().All() {
		if name != "~" && name != "from" && name != "to" {
			names = append(names, name)
		}
	}
	slices.Sort(names)
	for _, name := range names {
		capture := m.HV().Get(name)
		if capture.Kind() == scalar.ArrayRef { // captured more than once
			for _, each := range capture.AV().All() {
				fmt.Printf("%s  %s: ", indent, name)
				show(each, indent+"  ")
			}
			continue
		}
		fmt.Printf("%s  %s: ", indent, name)
		show(capture, indent+"  ")
	}
}
```

It's your first program with two functions added. `run` does what your
`main` did: it compiles the grammar, finds every match, and hands each
one to `show`. `show` prints the match's text, in quotes so you can see
any spaces in it, then goes through its captures in alphabetical order,
and calls itself for each, one level further in. A capture that matched
more than once, which you'll meet at step 5, is a list, and `show`
prints each match in it.

For each step, put the step's grammar between the backquotes of `pay`,
and `go run .` again. The output after each step is what you'll see.

### Step 1: the digits

Start as small as you can:

<!-- tour: step -->
```raku
grammar Pay {
    token TOP { \d+ }
}
```

<!-- tour: output -->
```
"45"
"55"
"000"
"5"
"18"
"50"
```

A grammar is a set of named rules. `token TOP { \d+ }` declares a rule
called `TOP`, the one every match starts from, and its body, between the
braces, says what it matches: `\d+`, one or more digits, as in a regex.
So far, it's nothing a regex couldn't do, and you can see the trouble:
"55,000" has come out as two numbers, and the pence of "18.50" as a
number of their own. A grammar needs to know what a figure looks like.

### Step 2: a pound sign, and a rule of its own

Pay starts with a pound sign, so ask for one, and give the number a rule
of its own:

<!-- tour: step -->
```raku
grammar Pay {
    token TOP { '£' <num> }
    token num { \d+ }
}
```

<!-- tour: output -->
```
"£45"
  num: "45"
"£55"
  num: "55"
"£5"
  num: "5"
"£18"
  num: "18"
```

`'£'` matches a pound sign: in a grammar, text to match exactly goes in
quotes. `<num>` calls the rule `num`, and does one more thing a regex
won't: it captures what `num` matched, under the name `num`. That's the
indented line under each match. You've lost the stray "000" and "50",
as neither follows a pound sign, but "£55" and "£18" are wrong: `num`
still stops at the comma and the decimal point.

### Step 3: commas and pence

Teach `num` what a figure looks like:

<!-- tour: step -->
```raku
grammar Pay {
    token TOP { '£' <num> }
    token num { \d ** 1..3 [ ',' \d ** 3 ]* [ '.' \d+ ]? }
}
```

<!-- tour: output -->
```
"£45"
  num: "45"
"£55,000"
  num: "55,000"
"£5"
  num: "5"
"£18.50"
  num: "18.50"
```

Read it from left to right: one to three digits (`\d ** 1..3`), then
any number of groups of a comma and three digits (`[ ',' \d ** 3 ]*`),
then, if it's there, a decimal point and more digits (`[ '.' \d+ ]?`).
Square brackets group, as round ones do in a regex, but they capture
nothing. Spaces inside a rule are only there to help you read it: to
match a space, you say so, as you'll see next. Now every figure is
whole.

### Step 4: thousands, written k

"£45" is really £45,000: the posting writes it "£45k". Add a rule for an
amount, a number and perhaps a "k":

<!-- tour: step -->
```raku
grammar Pay {
    token TOP    { '£' \s? <amount> }
    token amount { <num> [ $<k>=[:i k] ]? }
    token num    { \d ** 1..3 [ ',' \d ** 3 ]* [ '.' \d+ ]? }
}
```

<!-- tour: output -->
```
"£45k"
  amount: "45k"
    k: "k"
    num: "45"
"£55,000"
  amount: "55,000"
    num: "55,000"
"£5k"
  amount: "5k"
    k: "k"
    num: "5"
"£18.50"
  amount: "18.50"
    num: "18.50"
```

`$<k>=[:i k]` matches a "k", ignoring its case (`:i`), and captures it
as `k`, and the `?` after its brackets makes it optional. When the "k"
is there, the match has a `k` capture; when it isn't, it has none, which
is how your code will tell the two apart. `\s?` allows a space after
the pound sign, as some postings have. Notice how the captures nest:
`num` is inside `amount`, because `amount` called it.

### Step 5: ranges

The first figure is really a range, £45k to £55,000. Give a sum of money
a rule of its own, `money`, and let `TOP` match one, or two with a
separator between:

<!-- tour: step -->
```raku
grammar Pay {
    token TOP    { <min=money> [ <.sep> <max=money> ]? }
    token money  { '£' \s? <amount> }
    token amount { <num> [ $<k>=[:i k] ]? }
    token num    { \d ** 1..3 [ ',' \d ** 3 ]* [ '.' \d+ ]? }
    token sep    { \s* [ '-' | '–' | to ] \s* }
}
```

<!-- tour: output -->
```
"£45k – £55,000"
  max: "£55,000"
    amount: "55,000"
      num: "55,000"
  min: "£45k"
    amount: "45k"
      k: "k"
      num: "45"
  money: "£45k"
    amount: "45k"
      k: "k"
      num: "45"
  money: "£55,000"
    amount: "55,000"
      num: "55,000"
"£5k"
  min: "£5k"
    amount: "5k"
      k: "k"
      num: "5"
  money: "£5k"
    amount: "5k"
      k: "k"
      num: "5"
"£18.50"
  min: "£18.50"
    amount: "18.50"
      num: "18.50"
  money: "£18.50"
    amount: "18.50"
      num: "18.50"
```

`<min=money>` calls `money` and captures it as `min`, and `<max=money>`
captures the second as `max`, so your code can ask for each by what it
means. Raku keeps them under `money` too, as a list, which is why you
see each twice; grammar does as Raku does. `<.sep>` calls `sep` without
capturing it, as the dash between doesn't matter once you have both
ends. And `sep` itself shows alternatives: a hyphen, an en dash or the
word "to", with any space around them. The range is one match now, and
the bonus and the hourly rate are still found on their own.

### Step 6: per annum, per hour

Last, the period. Add a `period` rule, and let `TOP` end with one if
it's there:

<!-- tour: step -->
```raku
grammar Pay {
    token TOP    { <min=money> [ <.sep> <max=money> ]? <period>? }
    token money  { '£' \s? <amount> }
    token amount { <num> [ $<k>=[:i k] ]? }
    token num    { \d ** 1..3 [ ',' \d ** 3 ]* [ '.' \d+ ]? }
    token sep    { \s* [ '-' | '–' | to ] \s* }
    token period { :i \s* [ 'p.a.' | pa | per \s+ [ annum | year | hour | day ] ] }
}
```

<!-- tour: output -->
```
"£45k – £55,000 per annum"
  max: "£55,000"
    amount: "55,000"
      num: "55,000"
  min: "£45k"
    amount: "45k"
      k: "k"
      num: "45"
  money: "£45k"
    amount: "45k"
      k: "k"
      num: "45"
  money: "£55,000"
    amount: "55,000"
      num: "55,000"
  period: " per annum"
"£5k"
  min: "£5k"
    amount: "5k"
      k: "k"
      num: "5"
  money: "£5k"
    amount: "5k"
      k: "k"
      num: "5"
"£18.50 per hour"
  min: "£18.50"
    amount: "18.50"
      num: "18.50"
  money: "£18.50"
    amount: "18.50"
      num: "18.50"
  period: " per hour"
```

`period` matches "per annum", "per year", "pa" and the rest, in any
case, with the space before it. Its text, " per annum", keeps that
space, which is worth knowing: you'll trim it in the next step. This is
the whole grammar. Six short rules, each doing one thing, and each of
them something you could test on its own.

### Step 7: from text to numbers

A match tells you where each piece is, and what it says. What you want
in Go is numbers. Actions turn one into the other: a Go function, named
after a rule, that's called with each match of that rule, and whatever
it returns is kept in the match as `made`. Then `To` fills a struct
from the match, reading each capture's `made` value where it has one.

<!-- recipe: ExampleTo_pay -->
```go
pay := grammar.MustCompile(`
grammar Pay {
    token TOP    { <min=money> [ <.sep> <max=money> ]? <period>? }
    token money  { '£' \s? <amount> }
    token amount { <num> [ $<k>=[:i k] ]? }
    token num    { \d ** 1..3 [ ',' \d ** 3 ]* [ '.' \d+ ]? }
    token sep    { \s* [ '-' | '–' | to ] \s* }
    token period { :i \s* [ 'p.a.' | pa | per \s+ [ annum | year | hour | day ] ] }
}`)

// What each rule's match is worth: an action's result is the match's
// made value, which To reads in place of its text.
acts := grammar.Actions(map[string]func(*scalar.SV) any{
	"amount": func(m *scalar.SV) any {
		n := m.At("num.~").S(`,`, "", "gr").Num() // "55,000" is 55000
		if m.At("k").Defined() {
			n *= 1000 // and "45k" is 45000
		}
		return n
	},
	"money":  func(m *scalar.SV) any { return m.At("amount.made") },
	"period": func(m *scalar.SV) any { return strings.TrimSpace(m.At("~").Str()) },
})

type Pay struct {
	Min, Max float64
	Period   string
}
posting := "We pay £45k – £55,000 per annum, plus a £5k bonus. Weekend shifts: £18.50 per hour."
for _, m := range pay.FindAll(posting, acts).All() {
	p, err := grammar.To[Pay](m)
	if err != nil {
		fmt.Println(err)
		continue
	}
	fmt.Printf("%-26q %+v\n", m.At("~").Str(), p)
}
```

```
"£45k – £55,000 per annum" {Min:45000 Max:55000 Period:per annum}
"£5k"                      {Min:5000 Max:0 Period:}
"£18.50 per hour"          {Min:18.5 Max:0 Period:per hour}
```

This is the inside of a `main` function, as every recipe in this guide
is. To run it, make it your program's `main`, and add `"strings"` and
`"github.com/nukopian/scalar"` to the program's imports; `go run` names
any import that's missing. Here's what may be new:

- **`grammar.Actions(map[string]func(*scalar.SV) any{ … })`:** the
  actions, as a map from each rule's name to its function. Each
  function is written in place, `func(m *scalar.SV) any { … }`: it's
  given a match, `m`, and returns a value of any type it likes. A match
  is a `*scalar.SV`, one of scalar's values, which is where `At` comes
  from.
- **The `amount` action** does the arithmetic. `S` replaces every comma
  in `num`'s text with nothing, as Perl's `s///` would, and `Num` reads
  what's left as a number; then it multiplies by a thousand when
  there's a `k`. `money` is worth its amount, and `period` is its text
  with the space before it trimmed off.
- **`type Pay struct { … }`:** the shape you want each figure in. A
  struct is a record with named fields.
- **`grammar.To[Pay](m)`:** fills a `Pay` from a match; the `[Pay]`
  says which type to fill. It matches the struct's fields to the
  captures by name, ignoring case, so `Min` takes `min`'s `made` value.
  Like most Go functions that can fail, it returns an error as well,
  which is `nil` when all went well: `if err != nil` checks for one.
- **`fmt.Printf`:** prints to a format. `%-26q` is the text in quotes,
  padded to 26 characters so the figures line up, and `%+v` is a struct
  with its field names.

The bonus is there too: it's pay-shaped, and the grammar finds every
figure that's pay-shaped. To tell a bonus from a salary, a grammar
needs the words around the figure, which the recipes come to.

### Where you've got to

You've written a grammar from scratch, and met most of what you'll use
every day: rules that call each other, captures and their names, groups,
quantifiers, alternatives, and actions that turn matches into values.
The reference's [Writing a grammar](REFERENCE.md#writing-a-grammar) has
every piece in its tables, when you want the detail, and
[The match](REFERENCE.md#the-match) has the whole shape of a match.

## Building blocks

The tour used a handful of grammar's pieces. These recipes show the
rest, one or two at a time, each on a job where it earns its place: most
of them are things a regex does badly, or can't do at all. Each is the
inside of a `main` function, as step 7 was, and each runs as a test, and
in Raku too, but for one that goes beyond Raku, which says so.

### Longest or first

A regex's `|` takes the first alternative that matches, so the order
you write them in matters, and "remote" can win over "remote first". A
grammar's `|` takes whichever matches the most text, wherever it is in
the list, so you can write alternatives in any order. When you do want
the first, as a regex has it, write `||`.

<!-- recipe: ExampleGrammar_FindAll_longestOrFirst -->
```go
longest := grammar.MustCompile(`
grammar Longest {
    token TOP { :i [ remote | 'remote first' | hybrid | 'on-site' ] }
}`)
first := grammar.MustCompile(`
grammar First {
    token TOP { :i [ remote || 'remote first' || hybrid || 'on-site' ] }
}`)
posting := "Remote first, with a hybrid option for on-site days."
for _, g := range []*grammar.Grammar{longest, first} {
	var found []string
	for _, m := range g.FindAll(posting).All() {
		found = append(found, m.At("~").Str())
	}
	fmt.Printf("%s: %q\n", g.Name(), found)
}
```

```
Longest: ["Remote first" "hybrid" "on-site"]
First: ["Remote" "hybrid" "on-site"]
```

`Name` gives each grammar's name, as its source declares it.

### Sets of characters

`<[…]>` matches one character from a set, as `[…]` does in a regex, and
`<-[…]>` one character not in it. `<:…>` matches one character by its
Unicode property, which knows things you'd otherwise list by hand:
`<:Sc>` is any currency symbol, `<:L>` any letter in any script, and
`<:Lu>` any capital.

<!-- recipe: ExampleGrammar_FindAll_characterClasses -->
```go
g := grammar.MustCompile(`
grammar DayRate {
    token TOP { <:Sc> \s? \d+ [ '.' \d ** 2 ]? }
}`)
var found []string
for _, m := range g.FindAll("Day rate: £450, €500 or $520.50, depending on the client.").All() {
	found = append(found, m.At("~").Str())
}
fmt.Printf("%q\n", found)
```

```
["£450" "€500" "$520.50"]
```

Pounds, euros and dollars, without naming one of them.

### Lists with separators

Lists are everywhere in postings, and the separator is the awkward
part: there's one between each pair, but none before the first or after
the last. `<skill>+ % sep` says exactly that: one or more skills, with
`sep` between them. Here the separator is a comma or "and", with any
spaces around it.

<!-- recipe: ExampleGrammar_Find_separatedList -->
```go
g := grammar.MustCompile(`
grammar Skills {
    token TOP   { 'Skills:' \s* <skill>+ % [ \s* [ ',' | and ] \s* ] }
    token skill { <:L>+ <[+#]>* }
}`)
m := g.Find("Senior SWE. Skills: Go, Raku, C++, C# and SQL. Nice to have: Rust.")
var skills []string
for _, skill := range m.At("skill").AV().All() {
	skills = append(skills, skill.At("~").Str())
}
fmt.Printf("%q\n", skills)
```

```
["Go" "Raku" "C++" "C#" "SQL"]
```

`Find` finds the first match anywhere in the text. A rule captured
more than once, as `skill` is, is a list, and `AV().All()` goes through
it. In a class, `#` is just a character, so `<[+#]>*` lets C++ and C#
through.

### Lists that may end with a separator

`%%` is `%` with one more separator allowed at the end, as lists typed
by hand often have.

<!-- recipe: ExampleGrammar_Parse_trailingSeparator -->
```go
strict := grammar.MustCompile(`grammar Strict { token TOP { <tag>+ % [ ',' \s* ] }; token tag { \w+ } }`)
loose := grammar.MustCompile(`grammar Loose { token TOP { <tag>+ %% [ ',' \s* ] }; token tag { \w+ } }`)
for _, g := range []*grammar.Grammar{strict, loose} {
	m := g.Parse("go, raku, sql,") // Parse matches the whole text, or nothing
	var tags []string
	for _, tag := range m.At("tag").AV().All() {
		tags = append(tags, tag.At("~").Str())
	}
	fmt.Printf("%s: %v %q\n", g.Name(), m.Defined(), tags)
}
```

```
Strict: false []
Loose: true ["go" "raku" "sql"]
```

`Parse` matches the whole text or nothing, which is how you check that
a field holds a list and nothing else: the strict grammar can't account
for the last comma, so it doesn't match at all.

### Repeats, and the start and end of the text

`x ** 1..2` matches `x` once or twice, and `x ** 3` exactly three times.
`^` and `$` match only at the very start and end of the text, so the
same postcode rule can find a postcode in a sentence, or, between `^`
and `$`, check that a form's field is a postcode and nothing else.

<!-- recipe: ExampleGrammar_FindAll_postcodes -->
```go
find := grammar.MustCompile(`
grammar Postcode {
    token TOP { <[A..Z]> ** 1..2 \d <[A..Z\d]>? \s \d <[A..Z]> ** 2 }
}`)
var found []string
for _, m := range find.FindAll("Offices: EC1A 1BB (Old Street) and SW1A 2AA.").All() {
	found = append(found, m.At("~").Str())
}
fmt.Printf("%q\n", found)

field := grammar.MustCompile(`
grammar Field is Postcode {
    token TOP { ^ <postcode> $ }
    token postcode { <[A..Z]> ** 1..2 \d <[A..Z\d]>? \s \d <[A..Z]> ** 2 }
}`, find)
for _, input := range []string{"EC1A 1BB", "EC1A 1BB (Old Street)"} {
	fmt.Printf("%q %v\n", input, field.Find(input).Defined())
}
```

```
["EC1A 1BB" "SW1A 2AA"]
"EC1A 1BB" true
"EC1A 1BB (Old Street)" false
```

`grammar Field is Postcode` makes a grammar that extends another:
`Field` has `Postcode`'s rules, and adds its own. Passing `find` to
`MustCompile` is how the new grammar finds its parent. `Defined` says
whether there was a match.

### Words and lines

`<<` matches where a word starts and `>>` where one ends, so `<< Java >>`
is Java the word, not the start of JavaScript. `^^` matches at the
start of any line, which is how you find a description's headings, and
`$$` at the end of one.

<!-- recipe: ExampleGrammar_FindAll_wordsAndLines -->
```go
java := grammar.MustCompile(`grammar Java { token TOP { << Java >> } }`)
fmt.Println(java.FindAll("Java and JavaScript, not Javanese; Java.").Length())

heading := grammar.MustCompile(`
grammar Heading {
    token TOP     { ^^ \h* <heading> ':' }
    token heading { <:Lu> <-[:\n]>* }
}`)
description := "About us: we hire.\nRequirements: Go, SQL.\nNice to have: Raku: any.\n  Benefits: lots."
var headings []string
for _, m := range heading.FindAll(description).All() {
	headings = append(headings, m.At("heading.~").Str())
}
fmt.Printf("%q\n", headings)
```

```
2
["About us" "Requirements" "Nice to have" "Benefits"]
```

`\h` is a horizontal space, a space or a tab, so a heading may be
indented. `Length` counts the matches.

### Looking ahead and behind

Sometimes what decides a match is next to it. `<!before …>` fails if
what follows matches, without matching it, so a figure followed by
"bonus" isn't taken as pay, and `<?before …>` is its opposite.
`<?after …>` succeeds only if what comes just before matches, and
`<!after …>` only if it doesn't, so you can pick out the figures that
come after "up to".

<!-- recipe: ExampleGrammar_FindAll_lookarounds -->
```go
pay := grammar.MustCompile(`
grammar Pay {
    token TOP { '£' \d+ <[kK]>? <!before \s* bonus> }
}`)
upTo := grammar.MustCompile(`
grammar UpTo {
    token TOP { <?after :i 'up to ' > '£' \d+ k? }
}`)
for _, c := range []struct {
	g    *grammar.Grammar
	text string
}{
	{pay, "£45k basic, plus a £5k bonus, and £2k relocation."},
	{upTo, "From £40k, up to £60k for the right person. Up to £5k bonus."},
} {
	var found []string
	for _, m := range c.g.FindAll(c.text).All() {
		found = append(found, m.At("~").Str())
	}
	fmt.Printf("%s: %q\n", c.g.Name(), found)
}
```

```
Pay: ["£45k" "£2k"]
UpTo: ["£60k" "£5k"]
```

The tour's grammar found the bonus as pay; this is one way to leave it
out.

### Brackets that belong together

`'(' ~ ')' x` is `'(' x ')'`, with the brackets written together, so the
rule reads as "something in brackets". When the closing bracket is
missing, `ParseErr` names the opening one it was for, as the
reference's [Inside a rule](REFERENCE.md#inside-a-rule) says.

<!-- recipe: ExampleGrammar_FindAll_brackets -->
```go
g := grammar.MustCompile(`
grammar Arrangement {
    token TOP  { '(' ~ ')' <mode> }
    token mode { :i [ remote | hybrid | 'on-site' ] }
}`)
var modes []string
for _, m := range g.FindAll("Senior SWE (Hybrid) - London (on-site) (full-time)").All() {
	modes = append(modes, m.At("mode.~").Str())
}
fmt.Printf("%q\n", modes)
```

```
["Hybrid" "on-site"]
```

The "(full-time)" isn't a workplace, so it isn't matched.

### Captures by position

Round brackets capture what they match by position, as a regex's do:
`0`, `1`, `2` and on. Unlike a regex's, each is a match of its own, with
its own captures, so `$<end>=( … )` captures the end time by name, with
its hour, minutes and am or pm inside it, numbered from `0` again.

<!-- recipe: ExampleGrammar_FindAll_hours -->
```go
g := grammar.MustCompile(`
grammar Hours {
    token TOP { (\d+) [ ':' (\d\d) ]? \s* (<[ap]>m) \s* [ '-' | '–' | to ] \s*
                $<end>=( (\d+) [ ':' (\d\d) ]? \s* (<[ap]>m) ) }
}`)
// clock reads a time from its three captures, the minutes left out
// when they're "00", which reads as undef when it's missing.
clock := func(t *scalar.SV) string {
	return t.At("0.~").Str() + ":" + t.At("1.~").Or("00").Str() + t.At("2.~").Str()
}
for _, m := range g.FindAll("Hours: 9am - 5:30pm, Fridays 8:30am to 4pm.").All() {
	fmt.Println(clock(m), "to", clock(m.At("end")))
}
```

```
9:00am to 5:30pm
8:30am to 4:00pm
```

`Or` gives a value to use in place of one that's missing: the minutes
are optional, and missing on "9am".

### Matching the same text again

`$<q>` matches, again, exactly the text the capture `q` matched, so a
title opened with a double quote must close with one too.

<!-- recipe: ExampleGrammar_FindAll_backreference -->
```go
g := grammar.MustCompile(`
grammar Quoted {
    token TOP { $<q>=<['"]> $<title>=[ <-['"]>+ ] $<q> }
}`)
var titles []string
for _, m := range g.FindAll(`Role: "Data Engineer", or 'Analyst" (quotes that don't pair).`).All() {
	titles = append(titles, m.At("title.~").Str())
}
fmt.Printf("%q\n", titles)
```

```
["Data Engineer"]
```

'Analyst" opens with one kind of quote and closes with the other, so it
isn't a title.

### Naming a capture once

You met `<min=money>` in the tour, and saw the match keep it under
`money` too, as Raku does. `<min=.amount>` captures it as `min` only,
so the match holds what you named and nothing else. `<.sep>`, without a
name, captures nothing at all.

<!-- recipe: ExampleGrammar_Parse_aliases -->
```go
both := grammar.MustCompile(`
grammar Both {
    token TOP    { <min=amount> \s* '-' \s* <max=amount> }
    token amount { \d+ }
}`)
only := grammar.MustCompile(`
grammar Only {
    token TOP    { <min=.amount> \s* '-' \s* <max=.amount> }
    token amount { \d+ }
}`)
for _, g := range []*grammar.Grammar{both, only} {
	m := g.Parse("30 - 40")
	fmt.Println(g.Name(), m.At("min.~"), m.At("max.~"), m.At("amount").Defined())
}
```

```
Both 30 40 true
Only 30 40 false
```

### A capture that's always there

`<?>` always matches, matching no text, and `<!>` never does. After
`||`, `$<per>=[ <?> ]` is a fallback that captures nothing, so `per` is
always there: the period when the text gives one, and empty when it
doesn't.

<!-- recipe: ExampleGrammar_FindAll_emptyCapture -->
```go
g := grammar.MustCompile(`
grammar Rate {
    token TOP { '£' $<amount>=[ \d+ ] [ \s* $<per>=[ :i per \s+ [ hour | day ] ] || $<per>=[ <?> ] ] }
}`)
for _, m := range g.FindAll("£18 per hour, £150 a shift, £400 per day").All() {
	fmt.Printf("%s %q\n", m.At("amount.~"), m.At("per.~").Str())
}
```

```
18 "per hour"
150 ""
400 "per day"
```

### Giving back: tokens and regexes

A `token` never gives back what one of its parts matched, so `\w+`
takes the whole of "Engineering", and there's no "ing" left for
`'ing'`. A `regex` gives back, a character at a time, until the rest
can match, as a Perl regex does. Giving back costs time, and most rules
don't need it, which is why the tour used tokens. Inside a regex, `:r`
stops it giving back from there on, and `\w+:` stops it for that part
alone.

<!-- recipe: ExampleGrammar_FindAll_backtracking -->
```go
text := "Engineering and testing"
for _, src := range []string{
	`grammar Token   { token TOP { \w+ 'ing' } }`,
	`grammar Regex   { regex TOP { \w+ 'ing' } }`,
	`grammar Ratchet { regex TOP { :r \w+ 'ing' } }`,
	`grammar Keep    { regex TOP { \w+: 'ing' } }`,
} {
	g := grammar.MustCompile(src)
	var found []string
	for _, m := range g.FindAll(text).All() {
		found = append(found, m.At("~").Str())
	}
	fmt.Printf("%s: %q\n", g.Name(), found)
}
```

```
Token: []
Regex: ["Engineering" "testing"]
Ratchet: []
Keep: []
```

### As few as possible

`.` matches any character at all. `.*` matches as many as it can, and
gives back only what it must, so it runs to the last `</b>`; `.*?`
matches as few as it can, so it stops at the first. Both are in a
`regex`, which can give back, as they need to.

<!-- recipe: ExampleGrammar_FindAll_frugal -->
```go
text := "<b>Salary</b>: £40k. <b>Hours</b>: 37.5"
for _, src := range []string{
	`grammar Greedy { regex TOP { '<b>' .* '</b>' } }`,
	`grammar Frugal { regex TOP { '<b>' .*? '</b>' } }`,
} {
	g := grammar.MustCompile(src)
	var found []string
	for _, m := range g.FindAll(text).All() {
		found = append(found, m.At("~").Str())
	}
	fmt.Printf("%s: %q\n", g.Name(), found)
}
```

```
Greedy: ["<b>Salary</b>: £40k. <b>Hours</b>"]
Frugal: ["<b>Salary</b>" "<b>Hours</b>"]
```

### Spaces that matter

In a token, spaces only help you read the rule. In a `rule`, a space
between two parts matches any amount of space in the text, so `per
annum` matches "per   annum" but not "perannum". `:s` does the same
inside a token, here with `:i` to ignore case as well.

<!-- recipe: ExampleGrammar_FindAll_significantSpaces -->
```go
text := "£40k per   annum, £30k perannum, £35k PER ANNUM"
for _, src := range []string{
	`grammar Rule  { rule TOP { per annum } }`,
	`grammar Token { token TOP { :i :s per annum } }`,
} {
	g := grammar.MustCompile(src)
	var found []string
	for _, m := range g.FindAll(text).All() {
		found = append(found, m.At("~").Str())
	}
	fmt.Printf("%s: %q\n", g.Name(), found)
}
```

```
Rule: ["per   annum"]
Token: ["per   annum" "PER ANNUM"]
```

### Two conditions at once

`x && y` matches only text that `x` and `y` both match, all of it. Each
condition is written on its own, so a reference that's made of capitals
and digits, holds at least one digit, and holds at least one capital,
is three short conditions rather than one regex that does it all.

<!-- recipe: ExampleGrammar_FindAll_conjunction -->
```go
g := grammar.MustCompile(`
grammar Reference {
    regex TOP { << [ <[A..Z0..9]>+ && .*? \d .* && .*? <[A..Z]> .* ] >> }
}`)
var found []string
for _, m := range g.FindAll("Quote ref JR104523 when you apply, ASAP, before 2027.").All() {
	found = append(found, m.At("~").Str())
}
fmt.Printf("%q\n", found)
```

```
["JR104523"]
```

### Word lists

A posting says where you'll work in many ways: "fully remote", "WFH",
"office-based". A word list holds the phrases, and each one's canonical
value, so the grammar matches any of them, the longest it can, and
hands back the canonical value as the rule's `made` value. `@where` in
the grammar is the list called `where`.

<!-- recipe: ExampleNewWordList_workplace -->
```go
where := grammar.NewWordList("where", grammar.FoldCase()).
	Add("Remote", "fully remote", "work from home", "WFH").
	Add("Hybrid", "flexible working").
	AddAs("On-site", "office-based", "in the office")
g := grammar.MustCompile(`
grammar Workplace {
    token TOP   { <where> }
    token where { << @where >> }
}`, where)
var found []string
for _, m := range g.FindAll("Fully remote or WFH; hybrid also fine. Office-based roles: none. On-site? No.").All() {
	found = append(found, m.At("where.made").Str())
}
fmt.Printf("%q\n", found)
```

```
["Remote" "Remote" "Hybrid" "On-site"]
```

`Add` takes a canonical value and its synonyms, and matches the
canonical value too, so "On-site?" would match if it were added that
way; `AddAs` gives a value to phrases without matching the value
itself. `FoldCase` ignores case. This is grammar going beyond Raku,
whose lists have no canonical values, so this recipe isn't compared
with Raku; the reference's [Word lists](REFERENCE.md#word-lists) has
the rest.

### Pattern lists

A pattern list is a list of patterns, each written as you'd write a
rule's body, and `<@hours>` matches the longest match of any of them.
The patterns can live outside the grammar, in a file or a table, and
change without the grammar changing.

<!-- recipe: ExampleMustPatternList_hours -->
```go
hours := grammar.MustPatternList("hours",
	`\d+ [ '.' \d+ ]? \s* :i [ hours? | hrs ]`,
	`:i [ full | part ] \- time`,
)
g := grammar.MustCompile(`grammar Hours { token TOP { <@hours> } }`, hours)
var found []string
for _, m := range g.FindAll("37.5 hours a week, full-time; 4 hrs on call. Part-time considered.").All() {
	found = append(found, m.At("~").Str())
}
fmt.Printf("%q\n", found)
```

```
["37.5 hours" "full-time" "4 hrs" "Part-time"]
```

`\-` is a hyphen: in a rule, a backslash before punctuation means the
character itself.

### Checks only code can make

A grammar says what text looks like, but not everything that makes it
right: a pay range should run upwards, and "£43,742 – £35,392" doesn't.
`<?{ name($/) }>` calls a Go function in the middle of the parse, with
the match so far, and the parse goes on only if it says yes. Here it's
inside the range's optional group, so a range that runs backwards isn't
taken, and each figure stands alone.

<!-- recipe: ExampleAssertion_orderedRange -->
```go
num := func(m *scalar.SV) float64 { return m.At("~").S(`,`, "", "gr").Num() }
ordered := grammar.Assertion("ordered", func(m *scalar.SV) bool {
	return num(m.At("min")) <= num(m.At("max"))
}, "min", "max")
g := grammar.MustCompile(`
grammar Band {
    token TOP { '£' <min=num> [ \s* '–' \s* '£' <max=num> <?{ ordered($/) }> ]? }
    token num { \d ** 1..3 [ ',' \d ** 3 ]* }
}`, ordered)
var found []string
for _, m := range g.FindAll("Band 5: £28,407 – £34,581. Band 6 (a typo): £43,742 – £35,392.").All() {
	found = append(found, m.At("~").Str())
}
fmt.Printf("%q\n", found)
```

```
["£28,407 – £34,581" "£43,742" "£35,392"]
```

`grammar.Assertion` names the function for the grammar, and says which
captures it reads, `min` and `max`, so only those are built for it.
The function reads text, so this recipe runs in Raku too, with the same
check written as a Raku sub.

## Getting values out

A grammar finds where things are. What you want in Go is values: numbers,
strings and structs. These recipes show the ways to get them, from
reading one capture to filling a slice of structs from every match.

### Reading a match

A match is ordinary [scalar](https://github.com/nukopian/scalar) data,
so you read it with scalar's methods. `At` takes a path of names
separated by dots, and a number picks one match from a list: `skill.0`
is the first skill. Reading something that isn't there gives undef,
never a crash, and `Or` gives a value to use instead.

<!-- recipe: ExampleGrammar_Subparse_reading -->
```go
g := grammar.MustCompile(`
grammar Skills {
    token TOP   { 'Skills:' \s* <skill>+ % [ \s* [ ',' | and ] \s* ] }
    token skill { <:L>+ <[+#]>* }
}`)
text := "Skills: Go, Raku and SQL. Nice to have: Rust."
m := g.Subparse(text)
fmt.Println(m.At("~"))
fmt.Println(m.At("skill.0.~"), m.At("skill.2.~"), m.At("skill.5.~").Or("(no sixth)"))
fmt.Println(g.Parse(text).Defined()) // Parse must match the whole text
```

```
Skills: Go, Raku and SQL
Go SQL (no sixth)
false
```

`Subparse` matches from the start of the text, and stops where the
grammar does; `Parse` must reach the end, so the same grammar fails on
the same text. `Find` searches for a match anywhere.

### Actions as methods

Step 7 gave its actions as a map. When a grammar has several, or you
want them tested on their own, write them as methods of a type: each is
named after its rule, `amount`'s as `Amount`, takes the rule's match,
and returns its made value. Actions run from the innermost rule out, so
`Money` can read the made value `Amount` returned.

<!-- recipe: ExampleActions_methods -->
```go
// RangeActions turns a pay range into numbers. Each method is an action,
// named after the rule it's for, and what it returns is that rule's made
// value.
type RangeActions struct{}

// Amount is called for each <amount>: "55,000" is 55000, and "45k" is
// 45000.
func (RangeActions) Amount(m *scalar.SV) any {
	n := m.At("num.~").S(`,`, "", "gr").Num()
	if m.At("k").Defined() {
		n *= 1000
	}
	return n
}

// Money is called for each <money>, after Amount, as actions run from the
// innermost rule out, so it can read the amount's made value.
func (RangeActions) Money(m *scalar.SV) any {
	return m.At("amount.made")
}

func ExampleActions_methods() {
	pay := grammar.MustCompile(`
grammar Pay {
    token TOP    { <min=money> [ \s* '–' \s* <max=money> ]? }
    token money  { '£' <amount> }
    token amount { <num> [ $<k>=[:i k] ]? }
    token num    { \d ** 1..3 [ ',' \d ** 3 ]* }
}`)
	m := pay.Find("Salary: £45k – £55,000, plus a bonus.", grammar.Actions(RangeActions{}))
	fmt.Println(m.At("min.made"), m.At("max.made"))
}
```

```
45000 55000
```

This recipe is a whole file, as a type and its methods sit outside any
function. In your program, the example function is your `main`.
`grammar.Actions(RangeActions{})` hands the methods to the parse.

### Plain data, and structs

`Values` reduces a match to plain data: each capture becomes its made
value if an action made one, or else a hash of its own captures, or
else its text. `To` does the same, then fills a struct from it,
matching fields to captures by name, ignoring case.

<!-- recipe: ExampleTo_title -->
```go
g := grammar.MustCompile(`
grammar Title {
    token TOP         { <seniority>? \s* <role> [ \s* '(' ~ ')' [ [ <arrangement> | <contract> ]+ % [ ',' \s* ] ] ]? }
    token seniority   { :i [ senior | junior | lead | principal ] }
    token role        { <:Lu> \w* [ \s+ <:Lu> \w* ]* }
    token arrangement { :i [ remote | hybrid | 'on-site' ] }
    token contract    { :i [ contract | permanent | 'fixed-term' ] }
}`)
m := g.Parse("Senior Data Engineer (Contract, Remote)")
fmt.Println(grammar.Values(m).Dump())

type Title struct {
	Seniority, Role       string
	Arrangement, Contract []string // inside a repeat, so lists
}
for _, text := range []string{"Senior Data Engineer (Contract, Remote)", "Data Engineer", "data engineer wanted!"} {
	t, err := grammar.To[Title](g.Parse(text))
	fmt.Printf("%+v %v %v\n", t, err, errors.Is(err, grammar.ErrNoMatch))
}
```

```
{
  arrangement => [
    "Remote",
  ],
  contract => [
    "Contract",
  ],
  role => "Data Engineer",
  seniority => "Senior",
}
{Seniority:Senior Role:Data Engineer Arrangement:[Remote] Contract:[Contract]} <nil> false
{Seniority: Role:Data Engineer Arrangement:[] Contract:[]} <nil> false
{Seniority: Role: Arrangement:[] Contract:[]} grammar: no match true
```

A capture inside a repeat, as `arrangement` and `contract` are here,
is a list, even when it matched once, so its field is a slice. A
capture that didn't match leaves its field empty. When there's no match
at all, `To` returns `grammar.ErrNoMatch`, so a failed parse isn't
mistaken for an empty title; `errors.Is` checks for it.

### Every match into a slice

`ToAll` is `To` for every match `FindAll` found, in order. A capture
by position has a number for its name, so a struct field takes it by a
`json` tag naming the number. `To` turns the text "5" into the `int` 5
for a field that wants a number.

<!-- recipe: ExampleToAll_bands -->
```go
g := grammar.MustCompile(`
grammar Band {
    token TOP { :i band \s* (\d) [ $<half>=[ <[ab]> ] ]? }
}`)
type Band struct {
	Number int `json:"0"`
	Half   string
}
bands, err := grammar.ToAll[Band](g.FindAll("Roles at Band 5, Band 6 and band 8a."))
fmt.Printf("%+v %v\n", bands, err)
```

```
[{Number:5 Half:} {Number:6 Half:} {Number:8 Half:a}] <nil>
```

### Captures in order

A match keeps each name's matches in the order they came, but not the
order of different names: it can't tell you whether the posting said
"(Contract, Remote)" or "(Remote, Contract)". `Caps` gives the captures
in the order the text has them, as Raku's `.caps` does. `Chunks` gives
the text between them as well, under `~`, so the chunks put the whole
text back together: here, marked up.

<!-- recipe: ExampleCaps_title -->
```go
g := grammar.MustCompile(`
grammar Title {
    token TOP         { <seniority>? \s* <role> [ \s* '(' ~ ')' [ [ <arrangement> | <contract> ]+ % [ ',' \s* ] ] ]? }
    token seniority   { :i [ senior | junior | lead | principal ] }
    token role        { <:Lu> \w* [ \s+ <:Lu> \w* ]* }
    token arrangement { :i [ remote | hybrid | 'on-site' ] }
    token contract    { :i [ contract | permanent | 'fixed-term' ] }
}`)
m := g.Parse("Senior Data Engineer (Contract, Remote)")
var caps []string
for name, c := range grammar.Caps(m) {
	caps = append(caps, fmt.Sprintf("%s=%q", name, c.At("~").Str()))
}
fmt.Println(strings.Join(caps, " "))

var marked strings.Builder
for name, c := range grammar.Chunks(m) {
	if name == "~" { // the text between captures
		marked.WriteString(c.Str())
		continue
	}
	fmt.Fprintf(&marked, "<%s>%s</%s>", name, c.At("~").Str(), name)
}
fmt.Println(marked.String())
```

```
seniority="Senior" role="Data Engineer" contract="Contract" arrangement="Remote"
<seniority>Senior</seniority> <role>Data Engineer</role> (<contract>Contract</contract>, <arrangement>Remote</arrangement>)
```

## Recipes

These recipes were written before the tour, and are being rewritten as
tested ones. They're checked by hand until then, and each prints what
its comments say. Those that use the tour's pay grammar call it `Pay`,
declared outside `main`:

```go
var Pay = grammar.MustCompile(`
grammar Pay {
    token TOP    { <min=money> [ <.sep> <max=money> ]? <period>? }
    token money  { '£' \s? <amount> }
    token amount { <num> [ $<k>=[:i k] ]? }
    token num    { \d ** 1..3 [ ',' \d ** 3 ]* [ '.' \d+ ]? }
    token sep    { \s* [ '-' | '–' | to ] \s* }
    token period { :i \s* [ 'p.a.' | pa | per \s+ [ annum | year | hour | day ] ] }
}`)
```

### Word lists from a synonym store

`WordLists` makes a word list of each set of synonym rules, in the format
Elasticsearch and Solr use, so the lists can come from wherever synonyms
are kept, rather than from code:

```go
// as they might come from a synonym store, one set of rules per list
stored := map[string]string{
	"units":     "Year, annum, pa, p.a.\nWeek, wk, pw\nHour, hr, ph",
	"seniority": "Senior, Snr, Sr\nJunior, Jnr, Jr",
}
uses, err := grammar.WordLists(stored, grammar.FoldCase())
if err != nil {
	return err
}
g, err := grammar.Compile(`
grammar Rate {
    token TOP  { '£' $<amount>=[ \d+ ] \s* [ per | a | '/' ]? \s* <unit> }
    token unit { @units }
}`, uses...)
if err != nil {
	return err
}
for _, text := range []string{"£450 per WK", "£18/hr", "£40000 p.a."} {
	m := g.Parse(text)
	fmt.Println(m.At("amount.~"), m.At("unit.made")) // made: the canonical value
}
// 450 Week
// 18 Hour
// 40000 Year
```

A list the grammar doesn't use, `seniority` here, is simply not called.
For titles, the same way, see [Titles](EXAMPLES.md#titles) in the
examples.

### The sections of a description

`Split` gives the text between a grammar's matches, with each match's
text in place between them, so a grammar of headings cuts a description
into sections:

```go
headings := grammar.MustCompile(`
grammar Headings {
    token TOP { <?after [ ^ | '.' \s+ ]> <heading> ':' }
    token heading { :i [ 'What you will do' | 'About you' | 'How to apply' ] }
}`)
text := "We're hiring. What you will do: lead a team. About you: you like Go. How to apply: email us."
pieces := headings.Split(text).StrSlice()
fmt.Printf("%q\n", pieces[0]) // before the first heading
for i := 1; i+1 < len(pieces); i += 2 {
	fmt.Printf("%-20s %q\n", strings.TrimSuffix(pieces[i], ":"), strings.TrimSpace(pieces[i+1]))
}
// "We're hiring. "
// What you will do     "lead a team."
// About you            "you like Go."
// How to apply         "email us."
```

The pieces alternate, text then heading, and there's always text before
the first heading and after the last, even if it's empty. The lookbehind,
`<?after …>`, means a heading counts only at the start of the text or
after a sentence. For a match's captures, rather than its text, use
`FindAll`.

### Sharing rules between grammars

A role is a library of rules. Compile it once, and pass it to each
grammar that uses it, so money is written once for both salary and bonus:

```go
money := grammar.MustCompile(`
role Money {
    token money  { '£' \s? <amount> }
    token amount { \d+ [ ',' \d ** 3 ]* $<k>=[:i k]? }
}`)
salary := grammar.MustCompile(`
grammar Salary does Money {
    token TOP { <min=money> \s* [ '-' | to ] \s* <max=money> }
}`, money)
bonus := grammar.MustCompile(`
grammar Bonus does Money {
    token TOP { :i bonus \s+ [ of | 'up to' ] \s+ <money> }
}`, money)

fmt.Println(salary.Find("Pay: £45k - £55,000 a year").At("max.~")) // £55,000
fmt.Println(bonus.Find("plus a bonus of £5k").At("money.~"))       // £5k
fmt.Println(bonus.Find("and a bonus up to £8k").At("money.~"))     // £8k
```

A grammar can also override a role's rule, by defining its own, and
inherit from another grammar with `is`. See [Roles](REFERENCE.md#roles).

### When a grammar won't match

`ParseErr` says where the parse got furthest, and what it expected
there, which is usually where the grammar and the text part company:

```go
for _, text := range []string{"£45k - 55,000", "£45k - £55,00", "£45k - £55k pa, DOE"} {
	_, err := Pay.ParseErr(text)
	fmt.Println(err)
}
// grammar Pay: line 1, column 8: expected <money>, found "55,000"
// grammar Pay: line 1, column 14: expected \d, found end of text
// grammar Pay: line 1, column 15: expected end of text, found ", DOE"
```

Then:

- **Check what Raku does.** A grammar here is Raku's syntax, so Rakudo
  can say whether it would match:
  `raku -e 'grammar Pay { … }; say Pay.parse("£45k - 55,000")'`.
  If Raku agrees, the grammar needs changing; if it doesn't, it may be a
  difference listed in [Differences from Raku](REFERENCE.md#differences-from-raku).
- **Check the assumptions.** Most surprises are a token not
  backtracking, or a space that means nothing: see
  [What you might assume](REFERENCE.md#what-you-might-assume).
- **Check a grammar built in Go.** `Compile` checks a grammar for
  mistakes, but one built in Go is only checked when first used. `Check`
  finds them sooner:
  ```go
  g := grammar.New("G").Token("TOP", grammar.Call("money"))
  fmt.Println(g.Check()) // grammar G: rule TOP calls <money>, which doesn't exist
  ```
- **Check the paths.** A misspelt capture reads undef, as one that
  didn't match does. `CheckPath` says whether a path can ever be
  defined, and if not, why; a test can check every path the program
  reads:
  ```go
  for _, path := range []string{"min.amount.num.~", "max.amount.num.~", "period.~"} {
      if err := Pay.CheckPath(path); err != nil {
          t.Error(err)
      }
  }
  fmt.Println(Pay.CheckPath("min.amont")) // grammar Pay: path "min.amont": rule money has no capture "amont" (it has: amount)
  ```
- **When a search finds nothing,** `FindErr` says why: of its attempts
  at each position, the one that got furthest past where it started, and
  what it expected there. See
  [Why nothing was found](REFERENCE.md#why-nothing-was-found-finderr-and-findallerr).
  ```go
  _, err := Pay.FindErr("Salary: £ TBC. Hours: 37.5 per week")
  fmt.Println(err)
  // grammar Pay: line 1, column 11: expected <amount>, found "TBC. Hours: 37.5 per" (trying from line 1, column 9)
  ```
- **A match that runs away** stops at `StepLimit` or `DepthLimit`, which
  `ParseErr` and `FindErr` return as an error. See
  [Runaway matches](REFERENCE.md#runaway-matches).

- **Watch it.** `Trace` prints each rule as it's tried, indented by
  depth, with what it matched or `* FAIL`, as Raku's `Grammar::Tracer`
  does:
  ```go
  Pay.Parse("£45k per annum", grammar.Trace(os.Stdout))
  ```
  ```
  TOP
  |  money
  |  |  amount
  |  |  |  num
  |  |  |  * MATCH "45"
  |  |  * MATCH "45k"
  |  * MATCH "£45k"
  |  sep
  |  * FAIL
  |  period
  |  * MATCH " per annum"
  * MATCH "£45k per annum"
  ```
  See [Watching a parse](REFERENCE.md#watching-a-parse-trace).

## A regex or a grammar?

The same job, pay from a short text, with a regex and with the `Pay`
grammar. Both give the same answers on these inputs:

```go
var payRe = regexp.MustCompile(`£\s?(\d{1,3}(?:,\d{3})*(?:\.\d+)?)([kK])?(?:\s*(?:-|–|to)\s*£\s?(\d{1,3}(?:,\d{3})*(?:\.\d+)?)([kK])?)?(?:\s*((?i:p\.a\.|pa|per\s+(?:annum|year|hour|day))))?`)

amount := func(num, k string) float64 {
	n, _ := strconv.ParseFloat(strings.ReplaceAll(num, ",", ""), 64)
	if k != "" {
		n *= 1000
	}
	return n
}
sm := payRe.FindStringSubmatch("£45k – £55,000 per annum")
fmt.Println(amount(sm[1], sm[2]), amount(sm[3], sm[4]), sm[5]) // 45000 55000 per annum
```

| Text | Regex | Grammar |
|---|---|---|
| `£45k – £55,000 per annum` | 45000–55000, per annum | 45000–55000, per annum |
| `£18.50 per hour` | 18.5, per hour | 18.5, per hour |
| `£30,000 to £35,000 pa` | 30000–35000, pa | 30000–35000, pa |
| `from £21k` | 21000 | 21000 |

The regex is shorter, and for one pattern that's what to use. The grammar
names each part, `<money>`, `<amount>`, `<period>`, so a change is made to
one readable rule, and a part is used again rather than copied, as the
regex repeats the amount pattern for the second figure. The captures come
back as a tree, `min.amount.~`, not numbered groups, and actions and `To`
turn them into values. When a text doesn't match, `ParseErr` says where
and why; the regex just doesn't match. See
[When not to use it](../README.md#when-not-to-use-it) for when the regex
is the better choice.
