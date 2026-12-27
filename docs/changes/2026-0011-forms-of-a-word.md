# 2026-0011. Forms of a word in word lists

**Status:** open

**Decisions:** D1 to D6 open, each with a recommendation: what the function
is given and gives, how it goes with `Plurals`, clashes, what the list
shows, more than one function, and what the guide teaches.

**Origin:** roadmap 2026-0011

## Decisions

- [ ] **D1.** What is the function? Recommended:
  `Forms(func(phrase string) []string)`, a list option. It's given each
  phrase as the list keeps it, in NFC with single spaces and its case as
  written, and returns its other forms, or nil. The caller sees the whole
  phrase, so which word changes is up to them.
- [ ] **D2.** Does `Plurals` apply to the forms too? Recommended: no. Each
  option is given only the phrase that was added, so the two never
  multiply, and a function that wants a form's plural returns it.
- [ ] **D3.** What if a form is also a phrase? Recommended: as for
  `Plurals`. A phrase added as itself wins, whichever came first, and a
  form that two phrases share has both their canonical values.
- [ ] **D4.** Do the forms show? Recommended: as for `Plurals`. Matching
  and `Canonical` know them, and `Phrases`, `Len` and `Ambiguous` show only
  what was added. To see what a function makes, call it on each of
  `Phrases()`.
- [ ] **D5.** Can `Forms` be given twice? Recommended: yes, and each
  function applies to the phrase as added, so one can be kept for each
  language, or each kind of ending.
- [ ] **D6.** Does grammar come with a function? Recommended: no, as the
  language is the caller's. The guide gets a recipe with a short one for
  "visit", "visiting" and "visits", on a job posting, and says why taking
  endings off is worse than adding them: tried on jdc-lab's headings,
  stemming read "Quality Assurance" as "qualities".

## Plan

- Add the option, on the keys `Plurals` already keeps apart as made.
- Extend `FuzzWords`: every form of a phrase matches, unless a phrase
  added as itself has it.
- Add the recipe, the reference's section beside Plurals, and the
  CHANGELOG line, and shorten the gap to fuzzy matching.

**Done when** a list with `Forms` matches each form its function gives,
with the phrase's canonical value; a list without it matches as before,
and as fast; and jdc-lab's output is unchanged.
