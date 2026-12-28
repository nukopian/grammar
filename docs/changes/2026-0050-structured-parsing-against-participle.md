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

