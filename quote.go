package grammar

import (
	"fmt"
	"strings"
	"unicode"
)

// Text written as Raku's syntax has it: in an error message, a trace, a comment in
// an EBNF, a diagram, and a grammar that FromEBNF writes. So what any of them
// shows can be put in a grammar, and means the same there.

// rakuLit is text in quotes: single ones, or double ones if a character in it has to
// be written by its number.
func rakuLit(rs []rune) string {
	for i, r := range rs {
		if r >= ' ' && r <= '~' {
			continue // most are, and an error message shouldn't wait for the rest
		}
		if unseen(r) || joins(r) && (i == 0 || !takesMark(rs[i-1])) {
			return `"` + inQuotes(rs) + `"`
		}
	}
	var b strings.Builder
	b.Grow(len(rs) + 2)
	b.WriteByte('\'')
	for _, r := range rs {
		if r == '\\' || r == '\'' {
			b.WriteByte('\\')
		}
		b.WriteRune(r)
	}
	b.WriteByte('\'')
	return b.String()
}

// joins reports whether r makes one character with what's before it, as a combining
// mark does. So do a few that Unicode doesn't call marks: a vowel in Thai and one in
// Lao, the half-width voicing marks of katakana, and the skin tones of emoji.
// Rakudo was asked about every character, and these are all.
func joins(r rune) bool {
	return unicode.Is(unicode.M, r) || r == 0xE33 || r == 0xEB3 || r == 0xFF9E || r == 0xFF9F || r >= 0x1F3FB && r <= 0x1F3FF
}

// takesMark reports whether what joins r can be written as it is after it. Raku
// reads the two as one character, so a quote with a mark on it isn't a quote.
func takesMark(r rune) bool { return inName(r) || r >= 0x80 && !unseen(r) }

// inQuotes is text as it's written between double quotes.
func inQuotes(rs []rune) string {
	var b strings.Builder
	apart := true
	for _, r := range rs {
		byNo := unseen(r) || apart && joins(r)
		apart = byNo || !takesMark(r)
		switch {
		case strings.ContainsRune(`"\$@%&{`, r):
			b.WriteRune('\\')
			b.WriteRune(r)
		case r == '\n':
			b.WriteString(`\n`)
		case r == '\t':
			b.WriteString(`\t`)
		case r == '\r':
			b.WriteString(`\r`)
		case byNo:
			b.WriteString(byNumber(r))
		default:
			b.WriteRune(r)
		}
	}
	return b.String()
}

// afterValue is text between double quotes that follows a variable or a capture there.
// What Raku would take as more of its name, or as a subscript or a method call on
// it, is escaped.
func afterValue(rs []rune) string {
	if len(rs) == 0 {
		return ""
	}
	goesOn := strings.ContainsRune("[<{(«", rs[0])
	if strings.ContainsRune(".!:-'", rs[0]) && len(rs) > 1 {
		goesOn = rs[1] != ' '
	}
	switch {
	case inName(rs[0]):
		return byNumber(rs[0]) + inQuotes(rs[1:])
	case goesOn && rs[0] != '{':
		return `\` + string(rs[0]) + inQuotes(rs[1:])
	}
	return inQuotes(rs)
}

// inName reports whether r would go on with a name.
func inName(r rune) bool { return r == '_' || unicode.IsLetter(r) || unicode.IsDigit(r) }

// asRakuPrints is text as Raku's Str.raku gives it, for a trace, which is what Raku's
// Grammar::Tracer prints. It's rakuLit, but always in double quotes, and a character
// that can't be seen is escaped only if it's a control character.
func asRakuPrints(s []rune) string {
	var b strings.Builder
	b.WriteByte('"')
	for i, r := range s {
		switch {
		case r == 0:
			b.WriteString(`\0`)
		case r == '\b':
			b.WriteString(`\b`)
		case unicode.IsControl(r), i == 0 && unicode.Is(unicode.M, r), strings.ContainsRune(`"\$@%&{`, r):
			b.WriteString(inQuotes([]rune{r}))
		default:
			b.WriteRune(r)
		}
	}
	b.WriteByte('"')
	return b.String()
}

// oneLine is s on one line, with any character that can't be seen escaped.
func oneLine(s string) string {
	var b strings.Builder
	for _, r := range s {
		switch {
		case r == '\n':
			b.WriteString(`\n`)
		case r == '\t':
			b.WriteString(`\t`)
		case unseen(r):
			b.WriteString(byNumber(r))
		default:
			b.WriteRune(r)
		}
	}
	return b.String()
}

// regexText is the pattern of a Re, with any character in it that can't be seen by its
// number, as regexp2 reads it. Space and new lines in it are as they were, and so is a
// character past U+FFFF, which regexp2 has no number for.
func regexText(pattern string) string {
	var b strings.Builder
	escaped := false // after a backslash, which is written with what follows it
	for _, r := range pattern {
		switch {
		case unseen(r) && (r >= 0x80 || !unicode.IsSpace(r)) && r <= 0xFFFF:
			fmt.Fprintf(&b, `\u%04X`, r) // which has a backslash of its own
			escaped = false
		case escaped:
			b.WriteByte('\\')
			b.WriteRune(r)
			escaped = false
		case r == '\\':
			escaped = true
		default:
			b.WriteRune(r)
		}
	}
	if escaped {
		b.WriteByte('\\')
	}
	return b.String()
}

// byNumber is r by its number, such as \x[200B].
func byNumber(r rune) string { return fmt.Sprintf(`\x[%X]`, r) }

// unseen reports whether r can't be seen, or can't be told from a space.
func unseen(r rune) bool { return r != ' ' && !unicode.IsGraphic(r) || r != ' ' && unicode.IsSpace(r) }

// obscure reports whether r, by itself, couldn't be seen for what it is.
func obscure(r rune) bool { return unseen(r) || joins(r) }
