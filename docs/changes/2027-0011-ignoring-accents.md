# 2027-0011. Ignoring accents, with `:m`

**Status:** open

**Decisions:** D1 settled: word lists have an option for it too. D2 settled: the letters that count as the same are those
that Rakudo says are. D3 settled: the word lists' option is `FoldAccents`.

**Origin:** roadmap 2027-0011

## Background

`:m`, or `:ignoremark`, makes a rule ignore accents, as `:i` makes it ignore case: `resume` matches "résumé". A word
list is a set of phrases made in Go, with options such as `FoldCase`, which ignores case in its phrases.

## Decisions

- [x] **D1.** Do word lists have an option for it too, beside `FoldCase`? Yes, on 2027-01-02, as recommended. Lists are
  where job titles and skills are matched, so it would be used most there. Raku has no word lists, so this is an
  addition to Raku, and the reference will say so.
- [x] **D2.** Which letters count as the same? Those that Rakudo says are, on 2027-01-02, as recommended. It compares
  what's left once the accents are taken off. In Rakudo 2025.11, `:m resume` matches "résumé", `:m résumé` matches
  "resume", and `:m o` doesn't match "ø", which is a letter of its own.
- [x] **D3.** What's the word lists' option called? `FoldAccents`, on 2027-01-02, as recommended, as it does for accents what
  `FoldCase` does for case.
