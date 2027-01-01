package grammar

import (
	"cmp"
	"encoding/xml"
	"fmt"
	"io"
	"math/rand"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/nukopian/scalar"
	"golang.org/x/text/unicode/norm"
)

// Every Raku case's rules can be drawn, at several widths, and what's drawn is
// what EBNF prints: following the track gives each rule back.
func TestDiagramsSayWhatEBNFDoes(t *testing.T) {
	seen := map[string]bool{}
	drawn, wrapped := 0, 0
	for _, c := range slices.Concat(rakuCases, exhaustiveCases) {
		if seen[c.Src] {
			continue
		}
		seen[c.Src] = true
		g, err := Compile(c.Src, c.uses()...)
		if err != nil {
			t.Fatalf("%s: %v", c.Src, err)
		}
		w, err := checkDiagrams(g, 80, 40, 12, 0)
		if err != nil {
			t.Errorf("%s: %v", c.Src, err)
		}
		wrapped += w
		drawn++
	}
	if drawn < 300 || wrapped < 500 {
		t.Errorf("%d grammars, with %d rows that carry on: too few to check much", drawn, wrapped)
	}
}

// checkDiagrams draws g both ways, in each of rooms characters, and checks
// what's there against the EBNF. It returns how many times a rule carried on
// along another line.
func checkDiagrams(g *Grammar, rooms ...int) (wrapped int, err error) {
	plain, marked := g.ebnf(false).lines, g.ebnf(true).lines
	if len(plain) != len(marked) {
		return 0, fmt.Errorf("EBNF has %d rules, and the diagrams %d", len(plain), len(marked))
	}
	if err := checkTracks(g, marked); err != nil {
		return 0, err
	}
	for _, room := range rooms {
		n, err := checkDrawing(plain, marked, room)
		if err != nil {
			return 0, fmt.Errorf("in %d characters: %w\n%s", room, err, drawRules(marked, room).text())
		}
		wrapped += n
	}
	return wrapped, nil
}

// checkTracks checks what's read from marked against what the tests' own reader
// of EBNF, a grammar, makes of what EBNF prints. That reads its text in NFC.
func checkTracks(g *Grammar, marked [][2]string) error {
	m, err := readEBNF(g.EBNF())
	if err != nil {
		return err
	}
	either := func(alts ...*track) *track { return &track{kind: trackAlt, items: alts} }
	var choice func(c *scalar.SV) *track
	choice = func(c *scalar.SV) *track {
		var alts []*track
		for _, s := range c.At("sequence").AV().All() {
			var items []*track
			for _, i := range s.At("item").AV().All() {
				var item *track
				for name, mark := range map[string]drawnAs{"name": markRule, "string": markText, "code": markSet, "set": markSet} {
					if v := i.At(name); v.Defined() {
						item = &track{text: v.At("~").Str(), mark: mark}
					}
				}
				if item == nil {
					item = choice(i.At("choice"))
				}
				switch i.At("count").At("~").Str() {
				case "?":
					item = either(&track{kind: trackSeq}, item)
				case "+":
					item = &track{kind: trackLoop, items: []*track{item}}
				case "*":
					item = either(&track{kind: trackSeq}, &track{kind: trackLoop, items: []*track{item}})
				}
				items = append(items, item)
			}
			alts = append(alts, trackOf(trackSeq, items))
		}
		return trackOf(trackAlt, alts)
	}
	for i, p := range m.At("production").AV().All() {
		read, _ := readTrack(marked[i][1])
		if got, want := norm.NFC.String(trackString(spelt(read))), trackString(choice(p.At("choice"))); got != want {
			return fmt.Errorf("%s is read as\n%s\nand is\n%s", marked[i][0], got, want)
		}
	}
	return nil
}

// spelt is t as EBNF spells it: without the parts that are only comments there,
// and with x again and again, and a comma between, as x ( "," x )*.
func spelt(t *track) *track {
	if t.kind == trackText {
		if t.mark == markPart {
			return &track{kind: trackSeq}
		}
		return t
	}
	var items []*track
	for _, item := range t.items {
		items = append(items, spelt(item))
	}
	if t.kind == trackLoop && len(items) == 2 {
		again := &track{kind: trackSeq, items: []*track{items[1], items[0]}}
		return &track{kind: trackSeq, items: []*track{items[0],
			{kind: trackAlt, items: []*track{{kind: trackSeq}, {kind: trackLoop, items: []*track{again}}}}}}
	}
	return &track{kind: t.kind, items: items}
}

func checkDrawing(plain, marked [][2]string, room int) (wrapped int, err error) {
	defer func() {
		if r := recover(); r != nil && err == nil {
			err = fmt.Errorf("panic: %v", r)
		}
	}()
	for i, l := range marked {
		if plain[i][0] != l[0] {
			return 0, fmt.Errorf("rule %d is %s in EBNF, and %s here", i, plain[i][0], l[0])
		}
		if unmarked := unmark(l[1]); unmarked != plain[i][1] {
			return 0, fmt.Errorf("%s is\n%s\nin EBNF, and here\n%s", l[0], plain[i][1], unmarked)
		}
		want, _ := readTrack(l[1])
		c := &canvas{}
		c.track(want, room)
		f := &follower{c: c}
		got, x, y := f.follow(1, 0, -1)
		wrapped += f.wrapped
		if c.rows[y][x].text != "●" {
			return 0, fmt.Errorf("%s doesn't end at its end, but at %d, %d", l[0], x, y)
		}
		if g, w := trackString(got), trackString(want); g != w {
			return 0, fmt.Errorf("%s is drawn as\n%s\nand is\n%s", l[0], g, w)
		}
		if err := f.unread(); err != nil {
			return 0, fmt.Errorf("%s: %w", l[0], err)
		}
		if err := checkPath(c, f.bends); err != nil {
			return 0, fmt.Errorf("%s: %w", l[0], err)
		}
		if wide := narrowest(want) + 2; room >= wide {
			for _, row := range c.rows {
				if len(row) > room {
					return 0, fmt.Errorf("%s takes %d characters", l[0], len(row))
				}
			}
		}
	}
	return wrapped, checkSVG(drawRules(marked, room))
}

// unmark is what ebnf wrote for a diagram as it writes it for EBNF.
func unmark(s string) string {
	var b strings.Builder
	for i, part := range strings.Split(s, partMark) {
		if i%2 == 1 {
			part = note(part)
		} else {
			part = strings.TrimSuffix(part, "    ")
		}
		b.WriteString(part)
	}
	return b.String()
}

// narrowest is the least room t can be drawn in: as much as its widest text
// takes, with what's round it.
func narrowest(t *track) int {
	switch t.kind {
	case trackText:
		return columns(t.boxed()) + 2
	case trackLoop:
		n := narrowest(t.items[0])
		if len(t.items) > 1 {
			n = max(n, columns(t.items[1].boxed())+4)
		}
		return n + 4
	}
	n := 1
	for _, item := range t.items {
		n = max(n, narrowest(item))
	}
	return n + 4 // for an alternative, or to turn in
}

// trackString is t written out, with brackets round everything, and a sequence
// in a sequence as one.
func trackString(t *track) string {
	var out []string
	switch t.kind {
	case trackText:
		return t.boxed()
	case trackSeq:
		var add func(items []*track)
		add = func(items []*track) {
			for _, item := range items {
				if item.kind == trackSeq {
					add(item.items)
				} else {
					out = append(out, trackString(item))
				}
			}
		}
		add(t.items)
		if len(out) == 1 {
			return out[0]
		}
		return "( " + strings.Join(out, " ") + " )"
	}
	for _, item := range t.items {
		out = append(out, trackString(item))
	}
	return map[trackKind]string{trackAlt: "one of ", trackLoop: "again "}[t.kind] + "[ " + strings.Join(out, " , ") + " ]"
}

// A follower reads a diagram as a person does, by following the track, knowing
// nothing of how it was laid out.
type follower struct {
	c       *canvas
	read    map[[2]int]bool // the characters it's been along
	bends   map[[2]int]byte // where it turned, or passed where another way joins or leaves, and between which sides
	wrapped int
}

func (f *follower) at(x, y int) cell {
	if f.read == nil {
		f.read = map[[2]int]bool{}
	}
	f.read[[2]int{x, y}] = true
	if y >= len(f.c.rows) || x >= len(f.c.rows[y]) {
		panic(fmt.Sprintf("the track runs out at %d, %d", x, y))
	}
	return f.c.rows[y][x]
}

func (f *follower) textAt(x, y int) *canvasText {
	for i, t := range f.c.texts {
		if t.x == x && t.y == y {
			return &f.c.texts[i]
		}
	}
	return nil
}

// follow goes along the track from x, y until column stop, or, if that's -1,
// until it joins the track above it or ends. It returns what it passed, and
// where it stopped.
func (f *follower) follow(x, y, stop int) (*track, int, int) {
	t := &track{kind: trackSeq}
	for x != stop {
		c := f.at(x, y)
		if c.text != "" {
			text := f.textAt(x, y)
			switch text.mark {
			case markEnd:
				return t, x, y
			case markOn:
				f.wrapped++
				x, y = f.next(x, y)
				continue
			}
			t.items = append(t.items, asTrack(text))
			for i := range text.width {
				f.at(x+i, y)
			}
			x += text.width
			continue
		}
		switch c.ways {
		case wayLeft | wayRight, wayUp | wayRight:
			x++
		case wayLeft | wayUp: // the last alternative, or the way back, joins above
			if stop >= 0 {
				panic("a branch ended before the others")
			}
			return t, x, y
		case wayLeft | wayRight | wayDown:
			var item *track
			item, x, y = f.fork(x, y)
			t.items = append(t.items, item)
		default:
			panic(fmt.Sprintf("the track goes nowhere at %d, %d: %04b", x, y, c.ways))
		}
	}
	return t, x, y
}

func asTrack(text *canvasText) *track {
	s := strings.TrimSuffix(strings.TrimPrefix(text.s, "┤ "), " ├")
	if text.mark != markPart {
		s = text.s
	}
	return &track{text: s, mark: text.mark}
}

// next is where the track goes on after the arrow at x, y: past the first arrow below
// that starts a row, and hasn't been read. What's to the left of the
// arrow is read already, and what's to the right isn't part of this.
func (f *follower) next(x, y int) (int, int) {
	for row := y + 1; row < len(f.c.rows); row++ {
		for col := min(x, len(f.c.rows[row])-1); col >= 0; col-- {
			if c := f.c.rows[row][col]; c.text == "→" && c.ways == wayRight && !f.read[[2]int{col, row}] && f.textAt(col, row).mark == markOn {
				f.at(col, row)
				return col + 1, row
			}
		}
	}
	panic(fmt.Sprintf("nothing carries on from %d, %d", x, y))
}

// bend notes that the track turns at x, y, between two sides.
func (f *follower) bend(x, y int, ways byte) {
	if f.bends == nil {
		f.bends = map[[2]int]byte{}
	}
	f.bends[[2]int{x, y}] = ways
}

// fork reads the alternatives that leave column x, or the loop there, and
// returns where the track goes on.
func (f *follower) fork(x, y int) (*track, int, int) {
	rows := []int{y}
	for row := y + 1; ; row++ {
		c := f.at(x, row)
		if c.ways&wayRight != 0 {
			rows = append(rows, row)
		}
		if c.ways&wayDown == 0 {
			break
		}
	}
	last := rows[len(rows)-1]
	// The last row says where they join, and whether it's a way back.
	under, join, end := f.follow(x+1, last, -1)
	if n := len(under.items); n > 0 && under.items[0].mark == markBack {
		if len(rows) != 2 {
			panic("a loop with branches")
		}
		item, _, out := f.follow(x+1, y, join)
		f.bend(join, out, wayLeft|wayDown) // down at the end, back, and up to join at the start
		f.bend(join, last, wayUp|wayLeft)
		f.bend(x, last, wayRight|wayUp)
		f.bend(x, y, wayDown|wayRight)
		return &track{kind: trackLoop, items: append([]*track{item}, under.items[1:]...)}, join + 1, out
	}
	t := &track{kind: trackAlt}
	first := y
	f.bend(x, y, wayLeft|wayDown) // down at the start, along, and up to join the first
	for _, row := range rows[1:] {
		f.bend(x, row, wayUp|wayRight)
	}
	for i, row := range rows[:len(rows)-1] {
		item, _, out := f.follow(x+1, row, join)
		if i == 0 {
			first = out
			f.bend(join, out, wayDown|wayRight)
		} else {
			f.bend(join, out, wayLeft|wayUp)
		}
		if f.at(join, out).ways&wayLeft == 0 {
			panic("a branch that doesn't join")
		}
		t.items = append(t.items, item)
	}
	t.items = append(t.items, under)
	f.bend(join, end, wayLeft|wayUp)
	return t, join + 1, first
}

// unread returns an error if there's something drawn that wasn't come to, but
// for the last column of a fork, or track that leads nowhere.
func (f *follower) unread() error {
	for y, row := range f.c.rows {
		for x, c := range row {
			if c.text != "" && !f.read[[2]int{x, y}] && c.text != "●" {
				return fmt.Errorf("nothing leads to %q at %d, %d", c.text, x, y)
			}
			if c.text != "" || c.over {
				continue
			}
			for _, side := range []struct {
				way, back byte
				x, y      int
			}{{wayRight, wayLeft, x + 1, y}, {wayDown, wayUp, x, y + 1}} {
				if c.ways&side.way == 0 {
					continue
				}
				if next := f.at(side.x, side.y); next.text == "" && next.ways&side.back == 0 {
					return fmt.Errorf("the track is broken after %d, %d", x, y)
				}
			}
		}
	}
	return nil
}

// checkPath checks that the picture's track goes where the canvas's does, and that
// it bends where a reader turns, and the way that they go: bends is from the follower.
// Each line of the SVG path has to cross from one character to the next, and each end
// of a bend has to touch a line, or another bend.
func checkPath(c *canvas, bends map[[2]int]byte) error {
	type point struct{ x, y int }
	type line struct{ from, to point }
	var lines []line
	got := map[[2]int]byte{} // the sides that track leaves each character by
	curves := map[[2]int]byte{}
	ends := map[point]int{}
	var at point
	for _, m := range pathMove.FindAllStringSubmatch(c.path(), -1) {
		n := make([]int, 4)
		for i := range n {
			n[i], _ = strconv.Atoi(m[i+2])
		}
		from := at
		switch m[1] {
		case "M":
			at = point{n[0], n[1]}
		case "H":
			at.x = n[0]
			lines = append(lines, line{from, at})
		case "V":
			at.y = n[0]
			lines = append(lines, line{from, at})
		case "Q":
			mid := [2]int{(n[0] - svgX(0)) / svgAcross, (n[1] - svgY(0)) / svgDown}
			if curves[mid] != 0 || svgX(mid[0]) != n[0] || svgY(mid[1]) != n[1] {
				return fmt.Errorf("a bend is round %d, %d", n[0], n[1])
			}
			at = point{n[2], n[3]}
			for _, end := range []point{from, at} {
				ends[end]++
				way := map[point]byte{{-1, 0}: wayLeft, {1, 0}: wayRight, {0, -1}: wayUp, {0, 1}: wayDown}[point{cmp.Compare(end.x, n[0]), cmp.Compare(end.y, n[1])}]
				curves[mid] |= way
			}
			got[mid] |= curves[mid]
			if curves[mid]&wayLeft != 0 { // a bend goes past the side of its character
				got[[2]int{mid[0] - 1, mid[1]}] |= wayRight
			} else {
				got[[2]int{mid[0] + 1, mid[1]}] |= wayLeft
			}
		}
	}
	for _, l := range lines {
		if l.from.x > l.to.x || l.from.y > l.to.y {
			return fmt.Errorf("a line goes back, from %v to %v", l.from, l.to)
		}
		for _, end := range []point{l.from, l.to} {
			if mid := [2]int{(end.x - svgX(0)) / svgAcross, (end.y - svgY(0)) / svgDown}; curves[mid] != 0 && svgX(mid[0]) == end.x && svgY(mid[1]) == end.y {
				return fmt.Errorf("a line ends in the corner that the bend at %v cuts off", mid)
			}
		}
		for y, row := range c.rows {
			for x := range row {
				if l.from.y == svgY(y) && l.to.y == svgY(y) && l.from.x <= svgX(x)+svgAcross/2 && l.to.x > svgX(x)+svgAcross/2 {
					got[[2]int{x, y}] |= wayRight
					got[[2]int{x + 1, y}] |= wayLeft
				}
				if l.from.x == svgX(x) && l.to.x == svgX(x) && l.from.y <= svgY(y)+svgDown/2 && l.to.y > svgY(y)+svgDown/2 {
					got[[2]int{x, y}] |= wayDown
					got[[2]int{x, y + 1}] |= wayUp
				}
			}
		}
	}
	for end, n := range ends {
		if n < 2 && !slices.ContainsFunc(lines, func(l line) bool {
			return l.from.x <= end.x && end.x <= l.to.x && l.from.y <= end.y && end.y <= l.to.y
		}) {
			return fmt.Errorf("a bend ends at %v, where there's no track", end)
		}
	}
	for y, row := range c.rows {
		for x, cell := range row {
			at := [2]int{x, y}
			if got[at] != cell.ways {
				return fmt.Errorf("the SVG's track at %d, %d leaves by %04b, and the text's by %04b", x, y, got[at], cell.ways)
			}
			if curves[at] != bends[at] {
				return fmt.Errorf("the SVG bends between %04b at %d, %d, and a reader goes between %04b", curves[at], x, y, bends[at])
			}
		}
	}
	return nil
}

var pathMove = regexp.MustCompile(`([MHVQ])(\d+)(?: (\d+))?(?: (\d+) (\d+))?`)

// checkMarks checks that the picture has each disc and arrow in the middle of the
// character where the canvas has it, and that an arrow points the way that the track
// is followed, with a repeat's the smaller.
func checkMarks(c *canvas) error {
	marks := svgMark.FindAllStringSubmatch(c.svg(""), -1)
	num := func(s string) int { n, _ := strconv.Atoi(s); return n }
	for _, t := range c.texts {
		if t.mark != markEnd && t.mark != markBack && t.mark != markOn {
			continue
		}
		if len(marks) == 0 {
			return fmt.Errorf("the SVG has no mark for the %s at %d, %d", t.s, t.x, t.y)
		}
		m := marks[0]
		marks = marks[1:]
		x, y, back := num(m[1]), num(m[2]), 0 // a disc's middle
		if m[3] != "" {
			back = num(m[5]) // from an arrow's tip to its other end: it points left if that's to the right
			x, y = num(m[3])+back/2, num(m[4])
		}
		right := map[drawnAs]bool{markEnd: back == 0, markBack: 0 < back && back < 8, markOn: back == -8}[t.mark]
		if !right || x < svgX(t.x)-1 || x > svgX(t.x)+1 || y != svgY(t.y) {
			return fmt.Errorf("the SVG's mark for the %s at %d, %d is %s", t.s, t.x, t.y, m[0])
		}
	}
	if len(marks) > 0 {
		return fmt.Errorf("the SVG has a mark too many: %s", marks[0][0])
	}
	return nil
}

var svgMark = regexp.MustCompile(`class="railroad-mark" (?:cx="(\d+)" cy="(\d+)"|d="M(\d+) (\d+)l(-?\d+) )`)

// checkSVG checks that the picture is XML, and that it has every text the drawing in characters has.
func checkSVG(c *canvas) error {
	if err := checkMarks(c); err != nil {
		return err
	}
	var got []string
	d := xml.NewDecoder(strings.NewReader(c.svg("a < b & c")))
	in := false
	text := ""
	for {
		tok, err := d.Token()
		if err == io.EOF {
			break
		}
		if err != nil {
			return fmt.Errorf("the SVG isn't XML: %w", err)
		}
		switch tok := tok.(type) {
		case xml.StartElement:
			in, text = tok.Name.Local == "text", ""
		case xml.CharData:
			text += string(tok)
		case xml.EndElement:
			if in {
				got = append(got, text)
			}
			in = false
		}
	}
	var want []string
	for _, t := range c.texts {
		if t.mark != markEnd && t.mark != markBack && t.mark != markOn {
			want = append(want, asTrack(&t).text)
		}
	}
	if !slices.Equal(got, want) {
		return fmt.Errorf("the SVG says %q, and the text %q", got, want)
	}
	return nil
}

func TestDiagramText(t *testing.T) {
	for _, c := range []struct {
		name, src string
		room      int
		want      string
	}{
		{"a loop with a separator", `token TOP { a+ % ',' b* }`, 80, `
TOP
●─┬─"a"───┬──┬─────────┬─●
  └─←─","─┘  └─┬─"b"─┬─┘
               └──←──┘
`},
		{"parts that EBNF can't say", `token TOP { <!after b> a | <?{ x($/) }> $<q>=b $<q> }`, 80, `
TOP
●─┬─┤ <!after 'b'> ├──"a"───────────┬─●
  └─┤ <?{ x($/) }> ├──"b"──┤ $<q> ├─┘
`},
		{"wide characters and accents", "token TOP { '時給' | 'e\u0301te\u0301' | 'x' }", 80, `
TOP
●─┬─"時給"─┬─●
  ├─"été"──┤
  └─"x"────┘
`},
		{"more than there's room for", `token TOP { 'aaaa' 'bbbb' 'cccc' 'dddd' }`, 30, `
TOP
●───"aaaa"──"bbbb"──"cccc"─→

  →─"dddd"───────────────────●
`},
		{"more than there's room for in a choice and in a repeat", `token TOP { a [ 'bbbb' 'cccc' 'dddd' | x+ ] [ 'eeee' 'ffff' 'gggg' ]+ }`, 30, `
TOP
●───"a"─→

  →─┬───"bbbb"──"cccc"─→
    │
    │ →─"dddd"───────────┬─→
    └─┬─"x"─┬────────────┘
      └──←──┘

  →─┬───"eeee"──"ffff"─→
    │
    │ →─"gggg"───────────┬───●
    └─────────←──────────┘
`},
		{"an adverb that stops before the rule does", `token TOP { [ :i a | b ] c [ :i d ]* }`, 80, `
TOP
●─┬─┤ :i ├──"a"──┤ :!i ├─┬──"c"──┬──────────────────────────┬─●
  └─┤ :i ├──"b"──┤ :!i ├─┘       └─┬─┤ :i ├──"d"──┤ :!i ├─┬─┘
                                   └──────────←───────────┘
`},
		{"nothing at all", `token TOP { '' }`, 80, `
TOP
●─┤ '' ├─●
`},
		{"a comment that takes two lines, and arguments", `token TOP($first, $second, $third) { a }; token b { <TOP(1, 2, 3)> }`, 20, `
TOP  ($first,
  $second, $third)
●─"a"─●

b
●───TOP─→

  →─┤ (1, 2, 3) ├───●
`},
	} {
		g, err := Compile("grammar G { "+c.src+" }", Assertion("x", func(*scalar.SV) bool { return true }))
		if err != nil {
			t.Errorf("%s: %v", c.name, err)
			continue
		}
		if got := g.DiagramText(DiagramWidth(c.room)); "\n"+got != c.want {
			t.Errorf("%s: got\n%s\nwant%s", c.name, got, c.want)
		}
	}
}

// What's in brackets in brackets takes time in proportion to how deep it goes,
// though a sequence that doesn't fit is laid out twice.
func TestDiagramDeep(t *testing.T) {
	const deep = 60
	g := MustCompile("grammar G { token TOP { " + strings.Repeat("[ a ", deep) + "b" + strings.Repeat(" c ]?", deep) + " } }")
	if _, err := checkDiagrams(g, 80, 0); err != nil {
		t.Error(err)
	}
}

// Each part of a grammar that EBNF can only say in a comment is in a box, as the
// grammar would write it, with nothing hidden in it.
func TestDiagramBoxes(t *testing.T) {
	none := NewWordList("none")
	nothing, err := NewPatternList("nothing")
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct{ src, want string }{
		{`token TOP { a ** 30 }`, "┤ ** 30 ├"},
		{`token TOP { a ** 2..90 % ',' }`, "┤ ** 2..90 % ',' ├"},
		{`token TOP { :i a :!i b }`, "┤ :i ├ ┤ :!i ├"},
		{`token TOP { \w & <[a..f]> }`, "┤ & <[a..f]> ├"},
		{`token TOP { ^ a $ <?before b> }`, "┤ ^ ├ ┤ $ ├ ┤ <?before 'b'> ├"},
		{`token TOP { '' }`, "┤ '' ├"},
		{`token TOP { <b(1)> }; token b($c) { c }`, "┤ (1) ├"},
		{`token TOP { a ** 0 }`, "┤ 'a' ** 0 ├"},
		{`token TOP { <.ws>+ % ',' }`, "┤ + % ',' ├"},
		{`token TOP { <[a] - [a]> }`, "┤ <[a] - [a]>, which matches nothing ├"},
		{`token TOP { (:i a) b }`, "┤ :i ├ ┤ :!i ├"},
		{`token TOP { :i a [ :!i b ] c }`, "┤ :i ├ ┤ :!i ├ ┤ :i ├"},
		{`token TOP { c [ :i a | b ] }`, "┤ :i ├ ┤ :i ├"},
		{"token TOP { <!before 'a\tb'> }", `┤ <!before "a\tb"> ├`},
		{`token TOP { c+ % [ :i x ] }`, "┤ :i ├ ┤ :!i ├"},
		{`token TOP { a <!before 'b  c'> }`, "┤ <!before 'b  c'> ├"},
		{`token TOP { (a) $0 }`, "┤ $0 ├"},
		{`token TOP { @none }`, "┤ @none has no phrases ├"},
		{`token TOP { <@nothing> }`, "┤ <@nothing> has no patterns ├"},
		{`token TOP { <x> }; proto token x {*}`, "┤ a proto with no variants ├"},
		{"token TOP { a & <[\x01]> }", `┤ & <[\x[1]]> ├`},
		{"token TOP { a & '\ufffd' }", "┤ & '\ufffd' ├"},
		{"token TOP { a & <[\u200b]> }", `┤ & <[\x[200B]]> ├`},
	} {
		g, err := Compile("grammar G { "+c.src+" }", none, nothing)
		if err != nil {
			t.Errorf("%s: %v", c.src, err)
			continue
		}
		var boxes []string
		for _, text := range g.diagram(nil).texts {
			if text.mark == markPart {
				boxes = append(boxes, text.s)
			}
		}
		if got := strings.Join(boxes, " "); got != c.want {
			t.Errorf("%s has the boxes\n%s\nand not\n%s", c.src, got, c.want)
		}
	}
}

// EBNF has brackets round what an adverb covers wherever more comes after it,
// since it would seem to cover that too.
func TestEBNFAdverbBrackets(t *testing.T) {
	for _, c := range []struct{ body, want string }{
		{`:i a b`, `/* :i */ "a" "b"`},
		{`x :i y`, `"x" /* :i */ "y"`},
		{`(:i a) b`, `( /* :i */ "a" ) "b"`},
		{`$<x>=[:i a] b`, `( /* :i */ "a" ) "b"`},
		{`[x [:i a]] y`, `( "x" /* :i */ "a" ) "y"`},
		{`[[:i a] | b]`, `( /* :i */ "a" ) | "b"`},
		{`[:i a | b]`, `/* :i */ "a" | /* :i */ "b"`},
		{`[:i a | b] | c`, `( /* :i */ "a" | /* :i */ "b" ) | "c"`},
		{`[x | [:i a | b]] | c`, `( "x" | /* :i */ "a" | /* :i */ "b" ) | "c"`},
		{`x [:i a | b]`, `"x" ( /* :i */ "a" | /* :i */ "b" )`},
		{`[:i a | b]+`, `( /* :i */ "a" | /* :i */ "b" )+`},
		{`[[:i a] | [:i b] | c]`, `( /* :i */ "a" ) | ( /* :i */ "b" ) | "c"`},
		{`[[x | [:i a]] | b]`, `( "x" | /* :i */ "a" ) | "b"`},
		{`[[:i a] | b :i c]`, `( /* :i */ "a" ) | "b" /* :i */ "c"`},
		{`[[a :i b] | [:i c]]`, `"a" /* :i */ "b" | /* :i */ "c"`},
		{`:i [[a | [:!i b]]]`, `/* :i */ ( "a" | /* :!i */ "b" )`},
		{`<?before [:i a] | b>`, `/* <?before [ :i 'a' ] | 'b'> */`},
		{`<?before [:i a] | [:i b] | c>`, `/* <?before [ :i 'a' ] | [ :i 'b' ] | 'c'> */`},
		{`<?before [a | [:i b]] | c>`, `/* <?before [ 'a' | :i 'b' ] | 'c'> */`},
		{`<?before [[:i a] | b] | c>`, `/* <?before [ :i 'a' ] | 'b' | 'c'> */`},
		{`<?before [:!r [a | [:i b]]] || [:!r c]>`, `/* <?before [ :!r 'a' | :i 'b' ] || :!r 'c'> */`},
		{`<?before :i c & [a | b]>`, `/* <?before :i 'c' & [ :i 'a' | 'b' ]> */`},
		{`<?before $<x>=[ (a) ]>`, `/* <?before $<x>=[ ( 'a' ) ]> */`},
		{`<?before $<x>=(a)>`, `/* <?before $<x>=( 'a' )> */`},
		{`<?before :i a | b>`, `/* <?before :i 'a' | :i 'b'> */`},
		{`<?before [:i a] & b>`, `/* <?before [ :i 'a' ] & 'b'> */`},
		{`<?before a & [b | c]>`, `/* <?before 'a' & [ 'b' | 'c' ]> */`},
		{`<?before a & b | c || d>`, `/* <?before 'a' & 'b' | 'c' || 'd'> */`},
		{`<?before [a || b] | c>`, `/* <?before [ 'a' || 'b' ] | 'c'> */`},
		{`c+ % [:i x]`, `"c" ( ( /* :i */ "x" ) "c" )*`},
		{`[:i a] & b`, `( /* :i */ "a" ) /* & 'b' */`},
	} {
		g := MustCompile("grammar G { token TOP { " + c.body + " } }")
		if got := g.ebnf(false).lines[0][1]; got != c.want {
			t.Errorf("%s is printed as\n%s\nand not\n%s", c.body, got, c.want)
		}
	}
}

// EBNF puts every text of a rule under the adverb that it's under in the
// grammar, whichever way a reader takes one to go on: to the end of its brackets,
// or only to the next |. The rules are random, as cases chosen by hand missed
// this three times.
func TestEBNFAdverbScope(t *testing.T) {
	r := rand.New(rand.NewSource(1))
	texts, rules, checked := 0, 0, 0
	var body func(depth int) string
	body = func(depth int) string {
		if depth == 0 {
			texts++
			return fmt.Sprintf("n%dq", texts)
		}
		a, b := body(depth-1), body(r.Intn(depth))
		return [...]string{a + " " + b, ":i " + a, ":!i " + a, a + " :i " + b, "[" + a + " | " + b + "]", "[" + a + " || " + b + "]",
			"[" + a + " & " + b + "]", "(" + a + ")", "[" + a + "]+", "[" + a + "]* % [" + b + "]", "[" + a + "] ~ [" + b + `] \d`,
			"<?before " + a + ">", "[" + a + "]"}[r.Intn(13)]
	}
	for range 5000 {
		texts = 0
		source := body(1 + r.Intn(5))
		g, err := Compile("grammar G { token TOP { " + source + " } }")
		if err != nil {
			continue // such as a ~ that needs brackets round what's before it
		}
		want := map[string]bool{}
		var walk func(Node, bool)
		walk = func(n Node, ci bool) {
			switch n := n.(type) {
			case lit:
				want[string(n.rs)] = ci
			case *mode:
				if n.ci != nil {
					ci = *n.ci
				}
			}
			for _, c := range children(n) {
				walk(c, ci)
			}
		}
		walk(g.lookup("TOP").body, false)
		rules++
		printed := g.ebnf(false).lines[0][1]
		for _, barEnds := range []bool{false, true} {
			got := adverbScopes(printed, barEnds)
			if len(got) != len(want) {
				t.Fatalf("%d texts, and not the %d of\n%s\nare in\n%s", len(got), len(want), source, printed)
			}
			checked += len(got)
			for text, ci := range got {
				if ci != want[text] {
					t.Fatalf("%s is under :i=%t in\n%s\nand :i=%t in\n%s", text, want[text], source, ci, printed)
				}
			}
		}
	}
	if rules < 4500 || checked < 20000 {
		t.Errorf("only %d rules and %d texts were checked", rules, checked)
	}
}

// A lookaround is printed in a comment as Raku would have it, so what's printed,
// read as a grammar, matches what the grammar does.
func TestEBNFCommentMeansTheSame(t *testing.T) {
	r := rand.New(rand.NewSource(1))
	var body func(depth int) string
	body = func(depth int) string {
		if depth == 0 || r.Intn(5) == 0 {
			return []string{"a", "b", "c", "ab"}[r.Intn(4)]
		}
		a, b := body(depth-1), body(depth-1)
		return [...]string{a + " " + b, "[" + a + " | " + b + "]", "[" + a + " || " + b + "]", "[" + a + " & " + b + "]",
			a + " & " + b, a + " | " + b, ":i " + a, ":!i " + a, "[" + a + "]", "[" + a + "]?"}[r.Intn(10)]
	}
	texts := []string{""}
	for _, a := range "aAbBcC" {
		texts = append(texts, string(a))
		for _, b := range "aAbBcC" {
			texts = append(texts, string(a)+string(b))
		}
	}
	rules, matched := 0, 0
	for range 5000 {
		source := "<?before " + body(1+r.Intn(4)) + ">"
		g, err := Compile("grammar G { token TOP { " + source + " .* } }")
		if err != nil {
			continue
		}
		rules++
		printed := rakuText(g.lookup("TOP").body.(seq)[0])
		same, err := Compile("grammar G { token TOP { " + printed + " .* } }")
		if err != nil {
			t.Fatalf("%s is printed as %s: %v", source, printed, err)
		}
		for _, text := range texts {
			a, b := g.Parse(text).Bool(), same.Parse(text).Bool()
			if a != b {
				t.Fatalf("on %q, %s gives %t, and as it's printed, %s, gives %t", text, source, a, printed, b)
			}
			if a {
				matched++
			}
		}
	}
	if rules < 4000 || matched < 20000 {
		t.Errorf("only %d of the 5,000 rules compile, and they match %d times", rules, matched)
	}
}

// adverbScopes gives each text such as n1q in EBNF, and whether it's under :i.
// Where barEnds, an adverb goes on only to the next |, but not in a comment,
// which has Raku's syntax, where it goes on past one.
func adverbScopes(ebnf string, barEnds bool) map[string]bool {
	scopes := map[string]bool{}
	var open []bool
	ci, comment := false, false
	for _, s := range regexp.MustCompile(`/\*|\*/|:!?i|n\d+q|[][()|]|<\?before|>`).FindAllString(ebnf, -1) {
		switch s {
		case "/*", "*/":
			comment = s == "/*"
		case ":i", ":!i":
			ci = s == ":i"
		case "[", "(", "<?before":
			open = append(open, ci)
		case "]", ")", ">":
			ci, open = open[len(open)-1], open[:len(open)-1]
		case "|":
			if barEnds && !comment {
				ci = len(open) > 0 && open[len(open)-1]
			}
		default:
			scopes[s] = ci
		}
	}
	return scopes
}

// Go code can give a rule or a list any name, and it's drawn as one that can be
// read.
func TestDiagramOddNames(t *testing.T) {
	for name, want := range map[string]string{
		"my list": "my-list", "(x": "x", "a|b": "a-b", "a)b": "a-b", "a*": "a", "/x": "x", "a\nb": "a-b",
		"jobs [UK": "jobs-UK", "2x": "_2x", "": "other", "*": "other", "don't": "don-t", "a.b_c-d": "a.b_c-d", "métier": "métier", "a-": "a", "a.": "a", "a--b": "a-b", "job_titles (UK)": "job-titles-UK", "क\u093f": "क",
	} {
		list := NewWordList(name).Add("one")
		g := New("G").Token("TOP", Seq(Words(list), Lit("R"), Call("rule "+name))).Token("rule "+name, Lit(strings.Repeat("long ", 20)))
		if _, err := checkDiagrams(g, 80, 0); err != nil {
			t.Errorf("%q: %v", name, err)
		}
		if got := g.DiagramText(); !strings.Contains(got, "●─"+want+"──\"R\"") {
			t.Errorf("a list named %q isn't %s in\n%s", name, want, got)
		}
	}
}

// What the documents promise of the width, the notes and the SVG's title.
func TestDiagramDefaults(t *testing.T) {
	g := MustCompile(`grammar G { token TOP { ` + strings.Repeat("abcd <?> ", 20) + ` } }`)
	widest := 0
	for line := range strings.Lines(g.DiagramText()) {
		widest = max(widest, columns(strings.TrimRight(line, "\n")))
	}
	if widest > 80 || widest < 65 {
		t.Errorf("a long rule is drawn %d characters across, and not nearly 80", widest)
	}
	if a, b := g.DiagramText(DiagramWidth(-1<<63)), g.DiagramText(DiagramWidth(0)); a != b {
		t.Error("a width below 0 isn't drawn as 0 is")
	}
	two := MustCompile(`grammar G { rule TOP($a = 'x  y') { b c } }`).DiagramText()
	if !strings.Contains(two, "spaces allowed") || !strings.Contains(two, "$a = 'x  y'") {
		t.Errorf("a note is missing from\n%s", two)
	}
	if svg := NewRole("R").Token("a", Lit("b")).DiagramSVG(); !strings.Contains(svg, "<title>role R</title>") {
		t.Errorf("a role's picture isn't called one:\n%s", svg)
	}
}

func TestColumns(t *testing.T) {
	for s, want := range map[string]int{"": 0, "abc": 3, "時給": 4, "e\u0301": 1, "\u0301": 1, "❤️": 2, "❤": 1, "👍": 2, "👍🏽": 2, "a🏽": 3, "£5": 2} {
		if got := columns(s); got != want {
			t.Errorf("%q takes %d columns, and not %d", s, got, want)
		}
	}
}

// A choice of a great many things is drawn in time that grows with their number,
// and not with its square, which took 11 seconds for this one where it takes 0.05.
func TestDiagramWideChoice(t *testing.T) {
	nodes := make([]Node, 50_000)
	for i := range nodes {
		nodes[i] = Lit(strconv.Itoa(i))
	}
	g := New("G").Token("TOP", Alt(nodes...))
	start := time.Now()
	if n := strings.Count(g.DiagramText(), "\n"); n != len(nodes)+1 {
		t.Errorf("%d lines", n)
	}
	if took := time.Since(start); took > 2*time.Second {
		t.Errorf("took %v", took)
	}
}

// A rule that a role calls and doesn't have is in a box, as it's all there is
// to say of it.
func TestDiagramMissingRule(t *testing.T) {
	if got := NewRole("R").Token("a", Call("b")).DiagramText(); !strings.Contains(got, "┤ not in the grammar: b ├") {
		t.Errorf("drawn as\n%s", got)
	}
}

// A rule keeps its own name, whatever another's becomes, and a pattern of a list
// shows where its adverb stops.
func TestEBNFNamesAndLists(t *testing.T) {
	g := New("G").Token("TOP", Seq(Call("my list"), Call("my-list"))).Token("my list", Lit("a")).Token("my-list", Lit("b"))
	if got := g.EBNF(); !strings.Contains(got, "::= my-list-2 my-list\n") {
		t.Errorf("a rule loses its name:\n%s", got)
	}
	if got, err := FromEBNF("H", New("G").Token("TOP", Call("a-")).Token("a-", Lit("x")).EBNF()); err != nil {
		t.Errorf("%v\n%s", err, got)
	}
	list, err := NewPatternList("pl", ":i a", "b")
	if err != nil {
		t.Fatal(err)
	}
	if got := MustCompile(`grammar G { token TOP { <@pl> } }`, list).EBNF(); !strings.Contains(got, `( /* :i */ "a" ) | "b"`) {
		t.Errorf("a list's :i has no end:\n%s", got)
	}
}
