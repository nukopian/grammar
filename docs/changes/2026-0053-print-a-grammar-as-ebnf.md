# 2026-0053. Print a grammar as EBNF

**Status:** open

**Decisions:** D1 open: which EBNF. D2 open: the method, and which rules it
prints. D3 open: the spaces a `rule` allows. D4 open: what EBNF has no way to
say. D5 open: how much of a word list to print.

**Origin:** roadmap 2026-0053

## Decisions

- [ ] **D1.** Which EBNF? There are several, and they don't agree.
  Recommended: the W3C's, as in the XML specification. It has character
  classes, such as `[a-z]`, which a grammar of text needs, and comments, for
  what it can't say. RR, a railroad diagram generator, reads it. The one
  Participle prints, and its diagram tool reads, has no character classes, as
  Participle's lexer deals with those. Go's own has none either.
- [ ] **D2.** What is the method, and which rules does it print?
  Recommended: `func (g *Grammar) EBNF() string`. It prints `TOP` first, then
  each rule it leads to, in the order they are first used, those from roles
  and parents included, and any left over after them. Nothing is parsed, so it
  takes no options.
- [ ] **D3.** What of the spaces a `rule` allows between its parts? Each is a
  call to `<.ws>`, and printing them all would bury the rest. Recommended:
  leave them out, and say so in a comment on the rule.
- [ ] **D4.** What of the things EBNF has no way to say: lookarounds,
  backreferences, code assertions, anchors, variables, and that a `token`
  never gives anything back? Recommended: a comment in its place, in Raku's
  syntax, such as `/* <!before \d> */`, so nothing is dropped without a word.
  A `token` needs no comment, as most rules are one: a line at the top says
  that EBNF shows what may match, not which way is tried first.
- [ ] **D5.** How much of a word list is printed? It can hold thousands of
  phrases. Recommended: the list is a rule of its own, with its first 20
  phrases as alternatives, and a comment that says how many more there are.

## What it might look like

A sketch, written by hand before any code, with every recommendation taken:

```ebnf
/* grammar Pay. EBNF shows what may match, not which way is tried first. */
TOP    ::= money ( sep money )? period? /* spaces allowed between the parts */
money  ::= "£" digit+ ( "," digit+ )* "k"? /* <!before \d> */
sep    ::= "-" | "–" | "to"
period ::= "per annum" | "per hour" | "a day" /* and 12 more in @periods */
digit  ::= [0-9] /* and other scripts' digits: \d */
```

## What is known

Found on 2026-12-29, before any plan:

- **Only a walk over the rules is needed.** Matching isn't touched, so nothing
  can get slower or match differently. The failure reports have a function
  that writes a node as the grammar would (`describe`), but only its first
  part.
- **A character class keeps its text, not its ranges.** It is a test of one
  character, with the source it was written as, so `<[a..z]>` has to be
  turned into `[a-z]` from that text, or the parser made to keep the ranges.
  Classes made of others, such as `<+alpha - [x]>`, may be best as comments.
- **Some names need changing.** A proto's variant, `period:sym<hour>`, isn't a
  name in the W3C's EBNF.

The plan is written here when work starts, once the decisions are settled.
