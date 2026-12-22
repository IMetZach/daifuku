package ui

import (
	"sort"
	"strings"

	"github.com/IMetZach/daifuku"
)

const tableGap = 1

// Align is the horizontal placement of cell text in a column.
type Align int

const (
	// AlignLeft places text at the start of the column.
	AlignLeft Align = iota
	// AlignCenter centers text in the column.
	AlignCenter
	// AlignRight places text at the end of the column.
	AlignRight
)

// SelectionMode is how a Table treats row selection.
type SelectionMode int

const (
	// SelectNone keeps a cursor and ignores selection.
	SelectNone SelectionMode = iota
	// SelectRow keeps one selected row, following the cursor.
	SelectRow
	// SelectMulti lets Space, a click, a, and n change a set of rows.
	SelectMulti
)

// SortOrder is the current column sort.
type SortOrder int

const (
	// SortOff leaves rows in the order they were set.
	SortOff SortOrder = iota
	// SortAsc sorts the column ascending.
	SortAsc
	// SortDesc sorts the column descending.
	SortDesc
)

// Cell is one table value. Text is drawn. A zero Style uses the table
// Style, or the row style when the row is selected, zebra, or the cursor.
type Cell struct {
	Text  string
	Style daifuku.Style
}

// Column is one table column.
//
// Width is a Phase 1 Constraint: Fixed, Flex, Percent, Min, and Max.
// A zero Width is Flex(1). Align defaults to AlignLeft. Less, when set,
// compares two cells in this column; a nil Less compares Text.
type Column struct {
	Title string
	Width Constraint
	Align Align
	Less  func(a, b Cell) bool
}

// TableOptions configures a Table. A zero Style selects the widget
// default. Header draws a sticky title row. Zebra paints alternate body
// rows. Sortable lets a header click or the sort keys reorder rows.
// Scrollbars draws a track when content overflows.
type TableOptions struct {
	Columns        []Column
	Rows           [][]Cell
	Header         bool
	Zebra          bool
	Selection      SelectionMode
	Sortable       bool
	Scrollbars     bool
	Style          daifuku.Style
	HeaderStyle    daifuku.Style
	SelectedStyle  daifuku.Style
	ZebraStyle     daifuku.Style
	ScrollbarStyle daifuku.Style
}

// Table is a scrolling grid of cells on a plane the caller owns.
//
// Draw paints the sticky header and the visible body and never calls
// NewPlane. Offer moves the cursor, scrolls, sorts, and selects.
//
// Up, Down, j, and k move the cursor. Page Up, Page Down, Home, End, g,
// and G jump. Left, Right, h, l, and Shift-Left or Shift-Right pan.
// When Sortable is set, [ and ] move the focused column and s cycles
// that column through ascending, descending, and off. Space and Enter
// select in SelectRow and toggle in SelectMulti. a selects every row
// and n clears the selection in SelectMulti.
//
// A header click cycles that column's sort. A body click moves the
// cursor and selects. The wheel scrolls. Mouse events are ignored
// unless the screen was opened with WithMouse.
type Table struct {
	plane     *daifuku.Plane
	opts      TableOptions
	cols      []Column
	rows      [][]Cell
	order     []int
	cursor    int
	colFocus  int
	sortCol   int
	sortOrd   SortOrder
	selected  map[int]bool
	offX      int
	offY      int
	widths    []int
	contentW  int
	headerHit []Rect
	rowHit    []Rect
	rowIndex  []int
}

// NewTable builds a table on plane. The plane is not closed.
func NewTable(plane *daifuku.Plane, opts TableOptions) (*Table, error) {
	if plane == nil {
		return nil, ErrNilPlane
	}
	t := &Table{
		plane:    plane,
		opts:     opts,
		sortCol:  -1,
		selected: map[int]bool{},
	}
	t.opts.Style = defaultStyle(opts.Style, daifuku.Style{})
	t.opts.HeaderStyle = defaultStyle(opts.HeaderStyle, daifuku.Style{}.WithAttr(daifuku.Bold))
	t.opts.SelectedStyle = defaultStyle(opts.SelectedStyle, daifuku.Style{}.WithAttr(daifuku.Reverse))
	t.opts.ZebraStyle = defaultStyle(opts.ZebraStyle, daifuku.Style{}.WithAttr(daifuku.Dim))
	t.opts.ScrollbarStyle = defaultStyle(opts.ScrollbarStyle, daifuku.Style{}.WithAttr(daifuku.Dim))
	t.setColumns(opts.Columns)
	t.setRows(opts.Rows)
	t.rebuild()
	return t, nil
}

// Plane is the plane the table draws on.
func (t *Table) Plane() *daifuku.Plane {
	if t == nil {
		return nil
	}
	return t.plane
}

// SetColumns replaces the columns. Sort state is cleared when the
// sorted column is gone.
func (t *Table) SetColumns(cols []Column) {
	if t == nil {
		return
	}
	t.setColumns(cols)
	t.rebuild()
}

// SetRows replaces the body. The cursor and selection are clamped.
func (t *Table) SetRows(rows [][]Cell) {
	if t == nil {
		return
	}
	t.setRows(rows)
	t.rebuild()
}

// SetStringRows replaces the body with unstyled text cells.
func (t *Table) SetStringRows(rows [][]string) {
	if t == nil {
		return
	}
	out := make([][]Cell, len(rows))
	for i, row := range rows {
		out[i] = make([]Cell, len(row))
		for j, s := range row {
			out[i][j] = Cell{Text: s}
		}
	}
	t.SetRows(out)
}

// Columns returns a copy of the current columns.
func (t *Table) Columns() []Column {
	if t == nil {
		return nil
	}
	return append([]Column(nil), t.cols...)
}

// Rows returns a copy of the body in the order it was set.
func (t *Table) Rows() [][]Cell {
	if t == nil {
		return nil
	}
	return cloneTableRows(t.rows)
}

// Cursor is the focused display row, or 0 when the table is empty.
func (t *Table) Cursor() int {
	if t == nil {
		return 0
	}
	return t.cursor
}

// SetCursor moves the cursor to a display row and reveals it.
func (t *Table) SetCursor(i int) {
	if t == nil {
		return
	}
	t.moveTo(i)
}

// CursorRow is the original body index under the cursor, or -1 when empty.
func (t *Table) CursorRow() int {
	if t == nil || t.cursor < 0 || t.cursor >= len(t.order) {
		return -1
	}
	return t.order[t.cursor]
}

// SelectedRows returns the original body indexes that are selected,
// in display order.
func (t *Table) SelectedRows() []int {
	if t == nil || t.opts.Selection == SelectNone {
		return nil
	}
	var out []int
	for _, src := range t.order {
		if t.selected[src] {
			out = append(out, src)
		}
	}
	return out
}

// SortColumn is the column being sorted, or -1 when sort is off.
func (t *Table) SortColumn() int {
	if t == nil || t.sortOrd == SortOff {
		return -1
	}
	return t.sortCol
}

// SortOrder is the current sort direction.
func (t *Table) SortOrder() SortOrder {
	if t == nil {
		return SortOff
	}
	return t.sortOrd
}

// SetSort sorts by column. SortOff, or a column outside the table,
// restores the original row order. Sortable does not have to be set.
func (t *Table) SetSort(col int, ord SortOrder) {
	if t == nil {
		return
	}
	if ord == SortOff || col < 0 || col >= len(t.cols) {
		t.sortCol = -1
		t.sortOrd = SortOff
		t.rebuild()
		return
	}
	t.sortCol = col
	t.sortOrd = ord
	t.colFocus = col
	t.rebuild()
}

// Offset is the current scroll origin: x in cells, y in body rows.
func (t *Table) Offset() (x, y int) {
	if t == nil {
		return 0, 0
	}
	return t.offX, t.offY
}

// ScrollBy moves the origin by dx cells and dy rows, then clamps.
func (t *Table) ScrollBy(dx, dy int) {
	if t == nil {
		return
	}
	t.offX += dx
	t.offY += dy
	t.clampScroll()
}

// ScrollTo sets the origin, then clamps.
func (t *Table) ScrollTo(x, y int) {
	if t == nil {
		return
	}
	t.offX, t.offY = x, y
	t.clampScroll()
}

// Resize re-clamps the cursor and scroll origin to the current plane
// size. Call it after the plane is resized, then Draw.
func (t *Table) Resize() {
	if t == nil {
		return
	}
	t.clampCursor()
	t.revealCursor()
	t.clampScroll()
}

// Offer handles navigation, sorting, selection, and mouse input.
func (t *Table) Offer(ev daifuku.Event) bool {
	if t == nil {
		return false
	}
	if key, ok := keyOf(ev); ok {
		return t.offerKey(key)
	}
	me, ok := ev.(daifuku.MouseEvent)
	if !ok || !mouseEnabled(t.plane) {
		return false
	}
	return t.offerMouse(me)
}

func (t *Table) offerKey(k daifuku.Key) bool {
	body := t.bodyHeight()
	if body < 1 {
		body = 1
	}
	switch k.Code {
	case daifuku.KeyUp:
		t.move(-1)
		return true
	case daifuku.KeyDown:
		t.move(1)
		return true
	case daifuku.KeyPgUp:
		t.move(-body)
		return true
	case daifuku.KeyPgDown:
		t.move(body)
		return true
	case daifuku.KeyHome:
		t.moveTo(0)
		return true
	case daifuku.KeyEnd:
		t.moveTo(len(t.order) - 1)
		return true
	case daifuku.KeyLeft:
		t.ScrollBy(-1, 0)
		return true
	case daifuku.KeyRight:
		t.ScrollBy(1, 0)
		return true
	case daifuku.KeyEnter:
		return t.activate()
	case daifuku.KeyRune:
		if k.Mod&^daifuku.ModShift != 0 {
			return false
		}
		switch k.Rune {
		case 'k':
			t.move(-1)
			return true
		case 'j':
			t.move(1)
			return true
		case 'h':
			t.ScrollBy(-1, 0)
			return true
		case 'l':
			t.ScrollBy(1, 0)
			return true
		case 'g':
			t.moveTo(0)
			return true
		case 'G':
			t.moveTo(len(t.order) - 1)
			return true
		case ' ':
			return t.activate()
		case '[':
			return t.shiftCol(-1)
		case ']':
			return t.shiftCol(1)
		case 's':
			return t.cycleSort(t.colFocus)
		case 'a':
			return t.selectAll()
		case 'n':
			return t.selectNone()
		default:
			return false
		}
	default:
		return false
	}
}

func (t *Table) offerMouse(me daifuku.MouseEvent) bool {
	x, y, inside := local(t.plane, me.X, me.Y)
	if !inside {
		return false
	}
	if me.Action == daifuku.MouseWheel {
		switch me.Button {
		case daifuku.ButtonWheelUp:
			t.ScrollBy(0, -1)
			return true
		case daifuku.ButtonWheelDown:
			t.ScrollBy(0, 1)
			return true
		case daifuku.ButtonWheelLeft:
			t.ScrollBy(-1, 0)
			return true
		case daifuku.ButtonWheelRight:
			t.ScrollBy(1, 0)
			return true
		default:
			return false
		}
	}
	if me.Action != daifuku.MousePress || me.Button != daifuku.ButtonLeft {
		return false
	}
	for i, r := range t.headerHit {
		if inRect(r, x, y) {
			t.colFocus = i
			t.cycleSort(i)
			return true
		}
	}
	for i, r := range t.rowHit {
		if inRect(r, x, y) {
			if i < len(t.rowIndex) {
				t.moveTo(t.rowIndex[i])
				t.activate()
			}
			return true
		}
	}
	return true
}

// Draw paints the sticky header and the visible body. The plane is
// cleared first so a shrink leaves no ghost cells.
func (t *Table) Draw() {
	if t == nil || t.plane == nil {
		return
	}
	w, h := t.plane.Size()
	t.plane.Clear()
	fillPlane(t.plane, t.opts.Style)
	t.headerHit = t.headerHit[:0]
	t.rowHit = t.rowHit[:0]
	t.rowIndex = t.rowIndex[:0]
	if w < 1 || h < 1 {
		return
	}
	t.clampCursor()
	t.clampScroll()
	vw, vh := t.viewSize()
	headerH := t.headerHeight()
	if t.opts.Header && headerH > 0 && vh+headerH > 0 {
		t.drawHeader(vw)
	}
	bodyH := vh
	for i := 0; i < bodyH; i++ {
		disp := t.offY + i
		if disp >= len(t.order) {
			break
		}
		y := headerH + i
		t.drawBodyRow(y, vw, disp)
		t.rowHit = append(t.rowHit, Rect{X: 0, Y: y, W: vw, H: 1})
		t.rowIndex = append(t.rowIndex, disp)
	}
	if t.opts.Scrollbars {
		t.drawScrollbars(w, h, vw, vh)
	}
}

func (t *Table) setColumns(cols []Column) {
	t.cols = make([]Column, len(cols))
	for i, c := range cols {
		if c.Width == (Constraint{}) {
			c.Width = Flex(1)
		}
		t.cols[i] = c
	}
	if t.colFocus >= len(t.cols) {
		t.colFocus = 0
	}
	if t.sortCol >= len(t.cols) {
		t.sortCol = -1
		t.sortOrd = SortOff
	}
}

func (t *Table) setRows(rows [][]Cell) {
	t.rows = cloneTableRows(rows)
}

func (t *Table) rebuild() {
	n := len(t.rows)
	t.order = make([]int, n)
	for i := 0; i < n; i++ {
		t.order[i] = i
	}
	if t.sortOrd != SortOff && t.sortCol >= 0 && t.sortCol < len(t.cols) {
		col := t.cols[t.sortCol]
		desc := t.sortOrd == SortDesc
		sort.SliceStable(t.order, func(i, j int) bool {
			a := t.cell(t.order[i], t.sortCol)
			b := t.cell(t.order[j], t.sortCol)
			less := cellLess(col, a, b)
			if desc {
				return cellLess(col, b, a)
			}
			return less
		})
	}
	keep := map[int]bool{}
	for src := range t.selected {
		if src >= 0 && src < n {
			keep[src] = true
		}
	}
	t.selected = keep
	t.clampCursor()
	t.syncRowSelect()
	t.revealCursor()
	t.clampScroll()
}

func (t *Table) cell(row, col int) Cell {
	if row < 0 || row >= len(t.rows) {
		return Cell{}
	}
	r := t.rows[row]
	if col < 0 || col >= len(r) {
		return Cell{}
	}
	return r[col]
}

func cellLess(col Column, a, b Cell) bool {
	if col.Less != nil {
		return col.Less(a, b)
	}
	return a.Text < b.Text
}

func (t *Table) move(delta int) {
	t.moveTo(t.cursor + delta)
}

func (t *Table) moveTo(i int) {
	if len(t.order) == 0 {
		t.cursor = 0
		t.offY = 0
		return
	}
	t.cursor = clamp(i, 0, len(t.order)-1)
	t.syncRowSelect()
	t.revealCursor()
}

func (t *Table) clampCursor() {
	if len(t.order) == 0 {
		t.cursor = 0
		return
	}
	t.cursor = clamp(t.cursor, 0, len(t.order)-1)
}

func (t *Table) revealCursor() {
	t.offY = reveal(t.cursor, t.offY, t.bodyHeight(), len(t.order))
}

func (t *Table) activate() bool {
	switch t.opts.Selection {
	case SelectRow:
		t.syncRowSelect()
		return true
	case SelectMulti:
		src := t.CursorRow()
		if src < 0 {
			return true
		}
		if t.selected[src] {
			delete(t.selected, src)
		} else {
			t.selected[src] = true
		}
		return true
	default:
		return false
	}
}

func (t *Table) syncRowSelect() {
	if t.opts.Selection != SelectRow {
		return
	}
	t.selected = map[int]bool{}
	if src := t.CursorRow(); src >= 0 {
		t.selected[src] = true
	}
}

func (t *Table) selectAll() bool {
	if t.opts.Selection != SelectMulti {
		return false
	}
	t.selected = map[int]bool{}
	for _, src := range t.order {
		t.selected[src] = true
	}
	return true
}

func (t *Table) selectNone() bool {
	if t.opts.Selection != SelectMulti {
		return false
	}
	t.selected = map[int]bool{}
	return true
}

func (t *Table) shiftCol(delta int) bool {
	if !t.opts.Sortable || len(t.cols) == 0 {
		return false
	}
	t.colFocus = clamp(t.colFocus+delta, 0, len(t.cols)-1)
	return true
}

func (t *Table) cycleSort(col int) bool {
	if !t.opts.Sortable || col < 0 || col >= len(t.cols) {
		return false
	}
	t.colFocus = col
	switch {
	case t.sortCol != col || t.sortOrd == SortOff:
		t.SetSort(col, SortAsc)
	case t.sortOrd == SortAsc:
		t.SetSort(col, SortDesc)
	default:
		t.SetSort(col, SortOff)
	}
	return true
}

func (t *Table) headerHeight() int {
	if t.opts.Header {
		return 1
	}
	return 0
}

func (t *Table) bodyHeight() int {
	_, vh := t.viewSize()
	if vh < 1 {
		return 1
	}
	return vh
}

func (t *Table) viewSize() (int, int) {
	if t.plane == nil {
		return 0, 0
	}
	w, h := t.plane.Size()
	if w < 0 {
		w = 0
	}
	if h < 0 {
		h = 0
	}
	headerH := t.headerHeight()
	bodyH := h - headerH
	if bodyH < 0 {
		bodyH = 0
	}
	t.measure(w)
	if !t.opts.Scrollbars {
		return w, bodyH
	}
	needV := len(t.order) > bodyH
	needH := t.contentW > w
	vw, vh := w, bodyH
	if needV && vw > 0 {
		vw--
	}
	if needH && h > 0 {
		vh = bodyH - 1
		if vh < 0 {
			vh = 0
		}
	}
	t.measure(vw)
	needV = len(t.order) > vh
	needH = t.contentW > vw
	vw, vh = w, bodyH
	if needV && vw > 0 {
		vw--
	}
	if needH && h > 0 {
		vh = bodyH - 1
		if vh < 0 {
			vh = 0
		}
	}
	t.measure(vw)
	return vw, vh
}

func (t *Table) measure(vw int) {
	t.widths = t.columnWidths(vw)
	t.contentW = 0
	for i, w := range t.widths {
		t.contentW += w
		if i < len(t.widths)-1 {
			t.contentW += tableGap
		}
	}
}

func (t *Table) columnWidths(vw int) []int {
	n := len(t.cols)
	if n == 0 {
		return nil
	}
	cs := make([]Constraint, n)
	natural := 0
	for i, c := range t.cols {
		cs[i] = c.Width
		if cs[i] == (Constraint{}) {
			cs[i] = Flex(1)
		}
		natural += columnNatural(cs[i])
	}
	if n > 1 {
		natural += tableGap * (n - 1)
	}
	size := vw
	if size < natural {
		size = natural
	}
	if size < 1 {
		size = 1
	}
	rects := Split(Rect{W: size, H: 1}, Horizontal, cs, tableGap)
	out := make([]int, n)
	for i, r := range rects {
		out[i] = r.W
	}
	return out
}

func columnNatural(c Constraint) int {
	min, max := 0, 1<<20
	if c.hasMin {
		min = c.min
	}
	if c.hasMax {
		max = c.max
	}
	n := min
	switch c.kind {
	case kindFixed:
		n = c.n
	case kindFlex:
		if n < 1 {
			n = 1
		}
	}
	if n < min {
		n = min
	}
	if n > max {
		n = max
	}
	if n < 0 {
		n = 0
	}
	return n
}

func (t *Table) clampScroll() {
	vw, vh := t.viewSize()
	maxX := t.contentW - vw
	if maxX < 0 {
		maxX = 0
	}
	maxY := len(t.order) - vh
	if maxY < 0 {
		maxY = 0
	}
	t.offX = clamp(t.offX, 0, maxX)
	t.offY = clamp(t.offY, 0, maxY)
}

func (t *Table) width(s string) int {
	if t.plane != nil && t.plane.Screen() != nil {
		return t.plane.Screen().StringWidth(s)
	}
	return daifuku.StringWidth(s)
}

func (t *Table) drawHeader(vw int) {
	fillRect(t.plane, 0, 0, vw, 1, t.opts.HeaderStyle)
	x := 0
	for i, col := range t.cols {
		cw := 0
		if i < len(t.widths) {
			cw = t.widths[i]
		}
		title := col.Title
		if t.sortOrd != SortOff && t.sortCol == i {
			if t.sortOrd == SortAsc {
				title += " ▲"
			} else {
				title += " ▼"
			}
		}
		st := t.opts.HeaderStyle
		if t.opts.Sortable && i == t.colFocus {
			st = st.WithAttr(st.Attr | daifuku.Underline)
		}
		t.paintText(x-t.offX, 0, cw, vw, title, st, col.Align)
		hx := x - t.offX
		hw := cw
		if hx < 0 {
			hw += hx
			hx = 0
		}
		if hx+hw > vw {
			hw = vw - hx
		}
		if hw > 0 {
			t.headerHit = append(t.headerHit, Rect{X: hx, Y: 0, W: hw, H: 1})
		} else {
			t.headerHit = append(t.headerHit, Rect{})
		}
		x += cw + tableGap
	}
}

func (t *Table) drawBodyRow(y, vw, disp int) {
	src := t.order[disp]
	st := t.rowStyle(disp, src)
	fillRect(t.plane, 0, y, vw, 1, st)
	x := 0
	for i := range t.cols {
		cw := 0
		if i < len(t.widths) {
			cw = t.widths[i]
		}
		cell := t.cell(src, i)
		cst := st
		if cell.Style != (daifuku.Style{}) && disp != t.cursor && !t.selected[src] {
			cst = cell.Style
		}
		align := AlignLeft
		if i < len(t.cols) {
			align = t.cols[i].Align
		}
		t.paintText(x-t.offX, y, cw, vw, cell.Text, cst, align)
		x += cw + tableGap
	}
}

func (t *Table) rowStyle(disp, src int) daifuku.Style {
	if disp == t.cursor || t.selected[src] {
		return t.opts.SelectedStyle
	}
	if t.opts.Zebra && disp%2 == 1 {
		return t.opts.ZebraStyle
	}
	return t.opts.Style
}

func (t *Table) paintText(x, y, colW, vw int, text string, st daifuku.Style, align Align) {
	if colW < 1 || y < 0 {
		return
	}
	label := alignText(text, colW, align, t.width)
	col := 0
	for label != "" && col < colW {
		g, rest, gw := nextGlyph(label, t.width)
		if gw < 1 {
			label = rest
			continue
		}
		px := x + col
		if px >= 0 && px+gw <= vw && px < vw {
			put(t.plane, px, y, g, st)
		}
		col += gw
		label = rest
	}
}

func (t *Table) drawScrollbars(w, h, vw, vh int) {
	st := t.opts.ScrollbarStyle
	headerH := t.headerHeight()
	if w > vw && h > 0 {
		trackH := h
		if h > vh+headerH {
			trackH = vh + headerH
		}
		thumbH, thumbY := thumb(trackH, len(t.order)+headerH, vh+headerH, t.offY)
		for y := 0; y < trackH; y++ {
			ch := '│'
			if y >= thumbY && y < thumbY+thumbH {
				ch = '█'
			}
			t.plane.SetCell(w-1, y, ch, st)
		}
	}
	if h > vh+headerH && w > 0 {
		trackW := w
		if w > vw {
			trackW = vw
		}
		thumbW, thumbX := thumb(trackW, t.contentW, vw, t.offX)
		for x := 0; x < trackW; x++ {
			ch := '─'
			if x >= thumbX && x < thumbX+thumbW {
				ch = '█'
			}
			t.plane.SetCell(x, h-1, ch, st)
		}
	}
}

func alignText(s string, cols int, align Align, width func(string) int) string {
	s = clipWidth(s, cols, width)
	w := width(s)
	if w >= cols {
		return s
	}
	pad := cols - w
	switch align {
	case AlignRight:
		return strings.Repeat(" ", pad) + s
	case AlignCenter:
		left := pad / 2
		return strings.Repeat(" ", left) + s + strings.Repeat(" ", pad-left)
	default:
		return s + strings.Repeat(" ", pad)
	}
}

func clipWidth(s string, cols int, width func(string) int) string {
	if cols <= 0 || s == "" {
		return ""
	}
	if width(s) <= cols {
		return s
	}
	var b strings.Builder
	n := 0
	rest := s
	for rest != "" {
		g, next, gw := nextGlyph(rest, width)
		if gw < 1 {
			if n > 0 {
				b.WriteString(g)
			}
			rest = next
			continue
		}
		if n+gw > cols {
			break
		}
		b.WriteString(g)
		n += gw
		rest = next
	}
	return b.String()
}

func cloneTableRows(rows [][]Cell) [][]Cell {
	out := make([][]Cell, len(rows))
	for i, row := range rows {
		out[i] = append([]Cell(nil), row...)
	}
	return out
}
