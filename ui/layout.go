package ui

import "github.com/IMetZach/daifuku"

// Direction is the axis Split divides.
type Direction int

const (
	// Horizontal splits left to right.
	Horizontal Direction = iota
	// Vertical splits top to bottom.
	Vertical
)

type constraintKind int

const (
	kindFixed constraintKind = iota
	kindPercent
	kindFlex
)

// Constraint is one Split or Grid track. Build it with Fixed, Percent, or
// Flex, then optionally clamp with Min and Max.
type Constraint struct {
	kind   constraintKind
	n      int
	min    int
	max    int
	hasMin bool
	hasMax bool
}

// Fixed takes n cells. A negative n is treated as 0.
func Fixed(n int) Constraint {
	if n < 0 {
		n = 0
	}
	return Constraint{kind: kindFixed, n: n}
}

// Percent takes p percent of the space left after gaps. p is clamped to 0–100.
func Percent(p int) Constraint {
	if p < 0 {
		p = 0
	}
	if p > 100 {
		p = 100
	}
	return Constraint{kind: kindPercent, n: p}
}

// Flex shares leftover space in proportion to weight. A weight below 1 is
// treated as 1.
func Flex(weight int) Constraint {
	if weight < 1 {
		weight = 1
	}
	return Constraint{kind: kindFlex, n: weight}
}

// Min clamps the track to at least n cells when the area can spare them.
func (c Constraint) Min(n int) Constraint {
	if n < 0 {
		n = 0
	}
	c.min = n
	c.hasMin = true
	if c.hasMax && c.max < c.min {
		c.max = c.min
	}
	return c
}

// Max clamps the track to at most n cells.
func (c Constraint) Max(n int) Constraint {
	if n < 0 {
		n = 0
	}
	c.max = n
	c.hasMax = true
	if c.hasMin && c.max < c.min {
		c.min = c.max
	}
	return c
}

// Split divides area into one rectangle per constraint.
//
// Horizontal lays tracks left to right. Vertical lays them top to bottom.
// gap is the empty cells between neighbors; a negative gap is 0. Split
// never allocates a plane. Tracks stay inside area: leftover cells from
// integer division go to flex tracks, then to percent tracks that were
// meant to fill the area, and sizes never run past the far edge.
func Split(area Rect, dir Direction, constraints []Constraint, gap int) []Rect {
	n := len(constraints)
	out := make([]Rect, n)
	if n == 0 {
		return out
	}
	if gap < 0 {
		gap = 0
	}
	size := area.W
	if dir == Vertical {
		size = area.H
	}
	if size < 0 {
		size = 0
	}
	var inner int
	gap, inner = fitGap(size, n, gap)
	sizes := distribute(inner, constraints)
	pos := area.X
	if dir == Vertical {
		pos = area.Y
	}
	for i, sz := range sizes {
		if dir == Vertical {
			out[i] = Rect{X: area.X, Y: pos, W: area.W, H: sz}
			if area.W < 0 {
				out[i].W = 0
			}
		} else {
			out[i] = Rect{X: pos, Y: area.Y, W: sz, H: area.H}
			if area.H < 0 {
				out[i].H = 0
			}
		}
		pos += sz
		if i < n-1 {
			pos += gap
		}
	}
	return out
}

func fitGap(size, n, gap int) (int, int) {
	if n <= 1 || size <= 0 {
		return 0, max(size, 0)
	}
	need := gap * (n - 1)
	if need <= size {
		return gap, size - need
	}
	// Gaps do not fit. Shrink the gap so tracks can still share what remains.
	gap = size / (n - 1)
	return gap, size - gap*(n-1)
}

func distribute(size int, cs []Constraint) []int {
	n := len(cs)
	sizes := make([]int, n)
	if n == 0 || size <= 0 {
		return sizes
	}
	mins := make([]int, n)
	maxs := make([]int, n)
	for i, c := range cs {
		mins[i], maxs[i] = trackBounds(c, size)
	}
	capMins(mins, maxs, size)

	flex := make([]int, 0, n)
	used := 0
	for i, c := range cs {
		if c.kind == kindFlex {
			flex = append(flex, i)
			continue
		}
		switch c.kind {
		case kindPercent:
			sizes[i] = size * c.n / 100
		default:
			sizes[i] = c.n
		}
		sizes[i] = clamp(sizes[i], mins[i], maxs[i])
		used += sizes[i]
	}

	if used > size {
		used -= shrink(sizes, mins, used-size, nonFlex(cs))
	}
	remain := size - used
	if remain < 0 {
		remain = 0
	}

	if len(flex) > 0 {
		remain = assignFlex(sizes, cs, flex, mins, maxs, remain)
	}
	if remain > 0 && shouldFill(cs) {
		remain -= grow(sizes, maxs, remain, fillOrder(cs, flex))
	}
	// Final overflow guard: never let tracks run past the inner size.
	total := 0
	for _, s := range sizes {
		total += s
	}
	if total > size {
		shrink(sizes, zeroMins(n), total-size, reverseIndex(n))
	}
	return sizes
}

func trackBounds(c Constraint, size int) (min, max int) {
	min = 0
	max = size
	if c.hasMin {
		min = c.min
	}
	if c.hasMax {
		max = c.max
	}
	if min > size {
		min = size
	}
	if max > size {
		max = size
	}
	if max < min {
		max = min
	}
	return min, max
}

func capMins(mins, maxs []int, size int) {
	sum := 0
	for _, m := range mins {
		sum += m
	}
	if sum <= size {
		return
	}
	over := sum - size
	for i := len(mins) - 1; i >= 0 && over > 0; i-- {
		take := mins[i]
		if take > over {
			take = over
		}
		mins[i] -= take
		over -= take
		if maxs[i] < mins[i] {
			maxs[i] = mins[i]
		}
	}
}

func assignFlex(sizes []int, cs []Constraint, flex, mins, maxs []int, remain int) int {
	need := 0
	for _, i := range flex {
		sizes[i] = mins[i]
		need += mins[i]
	}
	if need > remain {
		shrink(sizes, zeroMins(len(sizes)), need-remain, reverseCopy(flex))
		for _, i := range flex {
			remain -= sizes[i]
		}
		if remain < 0 {
			return 0
		}
		return remain
	}
	remain -= need
	weights := make([]int, len(flex))
	totalW := 0
	for j, i := range flex {
		w := cs[i].n
		if w < 1 {
			w = 1
		}
		weights[j] = w
		totalW += w
	}
	if totalW < 1 {
		totalW = len(flex)
	}
	given := 0
	type frac struct {
		j, rem int
	}
	order := make([]frac, len(flex))
	for j, i := range flex {
		share := 0
		if totalW > 0 {
			share = remain * weights[j] / totalW
		}
		room := maxs[i] - sizes[i]
		if share > room {
			share = room
		}
		if share < 0 {
			share = 0
		}
		sizes[i] += share
		given += share
		order[j] = frac{j: j, rem: 0}
		if totalW > 0 {
			order[j].rem = (remain * weights[j]) % totalW
		}
	}
	left := remain - given
	// Largest remainder, then earlier tracks, so leftover cells are stable.
	for a := 0; a < len(order); a++ {
		for b := a + 1; b < len(order); b++ {
			if order[b].rem > order[a].rem || (order[b].rem == order[a].rem && order[b].j < order[a].j) {
				order[a], order[b] = order[b], order[a]
			}
		}
	}
	for left > 0 {
		progress := false
		for _, f := range order {
			if left == 0 {
				break
			}
			i := flex[f.j]
			if sizes[i] < maxs[i] {
				sizes[i]++
				left--
				progress = true
			}
		}
		if !progress {
			break
		}
	}
	return left
}

func shouldFill(cs []Constraint) bool {
	pct := 0
	flex := false
	for _, c := range cs {
		if c.kind == kindFlex {
			flex = true
		}
		if c.kind == kindPercent {
			pct += c.n
		}
	}
	return flex || pct >= 100
}

func fillOrder(cs []Constraint, flex []int) []int {
	if len(flex) > 0 {
		return reverseCopy(flex)
	}
	var pct []int
	for i, c := range cs {
		if c.kind == kindPercent {
			pct = append(pct, i)
		}
	}
	return reverseCopy(pct)
}

func grow(sizes, maxs []int, remain int, order []int) int {
	given := 0
	for remain > 0 {
		progress := false
		for _, i := range order {
			if remain == 0 {
				break
			}
			if sizes[i] < maxs[i] {
				sizes[i]++
				remain--
				given++
				progress = true
			}
		}
		if !progress {
			break
		}
	}
	return given
}

func shrink(sizes, mins []int, overflow int, order []int) int {
	took := 0
	for overflow > 0 {
		progress := false
		for _, i := range order {
			if overflow == 0 {
				break
			}
			if sizes[i] > mins[i] {
				sizes[i]--
				overflow--
				took++
				progress = true
			}
		}
		if !progress {
			break
		}
	}
	return took
}

func nonFlex(cs []Constraint) []int {
	var out []int
	for i := len(cs) - 1; i >= 0; i-- {
		if cs[i].kind != kindFlex {
			out = append(out, i)
		}
	}
	return out
}

func reverseIndex(n int) []int {
	out := make([]int, n)
	for i := 0; i < n; i++ {
		out[i] = n - 1 - i
	}
	return out
}

func reverseCopy(in []int) []int {
	out := make([]int, len(in))
	for i := range in {
		out[i] = in[len(in)-1-i]
	}
	return out
}

func zeroMins(n int) []int {
	return make([]int, n)
}

// GridChild is one occupant of a Grid. RowSpan and ColSpan of 0 mean 1.
// Nested, when set, is placed inside the spanned rectangle.
type GridChild struct {
	Row, Col int
	RowSpan  int
	ColSpan  int
	Nested   *Grid
}

// Grid divides an area into rows and columns.
//
// Gap is used on an axis whose RowGap or ColGap is 0. Cells returns the
// track rectangles. Place returns one rectangle per child, or every cell
// in row-major order when Children is empty. Nested grids recurse.
// Grid never allocates a plane.
type Grid struct {
	Rows     []Constraint
	Cols     []Constraint
	Gap      int
	RowGap   int
	ColGap   int
	Children []GridChild
}

func (g Grid) rowGap() int {
	if g.RowGap != 0 {
		return g.RowGap
	}
	return g.Gap
}

func (g Grid) colGap() int {
	if g.ColGap != 0 {
		return g.ColGap
	}
	return g.Gap
}

func tracksOrFill(cs []Constraint) []Constraint {
	if len(cs) == 0 {
		return []Constraint{Flex(1)}
	}
	return cs
}

// Cells returns the rectangle of every row and column intersection.
func (g Grid) Cells(area Rect) [][]Rect {
	rows := Split(area, Vertical, tracksOrFill(g.Rows), g.rowGap())
	cols := Split(area, Horizontal, tracksOrFill(g.Cols), g.colGap())
	out := make([][]Rect, len(rows))
	for r, row := range rows {
		out[r] = make([]Rect, len(cols))
		for c, col := range cols {
			out[r][c] = Rect{X: col.X, Y: row.Y, W: col.W, H: row.H}
		}
	}
	return out
}

// Place returns the rectangle for each child. When Children is empty it
// returns every cell in row-major order. A nested child still occupies
// one slot; NestedRects reports the inner rectangles of that child.
func (g Grid) Place(area Rect) []Rect {
	cells := g.Cells(area)
	if len(g.Children) == 0 {
		var out []Rect
		for _, row := range cells {
			out = append(out, row...)
		}
		return out
	}
	out := make([]Rect, len(g.Children))
	for i, ch := range g.Children {
		out[i] = spanRect(cells, ch)
	}
	return out
}

// NestedRects is the inner placement of Children[i] when that child has a
// Nested grid. Other children return nil.
func (g Grid) NestedRects(area Rect, i int) []Rect {
	if i < 0 || i >= len(g.Children) || g.Children[i].Nested == nil {
		return nil
	}
	inner := spanRect(g.Cells(area), g.Children[i])
	return g.Children[i].Nested.Place(inner)
}

func spanRect(cells [][]Rect, ch GridChild) Rect {
	if len(cells) == 0 || len(cells[0]) == 0 {
		return Rect{}
	}
	rs, cs := ch.RowSpan, ch.ColSpan
	if rs < 1 {
		rs = 1
	}
	if cs < 1 {
		cs = 1
	}
	r0 := clamp(ch.Row, 0, len(cells)-1)
	c0 := clamp(ch.Col, 0, len(cells[0])-1)
	r1 := clamp(r0+rs-1, 0, len(cells)-1)
	c1 := clamp(c0+cs-1, 0, len(cells[0])-1)
	a := cells[r0][c0]
	b := cells[r1][c1]
	x2 := b.X + b.W
	y2 := b.Y + b.H
	w := x2 - a.X
	h := y2 - a.Y
	if w < 0 {
		w = 0
	}
	if h < 0 {
		h = 0
	}
	return Rect{X: a.X, Y: a.Y, W: w, H: h}
}

// Layout holds child planes created once on a parent. Sync moves and
// resizes those planes in place. It never creates or closes a plane.
type Layout struct {
	parent *daifuku.Plane
	planes []*daifuku.Plane
}

// NewLayout creates n child planes on parent. n below 1 creates none.
// The parent is not closed.
func NewLayout(parent *daifuku.Plane, n int) (*Layout, error) {
	if parent == nil {
		return nil, ErrNilPlane
	}
	if n < 0 {
		n = 0
	}
	l := &Layout{parent: parent, planes: make([]*daifuku.Plane, n)}
	for i := 0; i < n; i++ {
		p := parent.NewPlane(0, 0, 1, 1)
		if p == nil {
			l.Close()
			return nil, ErrNilPlane
		}
		l.planes[i] = p
	}
	return l, nil
}

// Planes is the child plane slice. The pointers stay the same across Sync.
func (l *Layout) Planes() []*daifuku.Plane {
	if l == nil {
		return nil
	}
	return l.planes
}

// Parent is the plane the children were created on.
func (l *Layout) Parent() *daifuku.Plane {
	if l == nil {
		return nil
	}
	return l.parent
}

// Sync moves and resizes existing children to rects. Extra planes or
// extra rects are ignored. An empty rectangle hides that plane by
// clipping it outside the parent instead of closing it.
func (l *Layout) Sync(rects []Rect) {
	if l == nil {
		return
	}
	SyncPlanes(l.planes, rects)
}

// Close closes the child planes this layout created.
func (l *Layout) Close() {
	if l == nil {
		return
	}
	for _, p := range l.planes {
		if p != nil {
			p.Close()
		}
	}
	l.planes = nil
}

// SyncPlanes moves and resizes planes to match rects. It does not create
// or close planes. A rectangle with W or H below 1 is hidden by moving
// the plane outside its parent so a later grow can reuse the same plane.
func SyncPlanes(planes []*daifuku.Plane, rects []Rect) {
	n := len(planes)
	if len(rects) < n {
		n = len(rects)
	}
	for i := 0; i < n; i++ {
		p := planes[i]
		if p == nil {
			continue
		}
		r := rects[i]
		if r.W < 1 || r.H < 1 {
			hidePlane(p)
			continue
		}
		p.Move(r.X, r.Y)
		p.Resize(r.W, r.H)
	}
}

func hidePlane(p *daifuku.Plane) {
	parent := p.Parent()
	x, y := 0, 0
	if parent != nil {
		x, y = parent.Size()
	} else {
		x, y = p.Size()
	}
	p.Move(x, y)
	p.Resize(1, 1)
}
