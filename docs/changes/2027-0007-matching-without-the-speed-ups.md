# 2027-0007. A second clean-up: matching doesn't need the speed-ups

**Status:** open

**Decisions:** D1 settled: each way to ask for a shortcut is tried on `starts.go` and measured, before one is chosen.
D2 settled: a link that can't be cut without slowing a match stays. D3 settled: the rest of the shortlist is decided on once
the main change is made. D4 settled: the number of links replaces the list of tangled files.

**Origin:** roadmap 2027-0007

## Decisions

"The five files" are those that only make grammar quicker: `starts.go`, `needs.go`, `phrases.go`, `prefix.go` and
`lookbehind.go`. A "link" is one file using what another declares, and the "tangle" is the files that each depend on
all the others. The [roadmap](ROADMAP.md) has what the change is for.

- [x] **D1.** How does the code that matches ask the five files for a shortcut? It's tried on the scanner in `starts.go` first, and
  measured, before a way is chosen, on 2027-01-02, as recommended. A call through an interface is the plainest way, but some
  shortcuts are asked for at every place in a text, where it might cost too much. Nobody knows yet whether it does.
- [x] **D2.** What if one of the nine links to the five files can't be cut without slowing a match? It stays, on 2027-01-01, and
  DESIGN.md lists it with what cutting it would have cost. Iain's rule is that the change mustn't make anything slower,
  and that comes before the design.
- [x] **D3.** Is the rest of the shortlist part of this? That's decided once the main change is made, on 2027-01-02, as recommended.
  Each is taken only if it makes the code smaller or the number of links lower. The two are one walk over a grammar for the searches in
  `needs.go`, `phrases.go` and `starts.go`, and moving what reads a pattern list to where the rest of Raku's syntax is read.
- [x] **D4.** DESIGN.md's rule about the tangle has both a list of its files and the number of links between them, since
  2027-01-01. Does the number replace the list? Yes, on 2027-01-02, as recommended, and as part of this change. Splitting a file makes
  the list longer though nothing is more tangled than it was, which is how it went from 17 files to 22 in v0.18.0. The
  number can only fall.
