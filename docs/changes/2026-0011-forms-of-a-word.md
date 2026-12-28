# 2026-0011. Forms of a word in word lists

**Status:** shipped in v0.9.0

**Decisions:** all settled on 2026-12-27, as recommended. D1: the function
is given a phrase and returns its other forms. D2: `Plurals` doesn't apply
to forms. D3: a phrase added as itself wins. D4: the list's phrases don't
show them. D5: more than one function is fine. D6: a recipe, not a function
of grammar's own.

**Started:** 2026-12-27, from c43753c

**Finished:** 2026-12-27

**Origin:** roadmap 2026-0011

## Decisions

- [x] **D1.** What is the function? Recommended:
  `Forms(func(phrase string) []string)`, a list option. It's given each
  phrase as the list keeps it, in NFC with single spaces and its case as
  written, and returns its other forms, or nil. The caller sees the whole
  phrase, so which word changes is up to them.
  *Settled on 2026-12-27, as recommended.*
- [x] **D2.** Does `Plurals` apply to the forms too? Recommended: no. Each
  option is given only the phrase that was added, so the two never
  multiply, and a function that wants a form's plural returns it.
  *Settled on 2026-12-27, as recommended.*
- [x] **D3.** What if a form is also a phrase? Recommended: as for
  `Plurals`. A phrase added as itself wins, whichever came first, and a
  form that two phrases share has both their canonical values.
  *Settled on 2026-12-27, as recommended.*
- [x] **D4.** Do the forms show? Recommended: as for `Plurals`. Matching
  and `Canonical` know them, and `Phrases`, `Len` and `Ambiguous` show only
  what was added. To see what a function makes, call it on each of
  `Phrases()`.
  *Settled on 2026-12-27, as recommended.*
- [x] **D5.** Can `Forms` be given twice? Recommended: yes, and each
  function applies to the phrase as added, so one can be kept for each
  language, or each kind of ending.
  *Settled on 2026-12-27, as recommended.*
- [x] **D6.** Does grammar come with a function? Recommended: no, as the
  language is the caller's. The guide gets a recipe with a short one for
  "visit", "visiting" and "visits", on a job posting, and says why taking
  endings off is worse than adding them: tried on jdc-lab's headings,
  stemming read "Quality Assurance" as "qualities".
  *Settled on 2026-12-27, as recommended.*

## Plan

- Add the option, on the keys `Plurals` already keeps apart as made.
- Extend `FuzzWords`: every form of a phrase matches, unless a phrase
  added as itself has it.
- Add the recipe, the reference's section beside Plurals, and the
  CHANGELOG line, and shorten the gap to fuzzy matching.

**Done when** a list with `Forms` matches each form its function gives,
with the phrase's canonical value; a list without it matches as before,
and as fast; and jdc-lab's output is unchanged.

## What happened

Everything in **Done when** holds:

- **Each form matches,** with its phrase's canonical value. `FuzzWords`
  checks it, for a list alone and with `JoinedSpacing` and `Plurals`, and
  ran for 90 seconds with nothing found.
- **A list without `Forms` is as fast.** Against the commit before,
  `ListExact` took 1.67 µs, not 1.66, and `ListJoined`, `FindLines` and
  `FindPhrases` showed no difference. Only adding a phrase does anything
  new; matching has not changed.
- **jdc-lab's output is the same** over its 29,597 ads.

**A change from D1:** it said the function is given a phrase "as the list
keeps it", with its case as written. The two can't both be true, as a list
with `FoldCase` keeps its phrases in lower case, and only `LooseSpacing`
makes runs of spacing single. The function is given the phrase as written,
in NFC with single spaces, whatever the options, so that it can tell "IT"
from "it", or a German noun from a verb. The forms it returns have their
spaces tidied in the same way, so `verb + "ing " + rest` needs no check
for a phrase of one word.

**What the fuzzer found** was in its own check, not in the list: with
`LooseSpacing`, "0" and "0-" are one phrase, but the function sees them as
they were written, so their forms can differ. Its two inputs led to a check
on the phrases as given, and are kept in `testdata/fuzz`.
