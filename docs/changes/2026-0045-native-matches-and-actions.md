# 2026-0045. Native matches and actions

**Status:** shipped in v0.10.0

**Decisions:** all settled on 2026-12-28, all but D4 as recommended. D1:
new calls, `ParseNative`, `FindNative` and `FindAllNative`. D2: `Actions`
takes native actions too. D3: scalar actions work on the native route. D4:
code assertions get a native form in this run of work, as 2026-0048. D5:
both routes agree on every Raku case, and today's calls are no slower. D6,
for 2026-0046: a field that converts its own text is given the match's. D7,
for 2026-0047: slower failures are a fair price.

**Origin:** roadmap 2026-0045, which takes up 2026-0031, a compact match
built into values only when read, dropped on 2026-12-13. This record
keeps the decisions and measurements for 2026-0046, structs filled
straight from a native match, 2026-0047, `ParseErr` tracking failures
only once there is one, and 2026-0048, native code assertions, too. The
first two were measured with it.

**Started:** 2026-12-28, from ed7a441, on the branch
`experiment/2026-0045-native-matches`

**Finished:** 2026-12-28

## What's settled

Iain set these on 2026-12-28, before the plan:

- **Nothing in today's interface breaks.** `Parse`, `Find`, `FindAll`,
  `At`, `To` and `Actions` give what they give now. Scalar data becomes
  one way of reading a match, and the native match another, added beside
  it.
- **The native match is public,** something to read and to write actions
  against. Kept internal, there would be no quick form of actions, and
  actions are too much a part of the library to leave on the slow route.
- **Each is built on an experiment branch,** and measured against
  Participle there, before it comes to `develop`.

## Decisions

- [x] **D1.** How is a native match asked for? Settled: by new calls
  beside `Parse`, `Find` and `FindAll`, with `Native` as the suffix, which
  Iain suggested: `ParseNative`, `FindNative` and `FindAllNative`. An
  option couldn't do it, as today's calls return scalar data whatever
  their options.
- [x] **D2.** How are native actions given? Settled: `Actions` takes the
  new form too, `func(grammar.Match) any`, so there's one option to learn.
  The other choice was an option of their own. The plan has to say what
  `Parse` does when it's given them.
- [x] **D3.** What do scalar actions, `func(*scalar.SV) any`, do on the
  native route? Settled: they work, with scalar data built only for the
  matches they're given. The other choice was an error.
- [x] **D4.** Do code assertions get a native form? Settled: yes, and not
  later, as was recommended. They're given scalar data while the text is
  being matched, jdc-lab uses two, and jdc-lab is a critical test of
  grammar in real use: without them, the native route couldn't be tried
  there in full. It's an item of its own, 2026-0048, as 2026-0045 is
  already an L, and ships with it.
- [x] **D5.** What must hold before it ships? Settled: both routes agree on
  every case in `rakuCases`, a planted bug shows the comparison would
  notice if they didn't, and today's calls are no slower, within noise.
- [x] **D6.** (2026-0046) What does a field whose type has `UnmarshalText`
  get from a match with captures? Settled: the match's text, so that an
  `Amount` type can read "£45k" without an action, as Participle's
  `Capture` does. `To` gives an error there, as it has a hash by then, not
  text, so it's the one place where the struct call takes what `To`
  refuses.
- [x] **D7.** (2026-0047) Are slower failures a fair price? Settled: yes, as
  most texts given to `ParseErr` should match. Tracking failures only when
  there is one means matching a failed text twice, as `FindErr` already
  does. In a prototype a match took 8.4 µs, not 12.5, and a failure
  4.3 µs, not 3.4. A code assertion could be called again at the same
  place, which matters only to one with side effects.

## The idea

The matcher doesn't produce scalar data. It makes a private tree of
positions, and the builder turns that into scalar values at the end. A
native match is a second way of reading the same tree. The names are
sketches:

```go
m.Text()            // "£45k"
m.Get("min").Text() // a capture
m.Made()            // a plain Go value, from an action
m.Scalar()          // today's match, built only now
```

2026-0046 then fills a struct from one, from made values, canonical values
or text, by the rules `To` has.

The cost is two ways to do a thing: two kinds of match, and two forms of
action, to document and keep in step.

## Measurements before the plan

Taken on 2026-12-28 on an Apple M2 with Go 1.26, from a throwaway
prototype. The job is the reference's comparison with Participle v2.1.4,
in `testdata/howto/participle`: "£45k – £55,000 per annum" into a struct,
the same grammar and actions, and pay at the end of a 4 KB posting.

| Job | Participle | grammar today | Prototype |
|---|---|---|---|
| Parse pay into a struct | 5.5 µs, 91 allocations | 12.5 µs, 268 | 2.2 µs, 18 |
| Find pay in a 4 KB posting | 11.4 µs, 141 | 31.9 µs, 278 | 22.5 µs, 27 |
| Reject "£45k – 55,000 pa", saying why | 3.7 µs, 53 | 3.4 µs, 91 | 4.3 to 5.5 µs, 98 |

So the prototype parses about two and a half times as fast as Participle,
and closes 46 percent of the gap in the search.

The prototype is an upper bound. It gave today's results and errors on
five short texts, and Participle's finds in the posting, but it has no
lists of captures, and fills only the kinds of field this job has. The
rejection's figures were noisy, and need taking again.

What each step of a parse costs today:

| Route to the struct | Time | Allocations |
|---|---|---|
| `ParseErr`, actions, `To`, as the comparison does it | 12.8 µs | 268 |
| `Parse`, actions, `To` | 8.4 µs | 140 |
| Filled straight from the positions, with today's actions | 5.5 µs | 100 |
| Filled straight from the positions, fields converting their own text | 1.85 µs | 17 |

- **`ParseErr` was more than half of the gap,** about 4 of the 7 µs. It
  tracks failures even when the text matches. The reference had put most
  of the gap down to scalar data.
- **Today's actions decide what a struct call can save.** Each needs its
  match as scalar data, and nearly every rule here has one, so keeping
  them only draws level with Participle.
- **Native actions are cheap:** the three here take about 0.3 µs in all.
- **What's left in the search is reading the text,** about three quarters
  of the time profiled in it: turning the text into runes, and checking
  each place for a start. None of the items changes that.

## The plan

**Serves:** speed

**What:**

- `Match`, a match as plain Go values, read from the positions the matcher
  found: `Text` (and `String`, so that it prints as its text), `From`, `To`,
  `Get` for a capture, `All` for one that can match more than once, `Caps`,
  `Made`, `Defined`, and `Scalar` for today's match, built then. The zero
  `Match` is no match, and reading through it gives no match, so reads
  chain as `At`'s paths do.
- `ParseNative`, `SubparseNative`, `FindNative` and `FindAllNative`, taking
  every option today's calls take. They give a match or none, not an error:
  `ParseErr` says why.
- `Actions` taking native actions, as a map or as methods, with both forms
  in one set of methods.
- `Parse` and the rest run native actions too, and the native calls run
  scalar ones, so any actions work with any call.

**How:** made values are kept on the matcher's own nodes when either the
call or an action is native, by one pass over the finished match, innermost
first. Scalar data takes them from there. With today's calls and today's
actions, the builder does what it does now.

**Steps:**

1. The benchmarks before the change.
2. `Match` and the calls, then actions both ways.
3. A test that every Raku case gives the same match by either route, read
   through `Match`'s methods and through `Scalar`, with actions of either
   form and both. A planted bug, to show it would notice.
4. The benchmarks again: today's calls no slower, and the comparison with
   Participle, with native actions.
5. A recipe, the reference and the CHANGELOG.

**Done when** both routes give the same results on every Raku case, today's
calls are no slower, and the comparison with Participle has been measured
again.

## What happened

- **Outcome:** done, against its Done when. `TestNativeMatchesScalar`
  compares the two routes about 100,000 times: every Raku case, on its own
  texts and a sample of the others', by each of the four calls, with no
  actions, scalar ones and native ones on either side. It reads the native
  match through its own methods and through `Scalar`, and counts the
  actions' calls. Four planted bugs each made it fail. `FuzzMatch` compares
  the routes too.
- **Against Participle,** medians on an Apple M2 with Go 1.26:

  | Job | Participle | `ParseErr` or `FindAll`, and `To` | Native |
  |---|---|---|---|
  | Parse pay into a struct | 5.5 to 5.9 µs, 91 allocations | 8.4 µs, 140 | 2.0 µs, 26 |
  | Find pay in a 4 KB posting | 11.4 to 11.6 µs, 141 | 31.5 µs, 278 | 22.3 µs, 38 |

  So parsing is nearly three times as fast as Participle's, and the search's
  gap is nearly half closed. The struct is filled by hand here, which
  2026-0046 is to do. The benchmarks are in
  `testdata/howto/participle/native_test.go`.
- **Today's calls** are within about 1 percent of what they were, either way,
  with old and new run in turn: `Parse` 1.8 percent quicker, `FindAll` the
  same, `FindProse` 0.9 percent slower. `FindProse` was slower in every
  comparison, by 0.9 to 2.4 percent, and taking the change apart found no
  single cause.
- **Found by measuring:** the first version made two more allocations a
  parse, and was 1 to 4 percent slower. The builder ran actions as it built,
  and as a native action could then keep hold of it, Go put every builder on
  the heap. Actions now run before anything is built.
- **Added to the plan's API:** nothing. `SubparseNative` is there beside the
  three calls D1 names, so that each of today's has its pair.
- **Settled on the way:** `Get` gives the first match of a capture that can
  match more than once, where `At` gives an array, and `Scalar` builds
  afresh each time, so that a `Match` never changes and can be read from
  several goroutines.
- **What's left:** `To` still needs scalar data, but `ToNative`, from
  [2026-0046](2026-0046-structs-from-a-native-match.md), doesn't. Code
  assertions did too, until [2026-0048](2026-0048-native-code-assertions.md),
  which tried the native route in jdc-lab.
- **Found in the wash-up:** a `Match` could be read from several goroutines
  only if no action had returned scalar data, as `Scalar` turned off
  autovivification in it, which is a write; it now gives a copy. And a
  native action that returned one of its captures put an empty hash in
  scalar data, so `To` couldn't fill a string from it; it's now the
  capture's text, as is a `Match` in JSON.
