# grammar: a guided tour

This guide teaches you to pull facts out of messy text with
[grammar](../README.md), starting from nothing. You don't need to know
Raku, the programming language whose grammars grammar brings to Go (it
began as Perl 6, and its grammars grew out of Perl's regexes), or to
have written a parser before. Nor do you need to know Go well: the guide explains its Go as it
goes, so if you've written a little code in any language, you have all
you need.

It starts with your first program, set up from scratch, then a tour:
one grammar, for the pay in a job posting, built a step at a time, so
you can see what each piece adds. Recipes follow, for
the jobs you'll meet once you start, then the same jobs done with a
regex, and with a parser generator, for when either would serve you
better.

Every program and grammar in the tour and the recipes, and every line
of output under them, runs as a test each time grammar changes. Each
recipe ends with its whole program, folded away, to save and run as it
stands. Each
grammar is run in Raku too, to check it matches as Raku does, unless
it uses a word list's options that go beyond Raku, as a few say. If the
guide says a grammar prints something, it does.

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
  - [A rule that takes arguments](#a-rule-that-takes-arguments)
  - [A value for every rule](#a-value-for-every-rule)
  - [Naming a capture once](#naming-a-capture-once)
  - [A capture that's always there](#a-capture-thats-always-there)
  - [Giving back: tokens and regexes](#giving-back-tokens-and-regexes)
  - [Giving back in one place](#giving-back-in-one-place)
  - [As few as possible](#as-few-as-possible)
  - [Spaces that matter](#spaces-that-matter)
  - [Two conditions at once](#two-conditions-at-once)
  - [Word lists](#word-lists)
  - [Other forms of a phrase](#other-forms-of-a-phrase)
  - [Pattern lists](#pattern-lists)
  - [Checks only code can make](#checks-only-code-can-make)
- [Getting values out](#getting-values-out)
  - [Reading a match](#reading-a-match)
  - [Actions as methods](#actions-as-methods)
  - [Plain data, and structs](#plain-data-and-structs)
  - [Every match into a slice](#every-match-into-a-slice)
  - [Captures in order](#captures-in-order)
  - [Plain Go values, sooner](#plain-go-values-sooner)
  - [A path, or a default](#a-path-or-a-default)
  - [Structs, sooner](#structs-sooner)
  - [Native checks](#native-checks)
  - [Native calls that say why](#native-calls-that-say-why)
  - [Declaring a grammar native](#declaring-a-grammar-native)
- [Real postings](#real-postings)
  - [Job titles](#job-titles)
  - [A title, part by part](#a-title-part-by-part)
  - [Checking a word list](#checking-a-word-list)
  - [Changing a word list while a program runs](#changing-a-word-list-while-a-program-runs)
  - [Headings that name something else](#headings-that-name-something-else)
  - [Rates from a synonym store](#rates-from-a-synonym-store)
  - [Working hours](#working-hours)
  - [Cutting a description into sections](#cutting-a-description-into-sections)
  - [Sections with their headings](#sections-with-their-headings)
  - [Sharing rules between grammars](#sharing-rules-between-grammars)
  - [Showing a grammar to others](#showing-a-grammar-to-others)
  - [Starting from EBNF](#starting-from-ebnf)
- [When a grammar won't match](#when-a-grammar-wont-match)
  - [Where it failed](#where-it-failed)
  - [When a search finds nothing](#when-a-search-finds-nothing)
  - [Paths that can't match](#paths-that-cant-match)
  - [Watching a parse](#watching-a-parse)
- [Grammars built in Go](#grammars-built-in-go)
  - [A grammar in Go](#a-grammar-in-go)
  - [Parameters in Go](#parameters-in-go)
  - [Variables in Go](#variables-in-go)
  - [Finding mistakes sooner](#finding-mistakes-sooner)
  - [Roles, protos and extensions in Go](#roles-protos-and-extensions-in-go)
  - [Every piece of the syntax in Go](#every-piece-of-the-syntax-in-go)
- [Speed and limits](#speed-and-limits)
  - [Runaway matches](#runaway-matches)
  - [Overlapping matches](#overlapping-matches)
  - [Every way of matching](#every-way-of-matching)
  - [Starting somewhere else](#starting-somewhere-else)
  - [Regexes you already have](#regexes-you-already-have)
- [Coming from Raku](#coming-from-raku)
  - [Parse, subparse and match](#parse-subparse-and-match)
  - [Actions](#actions)
  - [Lists of captures](#lists-of-captures)
  - [Synonyms](#synonyms)
  - [Caps and chunks](#caps-and-chunks)
  - [Split](#split)
  - [Overlaps](#overlaps)
  - [Every way, exhaustively](#every-way-exhaustively)
  - [Another rule, another place](#another-rule-another-place)
- [A regex or a grammar?](#a-regex-or-a-grammar)
  - [One pattern](#one-pattern)
  - [Pay, both ways](#pay-both-ways)
  - [The longest alternative](#the-longest-alternative)
  - [Lists](#lists)
  - [Synonyms and a map](#synonyms-and-a-map)
  - [Phrases that overlap](#phrases-that-overlap)
  - [Which to use](#which-to-use)
- [A grammar or a parser generator?](#a-grammar-or-a-parser-generator)
  - [Setting up for Participle](#setting-up-for-participle)
  - [Pay, parsed both ways](#pay-parsed-both-ways)
  - [What it shows](#what-it-shows)
  - [A query language, parsed both ways](#a-query-language-parsed-both-ways)
  - [What the query shows](#what-the-query-shows)
  - [Choosing between them](#choosing-between-them)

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

<details>
<summary>The whole program</summary>

```go
package main

import (
	"fmt"
	"strings"

	"github.com/nukopian/grammar"
	"github.com/nukopian/scalar"
)

// The tour's pay grammar, with actions that make numbers of its amounts,
// and To filling a struct from each match.
func main() {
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
}
```

</details>

This is the inside of a `main` function, as every recipe in this guide
is. To run it, open "The whole program" under it, and save that as your
`main.go`: it has the `package` line, the imports the recipe needs, and
anything it shares with other recipes. Here's what may be new:

- **`grammar.Actions(map[string]func(*scalar.SV) any{ … })`:** the
  actions, as a map from each rule's name to its function. Each
  function is written in place, `func(m *scalar.SV) any { … }`: it's
  given a match, `m`, and returns a value of any type it likes. A match
  is a `*scalar.SV`, one of scalar's values, which is where `At` comes
  from.
- **The `amount` action** does the arithmetic. `S` is scalar's
  search and replace: `S(`,`, "", "gr")` replaces each comma in `num`'s
  text with nothing, every one (`g`) rather than the first, and returns
  the result (`r`). `Num` reads what's left as a number; then it multiplies by a thousand when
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
inside of a `main` function, as step 7 was, with its whole program
folded away beneath it. Each runs as a test, and in Raku too, but for
one that goes beyond Raku, which says so.

### Longest or first

A regex's `|` takes the first alternative that matches, so the order
you write them in matters, and "remote" can win over "remote first". A
grammar's `|` tries whichever could match the most text first, wherever
it is in the list, so you can write alternatives in any order. When you do want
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

<details>
<summary>The whole program</summary>

```go
package main

import (
	"fmt"

	"github.com/nukopian/grammar"
)

// | takes the longest alternative, wherever it is in the list; || takes
// the first that matches, as a regex's | does.
func main() {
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
}
```

</details>

`Name` gives each grammar's name, as its source declares it.

What `|` compares is how far each alternative could match by looking at
characters alone. It stops looking at anything that takes more than
that, such as a lookahead, `{}` or, in a `rule`, the space between two
words. Then the alternatives' order can matter after all. Here both start
with "sales", which is as far as `|` looks, so they tie, and the first
one written wins:

<!-- recipe: ExampleGrammar_Find_phrasesInARule -->
```go
words := grammar.MustCompile(`
grammar Words {
    rule TOP { :i [ sales assistant | sales assistant manager ] }
}`)
quoted := grammar.MustCompile(`
grammar Quoted {
    rule TOP { :i [ 'sales assistant' | 'sales assistant manager' ] }
}`)
posting := "Sales Assistant Manager, Leeds"
for _, g := range []*grammar.Grammar{words, quoted} {
	fmt.Printf("%s: %q\n", g.Name(), g.Find(posting).At("~").Str())
}
```

```
Words: "Sales Assistant "
Quoted: "Sales Assistant Manager"
```

<details>
<summary>The whole program</summary>

```go
package main

import (
	"fmt"

	"github.com/nukopian/grammar"
)

// In a rule, a space ends what | compares, so phrases that start with the
// same word tie, and the first written is tried first. Quoted, each is
// compared whole.
func main() {
	words := grammar.MustCompile(`
grammar Words {
    rule TOP { :i [ sales assistant | sales assistant manager ] }
}`)
	quoted := grammar.MustCompile(`
grammar Quoted {
    rule TOP { :i [ 'sales assistant' | 'sales assistant manager' ] }
}`)
	posting := "Sales Assistant Manager, Leeds"
	for _, g := range []*grammar.Grammar{words, quoted} {
		fmt.Printf("%s: %q\n", g.Name(), g.Find(posting).At("~").Str())
	}
}
```

</details>

Quoted, a phrase is one piece, and is compared whole. Writing the longer
one first would do as well, and so would a [word list](#word-lists),
which takes its longest phrase. A `token` whose alternatives are
plain text never has the problem. The reference has [everything that
stops `|` looking](REFERENCE.md#one-thing-or-another-or-both).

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

<details>
<summary>The whole program</summary>

```go
package main

import (
	"fmt"

	"github.com/nukopian/grammar"
)

// A character class matches one character from a set; a Unicode property
// matches one of a kind, such as any currency symbol.
func main() {
	g := grammar.MustCompile(`
grammar DayRate {
    token TOP { <:Sc> \s? \d+ [ '.' \d ** 2 ]? }
}`)
	var found []string
	for _, m := range g.FindAll("Day rate: £450, €500 or $520.50, depending on the client.").All() {
		found = append(found, m.At("~").Str())
	}
	fmt.Printf("%q\n", found)
}
```

</details>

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

<details>
<summary>The whole program</summary>

```go
package main

import (
	"fmt"

	"github.com/nukopian/grammar"
)

// x+ % sep matches one or more x with sep between them, so a list's
// commas and "and"s need no special case for the first item or the last.
func main() {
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
}
```

</details>

`Find` finds the first match anywhere in the text. A rule captured
more than once, as `skill` is, is a list, and `AV().All()` goes through
it. In a class, `#` is just a character, so `<[+#]>*` lets C++ and C#
through.

Quote a separator that's a word, or put it in brackets, as `and` is here.
In Raku, and so in grammar, a bare word after `%` is taken a letter at a
time: `<skill>+ % and` is separated by `a`, with `nd` to match after the
list. Write `% 'and'` or `% [ and ]`. An error that expects `'a'` where you
meant `'and'` is the sign of it.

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

<details>
<summary>The whole program</summary>

```go
package main

import (
	"fmt"

	"github.com/nukopian/grammar"
)

// x+ %% ',' is x+ % ',' with a separator allowed at the end too, as a
// list typed by hand often has.
func main() {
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
}
```

</details>

`Parse` matches the whole text or nothing, and `Defined` says whether
there was a match. That's how you check that a field holds a list and
nothing else: the strict grammar can't account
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

<details>
<summary>The whole program</summary>

```go
package main

import (
	"fmt"

	"github.com/nukopian/grammar"
)

// x ** 1..2 matches x once or twice; ^ and $ match only at the start and
// end of the text, so the same rule both finds a postcode in a sentence
// and checks that a form's field is one, and nothing else.
func main() {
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
}
```

</details>

`grammar Field is Postcode` makes a grammar that extends another:
`Field` has `Postcode`'s rules, and adds its own. Passing `find` to
`MustCompile` is how the new grammar finds its parent.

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

<details>
<summary>The whole program</summary>

```go
package main

import (
	"fmt"

	"github.com/nukopian/grammar"
)

// << and >> match where a word starts and ends, so Java isn't found in
// JavaScript; ^^ matches at the start of each line.
func main() {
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
}
```

</details>

`\h` is a horizontal space, a space or a tab, so a heading may be
indented. `Length` counts the matches.

### Looking ahead and behind

Sometimes what decides a match is next to it. `<!before …>` fails if
what follows matches, without matching it, so a figure followed by
"bonus" isn't taken as pay, and `<?before …>` is its opposite.
`<?after …>` succeeds only if what comes just before matches, and
`<!after …>` only if it doesn't, so you can pick out the figures that
come after "up to". Both look for any way that what's just before could match,
even in a `token`, so nothing slips past them; the reference has [the
detail](REFERENCE.md#looking-behind).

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

<details>
<summary>The whole program</summary>

```go
package main

import (
	"fmt"

	"github.com/nukopian/grammar"
)

// <!before …> fails when what follows matches, without matching it, so a
// figure followed by "bonus" isn't pay; <?after …> succeeds only when
// what comes just before matches.
func main() {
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
}
```

</details>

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

<details>
<summary>The whole program</summary>

```go
package main

import (
	"fmt"

	"github.com/nukopian/grammar"
)

// '(' ~ ')' x matches x between brackets, the pair written together so it
// reads as one.
func main() {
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
}
```

</details>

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

<details>
<summary>The whole program</summary>

```go
package main

import (
	"fmt"

	"github.com/nukopian/grammar"
	"github.com/nukopian/scalar"
)

// ( … ) captures by position, as 0, 1, 2 and on, and $<end>=( … ) by name,
// each with captures of its own inside.
func main() {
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
}
```

</details>

A capture that didn't match reads as undef, scalar's word for no value,
and `Or` gives a value to use in its place: the minutes are optional,
and missing on "9am".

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

<details>
<summary>The whole program</summary>

```go
package main

import (
	"fmt"

	"github.com/nukopian/grammar"
)

// $<q> matches again exactly what the capture q matched, so a title
// opened with one kind of quote must close with the same.
func main() {
	g := grammar.MustCompile(`
grammar Quoted {
    token TOP { $<q>=<['"]> $<title>=[ <-['"]>+ ] $<q> }
}`)
	var titles []string
	for _, m := range g.FindAll(`Role: "Data Engineer", or 'Analyst" (quotes that don't pair).`).All() {
		titles = append(titles, m.At("title.~").Str())
	}
	fmt.Printf("%q\n", titles)
}
```

</details>

'Analyst" opens with one kind of quote and closes with the other, so it
isn't a title.

### A rule that takes arguments

A posting is full of labelled fields: salary, hours, location. Rather than
write a rule for each, write one that's told the label.

<!-- recipe: ExampleCompile_parameters -->
```go
g := grammar.MustCompile(`
grammar Posting {
    token TOP { <salary=.field('Salary')> \n <hours=.field('Hours', ' =', 'hours')> }
    token field($label, $sep = ':', $unit?) {
        $label $sep \h* $<value>=[ \N+? ] [ \h* $unit ]? $$
    }
}`)
m := g.Parse("Salary: £45k\nHours = 37.5 hours")
fmt.Printf("%q\n", m.At("salary.value.~").Str())
fmt.Printf("%q\n", m.At("hours.value.~").Str())
```

```
"£45k"
"37.5"
```

<details>
<summary>The whole program</summary>

```go
package main

import (
	"fmt"

	"github.com/nukopian/grammar"
)

// A rule that takes arguments: field matches any labelled field, given its
// label, what comes between the two if it isn't a colon, and a unit to
// leave out of the value, if there is one.
func main() {
	g := grammar.MustCompile(`
grammar Posting {
    token TOP { <salary=.field('Salary')> \n <hours=.field('Hours', ' =', 'hours')> }
    token field($label, $sep = ':', $unit?) {
        $label $sep \h* $<value>=[ \N+? ] [ \h* $unit ]? $$
    }
}`)
	m := g.Parse("Salary: £45k\nHours = 37.5 hours")
	fmt.Printf("%q\n", m.At("salary.value.~").Str())
	fmt.Printf("%q\n", m.At("hours.value.~").Str())
}
```

</details>

`field` has three parameters, and matches the text it's given for each.
`$sep` has a default, so the salary's call leaves it out. `$unit`, with a
`?`, can be left out too, and then matches nothing, so the brackets around
it are skipped. The text can have any characters in it: "C++" as a label
means C and two plus signs.

A parameter can go in a string in double quotes too, which is how a rule
passes on a little more than it was given. That's all it takes to read a
list nested by its indentation:

<!-- recipe: ExampleCompile_indentation -->
```go
g := grammar.MustCompile(`
grammar Skills {
    token TOP { <item('')>+ }
    token item($indent) { $indent '- ' $<name>=[ \N+ ] \n <item("$indent  ")>* }
}`)
m := g.Parse(`- Languages
  - Go
  - Raku
- Databases
  - SQL
    - Postgres
`)
var show func(items []*scalar.SV, depth int)
show = func(items []*scalar.SV, depth int) {
	for _, item := range items {
		fmt.Printf("%d %s\n", depth, item.At("name.~"))
		show(item.At("item").AV().Items(), depth+1)
	}
}
show(m.At("item").AV().Items(), 1)
```

```
1 Languages
2 Go
2 Raku
1 Databases
2 SQL
3 Postgres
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

// A list nested by its indentation: each level passes on its own, and two
// spaces more, so an item belongs to the one it's indented under.
func main() {
	g := grammar.MustCompile(`
grammar Skills {
    token TOP { <item('')>+ }
    token item($indent) { $indent '- ' $<name>=[ \N+ ] \n <item("$indent  ")>* }
}`)
	m := g.Parse(`- Languages
  - Go
  - Raku
- Databases
  - SQL
    - Postgres
`)
	var show func(items []*scalar.SV, depth int)
	show = func(items []*scalar.SV, depth int) {
		for _, item := range items {
			fmt.Printf("%d %s\n", depth, item.At("name.~"))
			show(item.At("item").AV().Items(), depth+1)
		}
	}
	show(m.At("item").AV().Items(), 1)
}
```

</details>

Each `item` matches the items below it with its own indent and two more
spaces, so "Postgres" goes under "SQL", and "Databases", with no indent,
starts again at the top.

You can pass on what a rule has just matched, such as a mark that has to
be matched again at the other end:

<!-- recipe: ExampleCompile_passedCapture -->
```go
const quoted = `
grammar Quoted {
    token TOP { <open> $<title>=[ \w+ ] {} <close($<open>)> }
    token open { '"' | '*' }
    token close($mark) { $mark }
}`
g := grammar.MustCompile(quoted)
fmt.Println(g.Find(`Role: "Analyst*, *Engineer*`).At("title.~"))
_, err := grammar.Compile(strings.Replace(quoted, "{}", "", 1))
fmt.Println(err)
```

```
Engineer
grammar: line 3, column 60: in TOP: $<open> isn't ready to use here, as in Raku: put {} between its capture and here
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

// A capture passed to a rule, which needs an empty block, {}, between the
// two, in Raku as here.
func main() {
	const quoted = `
grammar Quoted {
    token TOP { <open> $<title>=[ \w+ ] {} <close($<open>)> }
    token open { '"' | '*' }
    token close($mark) { $mark }
}`
	g := grammar.MustCompile(quoted)
	fmt.Println(g.Find(`Role: "Analyst*, *Engineer*`).At("title.~"))
	_, err := grammar.Compile(strings.Replace(quoted, "{}", "", 1))
	fmt.Println(err)
}
```

</details>

The `{}` is an empty block of Raku code, which does nothing itself. Raku
brings a rule's captures up to date only when it runs some code, so without
one, `$<open>` would have nothing in it. Raku doesn't tell you; the match
just fails. Here, the grammar won't compile until you add it.

Go can pass a value too, to the rule a match starts at. This grammar finds
pay in whichever currency you ask for:

<!-- recipe: ExampleArgs -->
```go
pay := grammar.MustCompile(`
grammar Pay {
    token TOP($currency) { $currency <amount> }
    token amount { \d+ k? }
}`)
text := "£45k in London, €50k in Dublin or US$60k in Austin"
for _, currency := range []string{"£", "€", "US$"} {
	fmt.Println(currency, pay.Find(text, grammar.Args(currency)).At("amount.~"))
}
```

```
£ 45k
€ 50k
US$ 60k
```

<details>
<summary>The whole program</summary>

```go
package main

import (
	"fmt"

	"github.com/nukopian/grammar"
)

// One grammar for every currency: the rule a search starts at takes the
// currency, and Args gives it.
func main() {
	pay := grammar.MustCompile(`
grammar Pay {
    token TOP($currency) { $currency <amount> }
    token amount { \d+ k? }
}`)
	text := "£45k in London, €50k in Dublin or US$60k in Austin"
	for _, currency := range []string{"£", "€", "US$"} {
		fmt.Println(currency, pay.Find(text, grammar.Args(currency)).At("amount.~"))
	}
}
```

</details>

You compile it once, and `Args` gives `TOP` its currency at each search.

### A value for every rule

A rule can have variables of its own, too. `:my $sep = ' | ';` declares one,
and the rest of the rule can use it, so a separator that comes up twice is
written once:

<!-- recipe: ExampleCompile_variable -->
```go
g := grammar.MustCompile(`
grammar Line {
    token TOP { :my $sep = ' | '; <title> $sep <place> $sep <pay> }
    token title { [ \w+ ]+ % ' ' }
    token place { \w+ }
    token pay   { '£' \d+ k }
}`)
m := g.Parse("Staff Nurse | Leeds | £31k")
fmt.Println(m.At("title.~"), "in", m.At("place.~"), "for", m.At("pay.~"))
```

```
Staff Nurse in Leeds for £31k
```

<details>
<summary>The whole program</summary>

```go
package main

import (
	"fmt"

	"github.com/nukopian/grammar"
)

// A variable of the rule's own, which says once what comes between the
// parts of a line.
func main() {
	g := grammar.MustCompile(`
grammar Line {
    token TOP { :my $sep = ' | '; <title> $sep <place> $sep <pay> }
    token title { [ \w+ ]+ % ' ' }
    token place { \w+ }
    token pay   { '£' \d+ k }
}`)
	m := g.Parse("Staff Nurse | Leeds | £31k")
	fmt.Println(m.At("title.~"), "in", m.At("place.~"), "for", m.At("pay.~"))
}
```

</details>

A `:my` matches no text itself, and ends with a semicolon.

Only the rule that declares `$sep` can use it. Sometimes a value matters
further down: in "£30k to €40k", the second currency ought to be the same
as the first, but it's another rule that reads it. You could pass it as an
argument, through every rule on the way. A dynamic variable saves you the
trouble. It has a `*` in its name, and the rules this one calls can use it,
and the rules they call:

<!-- recipe: ExampleCompile_dynamicVariable -->
```go
g := grammar.MustCompile(`
grammar Range {
    token TOP { <currency> {} :my $*CURRENCY = $<currency>; <min=.amount> ' to ' <max=.pay> }
    token currency { '£' | '€' }
    token pay { $*CURRENCY? <amount> }
    token amount { \d+ k? }
}`)
for _, text := range []string{"£30k to £40k", "€30k to 40k", "£30k to €40k"} {
	fmt.Println(text, g.Parse(text).Defined())
}
```

```
£30k to £40k true
€30k to 40k true
£30k to €40k false
```

<details>
<summary>The whole program</summary>

```go
package main

import (
	"fmt"

	"github.com/nukopian/grammar"
)

// A dynamic variable, which the rules TOP calls can use: once the first
// currency is known, a second one must be the same, or be left out.
func main() {
	g := grammar.MustCompile(`
grammar Range {
    token TOP { <currency> {} :my $*CURRENCY = $<currency>; <min=.amount> ' to ' <max=.pay> }
    token currency { '£' | '€' }
    token pay { $*CURRENCY? <amount> }
    token amount { \d+ k? }
}`)
	for _, text := range []string{"£30k to £40k", "€30k to 40k", "£30k to €40k"} {
		fmt.Println(text, g.Parse(text).Defined())
	}
}
```

</details>

`TOP` keeps the first currency in `$*CURRENCY`, after a `{}`, as for an
argument. `pay` then takes that currency or none. When `TOP` is done, so is
its variable.

A variant of a proto can't take arguments, so for those a dynamic variable
is the only way. It can come from Go as well, with `With`:

<!-- recipe: ExampleWith -->
```go
g := grammar.MustCompile(`
grammar Pay {
    token TOP { <pay> }
    proto token pay {*}
    token pay:sym<salary> { <amount> k }
    token pay:sym<rate> { <amount> ' an hour' }
    token amount { $*CURRENCY \d+ }
}`)
text := "£45k in London, €30 an hour in Dublin"
for _, currency := range []string{"£", "€"} {
	fmt.Println(g.Find(text, grammar.With("CURRENCY", currency)).At("~"))
}
_, err := g.FindErr(text)
var missing *grammar.VariableError
if errors.As(err, &missing) {
	fmt.Println(missing.Name, missing.Rule)
	fmt.Println(missing.Error())
}
```

```
£45k
€30 an hour
$*CURRENCY amount
grammar Pay: $*CURRENCY isn't there, in amount from line 1, column 1: declare it with :my in a rule that calls the one using it, or give it with With
```

<details>
<summary>The whole program</summary>

```go
package main

import (
	"errors"
	"fmt"

	"github.com/nukopian/grammar"
)

// A dynamic variable from Go: With gives every rule the currency, the
// variants of a proto included. Without it, the first rule to use the
// variable is an error.
func main() {
	g := grammar.MustCompile(`
grammar Pay {
    token TOP { <pay> }
    proto token pay {*}
    token pay:sym<salary> { <amount> k }
    token pay:sym<rate> { <amount> ' an hour' }
    token amount { $*CURRENCY \d+ }
}`)
	text := "£45k in London, €30 an hour in Dublin"
	for _, currency := range []string{"£", "€"} {
		fmt.Println(g.Find(text, grammar.With("CURRENCY", currency)).At("~"))
	}
	_, err := g.FindErr(text)
	var missing *grammar.VariableError
	if errors.As(err, &missing) {
		fmt.Println(missing.Name, missing.Rule)
		fmt.Println(missing.Error())
	}
}
```

</details>

Nothing in this grammar declares `$*CURRENCY`, so a search has to be given
it. Leave it out, and `FindErr` returns a `*VariableError`, which names the
variable and the rule that needed it. `Find` returns no error, so it panics.

### Naming a capture once

You met `<min=money>` in the tour, and saw the match keep it under
`money` too, as Raku does. `<min=.amount>` captures it as `min` only,
so the match holds what you named and nothing else. `<.sep>`, without a
name, captures nothing at all.

The dot matters most when the rule's own name is a capture you want too.
With `<value> | <in=value> ** 2 % ','`, each of the two is kept under
`value` as well as `in`, so `value` is a list there, and won't fill a
struct's field that holds one. `<in=.value>` leaves `value` alone.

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

<details>
<summary>The whole program</summary>

```go
package main

import (
	"fmt"

	"github.com/nukopian/grammar"
)

// <min=amount> captures the rule as min, and as amount too, as Raku does;
// <min=.amount> captures it as min only, so the match holds what you
// named and nothing else.
func main() {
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
}
```

</details>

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

<details>
<summary>The whole program</summary>

```go
package main

import (
	"fmt"

	"github.com/nukopian/grammar"
)

// <?> always matches, matching no text, so $<per>=[ <?> ] after || is a
// capture that's always there, empty when the text gave none.
func main() {
	g := grammar.MustCompile(`
grammar Rate {
    token TOP { '£' $<amount>=[ \d+ ] [ \s* $<per>=[ :i per \s+ [ hour | day ] ] || $<per>=[ <?> ] ] }
}`)
	for _, m := range g.FindAll("£18 per hour, £150 a shift, £400 per day").All() {
		fmt.Printf("%s %q\n", m.At("amount.~"), m.At("per.~").Str())
	}
}
```

</details>

### Giving back: tokens and regexes

A `token` never gives back what one of its parts matched, so `\w+`
takes the whole of "Engineering", and there's no "ing" left for
`'ing'`. A `regex` gives back, a character at a time, until the rest
can match, as regexes do in Perl, Python and most languages. Giving back costs time, and most rules
don't need it, which is why the tour used tokens. Inside a regex, `:r`
stops it giving back from there on, and `\w+:` stops it for that part
alone. Inside a token, `:!r` does the opposite, up to the end of its brackets:
`[ :!r \w+ ] 'ing'` finds "Engineering" and "testing" too.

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

<details>
<summary>The whole program</summary>

```go
package main

import (
	"fmt"

	"github.com/nukopian/grammar"
)

// A token never gives back what one of its parts matched; a regex does,
// so \w+ can give back "ing" for 'ing' to match. :r, or a possessive
// \w+:, stops a regex giving back, where you know it needn't.
func main() {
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
}
```

</details>

### Giving back in one place

Often it's only one repeat that has to give something back. Put a `!` after it, and it
still takes as many as it can, but lets go of the last few if what follows can't match
without them. Here, the title is any words, and then "manager", which is a word too. With a plain
`*`, the words take "manager" along with the rest.

<!-- recipe: ExampleGrammar_Parse_givingBack -->
```go
for _, src := range []string{
	`grammar Keeps { token TOP { <title> }; token title { [ \w+ ' ' ]* $<role>=[ \w+ ] ' '? manager } }`,
	`grammar Gives { token TOP { <title> }; token title { [ \w+ ' ' ]*! $<role>=[ \w+ ] ' '? manager } }`,
} {
	g := grammar.MustCompile(src)
	m := g.Parse("senior regional sales manager")
	fmt.Printf("%s: %v %q\n", g.Name(), m.Defined(), m.At("title.role.~").Str())
}
```

```
Keeps: false ""
Gives: true "sales"
```

<details>
<summary>The whole program</summary>

```go
package main

import (
	"fmt"

	"github.com/nukopian/grammar"
)

// A ! after a repeat lets it give back what it took, if what follows needs it, even
// in a token.
func main() {
	for _, src := range []string{
		`grammar Keeps { token TOP { <title> }; token title { [ \w+ ' ' ]* $<role>=[ \w+ ] ' '? manager } }`,
		`grammar Gives { token TOP { <title> }; token title { [ \w+ ' ' ]*! $<role>=[ \w+ ] ' '? manager } }`,
	} {
		g := grammar.MustCompile(src)
		m := g.Parse("senior regional sales manager")
		fmt.Printf("%s: %v %q\n", g.Name(), m.Defined(), m.At("title.role.~").Str())
	}
}
```

</details>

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

<details>
<summary>The whole program</summary>

```go
package main

import (
	"fmt"

	"github.com/nukopian/grammar"
)

// .* matches as much as it can, and gives back only what it must; .*?
// matches as little as it can, so it stops at the first </b>, not the
// last.
func main() {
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
}
```

</details>

### Spaces that matter

In a token, spaces only help you read the rule. In a `rule`, a space
between two parts matches any amount of space in the text, so `per
annum` matches "per   annum" but not "perannum". `:s` does the same
inside a token, here with `:i` to ignore case as well.

If you know Raku, there's one place where a space counts here and not there: before
the `%` of a list with a name in front, as in `$<days>=<day>+ % ',' <hours>`. Here it
lets a space follow the list, so "Mon, Tue 9-5" matches, as it would with no name. The
reference [says why](REFERENCE.md#spaces-in-rules).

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

<details>
<summary>The whole program</summary>

```go
package main

import (
	"fmt"

	"github.com/nukopian/grammar"
)

// In a rule, a space between two parts matches any spaces in the text, as
// :s does in a token: spaces in the grammar mean spaces in the text.
func main() {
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
}
```

</details>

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

<details>
<summary>The whole program</summary>

```go
package main

import (
	"fmt"

	"github.com/nukopian/grammar"
)

// x && y matches only text that x and y both match, all of it, so each
// condition is written on its own: here, capitals and digits, with at
// least one digit and at least one capital.
func main() {
	g := grammar.MustCompile(`
grammar Reference {
    regex TOP { << [ <[A..Z0..9]>+ && .*? \d .* && .*? <[A..Z]> .* ] >> }
}`)
	var found []string
	for _, m := range g.FindAll("Quote ref JR104523 when you apply, ASAP, before 2027.").All() {
		found = append(found, m.At("~").Str())
	}
	fmt.Printf("%q\n", found)
}
```

</details>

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

<details>
<summary>The whole program</summary>

```go
package main

import (
	"fmt"

	"github.com/nukopian/grammar"
)

// A word list matches the longest of its phrases that the text holds, and
// its rule's made value is the phrase's canonical value, so the many ways
// a posting says where you'll work come back as three.
func main() {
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
}
```

</details>

`Add` takes a canonical value and its synonyms, and matches the
canonical value too, so "On-site?" would match if it were added that
way; `AddAs` gives a value to phrases without matching the value
itself. `FoldCase` ignores case. This is grammar going beyond Raku,
whose lists have no canonical values, so this recipe isn't compared
with Raku; the reference's [Word lists](REFERENCE.md#word-lists) has
the rest.

### Other forms of a phrase

Your list says "visit clients", and the posting says "visiting
clients". You could add every form by hand, but `Forms` saves you the
trouble: you give it a function, the list calls it with each phrase you
add, and the forms it returns match too, meaning the same.

<!-- recipe: ExampleForms_duties -->
```go
forms := func(phrase string) []string {
	verb, rest, _ := strings.Cut(phrase, " ")
	return []string{
		verb + "s " + rest, // "visits clients"
		strings.TrimSuffix(verb, "e") + "ing " + rest, // "visiting clients", "managing staff"
	}
}
duties := grammar.NewWordList("duties", grammar.FoldCase(), grammar.WholeWords(), grammar.Forms(forms)).
	Add("visit clients", "visit").
	Add("manage staff", "manage a team")
g := grammar.MustCompile(`grammar Duties { token TOP { @duties } }`, duties)
text := "You'll be visiting clients at home and managing a team. The role manages staff in Leeds, and visits Hull."
found, err := grammar.ToAll[string](g.FindAll(text))
fmt.Printf("%q %v\n", found, err)
```

```
["visit clients" "manage staff" "manage staff" "visit clients"] <nil>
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

// With Forms, a list matches the other forms of its phrases that a function
// gives, so "visiting clients" is found, and means "visit clients", though
// only the latter was added. The function is given the whole phrase, and
// here changes its first word, the verb.
func main() {
	forms := func(phrase string) []string {
		verb, rest, _ := strings.Cut(phrase, " ")
		return []string{
			verb + "s " + rest, // "visits clients"
			strings.TrimSuffix(verb, "e") + "ing " + rest, // "visiting clients", "managing staff"
		}
	}
	duties := grammar.NewWordList("duties", grammar.FoldCase(), grammar.WholeWords(), grammar.Forms(forms)).
		Add("visit clients", "visit").
		Add("manage staff", "manage a team")
	g := grammar.MustCompile(`grammar Duties { token TOP { @duties } }`, duties)
	text := "You'll be visiting clients at home and managing a team. The role manages staff in Leeds, and visits Hull."
	found, err := grammar.ToAll[string](g.FindAll(text))
	fmt.Printf("%q %v\n", found, err)
}
```

</details>

The function sees the whole phrase, so which word changes is up to you:
here it's the first, the verb. For "visit" alone it gives "visiting " with
a space at the end, which the list ignores. Its rules can be simple. "run a team"
would get "runing a team", which does no harm, as no posting says it, but
"running a team" wouldn't match until you added it as a synonym. The
language is yours too, as grammar knows nothing of it. Where you only need
English plurals, `Plurals` makes them for you, as [Job
titles](#job-titles) shows.

You might wonder why the list doesn't take the endings off the words in
the text instead, as search engines often do. It matches too much. Tried
on the headings of real postings, it read "Quality Assurance" as
"qualities". Adding endings to phrases you chose makes only forms you can
read through first: call your function on each of the list's `Phrases()`,
and print what it gives.

The reference's [Forms](REFERENCE.md#forms) has what happens when a form
is a phrase too, and how it goes with the other options.

### Pattern lists

A pattern list is a list of patterns, each written as you'd write a
rule's body, and `<@hours>` matches the longest match of any of them.
The patterns can live outside the grammar, in a file or a table, and
change without the grammar changing. If you use one list both with `:i` and without, put
the `:i` or `:!i` in its patterns, as these have: Rakudo gets that wrong otherwise, as the
[reference says](REFERENCE.md#pattern-lists).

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

<details>
<summary>The whole program</summary>

```go
package main

import (
	"fmt"

	"github.com/nukopian/grammar"
)

// <@name> matches the longest match of any of a pattern list's patterns,
// so patterns kept outside the grammar, in a file or a table, can join
// it.
func main() {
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
}
```

</details>

`\-` is a hyphen: in a rule, a backslash before punctuation means the
character itself.

### Checks only code can make

A grammar says what text looks like, but not everything that makes it
right: a pay range should run upwards, and "£43,742 – £35,392" doesn't.
`<?{ name($/) }>` calls a Go function in the middle of the parse, with
the match so far (`$/` is Raku's name for it), and the parse goes on only if it says yes. Here it's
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

<details>
<summary>The whole program</summary>

```go
package main

import (
	"fmt"

	"github.com/nukopian/grammar"
	"github.com/nukopian/scalar"
)

// <?{ name($/) }> calls a Go function in the middle of the parse, with
// the match so far, and goes on only if it says yes: here, only if a
// range runs upwards. A range that doesn't is left as two figures.
func main() {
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
}
```

</details>

`grammar.Assertion` names the function for the grammar, and says which
captures it reads, `min` and `max`, so only those are built for it.
The function reads text, so this recipe runs in Raku too, with the same
check written as a Raku sub.

If a rule takes arguments (see [A rule that takes
arguments](#a-rule-that-takes-arguments)), its check can be given them.
Give `grammar.Assertion` a function that takes them, and pass them after the
match:

<!-- recipe: ExampleAssertion_values -->
```go
atMost := grammar.Assertion("atMost", func(m *scalar.SV, args ...*scalar.SV) bool {
	return scalar.NumCmp(m.At("~"), args[0]) <= 0
})
g := grammar.MustCompile(`
grammar Shifts {
    token TOP { <hours=.number(24)> ' hours, ' <days=.number: 7> ' days' }
    token number($max) { \d+ <?{ atMost($/, $max) }> }
}`, atMost)
for _, text := range []string{"12 hours, 4 days", "48 hours, 4 days", "8 hours, 9 days"} {
	fmt.Printf("%-16s %v\n", text, g.Parse(text).Defined())
}
```

```
12 hours, 4 days true
48 hours, 4 days false
8 hours, 9 days  false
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

// A check given values as well as the match: each call of number sets its
// own limit, and atMost is told it.
func main() {
	atMost := grammar.Assertion("atMost", func(m *scalar.SV, args ...*scalar.SV) bool {
		return scalar.NumCmp(m.At("~"), args[0]) <= 0
	})
	g := grammar.MustCompile(`
grammar Shifts {
    token TOP { <hours=.number(24)> ' hours, ' <days=.number: 7> ' days' }
    token number($max) { \d+ <?{ atMost($/, $max) }> }
}`, atMost)
	for _, text := range []string{"12 hours, 4 days", "48 hours, 4 days", "8 hours, 9 days"} {
		fmt.Printf("%-16s %v\n", text, g.Parse(text).Defined())
	}
}
```

</details>

The same rule reads both numbers, with a limit of 24 for one and 7 for the
other. `<days=.number: 7>` is Raku's other way to write a call with
arguments, and does the same as `<days=.number(7)>`. Your function gets them after the match, in the order they're
written.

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

<details>
<summary>The whole program</summary>

```go
package main

import (
	"fmt"

	"github.com/nukopian/grammar"
)

// At reads a match by a path of names, with a number for one match of a
// list; Or gives a value in place of one that's missing. Subparse
// matches from the start of the text, without having to reach the end.
func main() {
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
}
```

</details>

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

<details>
<summary>The whole program</summary>

```go
package main

import (
	"fmt"

	"github.com/nukopian/grammar"
	"github.com/nukopian/scalar"
)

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

func main() {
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

</details>

This recipe is a whole file, as a type and its methods sit outside any
function. In the whole program, the example function is `main`.
`grammar.Actions(RangeActions{})` hands the methods to the parse.

### Plain data, and structs

`Values` reduces a match to plain data: each capture becomes its made
value if an action made one, or else a hash, scalar's map, of its own
captures, or
else its text. `To` does the same, then fills a struct from it,
matching fields to captures by name, ignoring case.

Three names are taken: a capture can't be called `from`, `to` or `made`, as
a match keeps its own values under those, so the grammar won't compile. For
a range, capture under other names, such as `<start=.date>` and
`<end=.date>`, and call the struct's fields `Start` and `End`.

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

<details>
<summary>The whole program</summary>

```go
package main

import (
	"errors"
	"fmt"

	"github.com/nukopian/grammar"
)

// Values reduces a match to plain data: each capture to its made value,
// if it has one, or else to its captures, or else to its text. To fills a
// struct from the same, and says ErrNoMatch when there was no match.
func main() {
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
}
```

</details>

A capture inside a repeat, as `arrangement` and `contract` are here,
is a list, even when it matched once, so its field is a slice. A
capture that didn't match leaves its field empty. When there's no match
at all, `To` returns `grammar.ErrNoMatch`, so a failed parse isn't
mistaken for an empty title; `errors.Is` checks for it.

### Every match into a slice

`ToAll` is `To` for every match `FindAll` found, in order. A capture
by position has a number for its name, so a struct field takes it by a
`json` tag naming the number: the text in backquotes after the field,
which `To` reads as Go's `encoding/json` does. `To` turns the text "5" into the `int` 5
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

<details>
<summary>The whole program</summary>

```go
package main

import (
	"fmt"

	"github.com/nukopian/grammar"
)

// ToAll is To for every match FindAll found. A capture by position, such
// as ( … )'s 0, fills the field whose json tag names it.
func main() {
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
}
```

</details>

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

<details>
<summary>The whole program</summary>

```go
package main

import (
	"fmt"
	"strings"

	"github.com/nukopian/grammar"
)

// A match is a hash, which keeps each name's matches in order, but not
// the order of different names. Caps gives the captures in the order the
// text has them, and Chunks the text between them too, so the chunks
// rebuild the text.
func main() {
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
}
```

</details>

### Plain Go values, sooner

Everything so far has given you a match as scalar data, which reads by
paths and changes shape as you like. Building it takes most of the time a
parse does. When you're reading a great many texts and know what you want
from each, ask for a native match instead: `ParseNative` in place of
`Parse`. You read it with Go methods, `Get` for a capture, `Text` for what
it matched and `Made` for what its action returned, and nothing is built
that you don't read. This is step 7's grammar again:

<!-- recipe: ExampleGrammar_ParseNative_pay -->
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
acts := grammar.Actions(map[string]func(grammar.Match) any{
	"amount": func(m grammar.Match) any {
		n, _ := strconv.ParseFloat(strings.ReplaceAll(m.Get("num").Text(), ",", ""), 64)
		if m.Get("k").Defined() {
			n *= 1000 // "45k" is 45000
		}
		return n
	},
	"money": func(m grammar.Match) any { return m.Get("amount").Made() },
})

for _, text := range []string{"£45k – £55,000 per annum", "£18.50 per hour", "negotiable"} {
	m := pay.ParseNative(text, acts)
	if !m.Defined() {
		fmt.Printf("%q isn't pay\n", text)
		continue
	}
	least, _ := m.Get("min").Made().(float64)
	most, ok := m.Get("max").Made().(float64)
	fmt.Println(least, most, ok, strings.TrimSpace(m.Get("period").Text()))
}
```

```
45000 55000 true per annum
18.5 0 false per hour
"negotiable" isn't pay
```

<details>
<summary>The whole program</summary>

```go
package main

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/nukopian/grammar"
)

// The tour's pay grammar read as plain Go values: ParseNative gives a
// Match, and each action is given one. What an action returns is the
// match's Made, just as it returned it.
func main() {
	pay := grammar.MustCompile(`
grammar Pay {
    token TOP    { <min=money> [ <.sep> <max=money> ]? <period>? }
    token money  { '£' \s? <amount> }
    token amount { <num> [ $<k>=[:i k] ]? }
    token num    { \d ** 1..3 [ ',' \d ** 3 ]* [ '.' \d+ ]? }
    token sep    { \s* [ '-' | '–' | to ] \s* }
    token period { :i \s* [ 'p.a.' | pa | per \s+ [ annum | year | hour | day ] ] }
}`)
	acts := grammar.Actions(map[string]func(grammar.Match) any{
		"amount": func(m grammar.Match) any {
			n, _ := strconv.ParseFloat(strings.ReplaceAll(m.Get("num").Text(), ",", ""), 64)
			if m.Get("k").Defined() {
				n *= 1000 // "45k" is 45000
			}
			return n
		},
		"money": func(m grammar.Match) any { return m.Get("amount").Made() },
	})

	for _, text := range []string{"£45k – £55,000 per annum", "£18.50 per hour", "negotiable"} {
		m := pay.ParseNative(text, acts)
		if !m.Defined() {
			fmt.Printf("%q isn't pay\n", text)
			continue
		}
		least, _ := m.Get("min").Made().(float64)
		most, ok := m.Get("max").Made().(float64)
		fmt.Println(least, most, ok, strings.TrimSpace(m.Get("period").Text()))
	}
}
```

</details>

The actions are native too: each takes a `grammar.Match`, not scalar data.
Today's actions work here as well, and native ones work with `Parse`, so
you can change one side at a time, though each scalar action has its match
built for it, which costs some of what you came to save.

`Made` gives back exactly what the action returned, as an `any`, so you say
which type you expect, as `.(float64)` does. Reading a capture that isn't
there is safe: it gives no text and no made value, so in the second line,
where there's no upper figure, `ok` is false.

A `Match` has the rest of what a match holds, too:

<!-- recipe: ExampleMatch_reading -->
```go
g := grammar.MustCompile(`
grammar Skills {
    token TOP   { Skills ':' \s* <skill>+ % [ ',' \s* ] }
    token skill { <name> [ \s* '(' <years> ' years)' ]? }
    token name  { <:L> <[\w+#]>* }
    token years { \d+ }
}`)
text := "Python shop. Skills: Go (3 years), C++, SQL (5 years). Apply now."
m := g.FindNative(text)
fmt.Println(m, m.From(), m.To()) // a match prints as its text

for _, skill := range m.All("skill") {
	fmt.Printf("%s: %q\n", skill.Get("name"), skill.Get("years").Text())
}
for name, c := range m.Get("skill").Caps() { // Get gives the first skill
	fmt.Println(name + "=" + c.String())
}
fmt.Println(m.Scalar().At("skill[2].years.~"))
asText, _ := m.Get("skill").MarshalText() // as JSON has it
fmt.Println(string(asText))

skill := grammar.Rule("skill")
fmt.Println(len(g.FindAllNative("Go, C++ (2 years)", skill)), g.SubparseNative("Go (3 years) and more", skill))
```

```
Skills: Go (3 years), C++, SQL (5 years) 13 53
Go: "3"
C++: ""
SQL: "5"
name=Go
years=3
5
Go (3 years)
2 Go (3 years)
```

<details>
<summary>The whole program</summary>

```go
package main

import (
	"fmt"

	"github.com/nukopian/grammar"
)

// Everything a Match gives: its text and place, its captures by name, by
// list and in order, and the match as scalar data, when that's wanted.
func main() {
	g := grammar.MustCompile(`
grammar Skills {
    token TOP   { Skills ':' \s* <skill>+ % [ ',' \s* ] }
    token skill { <name> [ \s* '(' <years> ' years)' ]? }
    token name  { <:L> <[\w+#]>* }
    token years { \d+ }
}`)
	text := "Python shop. Skills: Go (3 years), C++, SQL (5 years). Apply now."
	m := g.FindNative(text)
	fmt.Println(m, m.From(), m.To()) // a match prints as its text

	for _, skill := range m.All("skill") {
		fmt.Printf("%s: %q\n", skill.Get("name"), skill.Get("years").Text())
	}
	for name, c := range m.Get("skill").Caps() { // Get gives the first skill
		fmt.Println(name + "=" + c.String())
	}
	fmt.Println(m.Scalar().At("skill[2].years.~"))
	asText, _ := m.Get("skill").MarshalText() // as JSON has it
	fmt.Println(string(asText))

	skill := grammar.Rule("skill")
	fmt.Println(len(g.FindAllNative("Go, C++ (2 years)", skill)), g.SubparseNative("Go (3 years) and more", skill))
}
```

</details>

A capture that can match more than once is read with `All`, and `Get`
gives the first. `Scalar` turns any match into the data `Parse` gives, for
code that wants it whole. The reference's [Native
matches](REFERENCE.md#native-matches) has the details, and how much time
they save.

`Chunks` is there as well, for when you want the text between the captures.
Each piece of it is a `Match` too, under the name `~`:

<!-- recipe: ExampleMatch_Chunks -->
```go
g := grammar.MustCompile(`
grammar Line {
    token TOP   { [ <money> || . ]+ }
    token money { '£' \d+ [ ',' \d ** 3 ]* }
}`)
m := g.ParseNative("Pays £45,000 to £55,000, plus £500 for a referral.")
var bold strings.Builder
for name, c := range m.Chunks() {
	if name == "~" { // the text between captures
		bold.WriteString(c.Text())
		continue
	}
	bold.WriteString("**" + c.Text() + "**")
}
fmt.Println(bold.String())
```

```
Pays **£45,000** to **£55,000**, plus **£500** for a referral.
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

// A native match's chunks: the money in a posting's line in bold, and the
// rest of the text as it was. A piece of text between captures is a Match
// too, so it's read as they are, and knows its place.
func main() {
	g := grammar.MustCompile(`
grammar Line {
    token TOP   { [ <money> || . ]+ }
    token money { '£' \d+ [ ',' \d ** 3 ]* }
}`)
	m := g.ParseNative("Pays £45,000 to £55,000, plus £500 for a referral.")
	var bold strings.Builder
	for name, c := range m.Chunks() {
		if name == "~" { // the text between captures
			bold.WriteString(c.Text())
			continue
		}
		bold.WriteString("**" + c.Text() + "**")
	}
	fmt.Println(bold.String())
}
```

</details>

### A path, or a default

A native match reads paths too. `At` takes the ones you'd use on what `Parse`
gives, and answers the same, so `Or` gives a default when any step of the path
isn't there. If you're reading captures with `Get`, `TextOr` does that job:

<!-- recipe: ExampleMatch_At_paths -->
```go
pay := grammar.MustCompile(`
grammar Pay {
    token TOP    { <range> [ ' per ' <unit> ]? }
    token range  { <min=amount> [ ' - ' <max=amount> ]? }
    token amount { '£' \d+ [ ',' \d ** 3 ]* }
    token unit   { hour | day | year }
}`)
type Range struct {
	Min string  `json:"min"`
	Max *string `json:"max"` // nil if there's no max
}
for _, text := range []string{"£45,000 - £55,000 per year", "£600"} {
	m := pay.ParseNative(text)
	fmt.Println(m.At("range.min.~"), m.At("range.max.~").Or("no max"), m.Get("unit").TextOr("no unit"))

	r, err := grammar.ToNative[Range](m.Get("range"))
	fmt.Println(r.Min, r.Max != nil, err)
}
```

```
£45,000 £55,000 year
£45,000 true <nil>
£600 no max no unit
£600 false <nil>
```

<details>
<summary>The whole program</summary>

```go
package main

import (
	"fmt"

	"github.com/nukopian/grammar"
)

// A native match read by path, as Parse's is, with a default for what may be
// missing, and a pointer for a struct that has to tell missing from empty.
func main() {
	pay := grammar.MustCompile(`
grammar Pay {
    token TOP    { <range> [ ' per ' <unit> ]? }
    token range  { <min=amount> [ ' - ' <max=amount> ]? }
    token amount { '£' \d+ [ ',' \d ** 3 ]* }
    token unit   { hour | day | year }
}`)
	type Range struct {
		Min string  `json:"min"`
		Max *string `json:"max"` // nil if there's no max
	}
	for _, text := range []string{"£45,000 - £55,000 per year", "£600"} {
		m := pay.ParseNative(text)
		fmt.Println(m.At("range.min.~"), m.At("range.max.~").Or("no max"), m.Get("unit").TextOr("no unit"))

		r, err := grammar.ToNative[Range](m.Get("range"))
		fmt.Println(r.Min, r.Max != nil, err)
	}
}
```

</details>

"£600" has no `max`, and each way of reading it says so. A plain `string`
field would be empty there, which is usually all you need. Make the field a
`*string` when your program has to know that the capture was missing, and not
only empty.

`Get` is the quicker of the two, as `At` makes scalar data for what the path
ends at. That's worth knowing for a path to a whole capture, such as
`m.At("range")`, which builds all of it: to ask only whether it's there, write
`m.Get("range").Defined()`.

### Structs, sooner

`ToNative` fills a struct from a native match, as `To` does from a scalar
one, and `ToAllNative` a slice of them from `FindAllNative`. The fields
match the captures' names in the same way, and nothing is built between
the two, so it takes far less time.

It can do one thing `To` can't. When a field's type has an `UnmarshalText`
method, Go's usual way for a type to read itself from text, it's given what
the capture matched. So `Sterling` here reads "£45k" by itself, and the
grammar needs no actions:

<!-- recipe: ExampleToNative_structs -->
```go
// Sterling is an amount in pounds, which knows how to read one.
type Sterling float64

// UnmarshalText reads "£45k" as 45000, and "£55,000" as 55000.
func (s *Sterling) UnmarshalText(text []byte) error {
	digits, thousands := strings.CutSuffix(strings.ToLower(string(text)), "k")
	n, err := strconv.ParseFloat(strings.NewReplacer("£", "", ",", "").Replace(digits), 64)
	if thousands {
		n *= 1000
	}
	*s = Sterling(n)
	return err
}

func ExampleToNative_structs() {
	type Pay struct {
		Min, Max Sterling
		Hours    int
		Per      string
	}
	g := grammar.MustCompile(`
grammar Pay {
    token TOP   { <min=money> [ \s* '–' \s* <max=money> ]? \s+ per \s+ <per> [ ', ' <hours> ' hours' ]? }
    token money { '£' <num> <k>? }
    token num   { \d ** 1..3 [ ',' \d ** 3 ]* [ '.' \d+ ]? }
    token k     { :i k }
    token per   { year | day | hour }
    token hours { \d+ }
}`)
	pay, err := grammar.ToNative[Pay](g.ParseNative("£45k – £55,000 per year, 37 hours"))
	fmt.Printf("%+v %v\n", pay, err)

	all, err := grammar.ToAllNative[Pay](g.FindAllNative("Days £150 per day, nights £21.50 per hour, 12 hours."))
	fmt.Printf("%+v %v\n", all, err)

	_, err = grammar.ToNative[Pay](g.ParseNative("negotiable"))
	fmt.Println(err)
}
```

```
{Min:45000 Max:55000 Hours:37 Per:year} <nil>
[{Min:150 Max:0 Hours:0 Per:day} {Min:21.5 Max:0 Hours:12 Per:hour}] <nil>
grammar: no match
```

<details>
<summary>The whole program</summary>

```go
package main

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/nukopian/grammar"
)

// Sterling is an amount in pounds, which knows how to read one.
type Sterling float64

// UnmarshalText reads "£45k" as 45000, and "£55,000" as 55000.
func (s *Sterling) UnmarshalText(text []byte) error {
	digits, thousands := strings.CutSuffix(strings.ToLower(string(text)), "k")
	n, err := strconv.ParseFloat(strings.NewReplacer("£", "", ",", "").Replace(digits), 64)
	if thousands {
		n *= 1000
	}
	*s = Sterling(n)
	return err
}

func main() {
	type Pay struct {
		Min, Max Sterling
		Hours    int
		Per      string
	}
	g := grammar.MustCompile(`
grammar Pay {
    token TOP   { <min=money> [ \s* '–' \s* <max=money> ]? \s+ per \s+ <per> [ ', ' <hours> ' hours' ]? }
    token money { '£' <num> <k>? }
    token num   { \d ** 1..3 [ ',' \d ** 3 ]* [ '.' \d+ ]? }
    token k     { :i k }
    token per   { year | day | hour }
    token hours { \d+ }
}`)
	pay, err := grammar.ToNative[Pay](g.ParseNative("£45k – £55,000 per year, 37 hours"))
	fmt.Printf("%+v %v\n", pay, err)

	all, err := grammar.ToAllNative[Pay](g.FindAllNative("Days £150 per day, nights £21.50 per hour, 12 hours."))
	fmt.Printf("%+v %v\n", all, err)

	_, err = grammar.ToNative[Pay](g.ParseNative("negotiable"))
	fmt.Println(err)
}
```

</details>

`To` would refuse here, as `money` has captures of its own, `num` and `k`,
and it gives a type those rather than the text. If you give a rule an
action as well, the type reads what the action made.

### Native checks

The checks in [Checks only code can make](#checks-only-code-can-make) have
the match so far built for them as scalar data every time they're asked,
which can be at every figure in a posting. Give `Assertion` a function that
takes a `grammar.Match` instead, and nothing is built. The grammar's text
doesn't change:

<!-- recipe: ExampleAssertion_native -->
```go
pay := grammar.Assertion("pay", func(m grammar.Match) bool {
	return m.Get("cur").Defined() || m.Get("per").Defined()
})
atMost := grammar.Assertion("atMost", func(m grammar.Match, args ...string) bool {
	n, _ := strconv.Atoi(m.Get("num").Text())
	limit, _ := strconv.Atoi(args[0])
	return n <= limit
})
g := grammar.MustCompile(`
grammar Facts {
    token TOP   { <pay> | <hours> }
    token pay   { <!after \d> <cur>? <num> <per>? <?{ pay($/) }> }
    token hours { <!after \d> <num> ' hours a ' [ day <?{ atMost($/, 24) }> | week <?{ atMost($/, 168) }> ] }
    token cur   { '£' }
    token num   { \d+ }
    token per   { ' per ' [ hour | day ] }
}`, pay, atMost)
for _, m := range g.FindAllNative("Ref 20417: £450, or 60 per hour. 8 hours a day, not 48 hours a day.") {
	fmt.Println(m)
}
```

```
£450
60 per hour
8 hours a day
```

<details>
<summary>The whole program</summary>

```go
package main

import (
	"fmt"
	"strconv"

	"github.com/nukopian/grammar"
)

// Checks given a Match: pay needs a currency or a period, and hours are
// at most the limit passed for each, which comes as text.
func main() {
	pay := grammar.Assertion("pay", func(m grammar.Match) bool {
		return m.Get("cur").Defined() || m.Get("per").Defined()
	})
	atMost := grammar.Assertion("atMost", func(m grammar.Match, args ...string) bool {
		n, _ := strconv.Atoi(m.Get("num").Text())
		limit, _ := strconv.Atoi(args[0])
		return n <= limit
	})
	g := grammar.MustCompile(`
grammar Facts {
    token TOP   { <pay> | <hours> }
    token pay   { <!after \d> <cur>? <num> <per>? <?{ pay($/) }> }
    token hours { <!after \d> <num> ' hours a ' [ day <?{ atMost($/, 24) }> | week <?{ atMost($/, 168) }> ] }
    token cur   { '£' }
    token num   { \d+ }
    token per   { ' per ' [ hour | day ] }
}`, pay, atMost)
	for _, m := range g.FindAllNative("Ref 20417: £450, or 60 per hour. 8 hours a day, not 48 hours a day.") {
		fmt.Println(m)
	}
}
```

</details>

A check can take values too, and here they come as strings, so `atMost`
reads its limit with `strconv.Atoi`. Native checks
work whichever way you parse, so you can swap one in without touching the
code that reads the matches.

In a grammar built in Go, each check is a node, and its name is only for
error messages:

<!-- recipe: ExampleAssert_native -->
```go
ordered := func(m grammar.Match) bool { return len(m.Get("min").Text()) <= len(m.Get("max").Text()) }
same := func(m grammar.Match) bool { return m.Get("min").Text() == m.Get("max").Text() }
longer := func(m grammar.Match, args ...string) bool {
	n, _ := strconv.Atoi(args[0])
	return len(m.Get("max").Text()) > n
}
g := grammar.New("Range").
	Token("TOP", grammar.Seq(
		grammar.Alias("min", "num"), grammar.Lit("-"), grammar.Alias("max", "num"),
		grammar.Assert("ordered", ordered),
		grammar.AssertNot("same", same),
		grammar.AssertWith("longer", longer, 1),
		grammar.AssertNotWith("longer", longer, 6))).
	Token("num", grammar.Plus(grammar.Digit))
for _, text := range []string{"30000-40000", "40-40", "300-40", "1-5", "30000-4000000"} {
	fmt.Println(text, g.ParseNative(text).Defined())
}
```

```
30000-40000 true
40-40 false
300-40 false
1-5 false
30000-4000000 false
```

<details>
<summary>The whole program</summary>

```go
package main

import (
	"fmt"
	"strconv"

	"github.com/nukopian/grammar"
)

// The same kind of check in a grammar built in Go, where each is a node.
func main() {
	ordered := func(m grammar.Match) bool { return len(m.Get("min").Text()) <= len(m.Get("max").Text()) }
	same := func(m grammar.Match) bool { return m.Get("min").Text() == m.Get("max").Text() }
	longer := func(m grammar.Match, args ...string) bool {
		n, _ := strconv.Atoi(args[0])
		return len(m.Get("max").Text()) > n
	}
	g := grammar.New("Range").
		Token("TOP", grammar.Seq(
			grammar.Alias("min", "num"), grammar.Lit("-"), grammar.Alias("max", "num"),
			grammar.Assert("ordered", ordered),
			grammar.AssertNot("same", same),
			grammar.AssertWith("longer", longer, 1),
			grammar.AssertNotWith("longer", longer, 6))).
		Token("num", grammar.Plus(grammar.Digit))
	for _, text := range []string{"30000-40000", "40-40", "300-40", "1-5", "30000-4000000"} {
		fmt.Println(text, g.ParseNative(text).Defined())
	}
}
```

</details>

Each line but the first fails a different check: the same figure twice,
running downwards, too short, and too long.

### Native calls that say why

A native match that isn't there says nothing about the reason. When you want
one, call `ParseErrNative`: it gives the match `ParseNative` does and, when
there's none, the error `ParseErr` gives. `SubparseErrNative`, `FindErrNative`
and `FindAllErrNative` do the same for the other calls, and `SplitNative`
gives you `Split`'s pieces as strings:

<!-- recipe: ExampleGrammar_ParseErrNative_why -->
```go
pay := grammar.MustCompile(`
grammar Pay {
    token TOP    { <amount> ' per ' <unit> }
    token amount { '£' \d+ [ ',' \d ** 3 ]* }
    token unit   { hour | day | year }
}`)
for _, text := range []string{"£45,000 per year", "£450 per shift"} {
	m, err := pay.ParseErrNative(text)
	if err != nil {
		fmt.Println(err)
		continue
	}
	fmt.Println(m.Get("amount"), "a", m.Get("unit"))
}

line := "Nights £21 per hour, days £18 per hour."
all, err := pay.FindAllErrNative(line)
fmt.Println(len(all), err)
_, err = pay.FindErrNative("Nights £21 or more")
fmt.Println(err)
_, err = pay.SubparseErrNative(line) // Subparse must match from the start
fmt.Println(err)

fmt.Printf("%q\n", pay.SplitNative(line))
```

```
£45,000 a year
grammar Pay: line 1, column 10: expected <unit>, found "shift"
2 <nil>
grammar Pay: line 1, column 11: expected ',' or ' per ', found " or more" (trying from line 1, column 8)
grammar Pay: line 1, column 1: expected <amount>, found "Nights £21 per hour,"
["Nights " "£21 per hour" ", days " "£18 per hour" "."]
```

<details>
<summary>The whole program</summary>

```go
package main

import (
	"fmt"

	"github.com/nukopian/grammar"
)

// The native calls that say why there's no match, with the errors ParseErr
// and FindErr give, and Split's pieces as strings.
func main() {
	pay := grammar.MustCompile(`
grammar Pay {
    token TOP    { <amount> ' per ' <unit> }
    token amount { '£' \d+ [ ',' \d ** 3 ]* }
    token unit   { hour | day | year }
}`)
	for _, text := range []string{"£45,000 per year", "£450 per shift"} {
		m, err := pay.ParseErrNative(text)
		if err != nil {
			fmt.Println(err)
			continue
		}
		fmt.Println(m.Get("amount"), "a", m.Get("unit"))
	}

	line := "Nights £21 per hour, days £18 per hour."
	all, err := pay.FindAllErrNative(line)
	fmt.Println(len(all), err)
	_, err = pay.FindErrNative("Nights £21 or more")
	fmt.Println(err)
	_, err = pay.SubparseErrNative(line) // Subparse must match from the start
	fmt.Println(err)

	fmt.Printf("%q\n", pay.SplitNative(line))
}
```

</details>

A shift isn't one of the grammar's units, so the first error points at the
word. It's worked out only when nothing matches, so a text that does match
is still about four times as quick to read as with `ParseErr`. [Where it
failed](#where-it-failed) has what else you can do with an error.

### Declaring a grammar native

Once you've settled on native matches for a grammar, you can say so where you
declare it, and leave it out of every call. End the declaration with
`Native()`, and `Parse`, `Find` and the rest give what `ParseNative`,
`FindNative` and the rest do. `To` and `ToAll` take either kind of match:

<!-- recipe: ExampleGrammar_Native_declared -->
```go
hours := grammar.MustCompile(`
grammar Hours {
    token TOP   { <n> ' hours' [ ' per ' <per> ]? }
    token n     { \d+ [ '.' \d+ ]? }
    token per   { day | week }
}`).Native()

type Hours struct {
	N   float64 `json:"n"`
	Per string  `json:"per"`
}
text := "Days are 37.5 hours per week, and nights 12 hours."
m := hours.Find(text) // a Match
fmt.Println(m.Get("n"), m.At("per.~").Or("no period"))

all, err := grammar.ToAll[Hours](hours.FindAll(text))
fmt.Println(all, err)
one, err := grammar.To[Hours](hours.Parse("8 hours per day"))
fmt.Println(one, err)

_, err = hours.ParseErr("8 hours per shift")
fmt.Println(err)
```

```
37.5 week
[{37.5 week} {12 }] <nil>
{8 day} <nil>
grammar Hours: line 1, column 13: expected <per>, found "shift"
```

<details>
<summary>The whole program</summary>

```go
package main

import (
	"fmt"

	"github.com/nukopian/grammar"
)

// A grammar declared native: every call gives plain Go values, with nothing in
// its name to say so.
func main() {
	hours := grammar.MustCompile(`
grammar Hours {
    token TOP   { <n> ' hours' [ ' per ' <per> ]? }
    token n     { \d+ [ '.' \d+ ]? }
    token per   { day | week }
}`).Native()

	type Hours struct {
		N   float64 `json:"n"`
		Per string  `json:"per"`
	}
	text := "Days are 37.5 hours per week, and nights 12 hours."
	m := hours.Find(text) // a Match
	fmt.Println(m.Get("n"), m.At("per.~").Or("no period"))

	all, err := grammar.ToAll[Hours](hours.FindAll(text))
	fmt.Println(all, err)
	one, err := grammar.To[Hours](hours.Parse("8 hours per day"))
	fmt.Println(one, err)

	_, err = hours.ParseErr("8 hours per shift")
	fmt.Println(err)
}
```

</details>

A grammar that says nothing gives scalar data, which is the easier to explore
while you're still working out what you want from it. So start there, and add
the word when you know.

When you add it to a grammar that's in use, let the compiler find what has to
change: nearly everything that reads scalar data won't compile until you've
changed it. Reading with `At`, `Defined`, `To` and `ToAll` goes on as it is. These
few compile too, and don't mean what they did, so look for them yourself:

| Your code | With scalar data | With a native match |
|---|---|---|
| `fmt.Println(m)`, or `m.String()` | `HASH(0x…)` | the text it matched |
| `m` written as JSON, or put in scalar data | everything in the match, and `null` as JSON for no match | the text it matched, and `""` for no match |
| `m.At("made").Set("mine")`, or any other write through `At` | the match is changed | nothing happens to the match, as `At` gives a copy |
| `m.Get("skill")`, for a capture that can match more than once | a list of them all, there even when it's empty | the first, or no match if there are none: `m.All("skill")` has them all |
| `At`, `To` or `ToAll`, where a scalar action writes to the match it's given, as in `m.HV().Set("k", v)` | what it wrote is there | it isn't: return the value from the action instead |
| `fmt.Println` of what `FindAll` or `Split` gives | everything in each match, and the pieces in quotes | the text of each match, and the pieces as they are |
| What `FindAll` gives when it finds nothing | an array, never nil, and `[]` as JSON | nil, and `null` as JSON |
| `m.Get("made")`, and `~`, `from` or `to` | the value | a panic, which names the method to use |
| `To` into a type with an `UnmarshalText` method, from a capture that has captures | an error | the type, read from the capture's text |

`Caps(m)` and `Chunks(m)` become `m.Caps()` and `m.Chunks()`, and a function of
your own that takes a match takes a `grammar.Match`. For code that's better left
alone, `m.Scalar()` gives what `Parse` gave, less anything that a [scalar
action](REFERENCE.md#native-matches) wrote to the match it was given.

You can still ask for the other kind, whichever way the grammar was declared.
Each call has a form that says what it gives, ending in `Native` or in
`Scalar`:

<!-- recipe: ExampleGrammar_ParseScalar_either -->
```go
ordinary := grammar.MustCompile(`
grammar Skill {
    token TOP   { <name> ' (' <years> ')' }
    token name  { <:L>+ }
    token years { \d+ }
}`)
native := ordinary.Native()

text := "Go (3), SQL (5)"
fmt.Println(ordinary.Subparse(text).At("name.~"), native.Subparse(text).Get("name"))
fmt.Println(native.SubparseScalar(text).At("name.~"), ordinary.SubparseNative(text).Get("name"))

for _, m := range native.FindAllScalar(text).All() { // scalar data, from a native grammar
	fmt.Println(m.At("name.~"), m.At("years.~").Int()+1)
}
fmt.Println(native.FindScalar(text).At("years.~"), native.ParseScalar(text).Defined())
fmt.Println(native.Split(text)[1], native.SplitScalar(text).Get(1)) // a string, and a scalar

// The calls that say why give the same reason either way.
_, why := native.FindErr("Go")
_, whyScalar := native.FindErrScalar("Go")
fmt.Println(why, whyScalar.Error() == why.Error())
_, why = native.SubparseErr("Go")
_, whyScalar = native.SubparseErrScalar("Go")
fmt.Println(why, whyScalar.Error() == why.Error())
_, whyScalar = native.ParseErrScalar("Go")
fmt.Println(whyScalar)
none, err := native.FindAllErr("Go")
noneScalar, errScalar := native.FindAllErrScalar("Go")
fmt.Println(len(none), err != nil, noneScalar.Length(), errScalar != nil)
```

```
Go Go
Go Go
Go 4
SQL 6
3 false
Go (3) Go (3)
grammar Skill: line 1, column 3: expected ' (', found end of text (trying from line 1, column 1) true
grammar Skill: line 1, column 3: expected ' (', found end of text true
grammar Skill: line 1, column 3: expected ' (', found end of text
0 true 0 true
```

<details>
<summary>The whole program</summary>

```go
package main

import (
	"fmt"

	"github.com/nukopian/grammar"
)

// The same grammar either way: a call can say which match it gives, whichever
// kind of grammar it's called on.
func main() {
	ordinary := grammar.MustCompile(`
grammar Skill {
    token TOP   { <name> ' (' <years> ')' }
    token name  { <:L>+ }
    token years { \d+ }
}`)
	native := ordinary.Native()

	text := "Go (3), SQL (5)"
	fmt.Println(ordinary.Subparse(text).At("name.~"), native.Subparse(text).Get("name"))
	fmt.Println(native.SubparseScalar(text).At("name.~"), ordinary.SubparseNative(text).Get("name"))

	for _, m := range native.FindAllScalar(text).All() { // scalar data, from a native grammar
		fmt.Println(m.At("name.~"), m.At("years.~").Int()+1)
	}
	fmt.Println(native.FindScalar(text).At("years.~"), native.ParseScalar(text).Defined())
	fmt.Println(native.Split(text)[1], native.SplitScalar(text).Get(1)) // a string, and a scalar

	// The calls that say why give the same reason either way.
	_, why := native.FindErr("Go")
	_, whyScalar := native.FindErrScalar("Go")
	fmt.Println(why, whyScalar.Error() == why.Error())
	_, why = native.SubparseErr("Go")
	_, whyScalar = native.SubparseErrScalar("Go")
	fmt.Println(why, whyScalar.Error() == why.Error())
	_, whyScalar = native.ParseErrScalar("Go")
	fmt.Println(whyScalar)
	none, err := native.FindAllErr("Go")
	noneScalar, errScalar := native.FindAllErrScalar("Go")
	fmt.Println(len(none), err != nil, noneScalar.Length(), errScalar != nil)
}
```

</details>

Building goes on with the ordinary grammar, so what `Extend` or `Token` gives
back isn't native, whatever you called it on. Put `Native()` last. In a
grammar's source it makes no difference: give `Compile` a native grammar, and
others can extend it as usual.

## Real postings

Postings don't hold still. They write the same title a dozen ways, put
hours in several shapes, and wrap what you want in headings and
boilerplate. These recipes take grammar to that text: word lists for
titles and units, a proto for hours, sections, and rules shared
between grammars.

### Job titles

Postings write the same title a dozen ways: "Front End Developer",
"Front-End Developers", "frontend developer". A word list with the
right options matches them all, and gives back the one way you chose to
write it, its canonical value. Each line of `AddRules` is a set of
synonyms, and the first on the line is what they all mean.

<!-- recipe: ExampleNewWordList_titles -->
```go
titles := grammar.NewWordList("titles",
	grammar.FoldCase(), grammar.Plurals(), grammar.LooseSpacing(),
	grammar.JoinedSpacing(), grammar.ExactAcronyms(), grammar.WholeWords())
if err := titles.AddRules(`
Front End Developer, Front End Engineer, UI Developer
IT Support, Helpdesk Analyst
Java Developer, Java Engineer, Java
`); err != nil {
	fmt.Println(err)
	return
}
g := grammar.MustCompile(`grammar Titles { token TOP { @titles } }`, titles)

text := "Hiring Front-End Developers and a frontend engineer. " +
	"Not a JavaScript Developer, and it support is someone else's job: " +
	"ask our IT Support team, or a Java developer."
found, err := grammar.ToAll[string](g.FindAll(text))
fmt.Printf("%q %v\n", found, err)
```

```
["Front End Developer" "Front End Developer" "IT Support" "Java Developer"] <nil>
```

<details>
<summary>The whole program</summary>

```go
package main

import (
	"fmt"

	"github.com/nukopian/grammar"
)

// A list of job titles, with the options postings need: Plurals for
// "Developers", LooseSpacing for "Front-End" and JoinedSpacing for
// "frontend", ExactAcronyms so "it" isn't "IT", and WholeWords so "Java"
// isn't the start of "JavaScript".
func main() {
	titles := grammar.NewWordList("titles",
		grammar.FoldCase(), grammar.Plurals(), grammar.LooseSpacing(),
		grammar.JoinedSpacing(), grammar.ExactAcronyms(), grammar.WholeWords())
	if err := titles.AddRules(`
Front End Developer, Front End Engineer, UI Developer
IT Support, Helpdesk Analyst
Java Developer, Java Engineer, Java
`); err != nil {
		fmt.Println(err)
		return
	}
	g := grammar.MustCompile(`grammar Titles { token TOP { @titles } }`, titles)

	text := "Hiring Front-End Developers and a frontend engineer. " +
		"Not a JavaScript Developer, and it support is someone else's job: " +
		"ask our IT Support team, or a Java developer."
	found, err := grammar.ToAll[string](g.FindAll(text))
	fmt.Printf("%q %v\n", found, err)
}
```

</details>

Each option is there for something real postings do:

- `FoldCase` ignores case, so "frontend engineer" counts.
- `Plurals` matches "Developers" for "Developer".
- `LooseSpacing` lets a hyphen stand for a space, as in "Front-End",
  and `JoinedSpacing` lets the space go, as in "frontend".
- `ExactAcronyms` keeps "IT" in capitals even under `FoldCase`, so "it
  support" isn't IT Support.
- `WholeWords` stops "Java" matching the start of "JavaScript", which
  is why the JavaScript role isn't in the output.

`ToAll[string]` turns each match into its canonical value, so the
result is plain Go strings. Raku's arrays have none of these options, so
this recipe isn't run in Raku.

### A title, part by part

A whole title has parts: a seniority, the title, perhaps a team after a
dash, and perhaps where you'll work, in brackets. A word list for each
kind of word, a grammar that says where each goes, and `To` hands back
a struct, every spelling turned into its canonical value. This is the
example the README opens with, whole.

<!-- recipe: ExampleTo_titleParts -->
```go
seniority := grammar.NewWordList("seniority", grammar.FoldCase())
titles := grammar.NewWordList("titles", grammar.FoldCase(), grammar.LooseSpacing())
arrangements := grammar.NewWordList("arrangements", grammar.FoldCase(), grammar.LooseSpacing())
for l, rules := range map[*grammar.WordList]string{
	seniority:    "Senior, Snr, Sr\nLead\nJunior, Jnr, Jr",
	titles:       "Software Engineer, Software Developer, SWE, Developer\nProduct Manager, PM",
	arrangements: "Remote, WFH, home based\nHybrid\nOnsite, on-site, office based",
} {
	if err := l.AddRules(rules); err != nil {
		fmt.Println(err)
		return
	}
}

g := grammar.MustCompile(`
grammar Title {
    token TOP         { [ <seniority> \s+ ]? <title> [ \s* <.dash> \s* <team> ]? [ \s* '(' <arrangement> ')' ]? }
    token seniority   { @seniority }
    token title       { @titles }
    token arrangement { @arrangements }
    token dash        { '-' | '–' | '|' }
    token team        { \w+ [ ' ' \w+ ]* }
}`, seniority, titles, arrangements)

// Capture names fill the fields of the same names, ignoring case: each
// word list's rule gives its canonical value, and team its text.
type Title struct {
	Seniority, Title, Team, Arrangement string
}
for _, text := range []string{
	"Snr SWE – Payments (WFH)",
	"product manager | Growth (office based)",
	"Lead Software Developer",
} {
	t, err := grammar.To[Title](g.Parse(text))
	fmt.Printf("%+v %v\n", t, err)
}
```

```
{Seniority:Senior Title:Software Engineer Team:Payments Arrangement:Remote} <nil>
{Seniority: Title:Product Manager Team:Growth Arrangement:Onsite} <nil>
{Seniority:Lead Title:Software Engineer Team: Arrangement:} <nil>
```

<details>
<summary>The whole program</summary>

```go
package main

import (
	"fmt"

	"github.com/nukopian/grammar"
)

// The workflow grammar is for: synonym lists, such as you'd pull from a
// synonym store, a grammar that says where each kind of word goes, and
// grammar.To to hand back typed Go. Every spelling of a title, a seniority
// or a working arrangement comes out as its canonical value.
func main() {
	seniority := grammar.NewWordList("seniority", grammar.FoldCase())
	titles := grammar.NewWordList("titles", grammar.FoldCase(), grammar.LooseSpacing())
	arrangements := grammar.NewWordList("arrangements", grammar.FoldCase(), grammar.LooseSpacing())
	for l, rules := range map[*grammar.WordList]string{
		seniority:    "Senior, Snr, Sr\nLead\nJunior, Jnr, Jr",
		titles:       "Software Engineer, Software Developer, SWE, Developer\nProduct Manager, PM",
		arrangements: "Remote, WFH, home based\nHybrid\nOnsite, on-site, office based",
	} {
		if err := l.AddRules(rules); err != nil {
			fmt.Println(err)
			return
		}
	}

	g := grammar.MustCompile(`
grammar Title {
    token TOP         { [ <seniority> \s+ ]? <title> [ \s* <.dash> \s* <team> ]? [ \s* '(' <arrangement> ')' ]? }
    token seniority   { @seniority }
    token title       { @titles }
    token arrangement { @arrangements }
    token dash        { '-' | '–' | '|' }
    token team        { \w+ [ ' ' \w+ ]* }
}`, seniority, titles, arrangements)

	// Capture names fill the fields of the same names, ignoring case: each
	// word list's rule gives its canonical value, and team its text.
	type Title struct {
		Seniority, Title, Team, Arrangement string
	}
	for _, text := range []string{
		"Snr SWE – Payments (WFH)",
		"product manager | Growth (office based)",
		"Lead Software Developer",
	} {
		t, err := grammar.To[Title](g.Parse(text))
		fmt.Printf("%+v %v\n", t, err)
	}
}
```

</details>

A capture that isn't there, such as the team in the last title, leaves
its field empty. As the lists fold case and make canonical values, this
recipe isn't run in Raku.

### Checking a word list

A word list that comes from a file or a synonym store can be wrong in
ways a grammar won't tell you about. The list can tell you itself:
how many phrases it holds, what they are, what each means, and which
phrases mean more than one thing. That's worth a test.

<!-- recipe: ExampleWordList_Ambiguous_checks -->
```go
roles := grammar.NewWordList("roles", grammar.FoldCase())
if err := roles.AddRules(`
# one rule a line, as a synonym store keeps them
Product Manager, Product Owner
Project Manager, Delivery Manager
PM => Product Manager, Project Manager
`); err != nil {
	fmt.Println(err)
	return
}
fmt.Println(roles.Name(), roles.Len())
fmt.Printf("%q\n", roles.Phrases())
fmt.Printf("%q\n", roles.Canonicals())
fmt.Printf("%q\n", roles.Canonical("delivery manager"))
fmt.Println(roles.Ambiguous())
```

```
roles 5
["delivery manager" "pm" "product manager" "product owner" "project manager"]
["Product Manager" "Project Manager"]
["Project Manager"]
map[pm:[Product Manager Project Manager]]
```

<details>
<summary>The whole program</summary>

```go
package main

import (
	"fmt"

	"github.com/nukopian/grammar"
)

// A word list can say what it holds, so a test can check a list that
// comes from a file or a synonym store before a grammar relies on it.
func main() {
	roles := grammar.NewWordList("roles", grammar.FoldCase())
	if err := roles.AddRules(`
# one rule a line, as a synonym store keeps them
Product Manager, Product Owner
Project Manager, Delivery Manager
PM => Product Manager, Project Manager
`); err != nil {
		fmt.Println(err)
		return
	}
	fmt.Println(roles.Name(), roles.Len())
	fmt.Printf("%q\n", roles.Phrases())
	fmt.Printf("%q\n", roles.Canonicals())
	fmt.Printf("%q\n", roles.Canonical("delivery manager"))
	fmt.Println(roles.Ambiguous())
}
```

</details>

`=>` maps a phrase to what it means without it being one of them, so
"pm" means both kinds of manager; `Ambiguous` finds such phrases, and a
match of one has the first meaning as its made value. With `FoldCase`
the phrases come back in lower case, as that's how the list compares
them.

### Changing a word list while a program runs

Suppose your program runs for weeks, searching adverts as they arrive, and someone adds
a synonym to the store. You can't just call `Add`: a list can't be changed while a
search is using it. Instead, build a new list and a new grammar, and swap the
grammar in for the old one. Go's `atomic.Pointer` makes the swap a single step,
so every search gets all of the old grammar or all of the new one.

<!-- recipe: ExampleNewWordList_changing -->
```go
var current atomic.Pointer[grammar.Grammar]

// refresh takes in the rules as the synonym store has them now.
refresh := func(rules string) error {
	roles := grammar.NewWordList("roles", grammar.FoldCase())
	if err := roles.AddRules(rules); err != nil {
		return err
	}
	g, err := grammar.Compile(`
grammar Advert {
    token TOP  { << <role> >> }
    token role { @roles }
}`, roles)
	if err != nil {
		return err
	}
	current.Store(g)
	return nil
}
// role is what any number of goroutines can call, at any time.
role := func(text string) string {
	return current.Load().Find(text).At("role.made").Str()
}

const advert = "We need an ETL developer in Leeds."
for _, rules := range []string{
	"Data Engineer, Data Developer",
	"Data Engineer, Data Developer, ETL Developer",
	"Data Engineer =>",
} {
	if err := refresh(rules); err != nil {
		fmt.Println(err)
	}
	fmt.Printf("%q\n", role(advert))
}
```

```
""
"Data Engineer"
grammar: synonym rule "Data Engineer =>" has nothing after =>
"Data Engineer"
```

<details>
<summary>The whole program</summary>

```go
package main

import (
	"fmt"
	"sync/atomic"

	"github.com/nukopian/grammar"
)

// A list can't be added to while a search is using it. So a program that
// learns new synonyms as it runs builds a new list and a new grammar, and
// swaps the grammar in for the old one in a single step.
func main() {
	var current atomic.Pointer[grammar.Grammar]

	// refresh takes in the rules as the synonym store has them now.
	refresh := func(rules string) error {
		roles := grammar.NewWordList("roles", grammar.FoldCase())
		if err := roles.AddRules(rules); err != nil {
			return err
		}
		g, err := grammar.Compile(`
grammar Advert {
    token TOP  { << <role> >> }
    token role { @roles }
}`, roles)
		if err != nil {
			return err
		}
		current.Store(g)
		return nil
	}
	// role is what any number of goroutines can call, at any time.
	role := func(text string) string {
		return current.Load().Find(text).At("role.made").Str()
	}

	const advert = "We need an ETL developer in Leeds."
	for _, rules := range []string{
		"Data Engineer, Data Developer",
		"Data Engineer, Data Developer, ETL Developer",
		"Data Engineer =>",
	} {
		if err := refresh(rules); err != nil {
			fmt.Println(err)
		}
		fmt.Printf("%q\n", role(advert))
	}
}
```

</details>

A search that had already started carries on with the grammar it loaded,
and the old one is freed when the last of them is done. So load the grammar once
for each piece of work, as `role` does. If you load it again halfway through
an advert, you could get two different lists.

The third set of rules has a mistake in it. `refresh` returns the
error before it gets as far as the swap, so searches carry on with the last
list that worked.

Building a grammar takes far longer than using one, so call
`refresh` when the store changes, or every few minutes, and not for each
advert.

### Headings that name something else

A heading such as "Legal notice" tells you what follows: the legal
part. A rule written with `=>` says so, mapping each phrase on the left
to the value on the right. Usually the value becomes a phrase too, as
synonym stores such as Elasticsearch have it, so "legal" on its own would also match. `MapOnly` stops
that: here, "Legal Secretary" isn't a heading, and `Canonical` finds no
meaning for "legal".

<!-- recipe: ExampleMapOnly_headings -->
```go
headings := grammar.NewWordList("headings", grammar.FoldCase(), grammar.MapOnly())
for _, rule := range []string{
	"legal notice, the legal bit => legal",
	"about the role, the role, your role => role",
} {
	if err := headings.AddRule(rule); err != nil {
		fmt.Println(err)
		return
	}
}
g := grammar.MustCompile(`
grammar Heading {
    token TOP     { ^^ <heading> ':' }
    token heading { @headings }
}`, headings)
text := "About the role: building maps.\nLegal Secretary wanted.\nLegal notice: we are an equal opportunities employer."
for _, m := range g.FindAll(text).All() {
	fmt.Printf("%-15q %s\n", m.At("heading.~").Str(), m.At("heading.made"))
}
fmt.Printf("%q\n", headings.Canonical("legal"))
```

```
"About the role" role
"Legal notice"  legal
[]
```

<details>
<summary>The whole program</summary>

```go
package main

import (
	"fmt"

	"github.com/nukopian/grammar"
)

// MapOnly maps a phrase to a value without making the value a phrase
// too, so "legal" can be what a heading means without "legal" being a
// heading.
func main() {
	headings := grammar.NewWordList("headings", grammar.FoldCase(), grammar.MapOnly())
	for _, rule := range []string{
		"legal notice, the legal bit => legal",
		"about the role, the role, your role => role",
	} {
		if err := headings.AddRule(rule); err != nil {
			fmt.Println(err)
			return
		}
	}
	g := grammar.MustCompile(`
grammar Heading {
    token TOP     { ^^ <heading> ':' }
    token heading { @headings }
}`, headings)
	text := "About the role: building maps.\nLegal Secretary wanted.\nLegal notice: we are an equal opportunities employer."
	for _, m := range g.FindAll(text).All() {
		fmt.Printf("%-15q %s\n", m.At("heading.~").Str(), m.At("heading.made"))
	}
	fmt.Printf("%q\n", headings.Canonical("legal"))
}
```

</details>

`AddRule` adds one rule at a time, for rules that come from somewhere
one by one; `AddRules` takes many, a line each. As the list folds case
and maps phrases to values, this recipe isn't run in Raku.

### Rates from a synonym store

When you keep synonyms in a store, such as those of the search engines
Elasticsearch and Solr,
`WordLists` makes a list of each set of rules, ready to hand to
`Compile`. Here the units of a rate come from the store, and the
grammar refers to them as `@units`.

<!-- recipe: ExampleWordLists_rates -->
```go
// as they might come from a synonym store, one set of rules per list
stored := map[string]string{
	"units":     "Year, annum, pa, p.a.\nWeek, wk, pw\nHour, hr, ph",
	"seniority": "Senior, Snr, Sr\nJunior, Jnr, Jr",
}
uses, err := grammar.WordLists(stored, grammar.FoldCase())
if err != nil {
	fmt.Println(err)
	return
}
g, err := grammar.Compile(`
grammar Rate {
    token TOP  { '£' $<amount>=[ \d+ ] \s* [ per | a | '/' ]? \s* <unit> }
    token unit { @units }
}`, uses...)
if err != nil {
	fmt.Println(err)
	return
}
for _, text := range []string{"£450 per WK", "£18/hr", "£40000 p.a."} {
	m := g.Parse(text)
	fmt.Println(m.At("amount.~"), m.At("unit.made"))
}
```

```
450 Week
18 Hour
40000 Year
```

<details>
<summary>The whole program</summary>

```go
package main

import (
	"fmt"

	"github.com/nukopian/grammar"
)

// WordLists makes a word list of each set of synonym rules, in the format
// Elasticsearch and Solr use, so the lists can live wherever your
// synonyms are kept rather than in code.
func main() {
	// as they might come from a synonym store, one set of rules per list
	stored := map[string]string{
		"units":     "Year, annum, pa, p.a.\nWeek, wk, pw\nHour, hr, ph",
		"seniority": "Senior, Snr, Sr\nJunior, Jnr, Jr",
	}
	uses, err := grammar.WordLists(stored, grammar.FoldCase())
	if err != nil {
		fmt.Println(err)
		return
	}
	g, err := grammar.Compile(`
grammar Rate {
    token TOP  { '£' $<amount>=[ \d+ ] \s* [ per | a | '/' ]? \s* <unit> }
    token unit { @units }
}`, uses...)
	if err != nil {
		fmt.Println(err)
		return
	}
	for _, text := range []string{"£450 per WK", "£18/hr", "£40000 p.a."} {
		m := g.Parse(text)
		fmt.Println(m.At("amount.~"), m.At("unit.made"))
	}
}
```

</details>

A list the grammar doesn't use, `seniority` here, is simply not
called. `Compile` and `WordLists` return errors rather than panicking,
for grammars and lists that arrive at run time; `MustCompile` is for
grammars written in your code, where a mistake is a bug. As the lists
fold case and make canonical values, this recipe isn't run in Raku.

### Working hours

Hours come in several shapes: "37.5 hours per week", "9am – 5:30pm",
"12-hour shifts". A proto is a family of rules for one thing, a variant
for each shape, named `hours:sym<…>`. A call to `<hours>` tries the
variants as `|` does, the one that could match the most text first.

<!-- recipe: ExampleGrammar_FindAll_workingHours -->
```go
g := grammar.MustCompile(`
grammar Hours {
    token TOP { <hours> }
    proto token hours {*}
    token hours:sym<weekly> { <n> \s* [ hours | hrs ] \s+ [ per \s+ week | a \s+ week | pw ] }
    token hours:sym<daily>  { <start=time> \s* [ '-' | '–' | to ] \s* <end=time> }
    token hours:sym<shifts> { <n> '-'? \s* hour \s+ <sym> }
    token n    { \d+ [ '.' \d+ ]? }
    token time { \d ** 1..2 [ ':' \d\d ]? [ am | pm ] }
}`)
acts := grammar.Actions(map[string]func(*scalar.SV) any{
	"hours:sym<weekly>": func(m *scalar.SV) any { return "weekly: " + m.At("n.~").Str() },
	"hours:sym<daily>": func(m *scalar.SV) any {
		return "daily: " + m.At("start.~").Str() + " to " + m.At("end.~").Str()
	},
	"hours:sym<shifts>": func(m *scalar.SV) any { return "shifts: " + m.At("n.~").Str() + " hours" },
})
text := "37.5 hours per week, 9am – 5:30pm, or 12-hour shifts."
for _, m := range g.FindAll(text, acts).All() {
	fmt.Printf("%-18s %q\n", m.At("hours.made"), m.At("~"))
}
```

```
weekly: 37.5       "37.5 hours per week"
daily: 9am to 5:30pm "9am – 5:30pm"
shifts: 12 hours   "12-hour shifts"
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

// A proto is a family of rules, one for each way a posting puts the
// same thing; <hours> matches whichever variant fits, and each
// variant can have its own action.
func main() {
	g := grammar.MustCompile(`
grammar Hours {
    token TOP { <hours> }
    proto token hours {*}
    token hours:sym<weekly> { <n> \s* [ hours | hrs ] \s+ [ per \s+ week | a \s+ week | pw ] }
    token hours:sym<daily>  { <start=time> \s* [ '-' | '–' | to ] \s* <end=time> }
    token hours:sym<shifts> { <n> '-'? \s* hour \s+ <sym> }
    token n    { \d+ [ '.' \d+ ]? }
    token time { \d ** 1..2 [ ':' \d\d ]? [ am | pm ] }
}`)
	acts := grammar.Actions(map[string]func(*scalar.SV) any{
		"hours:sym<weekly>": func(m *scalar.SV) any { return "weekly: " + m.At("n.~").Str() },
		"hours:sym<daily>": func(m *scalar.SV) any {
			return "daily: " + m.At("start.~").Str() + " to " + m.At("end.~").Str()
		},
		"hours:sym<shifts>": func(m *scalar.SV) any { return "shifts: " + m.At("n.~").Str() + " hours" },
	})
	text := "37.5 hours per week, 9am – 5:30pm, or 12-hour shifts."
	for _, m := range g.FindAll(text, acts).All() {
		fmt.Printf("%-18s %q\n", m.At("hours.made"), m.At("~"))
	}
}
```

</details>

Inside a variant, `<sym>` matches the name in its angle brackets, so
`hours:sym<shifts>` matches the word "shifts". Each variant has its own
action, named after it in full. A grammar that extends this one can add
a variant, such as `hours:sym<rota>`, without touching the others.

### Cutting a description into sections

`Split` gives the text between a grammar's matches, with each match's
text in place between them, so a grammar of headings cuts a
description into sections:

<!-- recipe: ExampleGrammar_Split_sections -->
```go
headings := grammar.MustCompile(`
grammar Headings {
    token TOP     { <?after [ ^ | '.' \s+ ]> <heading> ':' }
    token heading { :i [ 'What you will do' | 'About you' | 'How to apply' ] }
}`)
text := "We're hiring. What you will do: lead a team. About you: you like Go. How to apply: email us."
pieces := headings.Split(text).StrSlice()
fmt.Printf("%q\n", pieces[0]) // before the first heading
for i := 1; i+1 < len(pieces); i += 2 {
	fmt.Printf("%-17s %q\n", pieces[i], strings.TrimSpace(pieces[i+1]))
}
```

```
"We're hiring. "
What you will do: "lead a team."
About you:        "you like Go."
How to apply:     "email us."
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

// Split cuts a text at a grammar's matches, keeping each match's text
// in place between the pieces, so a grammar of headings cuts a
// description into sections.
func main() {
	headings := grammar.MustCompile(`
grammar Headings {
    token TOP     { <?after [ ^ | '.' \s+ ]> <heading> ':' }
    token heading { :i [ 'What you will do' | 'About you' | 'How to apply' ] }
}`)
	text := "We're hiring. What you will do: lead a team. About you: you like Go. How to apply: email us."
	pieces := headings.Split(text).StrSlice()
	fmt.Printf("%q\n", pieces[0]) // before the first heading
	for i := 1; i+1 < len(pieces); i += 2 {
		fmt.Printf("%-17s %q\n", pieces[i], strings.TrimSpace(pieces[i+1]))
	}
}
```

</details>

The pieces alternate, text then heading, and there's always text
before the first heading and after the last, even if it's empty. The
lookbehind, `<?after …>`, means a heading counts only at the start of
the text or after a sentence.

### Sections with their headings

A grammar can capture each section whole instead, its heading and
its body. The body runs on until the next heading, which
`<!heading>` checks for before each character: it calls the rule to
look ahead, without matching anything.

<!-- recipe: ExampleGrammar_FindAll_sections -->
```go
g := grammar.MustCompile(`
grammar Sections {
    token TOP     { <heading> \s* $<body>=[ [ <!heading> . ]+ ] }
    token heading { :i [ 'What you will do' | 'About you' | 'How to apply' ] ':' }
}`)
text := "We're hiring. What you will do: lead a team. About you: you like Go. How to apply: email us."
for _, m := range g.FindAll(text).All() {
	fmt.Printf("%-17s %q\n", m.At("heading.~"), strings.TrimSpace(m.At("body.~").Str()))
}
```

```
What you will do: "lead a team."
About you:        "you like Go."
How to apply:     "email us."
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

// A section is a heading and what follows it, up to the next heading:
// <!heading> stops the body where another heading starts.
func main() {
	g := grammar.MustCompile(`
grammar Sections {
    token TOP     { <heading> \s* $<body>=[ [ <!heading> . ]+ ] }
    token heading { :i [ 'What you will do' | 'About you' | 'How to apply' ] ':' }
}`)
	text := "We're hiring. What you will do: lead a team. About you: you like Go. How to apply: email us."
	for _, m := range g.FindAll(text).All() {
		fmt.Printf("%-17s %q\n", m.At("heading.~"), strings.TrimSpace(m.At("body.~").Str()))
	}
}
```

</details>

`<?heading>` is the opposite, succeeding only where a heading starts.
Both are lookarounds, like `<?before …>`, written as a call to a rule
you've named.

### Sharing rules between grammars

Salary, bonus and pay all need money. A role is a library of rules,
here `Money`, that a grammar takes in with `does`. A grammar can also
inherit from others with `is`, one parent or several, and replace any
rule it inherits by defining its own, as `Pay` replaces `TOP`.

<!-- recipe: ExampleGrammar_FindAll_sharedRules -->
```go
money := grammar.MustCompile(`
role Money {
    token money  { '£' \s? <amount> }
    token amount { <num> $<k>=[:i k]? }
    token num    { \d+ [ ',' \d ** 3 ]* [ '.' \d+ ]? }
}`)
salary := grammar.MustCompile(`
grammar Salary does Money {
    token TOP   { <range> }
    token range { <min=money> \s* [ '-' | '–' | to ] \s* <max=money> }
}`, money)
bonus := grammar.MustCompile(`
grammar Bonus does Money {
    token TOP { :i bonus \s+ [ of | 'up to' ] \s+ <money> }
}`, money)
period := grammar.MustCompile(`
grammar Period {
    token TOP    { <period> }
    token period { :i per \s+ [ annum | year | hour ] }
}`)
pay := grammar.MustCompile(`
grammar Pay is Salary is Period {
    token TOP { <range> \s+ <period> }
}`, salary, period)

text := "Pay: £45k - £55,000 per annum, plus a bonus of £5k."
for _, g := range []*grammar.Grammar{salary, bonus, period, pay} {
	for _, m := range g.FindAll(text).All() {
		fmt.Printf("%-6s %q\n", g.Name(), m.At("~"))
	}
}
fmt.Println(pay.Find(text).At("range.max.amount.num.~"))
```

```
Salary "£45k - £55,000"
Bonus  "bonus of £5k"
Period "per annum"
Pay    "£45k - £55,000 per annum"
55,000
```

<details>
<summary>The whole program</summary>

```go
package main

import (
	"fmt"

	"github.com/nukopian/grammar"
)

// A role is a library of rules that grammars take in with does; a
// grammar inherits from one or more others with is, and overrides a
// rule by defining its own. Compile each once, and pass it to the
// grammars that use it.
func main() {
	money := grammar.MustCompile(`
role Money {
    token money  { '£' \s? <amount> }
    token amount { <num> $<k>=[:i k]? }
    token num    { \d+ [ ',' \d ** 3 ]* [ '.' \d+ ]? }
}`)
	salary := grammar.MustCompile(`
grammar Salary does Money {
    token TOP   { <range> }
    token range { <min=money> \s* [ '-' | '–' | to ] \s* <max=money> }
}`, money)
	bonus := grammar.MustCompile(`
grammar Bonus does Money {
    token TOP { :i bonus \s+ [ of | 'up to' ] \s+ <money> }
}`, money)
	period := grammar.MustCompile(`
grammar Period {
    token TOP    { <period> }
    token period { :i per \s+ [ annum | year | hour ] }
}`)
	pay := grammar.MustCompile(`
grammar Pay is Salary is Period {
    token TOP { <range> \s+ <period> }
}`, salary, period)

	text := "Pay: £45k - £55,000 per annum, plus a bonus of £5k."
	for _, g := range []*grammar.Grammar{salary, bonus, period, pay} {
		for _, m := range g.FindAll(text).All() {
			fmt.Printf("%-6s %q\n", g.Name(), m.At("~"))
		}
	}
	fmt.Println(pay.Find(text).At("range.max.amount.num.~"))
}
```

</details>

Each grammar is compiled once, and passed to `MustCompile` for the
grammars that use it, so money is written once. `Pay` reads
`range.max.amount.num`: the capture names go down through the rules,
from `Pay` to `Salary` to `Money`, wherever each was defined.

### Showing a grammar to others

Someone who knows the postings may need to check your rules without knowing
any Raku. `EBNF` prints them in EBNF, the notation that specifications such
as XML's use: `::=` means "is", `|` means "or", and `?`, `*` and `+` mean
what they do in a regex.

<!-- recipe: ExampleGrammar_EBNF_pay -->
```go
periods := grammar.NewWordList("periods", grammar.FoldCase()).
	Add("per year", "per annum", "p.a.", "a year").
	Add("per hour", "an hour", "hourly")
pay := grammar.MustCompile(`
grammar Pay {
    rule  TOP    { <min=money> [ '-' <max=money> ]? <period>? }
    token money  { '£' <num> k? <!before \d> }
    token num    { \d ** 1..3 [ ',' \d ** 3 ]* }
    token period { @periods }
}`, periods)
fmt.Print(pay.EBNF())
```

```
/* grammar Pay: which texts may match, but not which way is tried first */
TOP    ::= /* spaces allowed between the parts: <.ws> */ money ( "-" money )? period?
money  ::= "£" num "k"? /* <!before \d> */
period ::= "a year" | "an hour" | "hourly" | "p.a." | "per annum" | "per hour"
         | "per year" /* in any case */
num    ::= digit digit? digit? ( "," digit digit digit )*
digit  ::= [0-9] /* and others beyond ASCII: \d */
```

<details>
<summary>The whole program</summary>

```go
package main

import (
	"fmt"

	"github.com/nukopian/grammar"
)

// EBNF prints a grammar's rules in EBNF, the notation that specifications
// use, for someone who doesn't read Raku, or for a tool that reads EBNF.
func main() {
	periods := grammar.NewWordList("periods", grammar.FoldCase()).
		Add("per year", "per annum", "p.a.", "a year").
		Add("per hour", "an hour", "hourly")
	pay := grammar.MustCompile(`
grammar Pay {
    rule  TOP    { <min=money> [ '-' <max=money> ]? <period>? }
    token money  { '£' <num> k? <!before \d> }
    token num    { \d ** 1..3 [ ',' \d ** 3 ]* }
    token period { @periods }
}`, periods)
	fmt.Print(pay.EBNF())
}
```

</details>

`TOP` comes first, then each rule in the order it's first used, the word list
and `\d` among them. What EBNF has no way to say is in a comment, as the
grammar writes it: here, that no digit may follow the pay, and that a `rule`
allows spaces between its parts.

Someone who reads neither Raku nor EBNF can still follow a picture.
`DiagramText` draws the same rules as railroad diagrams:

<!-- recipe: ExampleGrammar_DiagramText_pay -->
```go
periods := grammar.NewWordList("periods", grammar.FoldCase()).
	Add("per year", "per annum", "p.a.", "a year").
	Add("per hour", "an hour", "hourly")
pay := grammar.MustCompile(`
grammar Pay {
    rule  TOP    { <min=money> [ '-' <max=money> ]? <period>? }
    token money  { '£' <num> k? <!before \d> }
    token num    { \d ** 1..3 [ ',' \d ** 3 ]* }
    token period { @periods }
}`, periods)
fmt.Print(pay.DiagramText())
```

```
TOP  (spaces allowed between the parts: <.ws>)
●─money──┬────────────┬──┬────────┬─●
         └─"-"──money─┘  └─period─┘

money
●─"£"──num──┬─────┬──┤ <!before \d> ├─●
            └─"k"─┘

period  (in any case)
●─┬─"a year"────┬─●
  ├─"an hour"───┤
  ├─"hourly"────┤
  ├─"p.a."──────┤
  ├─"per annum"─┤
  ├─"per hour"──┤
  └─"per year"──┘

num
●─digit──┬───────┬──┬───────┬──┬──────────────────────────────┬─●
         └─digit─┘  └─digit─┘  └─┬─","──digit──digit──digit─┬─┘
                                 └────────────←─────────────┘

digit  (and others beyond ASCII: \d)
●─[0-9]─●
```

<details>
<summary>The whole program</summary>

```go
package main

import (
	"fmt"

	"github.com/nukopian/grammar"
)

// DiagramText draws a grammar's rules as railroad diagrams, for someone who
// reads neither Raku nor EBNF. Follow the track from left to right.
func main() {
	periods := grammar.NewWordList("periods", grammar.FoldCase()).
		Add("per year", "per annum", "p.a.", "a year").
		Add("per hour", "an hour", "hourly")
	pay := grammar.MustCompile(`
grammar Pay {
    rule  TOP    { <min=money> [ '-' <max=money> ]? <period>? }
    token money  { '£' <num> k? <!before \d> }
    token num    { \d ** 1..3 [ ',' \d ** 3 ]* }
    token period { @periods }
}`, periods)
	fmt.Print(pay.DiagramText())
}
```

</details>

Start at the left and follow the track to the right. Where it forks, take any
branch: the pay may have a second figure, or go straight past it. An arrow marks
the way back round, so after the first few digits of a number, a comma and three
more may come as often as you like.

A text that can follow the track may still not match. Like the EBNF, a picture
doesn't show which way is tried first, or that a `token` never gives back what it
has taken.

What was a comment in the EBNF is one of two things here. A part of the rule
that EBNF can't say, such as `<!before \d>`, is in a box on the track, where
it's checked. A note, such as "in any case", is beside the rule's name.

A drawing is up to 80 characters wide, and a longer rule carries on along a line
below: a `→` ends the one, and another starts the next. `DiagramWidth` changes the width, which is
handy for a comment in your code. A long phrase is drawn whole, and brackets inside
brackets each need room for their track, so either can still make a drawing wider.

For a web page, `DiagramSVG` draws the same thing as a picture:

<!-- recipe: ExampleGrammar_DiagramSVG_page -->
```go
hours := grammar.MustCompile(`
grammar Hours {
    token TOP    { <num> ' ' [ hours | hrs ] ' ' <period> }
    token num    { \d ** 1..2 }
    token period { 'per week' | 'a week' | weekly }
}`)
page := "<h2>How hours are read</h2>\n" + hours.DiagramSVG(grammar.DiagramWidth(40))
fmt.Println("rules drawn:", strings.Count(page, `class="railroad-name"`))
```

```
rules drawn: 4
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

// DiagramSVG draws the same diagrams as a picture, to put in a web page.
// DiagramWidth makes them narrower, to fit beside something else.
func main() {
	hours := grammar.MustCompile(`
grammar Hours {
    token TOP    { <num> ' ' [ hours | hrs ] ' ' <period> }
    token num    { \d ** 1..2 }
    token period { 'per week' | 'a week' | weekly }
}`)
	page := "<h2>How hours are read</h2>\n" + hours.DiagramSVG(grammar.DiagramWidth(40))
	fmt.Println("rules drawn:", strings.Count(page, `class="railroad-name"`))
}
```

</details>

This is the pay grammar again, from `DiagramSVG`:

![The rules of the pay grammar as railroad diagrams: TOP, money, period, num and digit](pay.svg)

Your page's own styles can change its colours. Each kind of shape is in a group
with a class, so `.railroad-rule rect { fill: white }` colours the boxes of
rules, and `.railroad-rule text { fill: navy }` the words in them.

### Starting from EBNF

If you know EBNF and not grammar, start from what you know. A format's
specification often gives its rules in EBNF, and `FromEBNF` writes them as a
grammar's source. These are XML's rules for an attribute, cut down a little,
with the numbers the specification gives them:

<!-- recipe: ExampleFromEBNF_attribute -->
```go
src, err := grammar.FromEBNF("Attributes", `
[41] Attribute ::= Name Eq AttValue
[5]  Name      ::= NameStart (NameStart | "-" | "." | [0-9])*
[4]  NameStart ::= ":" | [A-Z] | "_" | [a-z]
[25] Eq        ::= #x20* "=" #x20*
[10] AttValue  ::= '"' [^<&"]* '"' | "'" [^<&']* "'"  /* no references */
`)
if err != nil {
	panic(err)
}
fmt.Print(src)

g := grammar.MustCompile(src)
fmt.Println(g.Parse(`pay = "£45k"`).At("Attribute.AttValue.~"))
```

```
# A place to start, written from EBNF by FromEBNF, for you to edit.
#
# Each rule is a regex, which tries every way of matching, as EBNF means it.
# Make one a token, which is quicker, if it never has to give back what it
# has matched, or a rule, which is a token, if spaces may come between its
# parts. <name> keeps what it matches, and <.name> doesn't.
grammar Attributes {
    regex TOP { <Attribute> }

    regex Attribute { <Name> <Eq> <AttValue> }
    regex Name { <NameStart> [ <NameStart> | '-' | '.' | <[0..9]> ]* }
    regex NameStart { ':' | <[A..Z]> | '_' | <[a..z]> }
    regex Eq { ' '* '=' ' '* }

    # no references
    regex AttValue { '"' <-[< & "]>* '"' | '\'' <-[< & ']>* '\'' }
}
"£45k"
```

<details>
<summary>The whole program</summary>

```go
package main

import (
	"fmt"

	"github.com/nukopian/grammar"
)

// FromEBNF writes a grammar's source from rules in EBNF, to edit. The rules
// are XML's for a name and an attribute, less most of its letters.
func main() {
	src, err := grammar.FromEBNF("Attributes", `
[41] Attribute ::= Name Eq AttValue
[5]  Name      ::= NameStart (NameStart | "-" | "." | [0-9])*
[4]  NameStart ::= ":" | [A-Z] | "_" | [a-z]
[25] Eq        ::= #x20* "=" #x20*
[10] AttValue  ::= '"' [^<&"]* '"' | "'" [^<&']* "'"  /* no references */
`)
	if err != nil {
		panic(err)
	}
	fmt.Print(src)

	g := grammar.MustCompile(src)
	fmt.Println(g.Parse(`pay = "£45k"`).At("Attribute.AttValue.~"))
}
```

</details>

Set beside each other, the two show most of the syntax: a name goes in angle
brackets, `[ … ]` groups, as `( … )` does in EBNF, and `[a-z]` is `<[a..z]>`.

It's a place to start, so save the source and edit it. What would you change
here? `Name`, `NameStart` and `Eq` never need to give anything back, so each
can be a `token`. [Giving back: tokens and
regexes](#giving-back-tokens-and-regexes) says how to tell. The reference has
[what changes on the way](REFERENCE.md#from-ebnf-fromebnf).

## When a grammar won't match

Sooner or later a grammar won't match text you think it should. grammar
can tell you where it gave up and what it expected, check your paths
before they fail quietly, and show you the parse as it happens. These
recipes use the tour's pay grammar, kept in a constant, which each
one's whole program includes:

<!-- recipe: payGrammar -->
```go
const payGrammar = `
grammar Pay {
    token TOP    { <min=money> [ <.sep> <max=money> ]? <period>? }
    token money  { '£' \s? <amount> }
    token amount { <num> [ $<k>=[:i k] ]? }
    token num    { \d ** 1..3 [ ',' \d ** 3 ]* [ '.' \d+ ]? }
    token sep    { \s* [ '-' | '–' | to ] \s* }
    token period { :i \s* [ 'p.a.' | pa | per \s+ [ annum | year | hour | day ] ] }
}`
```

Two other checks help. A grammar here is Raku's syntax, so Rakudo can
say whether it would match: if Raku agrees with grammar, the grammar
needs changing; if not, it may be one of the
[differences from Raku](REFERENCE.md#differences-from-raku). And most
surprises are a token not giving back, or a space that means nothing:
see [What you might assume](REFERENCE.md#what-you-might-assume).

### Where it failed

`ParseErr` is `Parse` with a reason when it fails: where the parse got
furthest, and what the grammar expected there. Everything before that
point matched something, so it's usually where the grammar and the text
part company.

<!-- recipe: ExampleGrammar_ParseErr_whereItFailed -->
```go
pay := grammar.MustCompile(payGrammar)
for _, text := range []string{"£45k - 55,000", "£45k - £55,00", "£45k - £55k pa, DOE"} {
	_, err := pay.ParseErr(text)
	fmt.Println(err)
}

// The same, as fields, for a program to act on
_, err := pay.ParseErr("£45k - 55,000")
var pe *grammar.ParseError
if errors.As(err, &pe) {
	fmt.Printf("column %d, expected %q, found %q\n", pe.Column, pe.Expected, pe.Found)
}
```

```
grammar Pay: line 1, column 8: expected <money>, found "55,000"
grammar Pay: line 1, column 14: expected \d, found end of text
grammar Pay: line 1, column 15: expected end of text, found ", DOE"
column 8, expected ["<money>"], found "55,000"
```

<details>
<summary>The whole program</summary>

```go
package main

import (
	"errors"
	"fmt"

	"github.com/nukopian/grammar"
)

// payGrammar is the tour's pay grammar, as several recipes use it.
const payGrammar = `
grammar Pay {
    token TOP    { <min=money> [ <.sep> <max=money> ]? <period>? }
    token money  { '£' \s? <amount> }
    token amount { <num> [ $<k>=[:i k] ]? }
    token num    { \d ** 1..3 [ ',' \d ** 3 ]* [ '.' \d+ ]? }
    token sep    { \s* [ '-' | '–' | to ] \s* }
    token period { :i \s* [ 'p.a.' | pa | per \s+ [ annum | year | hour | day ] ] }
}`

// ParseErr says where a parse got furthest, and what it expected there,
// which is usually where the grammar and the text part company.
func main() {
	pay := grammar.MustCompile(payGrammar)
	for _, text := range []string{"£45k - 55,000", "£45k - £55,00", "£45k - £55k pa, DOE"} {
		_, err := pay.ParseErr(text)
		fmt.Println(err)
	}

	// The same, as fields, for a program to act on
	_, err := pay.ParseErr("£45k - 55,000")
	var pe *grammar.ParseError
	if errors.As(err, &pe) {
		fmt.Printf("column %d, expected %q, found %q\n", pe.Column, pe.Expected, pe.Found)
	}
}
```

</details>

The first says a `£` was missing before 55,000. The second ran out of
text inside `\d ** 3`. The third matched, but left text over, which
`Parse` doesn't allow. The error is a `*grammar.ParseError`, whose fields
a program can act on, as the last line does.

### When a search finds nothing

A search tries every position, so "it failed" could mean anywhere.
`FindErr` reports the attempt that got furthest past where it started,
and where that was. `FindAllErr` is `FindAll` with the same error when
there are no matches at all, and `SubparseErr` is `Subparse` with
`ParseErr`'s.

<!-- recipe: ExampleGrammar_FindErr_nothingFound -->
```go
pay := grammar.MustCompile(payGrammar)
text := "Salary: £ TBC. Hours: 37.5 per week"
_, err := pay.FindErr(text)
fmt.Println(err)
all, err := pay.FindAllErr(text)
fmt.Println(all.Length(), err != nil)
_, err = pay.SubparseErr("Up to £45k") // Subparse must match from the start
fmt.Println(err)
```

```
grammar Pay: line 1, column 11: expected <amount>, found "TBC. Hours: 37.5 per" (trying from line 1, column 9)
0 true
grammar Pay: line 1, column 1: expected <money>, found "Up to £45k"
```

<details>
<summary>The whole program</summary>

```go
package main

import (
	"fmt"

	"github.com/nukopian/grammar"
)

// payGrammar is the tour's pay grammar, as several recipes use it.
const payGrammar = `
grammar Pay {
    token TOP    { <min=money> [ <.sep> <max=money> ]? <period>? }
    token money  { '£' \s? <amount> }
    token amount { <num> [ $<k>=[:i k] ]? }
    token num    { \d ** 1..3 [ ',' \d ** 3 ]* [ '.' \d+ ]? }
    token sep    { \s* [ '-' | '–' | to ] \s* }
    token period { :i \s* [ 'p.a.' | pa | per \s+ [ annum | year | hour | day ] ] }
}`

// FindErr says why a search found nothing: of its attempts at each
// position, the one that got furthest past where it started.
func main() {
	pay := grammar.MustCompile(payGrammar)
	text := "Salary: £ TBC. Hours: 37.5 per week"
	_, err := pay.FindErr(text)
	fmt.Println(err)
	all, err := pay.FindAllErr(text)
	fmt.Println(all.Length(), err != nil)
	_, err = pay.SubparseErr("Up to £45k") // Subparse must match from the start
	fmt.Println(err)
}
```

</details>

Here the attempt from the `£` at column 9 got furthest: it expected an
amount and found "TBC".

### Paths that can't match

`At` gives undef for a capture that didn't match, and also for one
that can't exist, so a typo such as `min.amont` fails quietly.
`CheckPath` says whether a path can ever be defined, and if not, why.
A test that checks every path your program reads catches the typo, and
catches a grammar that changed under the program.

<!-- recipe: ExampleGrammar_CheckPath_typos -->
```go
pay := grammar.MustCompile(payGrammar)
for _, path := range []string{"min.amount.num.~", "max.amount.k.~", "period.~", "min.amont", "per.~"} {
	fmt.Println(path, pay.CheckPath(path))
}
```

```
min.amount.num.~ <nil>
max.amount.k.~ <nil>
period.~ <nil>
min.amont grammar Pay: path "min.amont": rule money has no capture "amont" (it has: amount)
per.~ grammar Pay: path "per.~": rule TOP has no capture "per" (it has: max, min, money, period)
```

<details>
<summary>The whole program</summary>

```go
package main

import (
	"fmt"

	"github.com/nukopian/grammar"
)

// payGrammar is the tour's pay grammar, as several recipes use it.
const payGrammar = `
grammar Pay {
    token TOP    { <min=money> [ <.sep> <max=money> ]? <period>? }
    token money  { '£' \s? <amount> }
    token amount { <num> [ $<k>=[:i k] ]? }
    token num    { \d ** 1..3 [ ',' \d ** 3 ]* [ '.' \d+ ]? }
    token sep    { \s* [ '-' | '–' | to ] \s* }
    token period { :i \s* [ 'p.a.' | pa | per \s+ [ annum | year | hour | day ] ] }
}`

// A misspelt capture reads undef, as one that didn't match does, so a
// typo fails quietly. CheckPath says whether a path can ever be defined,
// and if not, why: a test can check every path a program reads.
func main() {
	pay := grammar.MustCompile(payGrammar)
	for _, path := range []string{"min.amount.num.~", "max.amount.k.~", "period.~", "min.amont", "per.~"} {
		fmt.Println(path, pay.CheckPath(path))
	}
}
```

</details>

A capture that's in the grammar but optional, such as `max.amount.k`,
passes: some text could define it.

### Watching a parse

When the reason still isn't clear, watch the grammar work. `Trace`
prints each rule as it's tried, indented by how deep it is, with what it
matched or `FAIL`, as Raku's `Grammar::Tracer` does.

<!-- recipe: ExampleTrace_pay -->
```go
pay := grammar.MustCompile(payGrammar)
pay.Parse("£45k per annum", grammar.Trace(os.Stdout))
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

<details>
<summary>The whole program</summary>

```go
package main

import (
	"os"

	"github.com/nukopian/grammar"
)

// payGrammar is the tour's pay grammar, as several recipes use it.
const payGrammar = `
grammar Pay {
    token TOP    { <min=money> [ <.sep> <max=money> ]? <period>? }
    token money  { '£' \s? <amount> }
    token amount { <num> [ $<k>=[:i k] ]? }
    token num    { \d ** 1..3 [ ',' \d ** 3 ]* [ '.' \d+ ]? }
    token sep    { \s* [ '-' | '–' | to ] \s* }
    token period { :i \s* [ 'p.a.' | pa | per \s+ [ annum | year | hour | day ] ] }
}`

// Trace prints each rule as it's tried, indented by depth, with what it
// matched or FAIL, as Raku's Grammar::Tracer does.
func main() {
	pay := grammar.MustCompile(payGrammar)
	pay.Parse("£45k per annum", grammar.Trace(os.Stdout))
}
```

</details>

`sep` failed, as the text has no range, and the parse went on to
`period`, which matched " per annum".

## Grammars built in Go

Every grammar so far was written as text. Each can also be built in Go,
rule by rule, node by node, which is how a program makes a grammar it
can't write in advance. Each recipe here builds a grammar both ways and
checks they agree.

### A grammar in Go

Writing a grammar as text is usually clearer, but sometimes a program
needs to build one: from configuration, say, or from parts chosen at
run time. `New` starts a grammar, `Token` and `Regex` add rules, and
each piece of the syntax is a node: `Lit` for `'£'`, `Call` for
`<amount>`, `Seq` for one thing after another, `Opt` for `?`, and so on.
This is part of the tour's pay grammar, built in Go and written as
text, and the two find the same matches.

<!-- recipe: ExampleNew_pay -->
```go
digit := grammar.Class(unicode.IsDigit) // \d
space := grammar.Class(unicode.IsSpace) // \s
built := grammar.New("Pay").
	Token("TOP", grammar.Seq(
		grammar.Alias("min", "money"),
		grammar.Opt(grammar.Seq(grammar.Silent("sep"), grammar.Alias("max", "money"))))).
	Token("money", grammar.Seq(grammar.Lit("£"), grammar.Opt(space), grammar.Call("amount"))).
	Token("amount", grammar.Seq(
		grammar.Call("num"),
		grammar.Opt(grammar.Named("k", grammar.IgnoreCase(grammar.Lit("k")))))).
	Token("num", grammar.Seq(
		grammar.Repeat(digit, 1, 3),
		grammar.Star(grammar.Seq(grammar.Lit(","), grammar.Repeat(digit, 3, 3))))).
	Token("sep", grammar.Seq(
		grammar.Star(space),
		grammar.Alt(grammar.Lit("-"), grammar.Lit("–"), grammar.Lit("to")),
		grammar.Star(space)))

written := grammar.MustCompile(`
grammar Pay {
    token TOP    { <min=money> [ <.sep> <max=money> ]? }
    token money  { '£' \s? <amount> }
    token amount { <num> [ $<k>=[:i k] ]? }
    token num    { \d ** 1..3 [ ',' \d ** 3 ]* }
    token sep    { \s* [ '-' | '–' | to ] \s* }
}`)

text := "We pay £45k – £55,000 per annum, plus a £5K bonus."
for _, m := range built.FindAll(text).All() {
	fmt.Println(m.At("min.~"), m.At("max.~").Or("-"))
}
fmt.Println("the same as the text:", built.FindAll(text).Diff(written.FindAll(text)) == "")
```

```
£45k £55,000
£5K -
the same as the text: true
```

<details>
<summary>The whole program</summary>

```go
package main

import (
	"fmt"
	"unicode"

	"github.com/nukopian/grammar"
)

// A grammar can be built in Go as well as written as text: New starts
// one, and each rule's body is made of nodes, one for each piece of the
// syntax. This is the tour's pay grammar, less its period, both ways.
func main() {
	digit := grammar.Class(unicode.IsDigit) // \d
	space := grammar.Class(unicode.IsSpace) // \s
	built := grammar.New("Pay").
		Token("TOP", grammar.Seq(
			grammar.Alias("min", "money"),
			grammar.Opt(grammar.Seq(grammar.Silent("sep"), grammar.Alias("max", "money"))))).
		Token("money", grammar.Seq(grammar.Lit("£"), grammar.Opt(space), grammar.Call("amount"))).
		Token("amount", grammar.Seq(
			grammar.Call("num"),
			grammar.Opt(grammar.Named("k", grammar.IgnoreCase(grammar.Lit("k")))))).
		Token("num", grammar.Seq(
			grammar.Repeat(digit, 1, 3),
			grammar.Star(grammar.Seq(grammar.Lit(","), grammar.Repeat(digit, 3, 3))))).
		Token("sep", grammar.Seq(
			grammar.Star(space),
			grammar.Alt(grammar.Lit("-"), grammar.Lit("–"), grammar.Lit("to")),
			grammar.Star(space)))

	written := grammar.MustCompile(`
grammar Pay {
    token TOP    { <min=money> [ <.sep> <max=money> ]? }
    token money  { '£' \s? <amount> }
    token amount { <num> [ $<k>=[:i k] ]? }
    token num    { \d ** 1..3 [ ',' \d ** 3 ]* }
    token sep    { \s* [ '-' | '–' | to ] \s* }
}`)

	text := "We pay £45k – £55,000 per annum, plus a £5K bonus."
	for _, m := range built.FindAll(text).All() {
		fmt.Println(m.At("min.~"), m.At("max.~").Or("-"))
	}
	fmt.Println("the same as the text:", built.FindAll(text).Diff(written.FindAll(text)) == "")
}
```

</details>

`Class` takes any Go function from a character to a bool, so `\d` is
`unicode.IsDigit` here. `Alias` is `<min=money>`, `Silent` is `<.sep>`,
and `Named` is `$<k>=[ … ]`.

### Parameters in Go

A rule built in Go can take [arguments](#a-rule-that-takes-arguments) too.
Wrap its body in `Params`, with the parameters as Raku writes them.

<!-- recipe: ExampleParams -->
```go
atMost := func(m *scalar.SV, args ...*scalar.SV) bool {
	return scalar.NumCmp(m.At("0.~"), args[0]) <= 0
}
g := grammar.New("Week").
	Token("TOP", grammar.Seq(
		grammar.CallWith("field", "Hours", 40), grammar.Lit(", "),
		grammar.SilentWith("field", "Days", 7, 3))).
	Token("field", grammar.Params(grammar.Seq(
		grammar.Var("label"), grammar.Lit(": "), grammar.Capture(grammar.Plus(grammar.Digit)),
		grammar.AssertWith("atMost", atMost, grammar.Var("max")),
		grammar.AssertNotWith("atMost", atMost, grammar.Var("over")),
	), "$label, $max, $over = 0"))
for _, text := range []string{"Hours: 37, Days: 5", "Hours: 37, Days: 3", "Hours: 50, Days: 5"} {
	fmt.Printf("%s: %q\n", text, g.Parse(text).At("field.0.~").Str())
}
```

```
Hours: 37, Days: 5: "37"
Hours: 37, Days: 3: ""
Hours: 50, Days: 5: ""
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

// The same in Go: Params says what a rule takes, as Raku writes it, Var is
// one of them, and CallWith passes it.
func main() {
	atMost := func(m *scalar.SV, args ...*scalar.SV) bool {
		return scalar.NumCmp(m.At("0.~"), args[0]) <= 0
	}
	g := grammar.New("Week").
		Token("TOP", grammar.Seq(
			grammar.CallWith("field", "Hours", 40), grammar.Lit(", "),
			grammar.SilentWith("field", "Days", 7, 3))).
		Token("field", grammar.Params(grammar.Seq(
			grammar.Var("label"), grammar.Lit(": "), grammar.Capture(grammar.Plus(grammar.Digit)),
			grammar.AssertWith("atMost", atMost, grammar.Var("max")),
			grammar.AssertNotWith("atMost", atMost, grammar.Var("over")),
		), "$label, $max, $over = 0"))
	for _, text := range []string{"Hours: 37, Days: 5", "Hours: 37, Days: 3", "Hours: 50, Days: 5"} {
		fmt.Printf("%s: %q\n", text, g.Parse(text).At("field.0.~").Str())
	}
}
```

</details>

`Var` is one of the rule's parameters. `CallWith` calls a rule with
arguments, and `SilentWith` does the same without capturing it, so `field`
here is the hours. `AssertWith` goes on when its function says yes, and
`AssertNotWith` when it says no: three days isn't over the three it's
given, so the second text doesn't match.

### Variables in Go

`My` declares a variable in a rule built in Go, as `:my` does (see [A value
for every rule](#a-value-for-every-rule)), and `Var` uses it. A `*` at the
start of its name makes it a dynamic one:

<!-- recipe: ExampleMy -->
```go
g := grammar.New("Range").
	Token("TOP", grammar.Seq(
		grammar.My("sep", " to "),
		grammar.Call("currency"), grammar.My("*CURRENCY", grammar.Backref("currency")),
		grammar.AliasOnly("min", "amount"), grammar.Var("sep"), grammar.AliasOnly("max", "pay"))).
	Token("currency", grammar.Alt(grammar.Lit("£"), grammar.Lit("€"))).
	Token("pay", grammar.Seq(grammar.Opt(grammar.Var("*CURRENCY")), grammar.Call("amount"))).
	Token("amount", grammar.Seq(grammar.Plus(grammar.Digit), grammar.Opt(grammar.Lit("k"))))
for _, text := range []string{"£30k to £40k", "£30k to €40k"} {
	fmt.Println(text, g.Parse(text).Defined())
}
```

```
£30k to £40k true
£30k to €40k false
```

<details>
<summary>The whole program</summary>

```go
package main

import (
	"fmt"

	"github.com/nukopian/grammar"
)

// The same in Go: My declares a variable, and Var uses it, in this rule, or
// if it's dynamic, with a *, in those it calls.
func main() {
	g := grammar.New("Range").
		Token("TOP", grammar.Seq(
			grammar.My("sep", " to "),
			grammar.Call("currency"), grammar.My("*CURRENCY", grammar.Backref("currency")),
			grammar.AliasOnly("min", "amount"), grammar.Var("sep"), grammar.AliasOnly("max", "pay"))).
		Token("currency", grammar.Alt(grammar.Lit("£"), grammar.Lit("€"))).
		Token("pay", grammar.Seq(grammar.Opt(grammar.Var("*CURRENCY")), grammar.Call("amount"))).
		Token("amount", grammar.Seq(grammar.Plus(grammar.Digit), grammar.Opt(grammar.Lit("k"))))
	for _, text := range []string{"£30k to £40k", "£30k to €40k"} {
		fmt.Println(text, g.Parse(text).Defined())
	}
}
```

</details>

A grammar built in Go needs no `{}`, so the currency can be kept as soon as
it's captured.

### Finding mistakes sooner

`Compile` reads a whole grammar, so it reports a call to a rule that
doesn't exist before anything is matched. A grammar built in Go is only
checked when it's first used, and then a mistake panics. `Check` finds
the same mistakes when you ask it to, so call it as soon as the grammar
is built, or in a test.

<!-- recipe: ExampleGrammar_Check_mistakes -->
```go
typo := grammar.New("Pay").
	Token("TOP", grammar.Seq(grammar.Lit("£"), grammar.Call("amout"))).
	Token("amount", grammar.Plus(grammar.Class(unicode.IsDigit)))
fmt.Println(typo.Check())

loop := grammar.New("Skills").
	Token("TOP", grammar.Seq(grammar.Call("TOP"), grammar.Lit(","), grammar.Call("skill"))).
	Token("skill", grammar.Plus(grammar.Class(unicode.IsLetter)))
fmt.Println(loop.Check())
```

```
grammar Pay: rule TOP calls <amout>, which doesn't exist
grammar Skills: rule TOP is left-recursive: TOP → TOP calls itself again before matching any text
```

<details>
<summary>The whole program</summary>

```go
package main

import (
	"fmt"
	"unicode"

	"github.com/nukopian/grammar"
)

// A grammar built in Go is checked only when it's first used, as Compile
// can't see it. Check finds its mistakes sooner: a call to a rule that
// doesn't exist, and a rule that calls itself before matching anything.
func main() {
	typo := grammar.New("Pay").
		Token("TOP", grammar.Seq(grammar.Lit("£"), grammar.Call("amout"))).
		Token("amount", grammar.Plus(grammar.Class(unicode.IsDigit)))
	fmt.Println(typo.Check())

	loop := grammar.New("Skills").
		Token("TOP", grammar.Seq(grammar.Call("TOP"), grammar.Lit(","), grammar.Call("skill"))).
		Token("skill", grammar.Plus(grammar.Class(unicode.IsLetter)))
	fmt.Println(loop.Check())
}
```

</details>

The second mistake is subtler: `TOP` calls itself before matching any
text, so it would never stop. Rakudo, given the same grammar and
"Go,Raku", was still going a minute later, with nothing to say;
`Check` tells you at once.

### Roles, protos and extensions in Go

Everything in [Sharing rules between grammars](#sharing-rules-between-grammars)
and [Working hours](#working-hours) can be built in Go too. `NewRole`
makes a role and `Does` takes it in; `Proto` declares a family of
rules, whose variants are added with `Token` under names such as
`hours:sym<daily>`; and `Extend` makes a grammar that inherits
another's rules, as `is` does, here adding a variant for shifts.

<!-- recipe: ExampleNewRole_hours -->
```go
digit := grammar.Class(unicode.IsDigit)
space := grammar.Class(unicode.IsSpace)
times := grammar.NewRole("Times").
	Token("time", grammar.Seq(
		grammar.Repeat(digit, 1, 2),
		grammar.Opt(grammar.Seq(grammar.Lit(":"), grammar.Repeat(digit, 2, 2))),
		grammar.Alt(grammar.Lit("am"), grammar.Lit("pm"))))
hours := grammar.New("Hours").Does(times).
	Token("TOP", grammar.Call("hours")).
	Proto("hours").
	Token("hours:sym<daily>", grammar.Seq(
		grammar.Alias("start", "time"),
		grammar.Star(space), grammar.Alt(grammar.Lit("–"), grammar.Lit("to")), grammar.Star(space),
		grammar.Alias("end", "time")))
rota := hours.Extend("Rota").
	Token("hours:sym<shifts>", grammar.Seq(
		grammar.Named("n", grammar.Plus(digit)), grammar.Opt(grammar.Lit("-")), grammar.Star(space),
		grammar.Lit("hour"), grammar.Plus(space), grammar.Sym()))
fmt.Println(times.IsRole(), hours.IsRole())

text := "9am – 5:30pm, or 12-hour shifts."
for _, g := range []*grammar.Grammar{hours, rota} {
	for _, m := range g.FindAll(text).All() {
		fmt.Printf("%-5s %q\n", g.Name(), m.At("~"))
	}
}

// The same, written as text
wTimes := grammar.MustCompile(`
role Times {
    token time { \d ** 1..2 [ ':' \d ** 2 ]? [ am | pm ] }
}`)
wHours := grammar.MustCompile(`
grammar Hours does Times {
    token TOP { <hours> }
    proto token hours {*}
    token hours:sym<daily> { <start=time> \s* [ '–' | to ] \s* <end=time> }
}`, wTimes)
wRota := grammar.MustCompile(`
grammar Rota is Hours {
    token hours:sym<shifts> { $<n>=[ \d+ ] '-'? \s* hour \s+ <sym> }
}`, wHours)
fmt.Println("the same as the text:",
	hours.FindAll(text).Diff(wHours.FindAll(text)) == "" && rota.FindAll(text).Diff(wRota.FindAll(text)) == "")
```

```
true false
Hours "9am – 5:30pm"
Rota  "9am – 5:30pm"
Rota  "12-hour shifts"
the same as the text: true
```

<details>
<summary>The whole program</summary>

```go
package main

import (
	"fmt"
	"unicode"

	"github.com/nukopian/grammar"
)

// Roles, protos and extensions in Go: NewRole makes a role, Does takes
// it in, Proto declares a family of rules, and Extend makes a grammar
// that inherits another's rules and can add variants to its protos.
func main() {
	digit := grammar.Class(unicode.IsDigit)
	space := grammar.Class(unicode.IsSpace)
	times := grammar.NewRole("Times").
		Token("time", grammar.Seq(
			grammar.Repeat(digit, 1, 2),
			grammar.Opt(grammar.Seq(grammar.Lit(":"), grammar.Repeat(digit, 2, 2))),
			grammar.Alt(grammar.Lit("am"), grammar.Lit("pm"))))
	hours := grammar.New("Hours").Does(times).
		Token("TOP", grammar.Call("hours")).
		Proto("hours").
		Token("hours:sym<daily>", grammar.Seq(
			grammar.Alias("start", "time"),
			grammar.Star(space), grammar.Alt(grammar.Lit("–"), grammar.Lit("to")), grammar.Star(space),
			grammar.Alias("end", "time")))
	rota := hours.Extend("Rota").
		Token("hours:sym<shifts>", grammar.Seq(
			grammar.Named("n", grammar.Plus(digit)), grammar.Opt(grammar.Lit("-")), grammar.Star(space),
			grammar.Lit("hour"), grammar.Plus(space), grammar.Sym()))
	fmt.Println(times.IsRole(), hours.IsRole())

	text := "9am – 5:30pm, or 12-hour shifts."
	for _, g := range []*grammar.Grammar{hours, rota} {
		for _, m := range g.FindAll(text).All() {
			fmt.Printf("%-5s %q\n", g.Name(), m.At("~"))
		}
	}

	// The same, written as text
	wTimes := grammar.MustCompile(`
role Times {
    token time { \d ** 1..2 [ ':' \d ** 2 ]? [ am | pm ] }
}`)
	wHours := grammar.MustCompile(`
grammar Hours does Times {
    token TOP { <hours> }
    proto token hours {*}
    token hours:sym<daily> { <start=time> \s* [ '–' | to ] \s* <end=time> }
}`, wTimes)
	wRota := grammar.MustCompile(`
grammar Rota is Hours {
    token hours:sym<shifts> { $<n>=[ \d+ ] '-'? \s* hour \s+ <sym> }
}`, wHours)
	fmt.Println("the same as the text:",
		hours.FindAll(text).Diff(wHours.FindAll(text)) == "" && rota.FindAll(text).Diff(wRota.FindAll(text)) == "")
}
```

</details>

`Hours` knows only the daily variant, so it finds one match; `Rota`
inherits that and adds shifts, so it finds both. `Sym` is `<sym>`, which
matches "shifts", the name in the variant's angle brackets.

### Every piece of the syntax in Go

Each piece of the syntax has a node. This table writes each one both
ways, builds a grammar of each, and checks the two find the same
matches. Each row is run in Raku as well, so you can trust the table
both ways, from the text to Go.

<!-- recipe: ExampleGrammar_Regex_syntaxInGo -->
```go
digit := grammar.Class(unicode.IsDigit) // \d
word := grammar.Class(unicode.IsLetter) // a letter, as <:L>
upper := grammar.Class(unicode.IsUpper) // <:Lu>
pound := grammar.Class(func(r rune) bool { return r == '£' || unicode.IsDigit(r) })
big := func(m *scalar.SV) bool { return m.At("~").Num() >= 100 }
langs := grammar.NewWordList("langs")
langs.Add("Go").Add("Raku").Add("SQL")

rows := []struct {
	text string
	node grammar.Node
}{
	{`'£' <?before \d>`, grammar.Seq(grammar.Lit("£"), grammar.Before(digit))},
	{`'£' <!before \d>`, grammar.Seq(grammar.Lit("£"), grammar.NotBefore(digit))},
	{`<?after '£'> \d+`, grammar.Seq(grammar.After(grammar.Lit("£")), grammar.Plus(digit))},
	{`<!after <[£\d]>> \d+`, grammar.Seq(grammar.NotAfter(pound), grammar.Plus(digit))},
	{`(\d) $0`, grammar.Seq(grammar.Capture(digit), grammar.Backref("0"))},
	{`[\d+]+ % ','`, grammar.Plus(grammar.Plus(digit)).Sep(grammar.Lit(","))},
	{`[\d+]+ %% ','`, grammar.Plus(grammar.Plus(digit)).SepTrailing(grammar.Lit(","))},
	{`'(' ~ ')' \d+`, grammar.Goal(grammar.Lit("("), grammar.Lit(")"), grammar.Plus(digit))},
	{`'£' \d+? 'k'`, grammar.Seq(grammar.Lit("£"), grammar.Plus(digit).Frugal(), grammar.Lit("k"))},
	{`\d+ '5'`, grammar.Seq(grammar.Plus(digit), grammar.Lit("5"))},
	{`[ :r \d+ ] '5'`, grammar.Seq(grammar.Ratchet(grammar.Plus(digit), true), grammar.Lit("5"))},
	{`<n=.num> 'k'`, grammar.Seq(grammar.AliasOnly("n", "num"), grammar.Lit("k"))},
	{`\d+ || <:L>+`, grammar.First(grammar.Plus(digit), grammar.Plus(word))},
	{`<:L>+ & [ <:Lu> <:L>* ]`, grammar.Conj(grammar.Plus(word), grammar.Seq(upper, grammar.Star(word)))},
	{`\d+ <?{ big($/) }>`, grammar.Seq(grammar.Plus(digit), grammar.Assert("big", big))},
	{`\d+ <!{ big($/) }>`, grammar.Seq(grammar.Plus(digit), grammar.AssertNot("big", big))},
	{`@langs`, grammar.Words(langs)},
}
text := "Pay £45k or £5k, (12) 455 shifts; Go, Raku and SQL, 1,2,3, £ TBC 11"
for _, row := range rows {
	built := grammar.New("G").
		Regex("TOP", row.node).
		Token("num", grammar.Plus(digit))
	written := grammar.MustCompile(`grammar G {
    regex TOP { `+row.text+` }
    token num { \d+ }
}`, grammar.Assertion("big", big), langs)
	var found []string
	for _, m := range built.FindAll(text).All() {
		found = append(found, m.At("~").Str())
	}
	same := built.FindAll(text).Diff(written.FindAll(text)) == ""
	fmt.Printf("%-24s %-5v %q\n", row.text, same, found)
}
```

```
'£' <?before \d>         true  ["£" "£"]
'£' <!before \d>         true  ["£"]
<?after '£'> \d+         true  ["45" "5"]
<!after <[£\d]>> \d+     true  ["12" "455" "1" "2" "3" "11"]
(\d) $0                  true  ["55" "11"]
[\d+]+ % ','             true  ["45" "5" "12" "455" "1,2,3" "11"]
[\d+]+ %% ','            true  ["45" "5" "12" "455" "1,2,3," "11"]
'(' ~ ')' \d+            true  ["(12)"]
'£' \d+? 'k'             true  ["£45k" "£5k"]
\d+ '5'                  true  ["45" "455"]
[ :r \d+ ] '5'           true  []
<n=.num> 'k'             true  ["45k" "5k"]
\d+ || <:L>+             true  ["Pay" "45" "k" "or" "5" "k" "12" "455" "shifts" "Go" "Raku" "and" "SQL" "1" "2" "3" "TBC" "11"]
<:L>+ & [ <:Lu> <:L>* ]  true  ["Pay" "Go" "Raku" "SQL" "TBC"]
\d+ <?{ big($/) }>       true  ["455"]
\d+ <!{ big($/) }>       true  ["45" "5" "12" "45" "5" "1" "2" "3" "11"]
@langs                   true  ["Go" "Raku" "SQL"]
```

<details>
<summary>The whole program</summary>

```go
package main

import (
	"fmt"
	"unicode"

	"github.com/nukopian/grammar"
	"github.com/nukopian/scalar"
)

// Every piece of the syntax has a node in Go. This table writes each
// both ways, builds a grammar of each, and checks the two find the same
// matches in a posting's text.
func main() {
	digit := grammar.Class(unicode.IsDigit) // \d
	word := grammar.Class(unicode.IsLetter) // a letter, as <:L>
	upper := grammar.Class(unicode.IsUpper) // <:Lu>
	pound := grammar.Class(func(r rune) bool { return r == '£' || unicode.IsDigit(r) })
	big := func(m *scalar.SV) bool { return m.At("~").Num() >= 100 }
	langs := grammar.NewWordList("langs")
	langs.Add("Go").Add("Raku").Add("SQL")

	rows := []struct {
		text string
		node grammar.Node
	}{
		{`'£' <?before \d>`, grammar.Seq(grammar.Lit("£"), grammar.Before(digit))},
		{`'£' <!before \d>`, grammar.Seq(grammar.Lit("£"), grammar.NotBefore(digit))},
		{`<?after '£'> \d+`, grammar.Seq(grammar.After(grammar.Lit("£")), grammar.Plus(digit))},
		{`<!after <[£\d]>> \d+`, grammar.Seq(grammar.NotAfter(pound), grammar.Plus(digit))},
		{`(\d) $0`, grammar.Seq(grammar.Capture(digit), grammar.Backref("0"))},
		{`[\d+]+ % ','`, grammar.Plus(grammar.Plus(digit)).Sep(grammar.Lit(","))},
		{`[\d+]+ %% ','`, grammar.Plus(grammar.Plus(digit)).SepTrailing(grammar.Lit(","))},
		{`'(' ~ ')' \d+`, grammar.Goal(grammar.Lit("("), grammar.Lit(")"), grammar.Plus(digit))},
		{`'£' \d+? 'k'`, grammar.Seq(grammar.Lit("£"), grammar.Plus(digit).Frugal(), grammar.Lit("k"))},
		{`\d+ '5'`, grammar.Seq(grammar.Plus(digit), grammar.Lit("5"))},
		{`[ :r \d+ ] '5'`, grammar.Seq(grammar.Ratchet(grammar.Plus(digit), true), grammar.Lit("5"))},
		{`<n=.num> 'k'`, grammar.Seq(grammar.AliasOnly("n", "num"), grammar.Lit("k"))},
		{`\d+ || <:L>+`, grammar.First(grammar.Plus(digit), grammar.Plus(word))},
		{`<:L>+ & [ <:Lu> <:L>* ]`, grammar.Conj(grammar.Plus(word), grammar.Seq(upper, grammar.Star(word)))},
		{`\d+ <?{ big($/) }>`, grammar.Seq(grammar.Plus(digit), grammar.Assert("big", big))},
		{`\d+ <!{ big($/) }>`, grammar.Seq(grammar.Plus(digit), grammar.AssertNot("big", big))},
		{`@langs`, grammar.Words(langs)},
	}
	text := "Pay £45k or £5k, (12) 455 shifts; Go, Raku and SQL, 1,2,3, £ TBC 11"
	for _, row := range rows {
		built := grammar.New("G").
			Regex("TOP", row.node).
			Token("num", grammar.Plus(digit))
		written := grammar.MustCompile(`grammar G {
    regex TOP { `+row.text+` }
    token num { \d+ }
}`, grammar.Assertion("big", big), langs)
		var found []string
		for _, m := range built.FindAll(text).All() {
			found = append(found, m.At("~").Str())
		}
		same := built.FindAll(text).Diff(written.FindAll(text)) == ""
		fmt.Printf("%-24s %-5v %q\n", row.text, same, found)
	}
}
```

</details>

Some rows are worth a second look. `\d+ '5'` finds "45" and "455",
giving back a digit to make room for the 5; with `:r` it can't give
back, so it finds nothing. In a regex, a code assertion that says no
backtracks too: `\d+ <!{ big($/) }>` rejects "455" whole, then tries
"45", and later "5" on its own.

## Speed and limits

A grammar that's compiled once and used many times is quick: compile it
with `MustCompile` in a package-level variable, so it's checked as the
program starts and never compiled again. A search skips every place a
match can't start, so a grammar that starts with something distinctive,
such as `£`, searches a posting much faster than one that could start
anywhere; [Speed](REFERENCE.md#speed) in the reference has the
measurements. These recipes are for the rest: matches that run away,
matches that overlap, and starting somewhere other than the beginning.

### Runaway matches

A regex rule that can split a text in many ways, and then fails at the
end, tries every way before giving up. On a long enough text that's
longer than you'd wait. grammar counts the steps each call takes, and
stops at a limit, about half a second's work by default; it stops
at another before deep recursion runs out of stack, which Go
can't recover from. `ParseErr` returns either as an error, saying which
rule it was in.

`MaxSteps` and `MaxDepth` set the limits for one call, so text from strangers
can have a lower one than text you trust. `StepLimit` and `DepthLimit` are for
every call that isn't given its own.

<!-- recipe: ExampleMaxSteps_runaway -->
```go
// Each word can be split into smaller words in many ways, and with no
// "!" at the end, the regex tries them all.
runaway := grammar.MustCompile(`
grammar Shout {
    regex TOP  { <word>* '!' }
    regex word { \w+ \s? }
}`)
const ad = "we are looking for an experienced engineer"
_, err := runaway.ParseErr(ad, grammar.MaxSteps(100_000)) // about 5 ms
var steps *grammar.StepLimitError
fmt.Println(errors.As(err, &steps), err)

// The same as tokens, which don't give back, fails at once.
calm := grammar.MustCompile(`
grammar Shout {
    token TOP  { <word>* '!' }
    token word { \w+ \s? }
}`)
_, err = calm.ParseErr(ad)
fmt.Println(err)

deep := grammar.MustCompile(`grammar Dots { token TOP { '.'* } }`)
_, err = deep.ParseErr(strings.Repeat(".", 5_000), grammar.MaxDepth(1_000))
var depth *grammar.DepthLimitError
fmt.Println(errors.As(err, &depth), err)

// For every call in a program, set these as it starts, before any match.
defer func(steps, depth int) { grammar.StepLimit, grammar.DepthLimit = steps, depth }(grammar.StepLimit, grammar.DepthLimit)
grammar.StepLimit, grammar.DepthLimit = 50_000, 10_000
_, err = runaway.ParseErr(ad)
fmt.Println(err)
```

```
true grammar Shout: match too long: gave up after 100000 steps, in word from line 1, column 43 (see StepLimit)
grammar Shout: line 1, column 43: expected '!', found end of text
true grammar Dots: match too deep: gave up after 1000 levels, in TOP from line 1, column 1 (see DepthLimit)
grammar Shout: match too long: gave up after 50000 steps, in word from line 1, column 37 (see StepLimit)
```

<details>
<summary>The whole program</summary>

```go
package main

import (
	"errors"
	"fmt"
	"strings"

	"github.com/nukopian/grammar"
)

// A regex rule that can try a text in too many ways runs away. MaxSteps
// caps the steps one call may take, and MaxDepth how deep it may
// recurse; past either, ParseErr returns an error that says where. StepLimit
// and DepthLimit do the same for every call that isn't given one.
func main() {
	// Each word can be split into smaller words in many ways, and with no
	// "!" at the end, the regex tries them all.
	runaway := grammar.MustCompile(`
grammar Shout {
    regex TOP  { <word>* '!' }
    regex word { \w+ \s? }
}`)
	const ad = "we are looking for an experienced engineer"
	_, err := runaway.ParseErr(ad, grammar.MaxSteps(100_000)) // about 5 ms
	var steps *grammar.StepLimitError
	fmt.Println(errors.As(err, &steps), err)

	// The same as tokens, which don't give back, fails at once.
	calm := grammar.MustCompile(`
grammar Shout {
    token TOP  { <word>* '!' }
    token word { \w+ \s? }
}`)
	_, err = calm.ParseErr(ad)
	fmt.Println(err)

	deep := grammar.MustCompile(`grammar Dots { token TOP { '.'* } }`)
	_, err = deep.ParseErr(strings.Repeat(".", 5_000), grammar.MaxDepth(1_000))
	var depth *grammar.DepthLimitError
	fmt.Println(errors.As(err, &depth), err)

	// For every call in a program, set these as it starts, before any match.
	defer func(steps, depth int) { grammar.StepLimit, grammar.DepthLimit = steps, depth }(grammar.StepLimit, grammar.DepthLimit)
	grammar.StepLimit, grammar.DepthLimit = 50_000, 10_000
	_, err = runaway.ParseErr(ad)
	fmt.Println(err)
}
```

</details>

The limits are lowered here so the example is quick, and the first line
puts them back when it's done: `defer` runs a function as the one
around it returns. In a program you'd leave them, or set them once at
startup. `Find`, `FindAll` and `Parse`
panic past a limit rather than return an error, as they have no error to
return. The usual fix is a `token`, which doesn't give back, wherever
the grammar doesn't need to: the same grammar written with tokens fails
at once, with an ordinary reason. Raku has no such limits, so this
recipe isn't run there.

### Overlapping matches

`FindAll` goes on from where each match ends, so a match that starts
inside another is never seen: "you will need" starts inside "In this
role you will". `Overlap` finds a match from every place one can start,
as Raku's `:ov` does. `Outermost` keeps only those not wholly inside
another, so "Profile" doesn't count twice for "Company Profile".

<!-- recipe: ExampleOverlap_phrases -->
```go
cues := grammar.NewWordList("cues", grammar.FoldCase())
cues.Add("in this role you will").Add("you will need").Add("company profile").Add("profile")
g := grammar.MustCompile(`grammar Cues { token TOP { @cues } }`, cues)
text := "In this role you will need Go. Company Profile: we make maps."
for _, opts := range [][]grammar.Option{nil, {grammar.Overlap()}, {grammar.Outermost()}} {
	var found []string
	for _, m := range g.FindAll(text, opts...).All() {
		found = append(found, m.At("~").Str())
	}
	fmt.Printf("%q\n", found)
}
```

```
["In this role you will" "Company Profile"]
["In this role you will" "you will need" "Company Profile" "Profile"]
["In this role you will" "you will need" "Company Profile"]
```

<details>
<summary>The whole program</summary>

```go
package main

import (
	"fmt"

	"github.com/nukopian/grammar"
)

// FindAll goes on from the end of each match, so matches that overlap
// are lost. Overlap finds a match from every place one starts, and
// Outermost keeps those not wholly inside another.
func main() {
	cues := grammar.NewWordList("cues", grammar.FoldCase())
	cues.Add("in this role you will").Add("you will need").Add("company profile").Add("profile")
	g := grammar.MustCompile(`grammar Cues { token TOP { @cues } }`, cues)
	text := "In this role you will need Go. Company Profile: we make maps."
	for _, opts := range [][]grammar.Option{nil, {grammar.Overlap()}, {grammar.Outermost()}} {
		var found []string
		for _, m := range g.FindAll(text, opts...).All() {
			found = append(found, m.At("~").Str())
		}
		fmt.Printf("%q\n", found)
	}
}
```

</details>

Raku has `:ov` but nothing like `Outermost`. The Raku check runs this
grammar without either option.

### Every way of matching

A grammar gives you the first way it finds to match. Sometimes you want
them all, to choose between them yourself. Where does "Sales and Marketing
Manager" divide into a department and a job? A `regex` can try every
place, and `Exhaustive` gives you each one, as Raku's `:ex` does.

<!-- recipe: ExampleExhaustive_splits -->
```go
g := grammar.MustCompile(`grammar Title { regex TOP { ^ $<department>=[ .+ ] ' ' $<job>=[ .+ ] $ } }`)
for _, m := range g.FindAll("Sales and Marketing Manager", grammar.Exhaustive()).All() {
	fmt.Printf("%s / %s\n", m.At("department.~"), m.At("job.~"))
}
```

```
Sales and Marketing / Manager
Sales and / Marketing Manager
Sales / and Marketing Manager
```

<details>
<summary>The whole program</summary>

```go
package main

import (
	"fmt"

	"github.com/nukopian/grammar"
)

// FindAll gives one match from each place. Exhaustive gives every way of
// matching there: each place a title could divide in two.
func main() {
	g := grammar.MustCompile(`grammar Title { regex TOP { ^ $<department>=[ .+ ] ' ' $<job>=[ .+ ] $ } }`)
	for _, m := range g.FindAll("Sales and Marketing Manager", grammar.Exhaustive()).All() {
		fmt.Printf("%s / %s\n", m.At("department.~"), m.At("job.~"))
	}
}
```

</details>

Use a `regex` for this: a `token` never gives anything back, so it has only
one way to match. The number of ways can grow very quickly with the length
of the text, so it's best on something short, such as a title.

### Starting somewhere else

A grammar's rules are useful on their own. `Rule` starts a match at
the rule you name instead of `TOP`, so the rota grammar finds every time
without a new grammar for it. `Pos` starts a match part of the way into
the text, as Raku's `:pos` does; the match's positions are still the
whole text's.

<!-- recipe: ExampleRule_rota -->
```go
g := grammar.MustCompile(`
grammar Rota {
    token TOP  { <day> \s+ <time> \s* [ '-' | '–' ] \s* <time> }
    token day  { Mon | Tue | Wed | Thu | Fri | Sat | Sun }
    token time { \d ** 1..2 ':' \d\d }
}`)
text := "Shifts: Mon 09:00 - 17:00, Sat 10:00 - 14:00."
var times []string
for _, m := range g.FindAll(text, grammar.Rule("time")).All() {
	times = append(times, m.At("~").Str())
}
fmt.Printf("%q\n", times)
fmt.Println(g.Find(text).At("~"))
fmt.Println(g.Find(text, grammar.Pos(26)).At("~"))
fmt.Println(g.Parse("17:30", grammar.Rule("time")).At("~"))
```

```
["09:00" "17:00" "10:00" "14:00"]
Mon 09:00 - 17:00
Sat 10:00 - 14:00
17:30
```

<details>
<summary>The whole program</summary>

```go
package main

import (
	"fmt"

	"github.com/nukopian/grammar"
)

// Rule starts a match at another rule than TOP, and Pos starts it part
// of the way into the text.
func main() {
	g := grammar.MustCompile(`
grammar Rota {
    token TOP  { <day> \s+ <time> \s* [ '-' | '–' ] \s* <time> }
    token day  { Mon | Tue | Wed | Thu | Fri | Sat | Sun }
    token time { \d ** 1..2 ':' \d\d }
}`)
	text := "Shifts: Mon 09:00 - 17:00, Sat 10:00 - 14:00."
	var times []string
	for _, m := range g.FindAll(text, grammar.Rule("time")).All() {
		times = append(times, m.At("~").Str())
	}
	fmt.Printf("%q\n", times)
	fmt.Println(g.Find(text).At("~"))
	fmt.Println(g.Find(text, grammar.Pos(26)).At("~"))
	fmt.Println(g.Parse("17:30", grammar.Rule("time")).At("~"))
}
```

</details>

### Regexes you already have

If you have regexes already, you needn't rewrite them all at once. A
pattern list holds patterns written as a rule's body is, made at run
time, perhaps from configuration, and `<@refs>` matches the longest.
`NewPatternList` returns an error for a pattern that won't compile, where
Raku would find out only when it tried it. `Re` takes a Perl-style regex,
the kind most languages use, as it is, for a grammar built in Go.

<!-- recipe: ExampleRe_existing -->
```go
refs, err := grammar.NewPatternList("refs", `'JOB-' \d ** 4..*`, `<[A..Z]> ** 2 \d ** 6`)
if err != nil {
	fmt.Println(err)
	return
}
g := grammar.MustCompile(`grammar Ref { token TOP { :i ref \W* $<ref>=<@refs> } }`, refs)
text := "Ref: JOB-20417. Apply by Friday, quoting ref AB123456."
for _, m := range g.FindAll(text).All() {
	fmt.Println(refs.Name(), m.At("ref.~"))
}

pay := grammar.New("Pay").Token("TOP", grammar.Re(`£\d[\d,]*(?:k\b)?`))
fmt.Println(pay.Find("Salary £45k, DOE").At("~"))
```

```
refs JOB-20417
refs AB123456
£45k
```

<details>
<summary>The whole program</summary>

```go
package main

import (
	"fmt"

	"github.com/nukopian/grammar"
)

// A pattern list holds patterns that come from outside the grammar,
// written as a rule's body is, and <@name> matches the longest. Re takes
// a Perl-style regex you already have, as it is, in a grammar built in
// Go.
func main() {
	refs, err := grammar.NewPatternList("refs", `'JOB-' \d ** 4..*`, `<[A..Z]> ** 2 \d ** 6`)
	if err != nil {
		fmt.Println(err)
		return
	}
	g := grammar.MustCompile(`grammar Ref { token TOP { :i ref \W* $<ref>=<@refs> } }`, refs)
	text := "Ref: JOB-20417. Apply by Friday, quoting ref AB123456."
	for _, m := range g.FindAll(text).All() {
		fmt.Println(refs.Name(), m.At("ref.~"))
	}

	pay := grammar.New("Pay").Token("TOP", grammar.Re(`£\d[\d,]*(?:k\b)?`))
	fmt.Println(pay.Find("Salary £45k, DOE").At("~"))
}
```

</details>

`Re` is quick to search with, as a grammar that starts with one asks
the regex where it can next match and skips everything before; the
reference's [Speed](REFERENCE.md#speed) section has the measurements.

## Coming from Raku

If you know Raku, you know grammar's syntax already: a grammar is the
same text in both. What changes is the code around it. Here each piece
of that code is written both ways, Raku first, and both run as tests:
each Raku program here runs in Rakudo, and must print exactly what the
Go beside it prints.

Each Raku program starts with the tour's posting and pay grammar:

<!-- raku: prelude -->
```raku
my $posting = "We pay £45k – £55,000 per annum, plus a £5k bonus. Weekend shifts: £18.50 per hour.";

grammar Pay {
    token TOP    { <min=money> [ <.sep> <max=money> ]? <period>? }
    token money  { '£' \s? <amount> }
    token amount { <num> [ $<k>=[:i k] ]? }
    token num    { \d ** 1..3 [ ',' \d ** 3 ]* [ '.' \d+ ]? }
    token sep    { \s* [ '-' | '–' | to ] \s* }
    token period { :i \s* [ 'p.a.' | pa | per \s+ [ annum | year | hour | day ] ] }
}
```

### Parse, subparse and match

Raku's `.parse` is `Parse`, and `.subparse` is `Subparse`: the first
must match the whole text, the second only from the start. A search,
Raku's `.match` with the grammar called inside a regex, is `Find`, and
with `:g`, `FindAll`. A capture is read by a path of names, `max.~`,
where Raku reads `<max>` and stringifies it.

<!-- raku: ExampleGrammar_Find_raku -->
```raku
my $first = $posting.match(/ <pay=Pay::TOP> /)<pay>;
say ~$first;
say ~$first<max>;
say $posting.match(/ <pay=Pay::TOP> /, :g).map({ ~.<pay> }).join("; ");
say ~Pay.parse("£30k pa")<min>, " ", ~Pay.subparse("£30k pa, DOE");
```

<!-- recipe: ExampleGrammar_Find_raku -->
```go
pay := grammar.MustCompile(payGrammar)
posting := "We pay £45k – £55,000 per annum, plus a £5k bonus. Weekend shifts: £18.50 per hour."
fmt.Println(pay.Find(posting).At("~"))
fmt.Println(pay.Find(posting).At("max.~"))
var all []string
for _, m := range pay.FindAll(posting).All() {
	all = append(all, m.At("~").Str())
}
fmt.Println(strings.Join(all, "; "))
fmt.Println(pay.Parse("£30k pa").At("min.~"), pay.Subparse("£30k pa, DOE").At("~"))
```

```
£45k – £55,000 per annum
£55,000
£45k – £55,000 per annum; £5k; £18.50 per hour
£30k £30k pa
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

// payGrammar is the tour's pay grammar, as several recipes use it.
const payGrammar = `
grammar Pay {
    token TOP    { <min=money> [ <.sep> <max=money> ]? <period>? }
    token money  { '£' \s? <amount> }
    token amount { <num> [ $<k>=[:i k] ]? }
    token num    { \d ** 1..3 [ ',' \d ** 3 ]* [ '.' \d+ ]? }
    token sep    { \s* [ '-' | '–' | to ] \s* }
    token period { :i \s* [ 'p.a.' | pa | per \s+ [ annum | year | hour | day ] ] }
}`

// Raku's parse, subparse and match, as grammar's Parse, Subparse, Find
// and FindAll, on the tour's posting and pay grammar.
func main() {
	pay := grammar.MustCompile(payGrammar)
	posting := "We pay £45k – £55,000 per annum, plus a £5k bonus. Weekend shifts: £18.50 per hour."
	fmt.Println(pay.Find(posting).At("~"))
	fmt.Println(pay.Find(posting).At("max.~"))
	var all []string
	for _, m := range pay.FindAll(posting).All() {
		all = append(all, m.At("~").Str())
	}
	fmt.Println(strings.Join(all, "; "))
	fmt.Println(pay.Parse("£30k pa").At("min.~"), pay.Subparse("£30k pa, DOE").At("~"))
}
```

</details>

### Actions

An action class is a Go type with a method for each rule, as in
[Actions as methods](#actions-as-methods). `make` is the method's
return value, and `.made` is `made` in a path. A method is named in
Go's style: `amount` is `Amount`. The Raku uses the prelude's pay
grammar, which parses this range as the Go's does.

<!-- raku: ExampleActions_methods -->
```raku
class RangeActions {
    method amount($/) { make $<num>.Str.subst(",", "", :g) * ($<k> ?? 1000 !! 1) }
    method money($/)  { make $<amount>.made }
}
my $text = "Salary: £45k – £55,000, plus a bonus.";
my $m = Pay.subparse($text, :pos($text.index("£")), :actions(RangeActions));
say $m<min>.made, " ", $m<max>.made;
```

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

<details>
<summary>The whole program</summary>

```go
package main

import (
	"fmt"

	"github.com/nukopian/grammar"
	"github.com/nukopian/scalar"
)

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

func main() {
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

</details>

### Lists of captures

A capture that can repeat is a list in both. Raku's `».Str` is a loop
in Go over the list's items.

<!-- raku: ExampleGrammar_Find_rakuLists -->
```raku
grammar Skills {
    token TOP   { 'Skills:' \s* <skill>+ % [ ',' \s* ] }
    token skill { \w+ }
}
my $m = "Must have — Skills: Go, Raku, SQL.".match(/ <skills=Skills::TOP> /)<skills>;
say $m<skill>».Str.join(","), " ", $m<skill>.elems;
```

<!-- recipe: ExampleGrammar_Find_rakuLists -->
```go
skills := grammar.MustCompile(`
grammar Skills {
    token TOP   { 'Skills:' \s* <skill>+ % [ ',' \s* ] }
    token skill { \w+ }
}`)
m := skills.Find("Must have — Skills: Go, Raku, SQL.")
var names []string
for _, s := range m.At("skill").AV().All() {
	names = append(names, s.At("~").Str())
}
fmt.Println(strings.Join(names, ","), len(names))
```

```
Go,Raku,SQL 3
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

// A list of captures, as Raku's: a capture that can repeat is a list.
func main() {
	skills := grammar.MustCompile(`
grammar Skills {
    token TOP   { 'Skills:' \s* <skill>+ % [ ',' \s* ] }
    token skill { \w+ }
}`)
	m := skills.Find("Must have — Skills: Go, Raku, SQL.")
	var names []string
	for _, s := range m.At("skill").AV().All() {
		names = append(names, s.At("~").Str())
	}
	fmt.Println(strings.Join(names, ","), len(names))
}
```

</details>

### Synonyms

Raku interpolates an array, `@phrases`, as alternatives, and keeps
what each means in a hash beside it. A word list holds both: its
phrases and their canonical values, which come back as each match's
made value, and options, such as `WholeWords`, for what Raku writes as
`<< … >>`.

<!-- raku: ExampleNewWordList_raku -->
```raku
my %canonical = 'per annum' => 'Year', 'pa' => 'Year', 'per hour' => 'Hour';
my @phrases = %canonical.keys;
say $posting.match(/:i << @phrases >>/, :g).map({ %canonical{.lc} }).join(",");
```

<!-- recipe: ExampleNewWordList_raku -->
```go
periods := grammar.NewWordList("periods", grammar.FoldCase(), grammar.WholeWords())
if err := periods.AddRules("Year, per annum, pa\nHour, per hour"); err != nil {
	fmt.Println(err)
	return
}
g := grammar.MustCompile(`grammar Period { token TOP { @periods } }`, periods)
posting := "We pay £45k – £55,000 per annum, plus a £5k bonus. Weekend shifts: £18.50 per hour."
found, _ := grammar.ToAll[string](g.FindAll(posting))
fmt.Println(strings.Join(found, ","))
```

```
Year,Hour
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

// Synonyms with canonical values: a hash beside an array in Raku, a word
// list in grammar.
func main() {
	periods := grammar.NewWordList("periods", grammar.FoldCase(), grammar.WholeWords())
	if err := periods.AddRules("Year, per annum, pa\nHour, per hour"); err != nil {
		fmt.Println(err)
		return
	}
	g := grammar.MustCompile(`grammar Period { token TOP { @periods } }`, periods)
	posting := "We pay £45k – £55,000 per annum, plus a £5k bonus. Weekend shifts: £18.50 per hour."
	found, _ := grammar.ToAll[string](g.FindAll(posting))
	fmt.Println(strings.Join(found, ","))
}
```

</details>

### Caps and chunks

Raku's `.caps` is `Caps`, and `.chunks` is `Chunks`.

<!-- raku: ExampleCaps_raku -->
```raku
grammar Title {
    token TOP         { <seniority>? \s* <role> [ \s* '(' ~ ')' [ [ <arrangement> | <contract> ]+ % [ ',' \s* ] ] ]? }
    token seniority   { :i [ senior | junior | lead | principal ] }
    token role        { <:Lu> \w* [ \s+ <:Lu> \w* ]* }
    token arrangement { :i [ remote | hybrid | 'on-site' ] }
    token contract    { :i [ contract | permanent | 'fixed-term' ] }
}
say Title.parse("Senior Data Engineer (Contract, Remote)").caps.map({ .key ~ "=" ~ .value }).join(" ");
```

<!-- recipe: ExampleCaps_raku -->
```go
g := grammar.MustCompile(`
grammar Title {
    token TOP         { <seniority>? \s* <role> [ \s* '(' ~ ')' [ [ <arrangement> | <contract> ]+ % [ ',' \s* ] ] ]? }
    token seniority   { :i [ senior | junior | lead | principal ] }
    token role        { <:Lu> \w* [ \s+ <:Lu> \w* ]* }
    token arrangement { :i [ remote | hybrid | 'on-site' ] }
    token contract    { :i [ contract | permanent | 'fixed-term' ] }
}`)
var caps []string
for name, c := range grammar.Caps(g.Parse("Senior Data Engineer (Contract, Remote)")) {
	caps = append(caps, name+"="+c.At("~").Str())
}
fmt.Println(strings.Join(caps, " "))
```

```
seniority=Senior role=Data Engineer contract=Contract arrangement=Remote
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

// Captures in the order the text has them, as Raku's .caps gives them.
func main() {
	g := grammar.MustCompile(`
grammar Title {
    token TOP         { <seniority>? \s* <role> [ \s* '(' ~ ')' [ [ <arrangement> | <contract> ]+ % [ ',' \s* ] ] ]? }
    token seniority   { :i [ senior | junior | lead | principal ] }
    token role        { <:Lu> \w* [ \s+ <:Lu> \w* ]* }
    token arrangement { :i [ remote | hybrid | 'on-site' ] }
    token contract    { :i [ contract | permanent | 'fixed-term' ] }
}`)
	var caps []string
	for name, c := range grammar.Caps(g.Parse("Senior Data Engineer (Contract, Remote)")) {
		caps = append(caps, name+"="+c.At("~").Str())
	}
	fmt.Println(strings.Join(caps, " "))
}
```

</details>

### Split

Raku's `split` with `:v` keeps what it split at; so does `Split`.

<!-- raku: ExampleGrammar_Split_raku -->
```raku
say "Go; Raku, SQL".split(/ \s* <[;,]> \s* /, :v).join("|");
```

<!-- recipe: ExampleGrammar_Split_raku -->
```go
sep := grammar.MustCompile(`grammar Sep { token TOP { \s* <[;,]> \s* } }`)
fmt.Println(sep.Split("Go; Raku, SQL").Join("|"))
```

```
Go|; |Raku|, |SQL
```

<details>
<summary>The whole program</summary>

```go
package main

import (
	"fmt"

	"github.com/nukopian/grammar"
)

// Split, keeping what it split at, as Raku's split with :v.
func main() {
	sep := grammar.MustCompile(`grammar Sep { token TOP { \s* <[;,]> \s* } }`)
	fmt.Println(sep.Split("Go; Raku, SQL").Join("|"))
}
```

</details>

### Overlaps

Raku's `:ov` is the option `Overlap`.

<!-- raku: ExampleOverlap_raku -->
```raku
my @cues = 'in this role you will', 'you will need';
say "in this role you will need".match(/ << @cues >> /, :ov).join("|");
```

<!-- recipe: ExampleOverlap_raku -->
```go
cues := grammar.NewWordList("cues", grammar.WholeWords())
cues.Add("in this role you will").Add("you will need")
g := grammar.MustCompile(`grammar Cue { token TOP { @cues } }`, cues)
var found []string
for _, m := range g.FindAll("in this role you will need", grammar.Overlap()).All() {
	found = append(found, m.At("~").Str())
}
fmt.Println(strings.Join(found, "|"))
```

```
in this role you will|you will need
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

// Overlapping matches, as Raku's :ov.
func main() {
	cues := grammar.NewWordList("cues", grammar.WholeWords())
	cues.Add("in this role you will").Add("you will need")
	g := grammar.MustCompile(`grammar Cue { token TOP { @cues } }`, cues)
	var found []string
	for _, m := range g.FindAll("in this role you will need", grammar.Overlap()).All() {
		found = append(found, m.At("~").Str())
	}
	fmt.Println(strings.Join(found, "|"))
}
```

</details>

### Every way, exhaustively

Raku's `:ex` is the option `Exhaustive`.

<!-- raku: ExampleExhaustive_raku -->
```raku
say "2024".match(/ \d+ /, :ex).join("|");
```

<!-- recipe: ExampleExhaustive_raku -->
```go
g := grammar.MustCompile(`grammar Digits { regex TOP { \d+ } }`)
var found []string
for _, m := range g.FindAll("2024", grammar.Exhaustive()).All() {
	found = append(found, m.At("~").Str())
}
fmt.Println(strings.Join(found, "|"))
```

```
2024|202|20|2|024|02|0|24|2|4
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

// Every way of matching, as Raku's :ex.
func main() {
	g := grammar.MustCompile(`grammar Digits { regex TOP { \d+ } }`)
	var found []string
	for _, m := range g.FindAll("2024", grammar.Exhaustive()).All() {
		found = append(found, m.At("~").Str())
	}
	fmt.Println(strings.Join(found, "|"))
}
```

</details>

### Another rule, another place

Raku's `:rule` and `:pos` are the options `Rule` and `Pos`. Positions
count characters, as Raku's do.

<!-- raku: ExampleRule_raku -->
```raku
grammar Rota {
    token TOP  { <day> \s+ <time> \s* [ '-' | '–' ] \s* <time> }
    token day  { Mon | Tue | Wed | Thu | Fri | Sat | Sun }
    token time { \d ** 1..2 ':' \d\d }
}
my $text = "Mon 09:00 - 17:00, Sat 10:00 - 14:00.";
say ~Rota.parse("17:30", :rule<time>);
say ~Rota.subparse($text, :pos(19));
say Rota.subparse($text, :pos(19))<time>[0].from;
```

<!-- recipe: ExampleRule_raku -->
```go
g := grammar.MustCompile(`
grammar Rota {
    token TOP  { <day> \s+ <time> \s* [ '-' | '–' ] \s* <time> }
    token day  { Mon | Tue | Wed | Thu | Fri | Sat | Sun }
    token time { \d ** 1..2 ':' \d\d }
}`)
text := "Mon 09:00 - 17:00, Sat 10:00 - 14:00."
fmt.Println(g.Parse("17:30", grammar.Rule("time")).At("~"))
fmt.Println(g.Subparse(text, grammar.Pos(19)).At("~"))
fmt.Println(g.Subparse(text, grammar.Pos(19)).At("time.0.from"))
```

```
17:30
Sat 10:00 - 14:00
23
```

<details>
<summary>The whole program</summary>

```go
package main

import (
	"fmt"

	"github.com/nukopian/grammar"
)

// Starting at another rule, or further into the text, as Raku's :rule
// and :pos.
func main() {
	g := grammar.MustCompile(`
grammar Rota {
    token TOP  { <day> \s+ <time> \s* [ '-' | '–' ] \s* <time> }
    token day  { Mon | Tue | Wed | Thu | Fri | Sat | Sun }
    token time { \d ** 1..2 ':' \d\d }
}`)
	text := "Mon 09:00 - 17:00, Sat 10:00 - 14:00."
	fmt.Println(g.Parse("17:30", grammar.Rule("time")).At("~"))
	fmt.Println(g.Subparse(text, grammar.Pos(19)).At("~"))
	fmt.Println(g.Subparse(text, grammar.Pos(19)).At("time.0.from"))
}
```

</details>

### Where grammar differs

Most differences are additions, things Raku has no word for: word
lists' canonical values and options, `FindErr`'s reasons, `CheckPath`,
`Outermost` and `Re`. A few are choices made on purpose: a call to a
rule that doesn't exist, a bad pattern in a pattern list and an unknown
Unicode property are errors when the grammar compiles, where Raku would
fail later or not at all. And one is behaviour you might meet: actions
run once the match succeeds, rather than as each rule matches.

A few more can make the same grammar match differently, so look for them
if you're moving one from Raku, or keeping one that runs in both:

- **Two word lists in one alternation.** `@short | @long` takes the longer
  phrase, whichever list has it. In Raku, the first list that matches
  wins, so put the list with the longer phrases first.
- **A `||` inside a `|`.** Rakudo never tries some alternatives that would
  have matched, such as the first of `[ [ x || y ] a | bc ]` on "ya".
  They're tried here, after the rest. Start such an alternative with `{}`,
  and Raku tries it too.
- **An alternation right after `~`,** as in `'(' ~ ')' [ a | ab ]`. Here
  it's like any other, and in Rakudo it takes the first that matches. Give
  it a rule of its own.
- **A repeat before a space in a `rule`,** as in `rule { [ <word> ]+ manager }`.
  Rakudo gives back words until "manager" can match, though a `rule` isn't
  meant to backtrack. We think that's a mistake in Rakudo, as the same rule written
  as a `token`, with `<.ws>` for its spaces, doesn't do it. Here it never does. Write
  `[ <word> ]+! manager`, as in [Giving back in one place](#giving-back-in-one-place),
  and both do.

The reference lists every difference, with when it matters:
[Differences from Raku](REFERENCE.md#differences-from-raku). It lists the syntax that
Raku has and grammar doesn't too, with what to write instead:
[Raku syntax that isn't here](REFERENCE.md#raku-syntax-that-isnt-here).

What grammar doesn't do at all is run Raku code. A code assertion calls
a Go function by name, `<?{ ordered($/) }>`, and a block of code in a
rule is an error.

## A regex or a grammar?

grammar has to earn its place against Go's `regexp`, which every Go
programmer already knows. So here are jobs done both ways, with the
output of each, including the one where the regex is simply better.

### One pattern

A job reference is one pattern, and a regex says it in one line. The
grammar finds the same, and adds nothing but words.

<!-- recipe: ExampleGrammar_FindAll_regexRefs -->
```go
text := "Ref: JOB-20417. Also see JOB-20533."

refRe := regexp.MustCompile(`JOB-\d+`)
fmt.Printf("%q\n", refRe.FindAllString(text, -1))

ref := grammar.MustCompile(`grammar Ref { token TOP { 'JOB-' \d+ } }`)
var refs []string
for _, m := range ref.FindAll(text).All() {
	refs = append(refs, m.At("~").Str())
}
fmt.Printf("%q\n", refs)
```

```
["JOB-20417" "JOB-20533"]
["JOB-20417" "JOB-20533"]
```

<details>
<summary>The whole program</summary>

```go
package main

import (
	"fmt"
	"regexp"

	"github.com/nukopian/grammar"
)

// For one pattern, a regex is shorter, and does the job as well.
func main() {
	text := "Ref: JOB-20417. Also see JOB-20533."

	refRe := regexp.MustCompile(`JOB-\d+`)
	fmt.Printf("%q\n", refRe.FindAllString(text, -1))

	ref := grammar.MustCompile(`grammar Ref { token TOP { 'JOB-' \d+ } }`)
	var refs []string
	for _, m := range ref.FindAll(text).All() {
		refs = append(refs, m.At("~").Str())
	}
	fmt.Printf("%q\n", refs)
}
```

</details>

For a job like this, use the regex. grammar earns its keep when a text
has parts that follow rules of their own.

### Pay, both ways

Pay has parts: two amounts, each perhaps in thousands, a separator,
and a period. Here's the tour's grammar, which the recipe below
compiles from the constant `payGrammar`:

<!-- recipe: payGrammar -->
```go
const payGrammar = `
grammar Pay {
    token TOP    { <min=money> [ <.sep> <max=money> ]? <period>? }
    token money  { '£' \s? <amount> }
    token amount { <num> [ $<k>=[:i k] ]? }
    token num    { \d ** 1..3 [ ',' \d ** 3 ]* [ '.' \d+ ]? }
    token sep    { \s* [ '-' | '–' | to ] \s* }
    token period { :i \s* [ 'p.a.' | pa | per \s+ [ annum | year | hour | day ] ] }
}`
```

And here's a regex beside it. On these texts they agree, number for
number.

<!-- recipe: ExampleGrammar_Find_regexPay -->
```go
payRe := regexp.MustCompile(`£\s?(\d{1,3}(?:,\d{3})*(?:\.\d+)?)([kK])?(?:\s*(?:-|–|to)\s*£\s?(\d{1,3}(?:,\d{3})*(?:\.\d+)?)([kK])?)?(?:\s*((?i:p\.a\.|pa|per\s+(?:annum|year|hour|day))))?`)
amount := func(num, k string) float64 {
	n, _ := strconv.ParseFloat(strings.ReplaceAll(num, ",", ""), 64)
	if k != "" {
		n *= 1000
	}
	return n
}

pay := grammar.MustCompile(payGrammar)
acts := grammar.Actions(map[string]func(*scalar.SV) any{
	"amount": func(m *scalar.SV) any {
		n := m.At("num.~").S(`,`, "", "gr").Num()
		if m.At("k").Defined() {
			n *= 1000
		}
		return n
	},
})

for _, text := range []string{"£45k – £55,000 per annum", "£18.50 per hour", "£30,000 to £35,000 pa", "from £21k"} {
	sm := payRe.FindStringSubmatch(text)
	var max float64
	if sm[3] != "" {
		max = amount(sm[3], sm[4])
	}
	fmt.Printf("regex:   %v %v %q\n", amount(sm[1], sm[2]), max, sm[5])

	m := pay.Find(text, acts)
	fmt.Printf("grammar: %v %v %q\n", m.At("min.amount.made"), m.At("max.amount.made").Or(0), strings.TrimSpace(m.At("period.~").Str()))
}

// A £ missing from the second figure: the regex matches what it can,
// and Parse, which must match it all, says where it stopped.
broken := "£45k – 55,000 pa"
fmt.Printf("regex:   %q\n", payRe.FindString(broken))
_, err := pay.ParseErr(broken)
fmt.Println("grammar:", err)
```

```
regex:   45000 55000 "per annum"
grammar: 45000 55000 "per annum"
regex:   18.5 0 "per hour"
grammar: 18.5 0 "per hour"
regex:   30000 35000 "pa"
grammar: 30000 35000 "pa"
regex:   21000 0 ""
grammar: 21000 0 ""
regex:   "£45k"
grammar: grammar Pay: line 1, column 8: expected <money>, found "55,000 pa"
```

<details>
<summary>The whole program</summary>

```go
package main

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"

	"github.com/nukopian/grammar"
	"github.com/nukopian/scalar"
)

// payGrammar is the tour's pay grammar, as several recipes use it.
const payGrammar = `
grammar Pay {
    token TOP    { <min=money> [ <.sep> <max=money> ]? <period>? }
    token money  { '£' \s? <amount> }
    token amount { <num> [ $<k>=[:i k] ]? }
    token num    { \d ** 1..3 [ ',' \d ** 3 ]* [ '.' \d+ ]? }
    token sep    { \s* [ '-' | '–' | to ] \s* }
    token period { :i \s* [ 'p.a.' | pa | per \s+ [ annum | year | hour | day ] ] }
}`

// Pay with a regex and with the tour's grammar: the same answers, from
// numbered groups or from named parts.
func main() {
	payRe := regexp.MustCompile(`£\s?(\d{1,3}(?:,\d{3})*(?:\.\d+)?)([kK])?(?:\s*(?:-|–|to)\s*£\s?(\d{1,3}(?:,\d{3})*(?:\.\d+)?)([kK])?)?(?:\s*((?i:p\.a\.|pa|per\s+(?:annum|year|hour|day))))?`)
	amount := func(num, k string) float64 {
		n, _ := strconv.ParseFloat(strings.ReplaceAll(num, ",", ""), 64)
		if k != "" {
			n *= 1000
		}
		return n
	}

	pay := grammar.MustCompile(payGrammar)
	acts := grammar.Actions(map[string]func(*scalar.SV) any{
		"amount": func(m *scalar.SV) any {
			n := m.At("num.~").S(`,`, "", "gr").Num()
			if m.At("k").Defined() {
				n *= 1000
			}
			return n
		},
	})

	for _, text := range []string{"£45k – £55,000 per annum", "£18.50 per hour", "£30,000 to £35,000 pa", "from £21k"} {
		sm := payRe.FindStringSubmatch(text)
		var max float64
		if sm[3] != "" {
			max = amount(sm[3], sm[4])
		}
		fmt.Printf("regex:   %v %v %q\n", amount(sm[1], sm[2]), max, sm[5])

		m := pay.Find(text, acts)
		fmt.Printf("grammar: %v %v %q\n", m.At("min.amount.made"), m.At("max.amount.made").Or(0), strings.TrimSpace(m.At("period.~").Str()))
	}

	// A £ missing from the second figure: the regex matches what it can,
	// and Parse, which must match it all, says where it stopped.
	broken := "£45k – 55,000 pa"
	fmt.Printf("regex:   %q\n", payRe.FindString(broken))
	_, err := pay.ParseErr(broken)
	fmt.Println("grammar:", err)
}
```

</details>

The regex is shorter to write once, and harder to change: its groups
are numbered, so adding one renumbers the rest, and the amount pattern
is written twice, once for each figure. The grammar names each part,
writes the amount once, and gives back a tree to read by name.

The last lines are where they part company. With the `£` missing from
the second figure, the regex quietly matches the first, and you'd never
know the range was there. `ParseErr` says where the text stopped making
sense.

### The longest alternative

A regex's `|` takes the first alternative that matches; a grammar's
takes the longest. With titles in a list, a short one can hide a longer
one in a regex.

<!-- recipe: ExampleGrammar_Find_regexLongest -->
```go
text := "Engineering Manager, London"

titleRe := regexp.MustCompile(`Engineer|Engineering Manager`)
fmt.Printf("regex:     %q\n", titleRe.FindString(text))

// Longest makes the whole regex take its longest match from now on.
titleRe.Longest()
fmt.Printf("Longest(): %q\n", titleRe.FindString(text))

title := grammar.MustCompile(`grammar Title { token TOP { Engineer | 'Engineering Manager' } }`)
fmt.Printf("grammar:   %q\n", title.Find(text).At("~").Str())
```

```
regex:     "Engineer"
Longest(): "Engineering Manager"
grammar:   "Engineering Manager"
```

<details>
<summary>The whole program</summary>

```go
package main

import (
	"fmt"
	"regexp"

	"github.com/nukopian/grammar"
)

// A grammar's | takes the longest alternative; a regex's takes the first
// that matches, so a shorter title can hide a longer one, unless the
// regex is told to take the longest with Longest.
func main() {
	text := "Engineering Manager, London"

	titleRe := regexp.MustCompile(`Engineer|Engineering Manager`)
	fmt.Printf("regex:     %q\n", titleRe.FindString(text))

	// Longest makes the whole regex take its longest match from now on.
	titleRe.Longest()
	fmt.Printf("Longest(): %q\n", titleRe.FindString(text))

	title := grammar.MustCompile(`grammar Title { token TOP { Engineer | 'Engineering Manager' } }`)
	fmt.Printf("grammar:   %q\n", title.Find(text).At("~").Str())
}
```

</details>

Go's regexp can take the longest too, as the second line shows: call
`Longest()` on the regex, or compile it with `regexp.CompilePOSIX`. But
that's a switch for the whole regex, not for one `|`: from then on,
every choice in it is made to give the longest match overall, and you
can't take the longest in one place and the first in another. A grammar
lets you choose at each alternation: `|` takes the longest, and `||`
the first, as a regex's `|` does. The building-blocks recipe
[Longest or first](#longest-or-first), earlier in this guide, uses both
on one posting.

### Lists

A regex can match a list, but captures it as one string, which you
then split and trim, repeating what the regex already knew. A grammar's
repeated capture is a list.

<!-- recipe: ExampleGrammar_Find_regexLists -->
```go
text := "Skills: Go, Raku, SQL."

skillsRe := regexp.MustCompile(`Skills:\s*(\w+(?:,\s*\w+)*)`)
var fromRe []string
for _, s := range strings.Split(skillsRe.FindStringSubmatch(text)[1], ",") {
	fromRe = append(fromRe, strings.TrimSpace(s))
}
fmt.Printf("%q\n", fromRe)

skills := grammar.MustCompile(`
grammar Skills {
    token TOP   { 'Skills:' \s* <skill>+ % [ ',' \s* ] }
    token skill { \w+ }
}`)
var fromGrammar []string
for _, s := range skills.Find(text).At("skill").AV().All() {
	fromGrammar = append(fromGrammar, s.At("~").Str())
}
fmt.Printf("%q\n", fromGrammar)
```

```
["Go" "Raku" "SQL"]
["Go" "Raku" "SQL"]
```

<details>
<summary>The whole program</summary>

```go
package main

import (
	"fmt"
	"regexp"
	"strings"

	"github.com/nukopian/grammar"
)

// A regex captures a list as one string, to split again; a grammar's
// repeated capture is a list.
func main() {
	text := "Skills: Go, Raku, SQL."

	skillsRe := regexp.MustCompile(`Skills:\s*(\w+(?:,\s*\w+)*)`)
	var fromRe []string
	for _, s := range strings.Split(skillsRe.FindStringSubmatch(text)[1], ",") {
		fromRe = append(fromRe, strings.TrimSpace(s))
	}
	fmt.Printf("%q\n", fromRe)

	skills := grammar.MustCompile(`
grammar Skills {
    token TOP   { 'Skills:' \s* <skill>+ % [ ',' \s* ] }
    token skill { \w+ }
}`)
	var fromGrammar []string
	for _, s := range skills.Find(text).At("skill").AV().All() {
		fromGrammar = append(fromGrammar, s.At("~").Str())
	}
	fmt.Printf("%q\n", fromGrammar)
}
```

</details>

### Synonyms and a map

With a regex, synonyms are an alternation and a map beside it, and
the two have to be kept in step by hand: a phrase added to one and not
the other is a bug that waits. A word list holds the phrases and what
they mean together, and can come from a synonym store.

<!-- recipe: ExampleNewWordList_regexSynonyms -->
```go
text := "Pay: £45k per annum, or £18.50 per hour; £350 pw."

canonical := map[string]string{"per annum": "Year", "pa": "Year", "per hour": "Hour", "pw": "Week"}
periodRe := regexp.MustCompile(`(?i)\b(?:per annum|pa|per hour|pw)\b`)
var fromRe []string
for _, p := range periodRe.FindAllString(text, -1) {
	fromRe = append(fromRe, canonical[strings.ToLower(p)])
}
fmt.Printf("%q\n", fromRe)

periods := grammar.NewWordList("periods", grammar.FoldCase(), grammar.WholeWords())
if err := periods.AddRules("Year, per annum, pa\nHour, per hour\nWeek, pw"); err != nil {
	fmt.Println(err)
	return
}
period := grammar.MustCompile(`grammar Period { token TOP { @periods } }`, periods)
fromGrammar, err := grammar.ToAll[string](period.FindAll(text))
fmt.Printf("%q %v\n", fromGrammar, err)
```

```
["Year" "Hour" "Week"]
["Year" "Hour" "Week"] <nil>
```

<details>
<summary>The whole program</summary>

```go
package main

import (
	"fmt"
	"regexp"
	"strings"

	"github.com/nukopian/grammar"
)

// Synonyms with a regex need a map beside it, kept in step by hand; a
// word list holds both.
func main() {
	text := "Pay: £45k per annum, or £18.50 per hour; £350 pw."

	canonical := map[string]string{"per annum": "Year", "pa": "Year", "per hour": "Hour", "pw": "Week"}
	periodRe := regexp.MustCompile(`(?i)\b(?:per annum|pa|per hour|pw)\b`)
	var fromRe []string
	for _, p := range periodRe.FindAllString(text, -1) {
		fromRe = append(fromRe, canonical[strings.ToLower(p)])
	}
	fmt.Printf("%q\n", fromRe)

	periods := grammar.NewWordList("periods", grammar.FoldCase(), grammar.WholeWords())
	if err := periods.AddRules("Year, per annum, pa\nHour, per hour\nWeek, pw"); err != nil {
		fmt.Println(err)
		return
	}
	period := grammar.MustCompile(`grammar Period { token TOP { @periods } }`, periods)
	fromGrammar, err := grammar.ToAll[string](period.FindAll(text))
	fmt.Printf("%q %v\n", fromGrammar, err)
}
```

</details>

As the list folds case and makes canonical values, this recipe isn't
run in Raku.

### Phrases that overlap

A regex search goes on from the end of each match, and Go's has no
way to ask it otherwise, so phrases that start inside one another take
a loop of your own. A grammar has `Overlap`.

<!-- recipe: ExampleOverlap_regex -->
```go
text := "in this role you will need"

phraseRe := regexp.MustCompile(`^(?:in this role you will|you will need)\b`)
var fromRe []string
for i := range text {
	if i > 0 && text[i-1] != ' ' {
		continue // a phrase starts a word
	}
	if p := phraseRe.FindString(text[i:]); p != "" {
		fromRe = append(fromRe, p)
	}
}
fmt.Printf("%q\n", fromRe)

cues := grammar.NewWordList("cues", grammar.WholeWords())
cues.Add("in this role you will").Add("you will need")
cue := grammar.MustCompile(`grammar Cue { token TOP { @cues } }`, cues)
var fromGrammar []string
for _, m := range cue.FindAll(text, grammar.Overlap()).All() {
	fromGrammar = append(fromGrammar, m.At("~").Str())
}
fmt.Printf("%q\n", fromGrammar)
```

```
["in this role you will" "you will need"]
["in this role you will" "you will need"]
```

<details>
<summary>The whole program</summary>

```go
package main

import (
	"fmt"
	"regexp"

	"github.com/nukopian/grammar"
)

// A regex's FindAll never overlaps, so finding phrases that start inside
// one another takes a loop of your own; a grammar has Overlap.
func main() {
	text := "in this role you will need"

	phraseRe := regexp.MustCompile(`^(?:in this role you will|you will need)\b`)
	var fromRe []string
	for i := range text {
		if i > 0 && text[i-1] != ' ' {
			continue // a phrase starts a word
		}
		if p := phraseRe.FindString(text[i:]); p != "" {
			fromRe = append(fromRe, p)
		}
	}
	fmt.Printf("%q\n", fromRe)

	cues := grammar.NewWordList("cues", grammar.WholeWords())
	cues.Add("in this role you will").Add("you will need")
	cue := grammar.MustCompile(`grammar Cue { token TOP { @cues } }`, cues)
	var fromGrammar []string
	for _, m := range cue.FindAll(text, grammar.Overlap()).All() {
		fromGrammar = append(fromGrammar, m.At("~").Str())
	}
	fmt.Printf("%q\n", fromGrammar)
}
```

</details>

### Which to use

For one pattern, use a regex. Reach for a grammar when a text has
parts, and the parts have rules: when you'd otherwise number groups,
split captures again, keep a map in step with an alternation, or wonder
why a match came back short. The README says when grammar isn't the
right tool at all: [When not to use it](../README.md#when-not-to-use-it).

## A grammar or a parser generator?

Go has parser generators too, and Participle is one of the best known: you
describe a grammar as Go types, and it parses text into them. For some
jobs it's the better tool. Here's the
same job both ways, as with the regex: the tour's pay, parsed, then
found in a posting.

### Setting up for Participle

The program needs Participle as well as grammar, so give it a folder
and a module of its own:

```bash
mkdir pay-participle && cd pay-participle
go mod init example.com/pay
go get github.com/alecthomas/participle/v2 github.com/nukopian/grammar
```

### Pay, parsed both ways

Save this as `main.go`:

<!-- program: testdata/howto/participle -->
```go
// Pay parsed two ways, with Participle and with grammar: the same texts,
// the same results, and a broken text, then pay found in a posting.
package main

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/alecthomas/participle/v2"
	"github.com/alecthomas/participle/v2/lexer"
	"github.com/nukopian/grammar"
	"github.com/nukopian/scalar"
)

// Pay is what both give back.
type Pay struct {
	Min, Max float64
	Period   string
}

// Participle first cuts the text into tokens with a lexer: each token's
// name and the regex it matches, tried in order. A "k" is part of a
// number here, decided before the grammar sees it.
var payLexer = lexer.MustSimple([]lexer.SimpleRule{
	{Name: "Pound", Pattern: `£`},
	{Name: "Number", Pattern: `(?i)\d+(?:,\d{3})*(?:\.\d+)?k?`},
	{Name: "Word", Pattern: `(?i)p\.a\.|[a-z]+`},
	{Name: "Dash", Pattern: `[-–]`},
	{Name: "Whitespace", Pattern: `\s+`},
	{Name: "Other", Pattern: `.`}, // anything else, so prose can be lexed
})

// Then its grammar is Go types, each field's tag saying what it matches:
// @@ is a type of its own, @ captures a token, and ? makes it optional.
type pRange struct {
	Min    pMoney         `parser:"@@"`
	Max    *pMoney        `parser:"( ( Dash | 'to' ) @@ )?"`
	Period *pPeriod       `parser:"@( 'p.a.' | 'pa' | 'per' ( 'annum' | 'year' | 'hour' | 'day' ) )?"`
	EndPos lexer.Position // where the match ended, filled in by Participle
}

type pMoney struct {
	Amount pAmount `parser:"Pound @Number"`
}

// pPeriod joins the words of a period with a space: Participle joins
// the tokens it captures as they are, and the spaces between were elided.
type pPeriod string

func (p *pPeriod) Capture(values []string) error {
	*p = pPeriod(strings.Join(values, " "))
	return nil
}

// pAmount turns a number token, such as "55,000" or "45k", into a float.
type pAmount float64

func (a *pAmount) Capture(values []string) error {
	s := strings.ToLower(values[0])
	n, err := strconv.ParseFloat(strings.ReplaceAll(strings.TrimSuffix(s, "k"), ",", ""), 64)
	if strings.HasSuffix(s, "k") {
		n *= 1000
	}
	*a = pAmount(n)
	return err
}

var payParser = participle.MustBuild[pRange](
	participle.Lexer(payLexer),
	participle.Elide("Whitespace"),
	participle.CaseInsensitive("Word"),
)

func (r *pRange) pay() Pay {
	p := Pay{Min: float64(r.Min.Amount)}
	if r.Max != nil {
		p.Max = float64(r.Max.Amount)
	}
	if r.Period != nil {
		p.Period = string(*r.Period)
	}
	return p
}

// withParticiple parses text that's pay and nothing else.
func withParticiple(text string) (Pay, error) {
	r, err := payParser.ParseString("", text)
	if err != nil {
		return Pay{}, err
	}
	return r.pay(), nil
}

// findWithParticiple finds pay in running text. Participle parses from
// the start of what it's given, so the search is the program's own: try
// at each £, allowing text after the match, and go on from its end.
func findWithParticiple(text string) []Pay {
	var found []Pay
	for i := 0; i < len(text); {
		j := strings.Index(text[i:], "£")
		if j < 0 {
			break
		}
		i += j
		r, err := payParser.ParseString("", text[i:], participle.AllowTrailing(true))
		if err != nil {
			i += len("£")
			continue
		}
		found = append(found, r.pay())
		i += r.EndPos.Offset
	}
	return found
}

// The same with grammar: the tour's grammar and its actions.
var payGrammar = grammar.MustCompile(`
grammar Pay {
    token TOP    { <min=money> [ <.sep> <max=money> ]? <period>? }
    token money  { '£' \s? <amount> }
    token amount { <num> [ $<k>=[:i k] ]? }
    token num    { \d ** 1..3 [ ',' \d ** 3 ]* [ '.' \d+ ]? }
    token sep    { \s* [ '-' | '–' | to ] \s* }
    token period { :i \s* [ 'p.a.' | pa | per \s+ [ annum | year | hour | day ] ] }
}`)

var acts = grammar.Actions(map[string]func(*scalar.SV) any{
	"amount": func(m *scalar.SV) any {
		n := m.At("num.~").S(`,`, "", "gr").Num()
		if m.At("k").Defined() {
			n *= 1000
		}
		return n
	},
	"money":  func(m *scalar.SV) any { return m.At("amount.made") },
	"period": func(m *scalar.SV) any { return strings.TrimSpace(m.At("~").Str()) },
})

func withGrammar(text string) (Pay, error) {
	m, err := payGrammar.ParseErr(text, acts)
	if err != nil {
		return Pay{}, err
	}
	return grammar.To[Pay](m)
}

func findWithGrammar(text string) []Pay {
	found, _ := grammar.ToAll[Pay](payGrammar.FindAll(text, acts))
	return found
}

func main() {
	for _, text := range []string{"£45k – £55,000 per annum", "£18.50 per hour", "£30,000 to £35,000 PA", "£21k", "£45k – 55,000 pa"} {
		p, errP := withParticiple(text)
		g, errG := withGrammar(text)
		fmt.Printf("%q\n  Participle: %+v %v\n  grammar:    %+v %v\n", text, p, errP, g, errG)
	}

	posting := "We pay £45k – £55,000 per annum, plus a £5k bonus. Weekend shifts: £18.50 per hour."
	fmt.Printf("In the posting:\n  Participle: %+v\n  grammar:    %+v\n", findWithParticiple(posting), findWithGrammar(posting))
}
```

Run it with `go run .`:

<!-- program: output -->
```
"£45k – £55,000 per annum"
  Participle: {Min:45000 Max:55000 Period:per annum} <nil>
  grammar:    {Min:45000 Max:55000 Period:per annum} <nil>
"£18.50 per hour"
  Participle: {Min:18.5 Max:0 Period:per hour} <nil>
  grammar:    {Min:18.5 Max:0 Period:per hour} <nil>
"£30,000 to £35,000 PA"
  Participle: {Min:30000 Max:35000 Period:PA} <nil>
  grammar:    {Min:30000 Max:35000 Period:PA} <nil>
"£21k"
  Participle: {Min:21000 Max:0 Period:} <nil>
  grammar:    {Min:21000 Max:0 Period:} <nil>
"£45k – 55,000 pa"
  Participle: {Min:0 Max:0 Period:} 1:8: unexpected token "55,000" (expected PMoney)
  grammar:    {Min:0 Max:0 Period:} grammar Pay: line 1, column 8: expected <money>, found "55,000 pa"
In the posting:
  Participle: [{Min:45000 Max:55000 Period:per annum} {Min:5000 Max:0 Period:} {Min:18.5 Max:0 Period:per hour}]
  grammar:    [{Min:45000 Max:55000 Period:per annum} {Min:5000 Max:0 Period:} {Min:18.5 Max:0 Period:per hour}]
```

### What it shows

Participle starts with a **lexer**, which cuts the text into tokens
before any grammar sees it: a pound sign, a number, a word, a dash.
That's a decision made once, for the whole text, so "45k" has to be one
token, a number with a "k" on it, and `pAmount`'s `Capture` method
unpicks it. grammar has no lexer. `amount` is a rule like any other, so
the "k" is a thousand after a number and an ordinary letter anywhere
else, and you never design tokens first.

Participle's **grammar is Go types**, a struct for each part, with a tag
on each field saying what it matches. What you get back is that struct,
and Go checks its fields when the program compiles, which is
Participle's real strength: code that reads a field that isn't there
won't build. With grammar,
the match is scalar data, read by paths, and `To` fills a struct from it
when the program runs; a misspelt path is caught only by
[`CheckPath`](#paths-that-cant-match) or a test.

Each has its own surprises. Participle joins the tokens it captures as
they are, and the spaces were elided from the token stream, so without
`pPeriod`'s `Capture`, "per annum" comes back as "perannum". grammar's
`period` keeps the space before it, which its action trims.

The **errors** agree on where: column 8, where the second figure has
lost its `£`. Participle names the Go type it expected, `PMoney`, and
grammar the rule, `<money>`.

**Finding** pay in a posting is where they differ most. Participle
parses from the start of what it's given, so the search is the
program's own: `findWithParticiple` tries at each `£`, and goes on from
the end of each match. That's a decision too, as pay in another
currency would need another loop. grammar's `FindAll` searches, and
works out for itself where a match can start.

On **speed**, it depends on how each is used. The program has grammar
build its match as data you can read by name, and Participle cut its tokens
with regexes, as its documents first show. Each has a quicker way. grammar's
is a native match, with `ToNative` to fill the struct, as in [Structs,
sooner](#structs-sooner). Participle's is a lexer written out as Go by its
experimental generator, which [the query below](#what-the-query-shows) says
more about. Parsing "£45,000 - £55,000 per annum", and finding pay at the
end of a 4 KB posting:

| | Parsing | Allocations | Finding | Allocations |
|---|---|---|---|---|
| Participle, as above | 5.6 µs | 91 | 11.4 µs | 141 |
| Participle, generated lexer | 3.3 µs | 82 | 5.4 µs | 117 |
| grammar, as above | 8.5 µs | 142 | 22.0 µs | 281 |
| grammar, native match | 2.3 µs | 30 | 12.2 µs | 44 |

Taking each at its quickest, grammar is about 1.4 times as fast at parsing
pay, and Participle a little over twice as fast at finding it. These are
medians of eight runs on an Apple M2, with Go 1.26, Participle v2.1.4 and
grammar v0.18.1, on 2027-01-02, and the benchmarks are beside the program.

### A query language, parsed both ways

Pay is the kind of text grammar was made for. A query language is the kind
Participle was made for: settled rules, brackets that nest, and a tree of
types to fill. Here's one for searching jobs, where `AND` binds tighter than
`OR`, and each side has to build the same tree. It needs a folder and a
module of its own, as the pay did. Save this as `main.go`:

<!-- program: testdata/howto/query -->
```go
// A query language for searching jobs, parsed two ways, with Participle and
// with grammar: the same queries, the same trees, and some broken queries.
package main

import (
	"encoding/json"
	"fmt"
	"log"
	"strings"

	"github.com/alecthomas/participle/v2"
	"github.com/alecthomas/participle/v2/lexer"
	"github.com/nukopian/grammar"
)

const query = `FIND jobs
WHERE (remote = true OR location = "Southampton") AND salary >= 45000
SORT BY salary DESC
LIMIT 20`

var broken = []string{
	"FIND",
	"FIND jobs WHERE salary >=",
	"FIND jobs WHERE (remote = true",
	"FIND jobs WHERE salary => 45000",
	"FIND jobs LIMIT many",
	"FIND jobs LIMIT 20 SORT BY salary",
}

// Participle first cuts the text into tokens with a lexer. Keywords come
// before identifiers, so that one can't be a field's name.
var queryLexer = lexer.MustSimple([]lexer.SimpleRule{
	{Name: "Keyword", Pattern: `(?i)\b(?:FIND|WHERE|AND|OR|SORT|BY|ASC|DESC|LIMIT|TRUE|FALSE)\b`},
	{Name: "Ident", Pattern: `[A-Za-z_]\w*`},
	{Name: "Number", Pattern: `\d+(?:\.\d+)?\b`},
	{Name: "String", Pattern: `"[^"]*"`},
	{Name: "Op", Pattern: `[<>!]=|[=<>]`},
	{Name: "Bracket", Pattern: `[()]`},
	{Name: "Whitespace", Pattern: `\s+`},
})

// Then its grammar is the tree's own types, each field's tag saying what it
// matches.
type pQuery struct {
	Find  string `parser:"'FIND' @Ident"`
	Where *pAny  `parser:"( 'WHERE' @@ )?"`
	Sort  *pSort `parser:"( 'SORT' 'BY' @@ )?"`
	Limit *int   `parser:"( 'LIMIT' @Number )?"`
}

type pAny struct {
	Any []*pAll `parser:"@@ ( 'OR' @@ )*"`
}

type pAll struct {
	All []*pTerm `parser:"@@ ( 'AND' @@ )*"`
}

type pTerm struct {
	Group *pAny  `parser:"  '(' @@ ')'"`
	Test  *pTest `parser:"| @@"`
}

type pTest struct {
	Field string `parser:"@Ident"`
	Op    string `parser:"@Op"`
	Value pValue `parser:"@@"`
}

type pValue struct {
	Text   *string  `parser:"  @String"`
	Number *float64 `parser:"| @Number"`
	Bool   *pBool   `parser:"| @( 'TRUE' | 'FALSE' )"`
}

type pSort struct {
	Field string `parser:"@Ident"`
	Desc  bool   `parser:"( @'DESC' | 'ASC' )?"`
}

// pBool is a literal true or false: a bool field alone says whether
// something was there.
type pBool bool

func (b *pBool) Capture(values []string) error {
	*b = pBool(strings.EqualFold(values[0], "true"))
	return nil
}

var queryParser = participle.MustBuild[pQuery](
	participle.Lexer(queryLexer),
	participle.Elide("Whitespace"),
	participle.CaseInsensitive("Keyword"),
	participle.Map(unquote, "String"),
)

// unquote takes the quotes off a string token.
func unquote(t lexer.Token) (lexer.Token, error) {
	t.Value = t.Value[1 : len(t.Value)-1]
	return t, nil
}

func withParticiple(text string) (*pQuery, error) {
	return queryParser.ParseString("", text)
}

// The same with grammar.

// grammar has no lexer: the rules say what the words are too. A rule
// allows space where its pattern has some.
var queryGrammar = grammar.MustCompile(`
grammar Query {
    rule TOP      { :i <.ws> FIND <find=name> [ WHERE <where=any> ]? [ SORT BY <sort> ]? [ LIMIT <limit=whole> ]? }
    rule any      { :i [ <any=all> ]+ % [ OR ] }
    rule all      { :i [ <all=term> ]+ % [ AND ] }
    rule term     { '(' <group=any> ')' | <test> }
    rule test     { <field=name> <op> <value> }
    token value   { :i '"' <text> '"' | <number> | <bool> }
    rule sort     { :i <field=name> [ <desc> | ASC ]? }
    token desc    { :i DESC }
    token op      { <[<>!]> '=' | <[=<>]> }
    token text    { <-["]>* }
    token number  { \d+ [ '.' \d+ ]? }
    token whole   { \d+ }
    token bool    { :i true | false }
    token name    { <!keyword> <[A..Za..z_]> \w* }
    token keyword { :i [ FIND | WHERE | AND | OR | SORT | BY | ASC | DESC | LIMIT | TRUE | FALSE ] » }
}`)

// The tree's types name the captures that fill them.
type gQuery struct {
	Find  string
	Where *gAny
	Sort  *gSort
	Limit *int
}

type gAny struct{ Any []*gAll }

type gAll struct{ All []*gTerm }

type gTerm struct {
	Group *gAny
	Test  *gTest
}

type gTest struct {
	Field, Op string
	Value     gValue
}

type gValue struct {
	Text   *string
	Number *float64
	Bool   *bool
}

type gSort struct {
	Field string
	Desc  bool
}

// DESC in the text is true in the tree.
var queryActions = grammar.Actions(map[string]func(grammar.Match) any{
	"desc": func(grammar.Match) any { return true },
})

func withGrammar(text string) (*gQuery, error) {
	m := queryGrammar.ParseNative(text, queryActions)
	if !m.Defined() {
		_, err := queryGrammar.ParseErr(text)
		return nil, err
	}
	q, err := grammar.ToNative[gQuery](m)
	if err != nil {
		return nil, err
	}
	return &q, nil
}

func main() {
	p, err := withParticiple(query)
	if err != nil {
		log.Fatal(err)
	}
	g, err := withGrammar(query)
	if err != nil {
		log.Fatal(err)
	}
	pay := g.Where.Any[0].All[1].Test // the second of the two joined by AND
	fmt.Println(pay.Field, pay.Op, *pay.Value.Number, "sorted by", g.Sort.Field, "limit", *g.Limit)
	fmt.Println("the same tree from both:", asJSON(p) == asJSON(g))

	for _, text := range broken {
		_, errP := withParticiple(text)
		_, errG := withGrammar(text)
		fmt.Printf("%s\n  Participle: %v\n  grammar:    %v\n", text, errP, errG)
	}
}

func asJSON(tree any) string {
	out, err := json.Marshal(tree)
	if err != nil {
		log.Fatal(err)
	}
	return string(out)
}
```

Run it, and it prints:

<!-- program: output -->
```
salary >= 45000 sorted by salary limit 20
the same tree from both: true
FIND
  Participle: 1:5: unexpected token "<EOF>" (expected <ident> ("WHERE" PAny)? ("SORT" "BY" PSort)? ("LIMIT" <number>)?)
  grammar:    grammar Query: line 1, column 5: expected <name>, found end of text
FIND jobs WHERE salary >=
  Participle: 1:26: unexpected token "<EOF>" (expected PValue)
  grammar:    grammar Query: line 1, column 26: expected <value>, found end of text
FIND jobs WHERE (remote = true
  Participle: 1:31: unexpected token "<EOF>" (expected ")")
  grammar:    grammar Query: line 1, column 31: expected 'AND' (ignoring case), 'OR' (ignoring case) or ')', found end of text
FIND jobs WHERE salary => 45000
  Participle: 1:25: unexpected token ">" (expected PValue)
  grammar:    grammar Query: line 1, column 25: expected <value>, found "> 45000"
FIND jobs LIMIT many
  Participle: 1:17: unexpected token "many" (expected <number>)
  grammar:    grammar Query: line 1, column 17: expected <whole>, found "many"
FIND jobs LIMIT 20 SORT BY salary
  Participle: 1:20: unexpected token "SORT"
  grammar:    grammar Query: line 1, column 20: expected end of text, found "SORT BY salary"
```

### What the query shows

The two are **much the same size**, at just under 60 lines each. In
Participle the grammar and the tree are one thing, so they can't drift apart,
with a lexer to design first. In grammar they're two, a grammar that reads
as a grammar and plain structs whose fields name its captures, with nothing
to check that they agree until the program runs. Each needs a little help
with true and false: Participle a type for the literal `true`, and grammar
an action for `DESC`. Neither is the simpler.

Look at `keyword` too. Participle's lexer settles once that `WHERE` isn't
a name. grammar has no tokens, so `name` has to say so itself, with
`<!keyword>`.

Their **errors** agree on the line and the column for all six broken queries.
With a bracket left open, grammar says that `AND` or `OR` would do as well
as `)`.

On **speed**, the lexer decides it. These are the same conditions as for the
pay, with grammar's match native:

| Query | Participle, as above | Participle, generated lexer | grammar |
|---|---|---|---|
| `FIND jobs` | 2.05 µs | 1.39 µs | 1.44 µs |
| three tests, no brackets | 26.5 µs | 14.2 µs | 15.7 µs |
| the one above | 29.8 µs | 16.9 µs | 19.4 µs |
| 50 tests in brackets | 371 µs | 195 µs | 238 µs |
| **Allocations,** the one above | 362 | 323 | 184 |

As written above, Participle takes 1.4 to 1.7 times as long as grammar, and
over half of its time goes on trying a regex for each kind of token. With the
generated lexer the two are level on the shortest query, and Participle is ahead
on the rest: grammar takes about 11 percent longer on the second, and a little
over a fifth longer on the longest. It allocates about half as often as either.

The generated lexer isn't free. Its command isn't in Participle's tagged
releases, so it was built here from v2.1.4's commit,
`bcbb39153e17f8018257f17aba8eac628d396b64`. It writes Go that you keep and
don't edit, 656 lines for this language, and make again whenever a token
changes. It's experimental, and its lexer doesn't always match as the regexes
do: in the pay's, a `£` on its own never matched, and nor did `.` at the very
end of a text, until each was written another way. If you use it, test it
against the regex lexer, as `query_test.go` does beside the program, over
20,000 made-up queries.

### Choosing between them

Reach for Participle when the input is a language with settled rules,
such as a configuration format or a query, parsed whole, at volume,
where typed results checked at compile time matter more than anything
else. If its speed matters, measure it with the generated lexer. grammar
will parse such a language too, at close to that speed, and is worth
considering when you already use it, or when the rules are still moving.
Use grammar to find out whether rules can do a job at all, on
prose that wasn't written to be parsed: searching it, with synonyms
from a word list, and with Raku's syntax and Raku to check against. A
grammar that has settled can be handed on: see
[Handing a grammar on](REFERENCE.md#handing-a-grammar-on).
