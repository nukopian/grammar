# 2026-0050. Structured parsing against Participle

**Status:** shipped, unreleased

**Decisions:** D1 settled: it lives here, beside the pay comparison. D2
settled: a query language with `OR` and brackets. D3 settled: what's
measured, before either side is written. D4 settled: Participle's generated
lexer is measured too.

**Origin:** roadmap 2026-0050

**Started:** 2026-12-28, on the branch
`experiment/2026-0050-structured-parsing`

## Decisions

- [x] **D1.** Here, or in jdc-lab? Here, on 2026-12-28: the comparison with
  Participle and its benchmarks are here, and the lab has no use for a query
  language. The pay comparison stays.
- [x] **D2.** Which language? One for searching jobs, on 2026-12-28, with
  `OR` and brackets added to the first proposal, which was a flat list: a
  tree that nests is what a parser generator is for.
- [x] **D3.** What's measured? What the plan lists, on 2026-12-28, fixed
  before either side is written, so that the result can't choose the test.
- [x] **D4.** Is Participle's generated lexer measured as well? Yes, on
  2026-12-28, as a row of its own. It's experimental, and its README says it
  lexes about ten times as fast. It needs Participle's own command run, and
  the code it writes kept here; but over half of Participle's time was its
  lexer, so without it the comparison would mislead.

## The plan

**Serves:** Examples

**What:** one query language, parsed by Participle and by grammar into a
typed tree of the same shape, in `testdata/howto/query`.

```
FIND jobs
WHERE (remote = true OR location = "Southampton") AND salary >= 45000
SORT BY salary DESC
LIMIT 20
```

- `WHERE`, `SORT BY` and `LIMIT` are each optional, in that order. `SORT BY`
  takes `ASC` or `DESC`, or neither.
- `AND` binds tighter than `OR`, and brackets nest.
- A test is a field, one of `=`, `!=`, `<`, `<=`, `>` and `>=`, and a value: a
  string in double quotes, with no escapes; a number, whole or decimal; or
  `true` or `false`.
- Keywords are in either case, and can't be field names. Space between
  words is free, line ends included.

**Why:** the pay comparison is of a kind of text grammar was made for.
Here the input is structured, the schema known and the result typed, which
is what Participle was made for. If grammar is behind, readers should see
that too.

**Fair play:** each side is written as its own documents recommend, and
parses straight into its own types, whose JSON is the same. Neither is
tuned after it's measured, unless the other is as well, and what was done is
said here. grammar uses `ParseNative` and `ToNative`.

**Measured:**

1. Time and allocations for a successful parse, medians of eight runs,
   taken in turn, of four queries: the shortest, `FIND jobs`; the flat one
   first proposed; the one above; and one with 50 tests in brackets, joined
   by `OR`.
2. What each says of six broken queries: `FIND`; `FIND jobs WHERE salary >=`;
   `FIND jobs WHERE (remote = true`; `FIND jobs WHERE salary => 45000`;
   `FIND jobs LIMIT many`; and `FIND jobs LIMIT 20 SORT BY salary`.
3. The change that adds `IN`, as in `location IN ("London", "Leeds")`, as a
   diff of each.
4. Lines of code, given as a fact and not a verdict, as one author wrote
   both.

**Done when:** a test shows both give the same tree for every query, and
both refuse the same broken ones, over made-up queries as well as those
above; the four measurements are here; and Iain has decided whether it goes
in the guide.

## What happened

Done, with the guide's section kept on the branch until Iain agreed, on
2026-12-28, that it goes in:

- **Both give the same tree** for 20,000 made-up queries, and refuse the same
  17,901 broken ones (`TestSameTrees`).
- **Time,** medians of eight runs, taken in turn, on an Apple M2 with Go
  1.26:

  | Query | Participle | Participle, generated lexer | grammar |
  |---|---|---|---|
  | shortest | 2.06 µs | 1.39 µs | 1.41 µs |
  | flat | 26.7 µs | 13.9 µs | 14.8 µs |
  | nested | 30.0 µs | 16.5 µs | 17.7 µs |
  | 50 tests | 370 µs | 190 µs | 214 µs |

  As its documents first show it, Participle takes 1.5 to 1.8 times as long
  as grammar. With its generated lexer it's the quicker of the two: grammar
  takes 1 to 13 percent longer. grammar allocates least: 174 times for the nested query, in 9.9
  KB, against 362 in 27.3 KB, and 323 in 26.7 KB with the generated lexer.
- **Why the lexer matters so much:** Participle's own tries a regex for each
  kind of token, which took 17.4 µs of the nested query's 30. The generated
  one took about 13 µs off that, so it's about four times as fast here, not
  ten. Before it was measured, a sum from the README's figure had put
  the query at 14 µs.
- **What the generated lexer asks:** its command is a module of its own,
  outside Participle's tagged releases, so it was built from v2.1.4's commit
  (bcbb39153e17f8018257f17aba8eac628d396b64). It's given the lexer's rules as
  JSON, and writes 656 lines of Go, to be made again when a rule changes. It
  passed the same test as the rest.
- **Errors:** both give the same line and column for all six, and say what
  was expected. Participle names its Go types ("expected PValue"), and
  grammar its rules ("expected `<value>`"). With a bracket left open,
  Participle expects ")", and grammar `AND`, `OR` or ")". With `SORT BY`
  after `LIMIT`, grammar says it expected the end of the text, and
  Participle only that `SORT` was unexpected.
- **Adding `IN`** changes about the same in each. Participle: a keyword and a
  comma in the lexer, and four lines of a struct. grammar: a keyword, one
  rule, and two lines of a struct. In both, the test's value becomes a
  pointer, as it may not be there.
- **Lines of code,** without blanks and comments: 57 with Participle, not
  counting what its generator writes, and 58 with grammar.
- **Where grammar tripped its author,** each worth a look for the guide:
  - `<x>+ % AND` is separated by `A`, not `AND`, as in Raku, where a bare
    word is taken a letter at a time. It has to be `'AND'` or `[ AND ]`. The
    error gave it away: "expected 'A' or 'ND'".
  - `<in=value>` captures under `value` as well, so two uses of `value` in
    one rule make it a list, and `ToNative` fails. `<in=.value>` doesn't.
  - A capture can't be called `from`, so the tree's field is `Find`.
  - `DESC` becomes `true` only with an action. Participle's `@'DESC'` sets
    a bool by itself, though it needs a type of its own for `true` and
    `false`, which grammar doesn't.
- **The pay comparison, measured again** with the generated lexer, which the
  plan hadn't foreseen, as the published claims rested on the regex one. The
  same machine and method:

  | | Participle | Participle, generated lexer | grammar, `Parse` and `To` | grammar, native |
  |---|---|---|---|---|
  | Parsing | 5.56 µs, 91 allocations, 6.4 KB | 3.33 µs, 82, 6.5 KB | 8.48 µs, 142, 8.6 KB | 2.31 µs, 30, 1.5 KB |
  | Finding, in 4 KB | 11.3 µs, 141, 11.5 KB | 5.38 µs, 117, 11.4 KB | 31.4 µs, 281, 31.2 KB | 21.6 µs, 44, 20.1 KB |

  So "more than twice as fast as Participle" at parsing pay was true only of
  its regex lexer. Against its quickest it's about 1.4 times, and finding
  takes about four times as long, not twice. The README, the guide and the
  reference now say so.
- **Two bugs in the generator,** found because the pay's lexer needed what
  they break. A literal with a character outside ASCII, such as `£`, is
  measured in characters where the code it writes counts bytes, so it never
  matches. And `.` never matches the last character of a text. The rules
  became `[£₤]` and `[^\r\n]`, which match the same here, and
  `TestGeneratedAgrees` compares the two lexers over 50,000 made-up texts. The
  first timing of the finding, 3.6 µs, was thrown away: the lexer had failed
  at the posting's last full stop. Both are
  [reported to Participle](#bug-reports-for-participle).
- **In the guide:** the query, both programs and the measurements, after the
  pay comparison; and three of the trips above, each where the guide teaches
  the feature. The generated lexers are test files, so a reader runs the
  program without them.
- **Run again for v0.10.2,** later on 2026-12-28, once 2026-0051 had made
  searching quicker, so that the guide's figures and the reference's all come
  from one run of the version released. Same machine and method, eight rounds
  in turn, with the allocations unchanged:

  | | Participle | Participle, generated lexer | grammar, `Parse` and `To` | grammar, native |
  |---|---|---|---|---|
  | Parsing pay | 5.60 µs | 3.35 µs | 8.50 µs | 2.33 µs |
  | Finding it in 4 KB | 11.5 µs | 5.40 µs | 22.1 µs | 12.2 µs |
  | The shortest query | 2.08 µs | 1.40 µs | | 1.43 µs |
  | The flat one | 26.8 µs | 14.1 µs | | 15.0 µs |
  | The nested one | 30.1 µs | 16.7 µs | | 17.9 µs |
  | 50 tests | 373 µs | 193 µs | | 218 µs |

  Finding pay is all that moved: it takes a little over twice as long as
  Participle's quickest, where it took four times. The rest is within about 2
  percent of the first run, and says the same.

## Bug reports for Participle

Drafted on 2026-12-28, and filed by Iain the same day, as Participle's
issues [499](https://github.com/alecthomas/participle/issues/499) and
[500](https://github.com/alecthomas/participle/issues/500). Writing them
showed that both faults go further than the pay's lexer had. Both are in
v2.1.4 and in Participle's `master` at
45edeaf37058c854eb1c78ab5a10db5f0fab70bf, each case below was run on both,
and a search of its issues and pull requests on that day found neither. The
fixes they suggest were tried in a copy of `master`: every case then gave
what the regex lexer gives, and Participle's own lexer tests passed.

### Report 1: literals outside ASCII

````markdown
**Title:** Generated lexer never matches literals containing non-ASCII characters

A literal containing a character outside ASCII matches with the regex lexer, but not with the lexer from `participle gen lexer`.

Seen with v2.1.4 (bcbb39153e17f8018257f17aba8eac628d396b64) and master (45edeaf37058c854eb1c78ab5a10db5f0fab70bf), Go 1.26.

**To reproduce**

```bash
echo '{"Root": [{"name": "Pound", "pattern": "£"}]}' | participle gen lexer main --name Gen > gen.go
```

```go
package main

import (
	"fmt"
	"strings"

	"github.com/alecthomas/participle/v2/lexer"
)

func main() {
	regex := lexer.MustSimple([]lexer.SimpleRule{{Name: "Pound", Pattern: `£`}})
	for _, text := range []string{"£"} {
		for _, def := range []lexer.Definition{regex, GenLexer} {
			lex, err := def.Lex("", strings.NewReader(text))
			if err != nil {
				panic(err)
			}
			tokens, err := lexer.ConsumeAll(lex)
			fmt.Printf("%q %v\n", tokens, err)
		}
	}
}
```

The first line is the regex lexer, the second the generated one:

```
["£" "<EOF>"] <nil>
[] 1:1: invalid input text "£"
```

Other literals I tried:

| Pattern | Generated lexer |
|---|---|
| `café` | doesn't match "café" |
| `(?i)é` | doesn't match "é" or "É" |
| `é` | doesn't match "é", but does match the first byte of "門", and splits the character |
| `€` | doesn't compile: `'€' (untyped rune constant 8364) overflows byte` |

**Cause**

In `cmd/participle/gen_lexer_cmd.go`, both the fast path for a single literal and `case syntax.OpLiteral` take the literal's length with `utf8.RuneCountInString`, but the generated code uses it as a number of bytes: `s[p:p+n]`, `s[p] == '£'` and `return p+n`.

**Possible fix**

Use the length in bytes in both places:

```go
n := len(string(re.Rune))
```

With that, every case above gives the same result as the regex lexer, and the tests under `lexer/` pass. It wouldn't cover a case-insensitive match between characters whose encodings differ in length, such as `(?i)k` and the Kelvin sign (U+212A).

**Workaround:** for one character, a class with a second member, such as `[£₤]`.
````

### Report 2: a dot at the end of the input

````markdown
**Title:** Generated lexer: `.` doesn't match the last character of the input, and can panic

In a lexer from `participle gen lexer`, `.` fails on the last character of the input, with or without `(?s)`. If there's no character left for it, it can index past the end of the input and panic. The regex lexer does neither.

Seen with v2.1.4 (bcbb39153e17f8018257f17aba8eac628d396b64) and master (45edeaf37058c854eb1c78ab5a10db5f0fab70bf), Go 1.26.

**To reproduce**

```bash
echo '{"Root": [{"name": "Comment", "pattern": "#.*"}]}' | participle gen lexer main --name Gen > gen.go
```

```go
package main

import (
	"fmt"
	"strings"

	"github.com/alecthomas/participle/v2/lexer"
)

func main() {
	regex := lexer.MustSimple([]lexer.SimpleRule{{Name: "Comment", Pattern: `#.*`}})
	for _, text := range []string{"# hi"} {
		for _, def := range []lexer.Definition{regex, GenLexer} {
			lex, err := def.Lex("", strings.NewReader(text))
			if err != nil {
				panic(err)
			}
			tokens, err := lexer.ConsumeAll(lex)
			fmt.Printf("%q %v\n", tokens, err)
		}
	}
}
```

The first line is the regex lexer, the second the generated one:

```
["# hi" "<EOF>"] <nil>
[] 1:4: invalid input text "i"
```

So a comment on the last line of a file with no newline after it loses its last character.

With the pattern `#.`, the input "#a" isn't matched, and the input "#" panics: `index out of range [1] with length 1`. The regex lexer returns an "invalid input text" error for "#".

**Cause**

In `cmd/participle/gen_lexer_cmd.go`, `case syntax.OpAnyCharNotNL` and `case syntax.OpAnyChar` write code that reads `s[p]` first, and checks the length afterwards with `if len(s) <= p+n { return -1 }`. That check comes too late to stop the read, and it also refuses a character that ends exactly at the end of the input.

**Possible fix**

In both cases, write `if len(s) <= p { return -1 }` before the character is read, as `OpCharClass` does, and drop the later length check, keeping the one for `\n`. With that, every case above gives the same result as the regex lexer, and the tests under `lexer/` pass.

**Workaround:** `[^\r\n]` in place of `.`, where `\r` needn't match. `[^\n]` isn't enough, as Go's `regexp/syntax` simplifies it to `.`.
````
