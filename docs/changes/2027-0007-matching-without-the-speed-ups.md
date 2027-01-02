# 2027-0007. A second clean-up: matching doesn't need the speed-ups

**Status:** shipped in v0.18.1

**Decisions:** D1 settled: each way to ask for a shortcut is tried on `starts.go` and measured, before one is chosen.
D2 settled: a link that can't be cut without slowing a match stays. D3 settled: the rest of the shortlist is decided on once
the main change is made. D4 settled: the number of links replaces the list of tangled files. D5 settled: each file is to
have one job.

**Origin:** roadmap 2027-0007

**Started:** 2027-01-02, from eb629bb

**Finished:** 2027-01-02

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

## What happened

The code that matches no longer names anything that makes it quicker, and a test holds that. What a grammar matches is the same
as in v0.18.0.

| | v0.18.0 | After |
|---|---|---|
| Files that each depend on all the others | 22 | 14, and a pair |
| Links between them | 160 | 77 |

The pair is `syntax.go` and `readvars.go`, which are one job in two files: reading a grammar. The plan expected 16 files and
about 96 links.

### What moved

- **`options.go`** has every option for a call. Three of them were each in the file of what they were about, which was the only reason
  that `calls.go` was in the circle.
- **`chars.go`** has the set of characters, which was part of `starts.go` and used by four other files.
- **`scan.go`** is a search going through a text. It was shared between `starts.go` and `needs.go`, each of which used the other for it.
- **Matching asks a `helper`,** in `node.go`, for what's worked out about an alternation and a lookbehind. `calls.go` gives it one. That's
  worked out once for each, until a grammar changes, and the answer is a type of the matcher's own, which it reads as it goes.
- **`needs.go` and `phrases.go` share one walk over a grammar.** Each had its own, one to find the characters that every match needs and
  the other to find the phrases, and the two did the same for every kind of node. That's 80 lines fewer.
- **What reads a pattern list is in `syntax.go`,** beside `Compile`, as both read Raku's syntax. So matching a list doesn't need the parser.

DESIGN.md has a new part, Planning, for the six files that work ahead from a grammar before it's matched: `scan.go`, `starts.go`, `needs.go`,
`phrases.go`, `prefix.go` and `lookbehind.go`. `TestDesignRules` fails if any part but Grammar, which has the calls that parse and search, names
anything in it. The list of files that depend on each other is still drawn there, but only the number of links is a rule.

### Changes from the plan

- **`scan.go` wasn't in the plan.** Once the matcher was out of the circle, `starts.go` and `needs.go` were left as a small circle of their own.
- **No link was kept for speed,** so D2's list of what was kept is empty.
- **Both items of D3's shortlist were taken.** The shared walk makes the code smaller, and moving the pattern lists' reading took the number of links
  from 92 to 77.
- **One walk for all the searches wasn't tried.** What a match can start with, in `starts.go`, is a different question from what it must hold, and
  has a different answer for most kinds of node. Sharing a walk would have joined two jobs rather than removed a copy of one.

### Tried, measured and changed

- **Asking the helper at each place in a text.** This was the first way tried. A lookbehind with a limit took 194 µs, where it took 157 µs before, and
  an alternation was 5 to 6 percent slower. It was undone. Asking once, and keeping the answer, made the lookbehind level.
- **An interface or a function?** Both made an alternation about 0.8 percent slower, as one call in it can no longer be made directly. The
  interface was kept, as it's the plainer.
- **Paying that back.** A set of characters is asked whether it has one at every branch of a `|`. That question was slightly too big a function for
  Go to copy into the code that calls it, which it does for small ones and which saves the call. Written to give the character's bit in the set's
  table, rather than true or false, it's just small enough (`charSet.bit`). An alternation also reads its table of orders directly for each character,
  where it made a call. Alternations are now about 1 percent faster than in v0.18.0.
- **Two ways to make it small enough that cost more than they saved.** The first kept a true or false for each ASCII character rather than a bit, so each
  table was 128 bytes, where it was 16. A grammar makes a set for each rule, each branch and each character of a literal, so the first search after
  a change took up to 2.3 percent longer, and up to 33 percent more memory. The second looked each character's bit up in another table.
  Turning away a text that can't hold a match then took up to 37 percent longer, as that's one more look-up for every character. No benchmark showed either, and
  the independent review found both.
- **What came of mending those.** Each loop that goes through a text now reads the set's table directly. Before, some of them
  called a function for each character, which is slower. Turning away a text of ASCII is now 12 to 19 percent faster than in v0.18.0, and one of
  French 40 percent. And a set's table was made by asking about all 128 characters, even for a set of one. It's now made from the characters that the
  set has, so a first search takes 15.7 µs for a small pay grammar, where it took 18.7 µs in v0.18.0, and 0.84 ms for a choice of 300
  literals, where it took 2.4 ms.
- **A search asked twice about a character that can't start a match.** Asking about the character at hand first saves a call where a match can start
  there. Where it can't, the loop that goes on from there began at the same character, and asked again. That took up to 11 percent longer than in
  v0.18.0, for a word list of 300 phrases searched for in French, as a character that isn't ASCII costs the most to ask about. The loop now begins at
  the next one. It's also part of the search (`scan.next`) and no longer a function of the set's, as calling it made a search for a choice of five
  words, or for something that can start at any space, 1 to 2 percent slower. All of these are now level with v0.18.0 or faster.
- **A search that starts with an `Re` became 3 percent slower,** in `BenchmarkFindRe`, which only the run of every benchmark showed. The
  benchmarks picked for that step didn't include it. The loop that goes through the text was looking at every character for one that can start a
  match, though for a grammar that's one `Re` there are none. It now goes straight to where the regex matches, and is 15 percent faster than
  in v0.18.0.
- **Benchmarks were missing for what most searches do.** `BenchmarkFindDigits` goes past characters that can't start a match,
  `BenchmarkFindNothing` turns texts away, `BenchmarkFindFirst` is a first search, `BenchmarkFindLiterals` tries a large choice nearly everywhere, and
  `BenchmarkFindMostPlaces` has three searches where a match could start at most places. Each was
  added after something that it would have shown was found another way.
- **A search of a short text became about 1 percent slower,** or 15 ns, in the three benchmarks of word lists. It looked like chance, and wasn't:
  it was still there with the program's functions put in eight different orders. Timing each step's commit found it in step 3, where
  what a search works out was kept in an `atomic.Value`, which checks its type each time that it's read. It's now an atomic pointer to
  a map, and an entry is no longer copied each time. Those three are level with v0.18.0.

### Measurements

Everything was compared with v0.18.0 on an Apple M2, in turn on the same machine.

- **Every benchmark** is level with v0.18.0 or faster, by 4.4 percent on average. One looked slower: a lookbehind without a limit, by 1.4 percent.
  Where the linker happens to put each function can account for that much, so both versions were built with their functions in
  12 different orders, the same 12 for each. Over those, it's level: 2.45 ms in both.
- **The programs that use grammar** give the same output as on v0.18.0, and pass their tests. jdc-lab's pipeline takes 17.4 seconds on both.
- **Raku:** every pair of pieces of its syntax, and the sets of three, match as they did.

### The review

A session that wrote none of this compared it with v0.18.0, in a copy of its own. It ran 80,000 random grammars, each on six texts, through every way
of parsing and searching, and compared the results and the number of steps. All were the same. It found no race, and nothing out of date after
a grammar changes. It planted nine faults for the design's tests to notice, and they noticed them all. It found three things, all mended. It looked at
what had changed since and found two more, and then once more and found another. Those are mended too:

- The first search after a change was slower and took more memory, as above.
- The CHANGELOG said that a search for an `Re` is 15 percent faster. That's so for the benchmark, but it was between 0 and 19 percent for
  the five that it tried, as what's saved is the same for each character whatever the regex costs.
- Turning away a text that can't hold a match was slower, as above, and so was a search for any of 300 literals, by nearly 2 percent.
- A search asked twice about some characters, as above. No benchmark searched a text that isn't ASCII for something that can start at most places.
- Three documents and a comment said that the matcher asks its helper once for each lookbehind. It asks again when it goes from one
  lookbehind to another, as v0.18.0 did, and the answer is kept.

## Taking it up

There's nothing to do. No exported name has changed, and a grammar matches what it did.
