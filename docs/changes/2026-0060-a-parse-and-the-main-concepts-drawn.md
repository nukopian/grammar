# 2026-0060. A parse and the main concepts, drawn

**Status:** in progress

**Decisions:** D1 settled: the first diagram is drawn from a parse that's been
watched. D2 settled: the second is drawn from the types. D3 settled: the words
beside them are the code's own comments.

**Origin:** roadmap 2026-0060

**Started:** 2026-12-29, from fde65cf

## Decisions

Settled with the plan on 2026-12-29, from what 2026-0059 decided: the page says
only what something keeps true.

- [x] **D1.** How is a parse's order known? By watching one. The test runs a
  small program with a copy of the source in which chosen functions say when
  they start and finish, and draws what they said. The order in the source
  isn't enough, as a node calls the next through a function value, which reading
  the code can't follow. The package itself isn't changed, nor slowed.
- [x] **D2.** What makes an arrow between two concepts true? The code's types.
  A concept is a Go type, and an arrow is a field of one that holds the other, a
  type that is one of the other's kind, or a function that's given one and gives
  back the other. Which types are concepts is a choice. How they relate isn't.
- [x] **D3.** Who says what a step or a concept is? Its comment in the code,
  whose first sentence goes on the page, as a speed switch's does. One that
  hasn't a comment gets one.

## The plan

**Serves:** design

**What:** two more diagrams for the design page: a text's way from `Parse` to a
match, and the main concepts, such as a rule, a node, a capture and a match,
with how they relate.

**Why:** the first diagram shows how the files depend on each other, which says
little to someone who wants to know how a parse works.

**Steps:**

1. A program in `testdata/design`, short enough to show on the page, that
   parses a pay with two actions.
2. A test that runs it with the watched copy, by `go run -overlay`, and writes a
   sequence diagram, whose columns are the page's parts.
3. The same for the other ways in, such as `Find` and `ParseNative`, as a table
   of the steps each takes.
4. The concepts and their arrows, from `go/types`.
5. A planted change for each, to show that it would be noticed.

**Done when:** both are on the page, every name in them is checked against the
code, and the order of the first is checked by a real parse.
