# grammar: a guided tour

This guide teaches you to pull facts out of messy text with
[grammar](../README.md), starting from nothing. You don't need to know
Raku, whose grammars grammar brings to Go, or to have written a parser
before. If you know Go and have met a regex or two, you have all you
need.

It starts with a tour: one grammar, for the pay in a job posting, built a
step at a time, so you can see what each piece adds. Recipes follow, for
the jobs you'll meet once you start, then a word on when a regex would
serve you better.

Every grammar in the tour, and every line of output under it, runs as a
test each time grammar changes, and each step is run in Raku too, to
check it matches as Raku does. If the guide says a grammar prints
something, it does. The recipes after the tour are being brought up to
the same standard; until then they're checked by hand.

- [Why a grammar?](#why-a-grammar)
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
- [Recipes](#recipes)
  - [Word lists from a synonym store](#word-lists-from-a-synonym-store)
  - [The sections of a description](#the-sections-of-a-description)
  - [Sharing rules between grammars](#sharing-rules-between-grammars)
  - [Checks only code can make](#checks-only-code-can-make)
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

## The tour

### What you'll run

Each step of the tour is a grammar. You'll run every one of them with
the same few lines of Go: compile the grammar, find every match in the
posting, and show each one.

<!-- tour: harness -->
```go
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

`run` takes the grammar as text. `FindAll` finds every match in the
posting, left to right. `show` prints what each match matched, then each
capture inside it, indented beneath. To try a step yourself, put these
in a `main` package with `func main() { run(src) }`, where `src` is the
step's grammar, and `go run` it.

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

The `amount` action does the arithmetic: it takes the commas out of
`num`'s text and multiplies by a thousand when there's a `k`. `money` is
worth its amount, and `period` is its text, trimmed. `To[Pay]` matches
the struct's fields to the captures by name, ignoring case, so `Min`
takes `min`'s `made` value. The bonus is there too: it's pay-shaped,
and the grammar finds every figure that's pay-shaped. To tell a bonus
from a salary, a grammar needs the words around the figure, which the
recipes come to.

### Where you've got to

You've written a grammar from scratch, and met most of what you'll use
every day: rules that call each other, captures and their names, groups,
quantifiers, alternatives, and actions that turn matches into values.
The reference's [Writing a grammar](REFERENCE.md#writing-a-grammar) has
every piece in its tables, when you want the detail, and
[The match](REFERENCE.md#the-match) has the whole shape of a match.

## Recipes

These recipes were written before the tour, and are being rewritten as
tested ones. They're checked by hand until then, and each prints what
its comments say. Those that use the tour's pay grammar call it `Pay`,
with its `amount` action as a method:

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

type PayActions struct{}

// Amount is called for each <amount>: "45,000" is 45000, and "45k" is too.
func (PayActions) Amount(m *scalar.SV) any {
	n := m.At("num.~").S(`,`, "", "gr").Num()
	if m.At("k").Defined() {
		n *= 1000
	}
	return n
}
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

### Checks only code can make

A grammar says what text looks like, but not everything that makes it
right: a range should run upwards, and "£43,742 – £35,392" doesn't. A
code assertion, `<?{ name($/) }>`, calls a Go function in the middle of
the parse with the match so far, and the parse goes on only if it says
yes. Here it's inside the range's `[ … ]?`, so a range that runs
backwards isn't taken, and each figure stands alone:

```go
ordered := grammar.Assertion("ordered", func(m *scalar.SV) bool {
	return m.At("min.amount.made").Num() <= m.At("max.amount.made").Num()
})
Range := grammar.MustCompile(`grammar Range is Pay {
    token TOP { <min=money> [ <.sep> <max=money> <?{ ordered($/) }> ]? <period>? }
}`, Pay, ordered)
acts := grammar.Actions(map[string]func(*scalar.SV) any{"amount": PayActions{}.Amount})

posting := "Band 5: £28,407 – £34,581 per annum. Band 6 (typo in the advert): £43,742 – £35,392 per annum."
for _, m := range Range.FindAll(posting, acts).All() {
	fmt.Printf("%q\n", m.At("~").Str())
}
// "£28,407 – £34,581 per annum"
// "£43,742"
// "£35,392 per annum"
```

The function reads `made` values, as the parse's actions made them for
the matches before the assertion. Checked afterwards instead, the
backwards range would have been one match to throw away, and its
figures lost with it. Each call builds the match so far; where a rule
captures much and the function reads little, naming what it reads after
it, as `grammar.Assertion("ordered", fn, "min", "max")`, builds only
those, which is quicker. The reference's
[Code assertions](REFERENCE.md#code-assertions) has the rest.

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
