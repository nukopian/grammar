package grammar

import (
	"encoding/xml"
	"fmt"
	"iter"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"

	"golang.org/x/text/width"
)

// DiagramText draws the grammar's rules as railroad diagrams, in characters,
// for a terminal, a comment or a document in a fixed-width font. Follow the
// track from left to right: a fork is a choice, ← is on the way back to repeat
// something, and → is at the end of a row that's too short for its rule, and at
// the start of the one that it carries on along.
//
//	money
//	●─"£"──digit──┬─────┬──┤ <!before \d> ├─●
//	              └─"k"─┘
//
// It draws the rules that EBNF prints, in the same order. What EBNF can't say,
// such as a lookbehind, is in a box on the track, as the grammar would write
// it, and what only explains is beside the rule's name.
//
// A diagram keeps to 80 characters across where it can, or to DiagramWidth.
//
// Raku has nothing like it.
func (g *Grammar) DiagramText(opts ...DiagramOption) string { return g.diagram(opts).text() }

// DiagramSVG draws the same diagrams as DiagramText does, as one SVG picture,
// for a web page or a document. Its lines break in the same places, and it
// shrinks to fit a page that's narrower.
//
// It has classes for a page's own styles. What's on the track is in groups of
// the classes railroad-text, railroad-rule, railroad-set and railroad-part, each
// with a rect and a text in it, so .railroad-rule rect { fill: … } colours the
// boxes, and .railroad-rule text the words. railroad-name and railroad-note are
// for what's above the track, railroad-track for the track itself, and
// railroad-mark for its arrows and ends. The whole picture is railroad.
func (g *Grammar) DiagramSVG(opts ...DiagramOption) string {
	what := "grammar "
	if g.role {
		what = "role "
	}
	return g.diagram(opts).svg(what + g.name)
}

// DiagramOption changes how DiagramText and DiagramSVG draw.
type DiagramOption func(*diagramOptions)

type diagramOptions struct{ width int }

// DiagramWidth has diagrams take up to n characters across, and not 80. A rule
// that needs more carries on along another line. A single part that's wider
// than that is drawn whole, and so is the track round brackets inside brackets,
// so a diagram may be wider. With 0, or less, each part has a line of its own.
func DiagramWidth(n int) DiagramOption { return func(o *diagramOptions) { o.width = max(n, 0) } }

// diagram draws the grammar's rules.
func (g *Grammar) diagram(opts []DiagramOption) *canvas {
	o := diagramOptions{width: 80}
	for _, opt := range opts {
		opt(&o)
	}
	return drawRules(g.ebnf(true).lines, o.width)
}

// drawRules draws rules, each its name and what ebnf defined it as for a
// diagram, one above another, room characters across.
func drawRules(rules [][2]string, room int) *canvas {
	c := &canvas{}
	for i, l := range rules {
		if i > 0 {
			c.at(0, len(c.rows)) // an empty line
		}
		t, notes := readTrack(l[1])
		c.heading(l[0], notes, room)
		c.track(t, room)
	}
	return c
}

// heading writes a rule's name, and beside it the comments that explain it.
func (c *canvas) heading(name string, notes []string, room int) {
	y := len(c.rows)
	x := c.write(0, y, name, markName)
	if len(notes) == 0 {
		return
	}
	x++
	for i, n := range notes { // a rule's parameters have brackets already
		if strings.HasPrefix(n, "(") && strings.HasSuffix(n, ")") {
			notes[i] = n[1 : len(n)-1]
		}
	}
	for _, word := range strings.Split("("+strings.Join(notes, "; ")+")", " ") {
		if word == "" { // two spaces together, in a parameter's text
			x++
			continue
		}
		if x > 2 && x+1+columns(word) > room {
			x, y = 1, y+1
		}
		x = c.write(x+1, y, word, markNote)
	}
}

// track draws t with a mark at each end.
func (c *canvas) track(t *track, room int) {
	b := (&layouter{}).of(t, room-2)
	y := len(c.rows)
	c.write(0, y, "●", markEnd)
	c.across(0, 1, y)
	b.draw(c, 1, y)
	c.across(b.width, b.width+1, y+b.out)
	c.write(b.width+1, y+b.out, "●", markEnd)
}

// A track is what a rule's EBNF says, as it's drawn: some text, or a way
// through items.
type track struct {
	kind  trackKind
	text  string
	mark  drawnAs
	items []*track // of a loop, what it repeats, and what's on the way back, if anything
	back  bool     // it turns back an adverb, and isn't in the EBNF
}

type trackKind int

const (
	trackText trackKind = iota
	trackSeq            // each of items in turn
	trackAlt            // one of items
	trackLoop           // items[0] once or more
)

// readTrack reads what ebnf defined a rule as for a diagram, and the comments
// in it that explain.
func readTrack(s string) (t *track, notes []string) {
	r := &trackReader{rest: s, adverb: ":!i"}
	t = r.alt()
	return endBare(t), r.notes
}

type trackReader struct {
	rest   string
	notes  []string
	adverb string // the one in force, :i or :!i
}

// alt reads alternatives, up to a closing bracket or the end. An adverb in one
// stops at its end, which EBNF shows by the brackets. A drawing has none, so
// it's turned back there, as in :i a :!i b for [ :i a ] b.
func (r *trackReader) alt() *track {
	was := r.adverb
	branch := func() *track {
		t := r.seq()
		if r.adverb == was {
			return t
		}
		r.adverb = was
		return &track{kind: trackSeq, items: []*track{t, {text: was, mark: markPart, back: true}}}
	}
	alts := []*track{branch()}
	for strings.HasPrefix(r.rest, "|") {
		r.rest = r.rest[1:]
		alts = append(alts, branch())
	}
	return trackOf(trackAlt, alts)
}

// endBare takes out what turns an adverb back at the end of t, a whole rule's
// track, as nothing follows it there.
func endBare(t *track) *track {
	switch t.kind {
	case trackSeq:
		if n := len(t.items); n > 0 && t.items[n-1].back {
			return endBare(trackOf(trackSeq, t.items[:n-1]))
		} else if n > 0 {
			t.items[n-1] = endBare(t.items[n-1])
		}
	case trackAlt:
		for i := range t.items {
			t.items[i] = endBare(t.items[i])
		}
	}
	return t
}

// trackOf is items as a kind of track, or the only one as it is.
func trackOf(kind trackKind, items []*track) *track {
	if len(items) == 1 {
		return items[0]
	}
	return &track{kind: kind, items: items}
}

func (r *trackReader) seq() *track {
	var items []*track
	for {
		r.rest = strings.TrimLeft(r.rest, " ")
		if r.rest == "" || r.rest[0] == '|' || r.rest[0] == ')' {
			return trackOf(trackSeq, items)
		}
		item := r.item()
		if item == nil {
			continue
		}
		for r.rest != "" && strings.IndexByte("?*+", r.rest[0]) >= 0 {
			switch r.rest[0] {
			case '?':
				item = maybe(item)
			case '+':
				item = &track{kind: trackLoop, items: []*track{item}}
			case '*':
				// x ( "," x )* is x again and again, with the comma on the way back.
				if n := len(items); n > 0 && item.kind == trackSeq && len(item.items) == 2 &&
					item.items[0].kind == trackText && sameTrack(items[n-1], item.items[1]) {
					item = &track{kind: trackLoop, items: []*track{items[n-1], item.items[0]}}
					items = items[:n-1]
				} else {
					item = maybe(&track{kind: trackLoop, items: []*track{item}})
				}
			}
			r.rest = r.rest[1:]
		}
		items = append(items, item)
	}
}

// maybe is t, or straight on.
func maybe(t *track) *track {
	return &track{kind: trackAlt, items: []*track{{kind: trackSeq}, t}}
}

func sameTrack(a, b *track) bool {
	return a.kind == b.kind && a.text == b.text && a.mark == b.mark && slices.EqualFunc(a.items, b.items, sameTrack)
}

// item reads one item, or nil for a comment that explains, which it notes.
func (r *trackReader) item() *track {
	// to takes the rest up to and including end, after its first skip bytes.
	to := func(skip int, end string) string {
		n := skip + strings.Index(r.rest[skip:], end) + len(end)
		s := r.rest[:n]
		r.rest = r.rest[n:]
		return s
	}
	switch r.rest[0] {
	case '(':
		r.rest = r.rest[1:]
		t := r.alt()
		r.rest = r.rest[1:] // the closing bracket
		return t
	case '"', '\'':
		return &track{text: to(1, r.rest[:1]), mark: markText}
	case '[':
		return &track{text: to(1, "]"), mark: markSet}
	case partMark[0]:
		part := to(1, partMark)
		part = part[1 : len(part)-1]
		if part == ":i" || part == ":!i" {
			r.adverb = part
		}
		return &track{text: oneLine(part), mark: markPart}
	case '/':
		r.notes = append(r.notes, oneLine(strings.TrimSuffix(strings.TrimPrefix(to(2, "*/"), "/* "), " */")))
		return nil
	}
	n := strings.IndexFunc(r.rest, func(c rune) bool { return c == ' ' || strings.ContainsRune("?*+()|", c) })
	if n < 0 {
		n = len(r.rest)
	}
	t := &track{text: r.rest[:n], mark: markRule}
	if strings.HasPrefix(t.text, "#x") {
		t.mark = markSet
	}
	r.rest = r.rest[n:]
	return t
}

// oneLine is s on one line, with any character that can't be seen written as
// Raku would escape it, such as \n or \x[A0].
func oneLine(s string) string {
	var b strings.Builder
	for _, r := range s {
		switch {
		case r == '\n':
			b.WriteString(`\n`)
		case r == '\t':
			b.WriteString(`\t`)
		case unseen(r) && !unicode.In(r, unicode.Mn, unicode.Me):
			fmt.Fprintf(&b, `\x[%X]`, r)
		default:
			b.WriteRune(r)
		}
	}
	return b.String()
}

// A block is a track laid out: a rectangle of characters with a way in at the
// left, on its first row, and a way out at the right, on the row out, which is
// lower down if the track turned to carry on.
type block struct {
	width, height, out int
	draw               func(c *canvas, x, y int)
}

// layouter lays tracks out. It keeps each layout, as a sequence that's too long
// is laid out twice, and so would be what's in it twice over at every level.
type layouter struct{ done map[layoutKey]block }

type layoutKey struct {
	t    *track
	room int
}

// of lays t out in room characters, if it can.
func (l *layouter) of(t *track, room int) block {
	key := layoutKey{t, max(room, 0)}
	b, ok := l.done[key]
	if ok {
		return b
	}
	switch t.kind {
	case trackText:
		b = layoutText(t)
	case trackSeq:
		b = l.seq(t.items, key.room)
	case trackAlt:
		b = l.alt(t.items, key.room)
	case trackLoop:
		b = l.loop(t.items, key.room)
	}
	if l.done == nil {
		l.done = map[layoutKey]block{}
	}
	l.done[key] = b
	return b
}

// boxed is t's text as it's drawn, a part's in a box.
func (t *track) boxed() string {
	if t.mark == markPart {
		return "┤ " + t.text + " ├"
	}
	return t.text
}

func layoutText(t *track) block {
	s := t.boxed()
	n := columns(s)
	return block{n + 2, 1, 0, func(c *canvas, x, y int) {
		c.across(x, x+1, y)
		c.across(x+n, x+n+1, y)
		c.write(x+1, y, s, t.mark)
	}}
}

// seq lays items out along a line, and along more lines below it if they don't
// fit, with an arrow at the end of each that carries on, and at the start of the next.
func (l *layouter) seq(items []*track, room int) block {
	if len(items) == 0 {
		return block{1, 1, 0, func(c *canvas, x, y int) { c.at(x, y) }}
	}
	lines, widest := l.lines(items, room)
	// Lines that carry on have room before them, and after for the arrow, so that
	// neither end touches the track of a fork that they're in.
	before, after := 0, 0
	if len(lines) > 1 {
		before, after = 2, 2
		lines, widest = l.lines(items, room-before-after)
	}
	wide := before + widest + after
	starts := make([]int, len(lines)) // the row each line starts on
	row, out := 0, 0
	for i, line := range lines {
		starts[i], out = row, row
		bottom := row
		for _, b := range line {
			bottom = max(bottom, out+b.height-1)
			out += b.out
		}
		row = bottom + 2 // leaving one between them
	}
	return block{wide, row - 1, out, func(c *canvas, x, y int) {
		for i, line := range lines {
			at, in := x+before, y+starts[i]
			c.across(x+min(i, before/2), at, in)
			if i > 0 { // it starts as the one before ended, with nothing between the two
				c.write(x+1, in, "→", markOn)
			}
			for _, b := range line {
				b.draw(c, at, in)
				at, in = at+b.width, in+b.out
				c.across(at-1, at, in)
			}
			if i == len(lines)-1 {
				c.across(at-1, x+wide-1, in)
				break
			}
			c.write(at, in, "→", markOn)
		}
	}}
}

// lines splits items into as many lines as they need, and gives the width of
// the widest.
func (l *layouter) lines(items []*track, room int) (lines [][]block, widest int) {
	at := 0
	for i, item := range items {
		b := l.of(item, room)
		if i == 0 || at+b.width > room {
			lines, at = append(lines, nil), 0
		}
		lines[len(lines)-1] = append(lines[len(lines)-1], b)
		at += b.width
		widest = max(widest, at)
	}
	return lines, widest
}

// alt lays items out one below another, the first on the line.
func (l *layouter) alt(items []*track, room int) block {
	var branches []block
	var starts []int
	widest, height := 0, 0
	for _, item := range items {
		b := l.of(item, room-4)
		branches, starts = append(branches, b), append(starts, height)
		widest = max(widest, b.width)
		height += b.height
	}
	return block{widest + 4, height, branches[0].out, func(c *canvas, x, y int) {
		left, right, out := x+1, x+widest+2, y+branches[0].out
		c.across(x, left, y)
		c.across(right, right+1, out)
		if len(branches) > 1 {
			c.bend(left, y, wayLeft|wayDown)
			c.bend(right, out, wayDown|wayRight)
		}
		from, to := y, out // where the last branch left, and where it joined
		for i, b := range branches {
			row := y + starts[i]
			c.across(left, left+1, row)
			c.down(left, from, row)
			b.draw(c, left+1, row)
			c.across(left+b.width, right, row+b.out)
			c.down(right, to, row+b.out)
			if i > 0 {
				c.bend(left, row, wayUp|wayRight)
				c.bend(right, row+b.out, wayLeft|wayUp)
			}
			from, to = row, row+b.out
		}
	}}
}

// loop lays out items[0], with a way back below it, and items[1] on that.
func (l *layouter) loop(items []*track, room int) block {
	item := l.of(items[0], room-4)
	n := 1 // the arrow
	if len(items) > 1 {
		n += 1 + columns(items[1].boxed())
	}
	wide := max(item.width, n+2)
	return block{wide + 4, item.height + 1, item.out, func(c *canvas, x, y int) {
		left, right, back := x+1, x+wide+2, y+item.height
		c.across(x, left+1, y)
		item.draw(c, left+1, y)
		c.across(left+item.width, right+1, y+item.out)
		c.down(left, y, back)
		c.down(right, y+item.out, back)
		c.across(left, right, back)
		c.bend(right, y+item.out, wayLeft|wayDown)
		c.bend(right, back, wayUp|wayLeft)
		c.bend(left, back, wayRight|wayUp)
		c.bend(left, y, wayDown|wayRight)
		at := left + 1 + (wide-n)/2
		c.write(at, back, "←", markBack)
		if len(items) > 1 {
			c.write(at+2, back, items[1].boxed(), items[1].mark)
		}
	}}
}

// drawnAs is what a piece of text on a canvas is.
type drawnAs int

const (
	markText drawnAs = iota // a literal
	markRule                // a rule's name, where it's called
	markSet                 // characters: [0-9], or #x20
	markPart                // what EBNF can't say
	markBack                // the arrow on a repeat's way back
	markOn                  // the arrow where a line carries on, or a later one starts
	markEnd                 // where a rule starts or ends
	markName                // the name of the rule that's drawn
	markNote                // what explains it
)

// A canvas is a grid of characters, each a piece of track or of text, which is
// written out as it is or as a picture.
type canvas struct {
	rows  [][]cell
	texts []canvasText
}

type cell struct {
	ways byte   // which of its sides track leaves by
	bend byte   // and the two of them that it's followed between, where it turns
	text string // or what's written on it
	over bool   // the character before is wide, and covers this one
}

type canvasText struct {
	x, y, width int
	s           string
	mark        drawnAs
}

const (
	wayLeft = 1 << iota
	wayRight
	wayUp
	wayDown
)

// at is the character at x, y, which it makes room for.
func (c *canvas) at(x, y int) *cell {
	for len(c.rows) <= y {
		c.rows = append(c.rows, nil)
	}
	for len(c.rows[y]) <= x {
		c.rows[y] = append(c.rows[y], cell{})
	}
	return &c.rows[y][x]
}

// across draws track along row y, from the middle of one character to the
// middle of another.
func (c *canvas) across(x1, x2, y int) {
	for x := x1; x < x2; x++ {
		c.at(x, y).ways |= wayRight
		c.at(x+1, y).ways |= wayLeft
	}
}

// down draws it along column x.
func (c *canvas) down(x, y1, y2 int) {
	for y := y1; y < y2; y++ {
		c.at(x, y).ways |= wayDown
		c.at(x, y+1).ways |= wayUp
	}
}

// bend has the track at x, y turn between two of its sides. The same shape can be
// turned at either way, as ┬ is where a choice starts, and where one ends.
func (c *canvas) bend(x, y int, ways byte) { c.at(x, y).bend = ways }

// write puts s at x, y, and returns the column after it.
func (c *canvas) write(x, y int, s string, m drawnAs) int {
	start := x
	for seen, n := range characters(s) {
		c.at(x, y).text = seen
		if n == 2 {
			c.at(x+1, y).over = true
		}
		x += n
	}
	c.texts = append(c.texts, canvasText{start, y, x - start, s, m})
	return x
}

// columns is how many characters across s takes in a fixed-width font.
func columns(s string) int {
	total := 0
	for _, n := range characters(s) {
		total += n
	}
	return total
}

// characters are those that s is seen as, with how many columns each takes, 1
// or 2. An accent goes with the letter before it, and an emoji's colour with the
// emoji.
func characters(s string) iter.Seq2[string, int] {
	return func(yield func(string, int) bool) {
		start, wide := 0, 0 // the character that's being read
		for i, r := range s {
			switch n := runeColumns(r); {
			case i > 0 && r == '\uFE0F': // the one before is an emoji, as in ❤️
				wide = 2
			case i > 0 && (n == 0 || r >= '\U0001F3FB' && r <= '\U0001F3FF' && wide == 2):
			default:
				if i > 0 && !yield(s[start:i], wide) {
					return
				}
				start, wide = i, max(n, 1)
			}
		}
		if s != "" {
			yield(s[start:], wide)
		}
	}
}

func runeColumns(r rune) int {
	if r < utf8.RuneSelf {
		return 1
	}
	if unicode.In(r, unicode.Mn, unicode.Me, unicode.Cf) {
		return 0
	}
	switch width.LookupRune(r).Kind() {
	case width.EastAsianWide, width.EastAsianFullwidth:
		return 2
	}
	return 1
}

// trackRunes are the characters that draw track, by the sides it leaves by.
var trackRunes = [16]rune{0: ' ',
	wayLeft: '─', wayRight: '─', wayLeft | wayRight: '─',
	wayUp: '│', wayDown: '│', wayUp | wayDown: '│',
	wayRight | wayDown: '┌', wayLeft | wayDown: '┐', wayRight | wayUp: '└', wayLeft | wayUp: '┘',
	wayRight | wayUp | wayDown: '├', wayLeft | wayUp | wayDown: '┤',
	wayLeft | wayRight | wayDown: '┬', wayLeft | wayRight | wayUp: '┴', wayLeft | wayRight | wayUp | wayDown: '┼',
}

func (c *canvas) text() string {
	var b strings.Builder
	for _, row := range c.rows {
		var line strings.Builder
		for _, cell := range row {
			switch {
			case cell.over:
			case cell.text != "":
				line.WriteString(cell.text)
			default:
				line.WriteRune(trackRunes[cell.ways])
			}
		}
		b.WriteString(strings.TrimRight(line.String(), " ") + "\n")
	}
	return b.String()
}

// How large a character is in a picture, and the margin around it all.
const (
	svgAcross = 9
	svgDown   = 26
	svgMargin = 12
	svgCurve  = 8 // how far from a bend the track starts to turn
)

// svgShapes are how each kind of text on the track is drawn: its class, how
// round its corners are, and its colours.
var svgShapes = map[drawnAs]struct{ class, attrs string }{
	markText: {"text", `rx="11" fill="#e6f4ea" stroke="#3c7a52"`},
	markRule: {"rule", `fill="#e8f0fc" stroke="#3a62a8"`},
	markSet:  {"set", `rx="4" fill="#fdf3dc" stroke="#94712a"`},
	markPart: {"part", `fill="#f1f1f1" stroke="#666" stroke-dasharray="4 2"`},
}

func (c *canvas) svg(title string) string {
	wide := 0
	for _, row := range c.rows {
		wide = max(wide, len(row))
	}
	w, h := wide*svgAcross+2*svgMargin, len(c.rows)*svgDown+2*svgMargin
	var b strings.Builder
	fmt.Fprintf(&b, `<svg xmlns="http://www.w3.org/2000/svg" class="railroad" width="%d" height="%d" viewBox="0 0 %d %d"`+
		` style="max-width:100%%;height:auto" font-family="ui-monospace, Menlo, Consolas, monospace" font-size="14" fill="#1a1a1a">`+"\n", w, h, w, h)
	fmt.Fprintf(&b, "<title>%s</title>\n", escapeXML(title))
	fmt.Fprintf(&b, `<rect width="%d" height="%d" fill="#fff"/>`+"\n", w, h)
	fmt.Fprintf(&b, `<path class="railroad-track" fill="none" stroke="#1a1a1a" stroke-width="1.5" d="%s"/>`+"\n", c.path())
	for _, t := range c.texts {
		c.svgText(&b, t)
	}
	b.WriteString("</svg>\n")
	return b.String()
}

// svgX and svgY are the middle of a character.
func svgX(x int) int { return svgMargin + x*svgAcross + svgAcross/2 }
func svgY(y int) int { return svgMargin + y*svgDown + svgDown/2 }

func (c *canvas) svgText(b *strings.Builder, t canvasText) {
	x, y, wide := svgMargin+t.x*svgAcross, svgY(t.y), t.width*svgAcross
	switch t.mark {
	case markEnd:
		fmt.Fprintf(b, `<circle class="railroad-mark" cx="%d" cy="%d" r="5"/>`+"\n", svgX(t.x), y)
		return
	case markBack:
		fmt.Fprintf(b, `<path class="railroad-mark" d="M%d %dl6 -3.5v7z"/>`+"\n", svgX(t.x)-3, y)
		return
	case markOn:
		fmt.Fprintf(b, `<path class="railroad-mark" d="M%d %dl-8 -5v10z"/>`+"\n", svgX(t.x)+4, y)
		return
	}
	// The text's length is given, so that it fits whatever font is there.
	text := func(attrs, s string) {
		fmt.Fprintf(b, `<text%s x="%d" y="%d" textLength="%d" lengthAdjust="spacingAndGlyphs" xml:space="preserve">%s</text>`+"\n",
			attrs, x, y+5, columns(s)*svgAcross-1, escapeXML(s))
	}
	switch t.mark {
	case markName:
		text(` class="railroad-name" font-weight="bold"`, t.s)
		return
	case markNote:
		text(` class="railroad-note" fill="#555"`, t.s)
		return
	}
	shape := svgShapes[t.mark]
	fmt.Fprintf(b, `<g class="railroad-%s"><rect x="%d" y="%d" width="%d" height="22" %s/>`+"\n", shape.class, x-4, y-11, wide+8, shape.attrs)
	s := t.s
	if t.mark == markPart { // its box is drawn already
		s = strings.TrimSuffix(strings.TrimPrefix(s, "┤ "), " ├")
		x += 2 * svgAcross
	}
	text("", s)
	b.WriteString("</g>\n")
}

// path is all the track, as the lines of an SVG path: along each row, down each
// column, and round each bend. Track that leaves a character only by its bend starts
// where that ends.
func (c *canvas) path() string {
	var b strings.Builder
	get := func(x, y int) cell {
		if y >= len(c.rows) || x >= len(c.rows[y]) {
			return cell{}
		}
		return c.rows[y][x]
	}
	// short is how far from the middle of x, y track that ends there stops.
	short := func(x, y int, way byte) int {
		if get(x, y).bend&way != 0 {
			return svgCurve
		}
		return 0
	}
	for y, row := range c.rows {
		for x, cell := range row {
			w := cell.ways
			if w&wayRight != 0 && (w&wayLeft == 0 || x == 0) {
				end := x + 1
				for get(end, y).ways&wayRight != 0 {
					end++
				}
				fmt.Fprintf(&b, "M%d %dH%d", svgX(x)+short(x, y, wayRight), svgY(y), svgX(end)-short(end, y, wayLeft))
			}
			if w&wayDown != 0 && w&wayUp == 0 {
				end := y + 1
				for get(x, end).ways&wayDown != 0 {
					end++
				}
				fmt.Fprintf(&b, "M%d %dV%d", svgX(x), svgY(y)+short(x, y, wayDown), svgY(end)-short(x, end, wayUp))
			}
			if cell.bend != 0 {
				across, down := svgCurve, svgCurve
				if cell.bend&wayLeft != 0 {
					across = -across
				}
				if cell.bend&wayUp != 0 {
					down = -down
				}
				fmt.Fprintf(&b, "M%d %dQ%d %d %d %d", svgX(x)+across, svgY(y), svgX(x), svgY(y), svgX(x), svgY(y)+down)
			}
		}
	}
	return b.String()
}

func escapeXML(s string) string {
	var b strings.Builder
	xml.EscapeText(&b, []byte(s)) // a Builder never fails
	return b.String()
}
