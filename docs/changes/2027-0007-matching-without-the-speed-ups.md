# 2027-0007. A second clean-up: matching doesn't need the speed-ups

**Status:** in progress

**Decisions:** D1 settled: each way to ask for a shortcut is tried on `starts.go` and measured, before one is chosen.
D2 settled: a link that can't be cut without slowing a match stays. D3 settled: the rest of the shortlist is decided on once
the main change is made. D4 settled: the number of links replaces the list of tangled files. D5 settled: each file is to
have one job.

**Origin:** roadmap 2027-0007

**Started:** 2027-01-02, from eb629bb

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
- [x] **D5.** Is this only about cutting links, or about what each file is for? What each file is for, on 2027-01-02. Iain asked
  for responsibilities to be consolidated. So where a link is there because something is in the wrong file, it's moved to the right
  one, and a go-between is used only where two jobs really do need each other.

## The plan

**Serves:** design

**What:** each of the files that match, search and make grammar quicker has one job, and the code that matches doesn't name the code
that makes it quicker.

**Why:** the five files have to know about the code that matches, and it has come to know about them. So neither can be read,
tested or changed without the other.

**What's known:** every use of a name in another file was listed, with the function that it's in, and each arrangement below was
tried on that list before any code was moved. The circle is 22 files with 160 links today.

- **Much of it is things in the wrong file.** `calls.go`, which has `Parse`, `Find` and the rest, is in the circle only because three
  options, `Args`, `With` and `Trace`, are each in the file of what they're about, and need the options that `calls.go` has. With all
  the options together, nothing below `calls.go` uses it. It can then use `starts.go` and `needs.go` directly, as it does now, and that's no
  longer part of a circle. Nothing has to be put between them, so it can't be slower.
- **Three smaller things are in the wrong file too:** `literalText` and the type `listed` are about nodes, and are in `prefix.go`. And the type
  `starts`, in `starts.go`, is a set of characters, which the other four files use for their own purposes.
- **`prefix.go` isn't only a speed-up,** as the roadmap says it is. It works out the order in which a `|` tries its branches, which decides
  what matches. What's only for speed is the table that it keeps of the orders it has found. So matching can't do without it.
- **Two links are two jobs that need each other.** A `|` has to ask for the order of its branches, and a lookbehind asks where it could start.
  Those need a go-between.
- **Together,** that's 16 files and about 96 links. The roadmap's nine cuts came to 17 files and 104 links.

**Steps,** each a commit of its own, with every benchmark and both programs run before and after:

1. **All the options go in one file,** `options.go`, and `calls.go` leaves the circle.
2. **A set of characters goes in a file of its own,** and `literalText` and `listed` go to the nodes.
3. **What a search works out is kept on the grammar without naming its type,** as what a lookbehind works out is already.
4. **The go-between for a lookbehind, and then the one for the order of a `|`.** Each is tried as an interface and as a function, and measured
   against the direct call. The quicker is kept if it's no slower than the direct call, and if neither is, the link stays.
5. **The rule in DESIGN.md changes:** the number of links replaces the list of files, and a test holds that the files that match name nothing
   in the five, but for what step 4 left.
6. **The rest of the shortlist** is decided on, as D3 says.

D1 said that the scanner in `starts.go` would be tried first. It now needs no go-between, so the trial moves to the two that do.

**Done when:** the files that match name nothing in the five, but for links that were kept for speed, and a test holds that; the number of
links in the circle is lower than 160; every result is the same; and no benchmark is slower, in grammar or in the programs that use it.
