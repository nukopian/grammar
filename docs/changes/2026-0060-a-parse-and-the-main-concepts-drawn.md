# 2026-0060. A parse and the main concepts, drawn

**Status:** shipped in v0.12.0

**Decisions:** D1 settled: the first diagram is drawn from a parse that's been
watched. D2 settled: the second is drawn from the types. D3 settled: the words
beside them are the code's own comments.

**Origin:** roadmap 2026-0060

**Started:** 2026-12-29, from fde65cf

**Finished:** 2026-12-29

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

## What happened

- **Outcome:** done as planned. The design page draws a parse of "£30-£40", step
  by step, has a table of the steps that seven other calls take, and draws
  twelve concepts with the arrows between them. `TestDesign` runs the watched
  parses and writes it all.
- **What's checked:** a step that's renamed, or that no parse takes, fails the
  test. So does a concept whose type has gone, and a function drawn as an arrow
  that doesn't take and give what the page says. `TestDesignChecksNotice` keeps
  the planted changes: a parse whose first steps swap, one that leaves a step
  out, a concept that holds another, and four arrows that aren't so.
- **Changes from the plan:** none in what was built. The comments of five
  functions and types were reworded so that their first sentence stands alone,
  and six that had none got one.
- **Found on the way:** the draft said that an action never runs for a rule
  that's matched and then given up. That's wrong for a grammar with a code
  assertion, which runs the actions of what it reads, and the reference says so.
  The page says it now. No test would have caught it, as it's prose.
- **Not covered:** the prose between the drawings, as that shows. Nor that the
  steps chosen are the ones worth seeing: a new step that matters isn't drawn
  until it's added to `steps`. A concept that refers to another only by name, as
  a match has its rule's name as text, has no arrow for it. The diagrams'
  syntax is only what Mermaid documents, and no test draws them.
- **What's left:** nothing.
