# 2026-0050. Structured parsing against Participle

**Status:** in progress

**Decisions:** D1 settled: it lives here, beside the pay comparison. D2
settled: a query language with `OR` and brackets. D3 settled: what's
measured, before either side is written. D4 open: whether to measure
Participle's generated lexer too.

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
- [ ] **D4.** Is Participle's generated lexer measured as well? It's
  experimental, and its README says it lexes about ten times as fast. It
  needs Participle's own command run, and the code it writes kept here. The
  recommendation is yes, as a row of its own, if this goes in the guide.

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

So far, with D4 open:

- **Both give the same tree** for 20,000 made-up queries, and refuse the same
  17,901 broken ones (`TestSameTrees`).
- **Time,** medians of eight runs, taken in turn, on an Apple M2 with Go
  1.26:

  | Query | Participle | grammar | Allocations |
  |---|---|---|---|
  | shortest | 2.06 µs | 1.39 µs | 33, 11 |
  | flat | 26.6 µs | 14.7 µs | 313, 144 |
  | nested | 29.9 µs | 17.5 µs | 362, 174 |
  | 50 tests | 369 µs | 213 µs | 4,419, 2,221 |

- **That isn't the last word, as D4 could turn it round.** Over half of
  Participle's time goes on its lexer, which tries a regex for each kind of
  token: 17.4 µs of the nested query's 29.9. If its generated lexer is ten
  times as fast, as its README says of it, the query would take about 14 µs,
  and Participle would be ahead by about a fifth. That's a sum, not a
  measurement. The generator isn't in Participle's tagged release: its
  command is a module of its own, which has to be installed from a commit.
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
- **Lines of code,** without blanks and comments: 62 with Participle, and
  60 with grammar.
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
