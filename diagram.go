package grammar

import (
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"
)

// DiagramText draws the grammar's rules as railroad diagrams, in characters.
func (g *Grammar) DiagramText(opts ...DiagramOption) string {
	o := diagramOptions{width: 80}
	for _, opt := range opts {
		opt(&o)
	}
	var b strings.Builder
	for i, l := range g.ebnf(true).lines {
		if i > 0 {
			b.WriteByte('\n')
		}
		track, notes := readTrack(l[1])
		b.WriteString(l[0])
		if len(notes) > 0 {
			b.WriteString("  (" + strings.Join(notes, "; ") + ")")
		}
		b.WriteByte('\n')
		b.WriteString(drawTrack(track, o.width).text())
	}
	return b.String()
}

// DiagramOption changes how DiagramText draws.
type DiagramOption func(*diagramOptions)

type diagramOptions struct{ width int }

// DiagramWidth has a diagram take no more than n characters across, where it
// can: a single part that's wider is drawn whole. It's 80 without it.
func DiagramWidth(n int) DiagramOption { return func(o *diagramOptions) { o.width = n } }

// A track is what a rule's EBNF says, to be drawn.
type (
	track     interface{}
	trackText struct {
		s    string
		part bool // what EBNF can't say, as the grammar has it
	}
	trackSeq  []track
	trackAlt  []track
	trackLoop struct{ item, back track } // once or more, with back, if any, between
)

// readTrack reads the right side of a rule that ebnf wrote, and the comments
// that explain it.
func readTrack(s string) (track, []string) {
	r := &trackReader{rs: []rune(s)}
	t := r.alt()
	return t, r.notes
}

type trackReader struct {
	rs    []rune
	pos   int
	notes []string
}

func (r *trackReader) next() rune {
	for r.pos < len(r.rs) && r.rs[r.pos] == ' ' {
		r.pos++
	}
	if r.pos == len(r.rs) {
		return 0
	}
	return r.rs[r.pos]
}

func (r *trackReader) alt() track {
	alts := trackAlt{r.seq()}
	for r.next() == '|' {
		r.pos++
		alts = append(alts, r.seq())
	}
	if len(alts) == 1 {
		return alts[0]
	}
	return alts
}

func (r *trackReader) seq() track {
	var items trackSeq
	for {
		c := r.next()
		if c == 0 || c == '|' || c == ')' {
			break
		}
		item := r.item()
		if item == nil {
			continue
		}
		for r.pos < len(r.rs) && strings.ContainsRune("?*+", r.rs[r.pos]) {
			switch r.rs[r.pos] {
			case '?':
				item = trackAlt{trackSeq{}, item}
			case '+':
				item = trackLoop{item: item}
			case '*':
				item = r.star(&items, item)
			}
			r.pos++
		}
		items = append(items, item)
	}
	if len(items) == 1 {
		return items[0]
	}
	return items
}

// star is item any number of times. After x, ( "," x )* is a loop of x, with
// the comma on the way back.
func (r *trackReader) star(before *trackSeq, item track) track {
	if in, ok := item.(trackSeq); ok && len(in) == 2 && len(*before) > 0 {
		last := (*before)[len(*before)-1]
		if _, one := in[0].(trackText); one && sameTrack(last, in[1]) {
			*before = (*before)[:len(*before)-1]
			return trackLoop{item: last, back: in[0]}
		}
	}
	return trackAlt{trackSeq{}, trackLoop{item: item}}
}

func sameTrack(a, b track) bool {
	switch a := a.(type) {
	case trackText:
		return a == b
	case trackSeq:
		b, ok := b.(trackSeq)
		return ok && slices.EqualFunc(a, b, sameTrack)
	case trackAlt:
		b, ok := b.(trackAlt)
		return ok && slices.EqualFunc(a, b, sameTrack)
	case trackLoop:
		b, ok := b.(trackLoop)
		return ok && sameTrack(a.item, b.item) && sameTrack(a.back, b.back)
	}
	return b == nil
}

func (r *trackReader) item() track {
	start := r.pos
	rest := string(r.rs[start:])
	take := func(n int) string {
		r.pos = start + n
		return string(r.rs[start:r.pos])
	}
	to := func(end string) int {
		return utf8.RuneCountInString(rest[:strings.Index(rest[1:], end)+1]) + utf8.RuneCountInString(end)
	}
	switch c := r.rs[start]; {
	case c == '(':
		r.pos++
		t := r.alt()
		r.next()
		r.pos++
		return t
	case c == '"' || c == '\'':
		return trackText{s: take(to(string(c)))}
	case c == '[':
		return trackText{s: take(to("]"))}
	case strings.HasPrefix(rest, "/*"):
		s := strings.TrimSuffix(strings.TrimPrefix(take(to("*/")), "/*"), " */")
		if s[0] == partMark {
			return trackText{s: s[1:], part: true}
		}
		r.notes = append(r.notes, s[1:])
		return nil
	}
	n := 1
	for start+n < len(r.rs) && !unicode.IsSpace(r.rs[start+n]) && !strings.ContainsRune("?*+()|", r.rs[start+n]) {
		n++
	}
	return trackText{s: take(n)}
}

// The drawing. A block is a piece of track that goes in at its left, on its
// first row, and out at its right, on the row out. Nothing is above the row
// it goes in on.
type block struct {
	width, height, out int
	draw               func(c *canvas, x, y int)
}

// layout lays t out in room characters, if it can.
func layout(t track, room int) block {
	switch t := t.(type) {
	case trackText:
		s := t.s
		if t.part {
			s = "┤ " + s + " ├"
		}
		n := utf8.RuneCountInString(s)
		return block{n + 2, 1, 0, func(c *canvas, x, y int) {
			c.across(x, x+1, y)
			c.across(x+n, x+n+1, y)
			c.write(x+1, y, s)
		}}
	case trackSeq:
		return layoutSeq(t, room)
	case trackAlt:
		return layoutAlt(t, room)
	}
	return layoutLoop(t.(trackLoop), room)
}

func layoutSeq(t trackSeq, room int) block {
	if len(t) == 0 {
		return block{1, 1, 0, func(c *canvas, x, y int) { c.across(x, x, y) }}
	}
	var lines [][]block
	var widths []int
	full := func(room int) {
		lines, widths = [][]block{nil}, []int{0}
		for _, item := range t {
			b := layout(item, room)
			last := len(lines) - 1
			if widths[last] > 0 && widths[last]+b.width > room {
				lines, widths = append(lines, nil), append(widths, 0)
				last++
			}
			lines[last] = append(lines[last], b)
			widths[last] += b.width
		}
	}
	if full(room); len(lines) > 1 {
		full(room - 4) // for the track to turn in
	}
	width := slices.Max(widths)
	if len(lines) > 1 {
		width += 4
	}
	// Where each line starts, and how far down it goes.
	rows := make([]int, len(lines))
	ends := make([]int, len(lines)) // the row it comes out on
	y := 0
	for i, line := range lines {
		rows[i] = y
		in, bottom := y, y
		for _, b := range line {
			bottom = max(bottom, in+b.height-1)
			in += b.out
		}
		ends[i] = in
		y = bottom + 2 // the row between is for the way back
	}
	height := y - 1
	return block{width, height, ends[len(ends)-1], func(c *canvas, x, y int) {
		for i, line := range lines {
			at, in := x, y+rows[i]
			if len(lines) > 1 {
				c.across(x+min(i, 1), x+2, in) // a later line starts where the track turned
				at += 2
			}
			for _, b := range line {
				b.draw(c, at, in)
				at += b.width
				c.across(at-1, at, in+b.out)
				in += b.out
			}
			if i == len(lines)-1 {
				c.across(at-1, x+width-1, in)
				break
			}
			back := y + rows[i+1] - 1
			right := x + width - 2
			c.across(at-1, right, in)
			c.down(right, in, back)
			c.across(x+1, right, back)
			c.write((x+right)/2, back, "←")
			c.down(x+1, back, y+rows[i+1])
		}
	}}
}

func layoutAlt(t trackAlt, room int) block {
	var branches []block
	width, height := 0, 0
	rows := make([]int, len(t))
	for i, b := range t {
		l := layout(b, room-4)
		branches = append(branches, l)
		width = max(width, l.width)
		rows[i] = height
		height += l.height
	}
	return block{width + 4, height, branches[0].out, func(c *canvas, x, y int) {
		left, right := x+1, x+width+2
		c.across(x, left, y)
		out := y + branches[0].out
		c.across(right, right+1, out)
		for i, b := range branches {
			row := y + rows[i]
			c.across(left, left+1, row)
			c.down(left, y, row)
			b.draw(c, left+1, row)
			c.across(left+b.width, right, row+b.out)
			c.down(right, out, row+b.out)
		}
	}}
}

func layoutLoop(t trackLoop, room int) block {
	item := layout(t.item, room-4)
	back := "←"
	if t.back != nil {
		b := t.back.(trackText)
		if back = b.s; b.part {
			back = "┤ " + back + " ├"
		}
		back = "← " + back
	}
	n := utf8.RuneCountInString(back)
	width := max(item.width, n+2)
	return block{width + 4, item.height + 1, item.out, func(c *canvas, x, y int) {
		left, right, under := x+1, x+width+2, y+item.height
		c.across(x, left+1, y)
		item.draw(c, left+1, y)
		c.across(left+item.width, right+1, y+item.out)
		c.down(left, y, under)
		c.down(right, y+item.out, under)
		c.across(left, right, under)
		c.write(left+1+(width-n)/2, under, back)
	}}
}

// A canvas is a grid of characters. Each has the ways that track leaves it,
// or a character of a part's text.
type canvas struct{ rows [][]cell }

type cell struct {
	ways byte
	text rune
}

const (
	wayLeft = 1 << iota
	wayRight
	wayUp
	wayDown
)

func (c *canvas) at(x, y int) *cell {
	for len(c.rows) <= y {
		c.rows = append(c.rows, nil)
	}
	for len(c.rows[y]) <= x {
		c.rows[y] = append(c.rows[y], cell{})
	}
	return &c.rows[y][x]
}

// across draws track along row y, from the middle of one character to that of
// another.
func (c *canvas) across(x1, x2, y int) {
	for x := x1; x < x2; x++ {
		c.at(x, y).ways |= wayRight
		c.at(x+1, y).ways |= wayLeft
	}
	if x1 == x2 {
		c.at(x1, y)
	}
}

// down draws it along column x.
func (c *canvas) down(x, y1, y2 int) {
	for y := min(y1, y2); y < max(y1, y2); y++ {
		c.at(x, y).ways |= wayDown
		c.at(x, y+1).ways |= wayUp
	}
}

func (c *canvas) write(x, y int, s string) {
	for i, r := range []rune(s) {
		c.at(x+i, y).text = r
	}
}

var trackRunes = [16]rune{0: ' ',
	wayLeft: '─', wayRight: '─', wayLeft | wayRight: '─', wayUp: '│', wayDown: '│', wayUp | wayDown: '│',
	wayRight | wayDown: '┌', wayLeft | wayDown: '┐', wayRight | wayUp: '└', wayLeft | wayUp: '┘',
	wayRight | wayUp | wayDown: '├', wayLeft | wayUp | wayDown: '┤',
	wayLeft | wayRight | wayDown: '┬', wayLeft | wayRight | wayUp: '┴', wayLeft | wayRight | wayUp | wayDown: '┼'}

func (c *canvas) text() string {
	var b strings.Builder
	for _, row := range c.rows {
		var line strings.Builder
		for _, cell := range row {
			if cell.text != 0 {
				line.WriteRune(cell.text)
			} else {
				line.WriteRune(trackRunes[cell.ways])
			}
		}
		b.WriteString(strings.TrimRight(line.String(), " ") + "\n")
	}
	return b.String()
}

// drawTrack draws t with a mark at each end, in width characters if it can.
func drawTrack(t track, width int) *canvas {
	b := layout(t, width-2)
	c := &canvas{}
	c.write(0, 0, "●")
	c.across(0, 1, 0)
	b.draw(c, 1, 0)
	c.across(b.width, b.width+1, b.out)
	c.write(b.width+1, b.out, "●")
	return c
}
