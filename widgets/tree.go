package widgets

import (
	"strings"

	"github.com/IMetZach/daifuku"
)

// TreeNode is one row of a Tree. Children are shown only while the node
// is expanded, unless a search is revealing a match underneath. The tree
// keeps these pointers; it does not copy the nodes.
type TreeNode struct {
	Text     string
	Data     any
	Children []*TreeNode
	expanded bool
}

// Expand shows the node's children on the next Draw.
func (n *TreeNode) Expand() {
	if n != nil {
		n.expanded = true
	}
}

// Collapse hides the node's children on the next Draw.
func (n *TreeNode) Collapse() {
	if n != nil {
		n.expanded = false
	}
}

// Toggle flips Expand and Collapse.
func (n *TreeNode) Toggle() {
	if n != nil {
		n.expanded = !n.expanded
	}
}

// Expanded reports whether children are shown outside of a search.
func (n *TreeNode) Expanded() bool {
	return n != nil && n.expanded
}

// TreeOptions configures a Tree. Indent is the number of columns per
// level; zero means 2. A zero Style selects the widget default.
type TreeOptions struct {
	Roots  []*TreeNode
	Indent int
	Body   daifuku.Style
	Focus  daifuku.Style
	Guide  daifuku.Style
}

// Tree is a collapsible outline with search.
//
// Up and Down move the highlight. Right expands a branch or steps into
// it. Left collapses a branch or steps out to the parent. Enter and Space
// toggle the highlight. Home, End, Page Up, and Page Down scroll. Slash
// starts a search; Esc clears it. n and N jump between matches while a
// query is active and search entry is closed. A click selects a row, and
// a click on the disclosure glyph toggles it, when mouse tracking is on.
type Tree struct {
	plane     *daifuku.Plane
	opts      TreeOptions
	roots     []*TreeNode
	focus     *TreeNode
	top       int
	query     string
	searching bool
	drawn     []treeRow
}

type treeRow struct {
	node  *TreeNode
	depth int
	y     int
}

// NewTree builds a tree on plane. A tree with no roots returns ErrEmpty.
// The first root takes focus. Roots start collapsed.
func NewTree(plane *daifuku.Plane, opts TreeOptions) (*Tree, error) {
	if plane == nil {
		return nil, ErrNilPlane
	}
	var roots []*TreeNode
	for _, n := range opts.Roots {
		if n != nil {
			roots = append(roots, n)
		}
	}
	if len(roots) == 0 {
		return nil, ErrEmpty
	}
	tr := &Tree{plane: plane, opts: opts, roots: roots, focus: roots[0]}
	if tr.opts.Indent < 1 {
		tr.opts.Indent = 2
	}
	tr.opts.Body = defaultStyle(opts.Body, daifuku.Style{})
	tr.opts.Focus = defaultStyle(opts.Focus, daifuku.Style{}.WithAttr(daifuku.Reverse))
	tr.opts.Guide = defaultStyle(opts.Guide, daifuku.Style{}.WithFG(daifuku.Indexed(daifuku.Cyan)))
	return tr, nil
}

// Plane is the plane the tree draws on.
func (t *Tree) Plane() *daifuku.Plane {
	if t == nil {
		return nil
	}
	return t.plane
}

// Close drops hit-test geometry. The caller's plane and nodes stay.
func (t *Tree) Close() {
	if t == nil {
		return
	}
	t.drawn = nil
}

// Focused is the highlighted node.
func (t *Tree) Focused() *TreeNode {
	if t == nil {
		return nil
	}
	return t.focus
}

// Query is the current search string, empty when there is no filter.
func (t *Tree) Query() string {
	if t == nil {
		return ""
	}
	return t.query
}

// Searching reports whether slash-search is still accepting characters.
func (t *Tree) Searching() bool {
	return t != nil && t.searching
}

// Offer handles tree keys and, when mouse tracking is on, clicks and the wheel.
func (t *Tree) Offer(ev daifuku.Event) bool {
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

func (t *Tree) offerKey(k daifuku.Key) bool {
	if t.searching {
		return t.offerSearch(k)
	}
	switch k.Code {
	case daifuku.KeyUp:
		t.move(-1)
		return true
	case daifuku.KeyDown:
		t.move(1)
		return true
	case daifuku.KeyPgUp:
		t.move(-t.viewHeight())
		return true
	case daifuku.KeyPgDown:
		t.move(t.viewHeight())
		return true
	case daifuku.KeyHome:
		t.move(-len(t.flatten()))
		return true
	case daifuku.KeyEnd:
		t.move(len(t.flatten()))
		return true
	case daifuku.KeyRight:
		t.stepIn()
		return true
	case daifuku.KeyLeft:
		t.stepOut()
		return true
	case daifuku.KeyEnter:
		t.toggleFocus()
		return true
	case daifuku.KeyEscape:
		if t.query == "" {
			return false
		}
		t.query = ""
		return true
	case daifuku.KeyRune:
		switch k.Rune {
		case ' ':
			t.toggleFocus()
			return true
		case '/':
			t.searching = true
			t.query = ""
			return true
		case 'n':
			if t.query == "" || k.Mod != 0 {
				return false
			}
			t.jumpMatch(1)
			return true
		case 'N':
			if t.query == "" {
				return false
			}
			t.jumpMatch(-1)
			return true
		default:
			return false
		}
	default:
		return false
	}
}

func (t *Tree) offerSearch(k daifuku.Key) bool {
	switch k.Code {
	case daifuku.KeyEscape:
		t.searching = false
		t.query = ""
		return true
	case daifuku.KeyEnter:
		t.searching = false
		t.ensureFocus()
		return true
	case daifuku.KeyBackspace:
		r := []rune(t.query)
		if len(r) == 0 {
			t.searching = false
			return true
		}
		t.query = string(r[:len(r)-1])
		t.ensureFocus()
		return true
	case daifuku.KeyUp:
		t.move(-1)
		return true
	case daifuku.KeyDown:
		t.move(1)
		return true
	case daifuku.KeyRune:
		if k.Mod != 0 || k.Rune < 0x20 {
			return false
		}
		t.query += string(k.Rune)
		t.ensureFocus()
		return true
	default:
		return false
	}
}

func (t *Tree) toggleFocus() {
	if t.focus != nil && len(t.focus.Children) > 0 {
		t.focus.Toggle()
	}
}

func (t *Tree) stepIn() {
	n := t.focus
	if n == nil || len(n.Children) == 0 {
		return
	}
	if !n.expanded {
		n.expanded = true
		return
	}
	for _, c := range n.Children {
		if c != nil {
			t.focus = c
			t.revealFocus()
			return
		}
	}
}

func (t *Tree) stepOut() {
	n := t.focus
	if n == nil {
		return
	}
	if len(n.Children) > 0 && n.expanded {
		n.expanded = false
		return
	}
	if p := t.parent(n); p != nil {
		t.focus = p
		t.revealFocus()
	}
}

func (t *Tree) parent(n *TreeNode) *TreeNode {
	var found *TreeNode
	var walk func(p *TreeNode)
	walk = func(p *TreeNode) {
		if p == nil || found != nil {
			return
		}
		for _, c := range p.Children {
			if c == n {
				found = p
				return
			}
			walk(c)
		}
	}
	for _, r := range t.roots {
		if r == n {
			return nil
		}
		walk(r)
	}
	return found
}

func (t *Tree) move(delta int) {
	rows := t.flatten()
	if len(rows) == 0 {
		return
	}
	i := t.rowIndex(rows)
	i = clamp(i+delta, 0, len(rows)-1)
	t.focus = rows[i].node
	t.top = reveal(i, t.top, t.viewHeight(), len(rows))
}

func (t *Tree) jumpMatch(delta int) {
	rows := t.flatten()
	if len(rows) == 0 || t.query == "" {
		return
	}
	i := t.rowIndex(rows)
	for step := 0; step < len(rows); step++ {
		i += delta
		if i < 0 {
			i = len(rows) - 1
		}
		if i >= len(rows) {
			i = 0
		}
		if nodeMatches(rows[i].node, t.query) {
			t.focus = rows[i].node
			t.top = reveal(i, t.top, t.viewHeight(), len(rows))
			return
		}
	}
}

func (t *Tree) ensureFocus() {
	rows := t.flatten()
	if len(rows) == 0 {
		return
	}
	if t.rowIndex(rows) < 0 || !t.onList(rows, t.focus) {
		t.focus = rows[0].node
	}
	t.revealFocus()
}

func (t *Tree) revealFocus() {
	rows := t.flatten()
	i := t.rowIndex(rows)
	if i < 0 {
		return
	}
	t.top = reveal(i, t.top, t.viewHeight(), len(rows))
}

func (t *Tree) onList(rows []treeRow, n *TreeNode) bool {
	for _, row := range rows {
		if row.node == n {
			return true
		}
	}
	return false
}

func (t *Tree) rowIndex(rows []treeRow) int {
	for i, row := range rows {
		if row.node == t.focus {
			return i
		}
	}
	if len(rows) == 0 {
		return -1
	}
	return 0
}

func (t *Tree) viewHeight() int {
	if t.plane == nil {
		return 1
	}
	_, h := t.plane.Size()
	if t.searching || t.query != "" {
		h--
	}
	if h < 1 {
		h = 1
	}
	return h
}

func (t *Tree) offerMouse(me daifuku.MouseEvent) bool {
	x, y, inside := local(t.plane, me.X, me.Y)
	if !inside {
		return false
	}
	if me.Action == daifuku.MouseWheel {
		switch me.Button {
		case daifuku.ButtonWheelUp:
			t.move(-1)
			return true
		case daifuku.ButtonWheelDown:
			t.move(1)
			return true
		default:
			return false
		}
	}
	if me.Action != daifuku.MousePress {
		return false
	}
	w, _ := t.plane.Size()
	for _, row := range t.drawn {
		if y != row.y || x < 0 || x >= w {
			continue
		}
		t.focus = row.node
		if row.node != nil && x == row.depth*t.opts.Indent && len(row.node.Children) > 0 {
			row.node.Toggle()
		}
		t.revealFocus()
		return true
	}
	return false
}

// Draw paints the visible rows and, during a search, the query line.
func (t *Tree) Draw() {
	if t == nil || t.plane == nil {
		return
	}
	w, h := t.plane.Size()
	fillRect(t.plane, 0, 0, w, h, t.opts.Body)
	t.drawn = t.drawn[:0]
	rows := t.flatten()
	if len(rows) > 0 && !t.onList(rows, t.focus) {
		t.focus = rows[0].node
	}
	view := t.viewHeight()
	if len(rows) > 0 {
		t.top = reveal(t.rowIndex(rows), t.top, view, len(rows))
	} else {
		t.top = 0
	}
	for i := 0; i < view && t.top+i < len(rows); i++ {
		row := rows[t.top+i]
		y := i
		st := t.opts.Body
		if row.node == t.focus {
			st = t.opts.Focus
		}
		glyph := "  "
		var mark rune
		if len(row.node.Children) > 0 {
			open := row.node.expanded || (t.query != "" && descendantMatch(row.node, t.query))
			if open {
				glyph = "▼ "
				mark = '▼'
			} else {
				glyph = "▶ "
				mark = '▶'
			}
		}
		indent := strings.Repeat(" ", row.depth*t.opts.Indent)
		line := indent + glyph + row.node.Text
		put(t.plane, 0, y, pad(line, w), st)
		// The disclosure glyph keeps the guide color when the row is not focused.
		if mark != 0 && row.node != t.focus {
			t.plane.SetCell(row.depth*t.opts.Indent, y, mark, t.opts.Guide)
		}
		t.drawn = append(t.drawn, treeRow{node: row.node, depth: row.depth, y: y})
	}
	if t.searching || t.query != "" {
		prompt := "/" + t.query
		if t.searching {
			prompt += " "
		}
		put(t.plane, 0, h-1, pad(prompt, w), t.opts.Guide)
	}
}

func (t *Tree) flatten() []treeRow {
	var out []treeRow
	var walk func(*TreeNode, int)
	walk = func(n *TreeNode, depth int) {
		if n == nil {
			return
		}
		filtering := t.query != ""
		if filtering && !keeps(n, t.query) {
			return
		}
		out = append(out, treeRow{node: n, depth: depth})
		open := n.expanded
		if filtering && descendantMatch(n, t.query) {
			open = true
		}
		if !open {
			return
		}
		for _, c := range n.Children {
			walk(c, depth+1)
		}
	}
	for _, r := range t.roots {
		walk(r, 0)
	}
	return out
}

func keeps(n *TreeNode, query string) bool {
	if n == nil {
		return false
	}
	if nodeMatches(n, query) || descendantMatch(n, query) {
		return true
	}
	return false
}

func descendantMatch(n *TreeNode, query string) bool {
	if n == nil {
		return false
	}
	for _, c := range n.Children {
		if nodeMatches(c, query) || descendantMatch(c, query) {
			return true
		}
	}
	return false
}

func nodeMatches(n *TreeNode, query string) bool {
	if n == nil || query == "" {
		return false
	}
	return strings.Contains(strings.ToLower(n.Text), strings.ToLower(query))
}
