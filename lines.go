package grammar

// Lines end where Raku's do: at any vertical whitespace, \r included, with
// \r\n one ending rather than two. Raku reads \r\n as one character;
// grammar keeps it as two, so that positions count the text's own, and \n,
// ^^ and $$ mind it instead.

func isVSpace(r rune) bool { return r >= '\n' && r <= '\r' || r == 0x85 || r == 0x2028 || r == 0x2029 }

// midCRLF reports whether pos is between the \r and the \n of a \r\n, where
// no line starts or ends.
func midCRLF(in []rune, pos int) bool {
	return pos > 0 && pos < len(in) && in[pos-1] == '\r' && in[pos] == '\n'
}

// lineStartsAt reports whether a line starts at pos: at the start of the
// text, and after a line's ending unless the text ends there.
func lineStartsAt(in []rune, pos int) bool {
	return pos == 0 || pos < len(in) && isVSpace(in[pos-1]) && !midCRLF(in, pos)
}

// lineEndsAt reports whether a line ends at pos: before a line's ending,
// and at the end of the text unless a line's ending is the last thing in it.
func lineEndsAt(in []rune, pos int) bool {
	if pos == len(in) {
		return pos == 0 || !isVSpace(in[pos-1])
	}
	return isVSpace(in[pos]) && !midCRLF(in, pos)
}

// lineCol returns the line and column of position at in in, both from 1.
func lineCol(in []rune, at int) (line, col int) {
	line, col = 1, 1
	for i, r := range in[:at] {
		// A \r\n counts at its \n.
		if isVSpace(r) && !midCRLF(in, i+1) {
			line, col = line+1, 1
		} else {
			col++
		}
	}
	return line, col
}
