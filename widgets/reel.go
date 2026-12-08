package widgets

import "github.com/IMetZach/daifuku"

// TabletDraw paints a tablet body. focused is true for the tablet the reel
// is spun to. p is already the body size.
type TabletDraw func(data any, p *daifuku.Plane, focused bool)

// Tablet is one block on a Reel. The pointer stays valid until Delete.
type Tablet struct {
	reel  *Reel
	lines int
	data  any
	draw  TabletDraw
	dead  bool
}

// Data is the value passed to Add.
func (t *Tablet) Data() any {
	if t == nil {
		return nil
	}
	return t.data
}

// SetLines changes how many body rows the next Draw gives the tablet.
// Values below 1 are raised to 1.
func (t *Tablet) SetLines(n int) {
	if t == nil {
		return
	}
	if n < 1 {
		n = 1
	}
	t.lines = n
}

func (t *Tablet) height(border bool) int {
	h := 1
	if t != nil && t.lines > 1 {
		h = t.lines
	}
	if border {
		h += 2
	}
	return h
}

// ReelOptions configures a Reel. Border frames the reel. TabletBorder
// frames each tablet. Circular lets Next and Prev wrap. A zero Style
// selects the widget default.
type ReelOptions struct {
	Border       bool
	TabletBorder bool
	Circular     bool
	BorderStyle  daifuku.Style
	TabletStyle  daifuku.Style
	FocusStyle   daifuku.Style
	Body         daifuku.Style
}

// Reel stacks tablets and spins the focused one into view.
//
// Up, Down, Page Up, Page Down, Home, and End move the focus. A click
// focuses the tablet under the pointer, and the wheel spins, but only
// when the screen opted into mouse tracking. Draw calls TabletDraw for
// each tablet that is at least partly visible.
type Reel struct {
	plane  *daifuku.Plane
	opts   ReelOptions
	order  []*Tablet
	focus  *Tablet
	kids   []*daifuku.Plane
	hits   []cellRect
	hitTab []*Tablet
}

// NewReel builds a reel on plane. The plane is not closed; Close only
// removes the tablet planes the reel created.
func NewReel(plane *daifuku.Plane, opts ReelOptions) (*Reel, error) {
	if plane == nil {
		return nil, ErrNilPlane
	}
	r := &Reel{plane: plane, opts: opts}
	r.opts.BorderStyle = defaultStyle(opts.BorderStyle, daifuku.Style{}.WithFG(daifuku.Indexed(daifuku.Blue)))
	r.opts.TabletStyle = defaultStyle(opts.TabletStyle, daifuku.Style{}.WithFG(daifuku.Indexed(daifuku.White)))
	r.opts.FocusStyle = defaultStyle(opts.FocusStyle, daifuku.Style{}.WithAttr(daifuku.Bold).WithFG(daifuku.Indexed(daifuku.Yellow)))
	r.opts.Body = defaultStyle(opts.Body, daifuku.Style{})
	return r, nil
}

// Plane is the plane the reel draws on.
func (r *Reel) Plane() *daifuku.Plane {
	if r == nil {
		return nil
	}
	return r.plane
}

// Close removes tablet planes created by Draw. The caller's plane stays.
func (r *Reel) Close() {
	if r == nil {
		return
	}
	r.closeKids()
	r.focus = nil
	r.hits = nil
	r.hitTab = nil
}

// Add appends a tablet of lines body rows. The first tablet takes focus.
func (r *Reel) Add(lines int, data any, draw TabletDraw) *Tablet {
	if r == nil {
		return nil
	}
	if lines < 1 {
		lines = 1
	}
	t := &Tablet{reel: r, lines: lines, data: data, draw: draw}
	r.order = append(r.order, t)
	if r.focus == nil || r.focus.dead {
		r.focus = t
	}
	return t
}

// Delete removes a tablet. If it had focus, the next survivor takes it,
// or the previous one when the deleted tablet was last.
func (r *Reel) Delete(t *Tablet) {
	if r == nil || t == nil || t.reel != r || t.dead {
		return
	}
	tabs := r.alive()
	idx := -1
	for i, tab := range tabs {
		if tab == t {
			idx = i
			break
		}
	}
	t.dead = true
	if r.focus != t {
		return
	}
	rest := r.alive()
	if len(rest) == 0 {
		r.focus = nil
		return
	}
	if idx >= len(rest) {
		idx = len(rest) - 1
	}
	if idx < 0 {
		idx = 0
	}
	r.focus = rest[idx]
}

// Focused is the tablet the reel is spun to, or nil when the reel is empty.
func (r *Reel) Focused() *Tablet {
	if r == nil || r.focus == nil || r.focus.dead {
		return nil
	}
	return r.focus
}

// Next spins to the following tablet.
func (r *Reel) Next() *Tablet {
	if r == nil {
		return nil
	}
	return r.move(1)
}

// Prev spins to the previous tablet.
func (r *Reel) Prev() *Tablet {
	if r == nil {
		return nil
	}
	return r.move(-1)
}

// Offer handles reel keys and, when mouse tracking is on, clicks and the wheel.
func (r *Reel) Offer(ev daifuku.Event) bool {
	if r == nil {
		return false
	}
	if key, ok := keyOf(ev); ok {
		return r.offerKey(key)
	}
	me, ok := ev.(daifuku.MouseEvent)
	if !ok || !mouseEnabled(r.plane) {
		return false
	}
	return r.offerMouse(me)
}

func (r *Reel) offerKey(k daifuku.Key) bool {
	switch k.Code {
	case daifuku.KeyUp:
		r.move(-1)
		return true
	case daifuku.KeyDown:
		r.move(1)
		return true
	case daifuku.KeyPgUp:
		r.move(-3)
		return true
	case daifuku.KeyPgDown:
		r.move(3)
		return true
	case daifuku.KeyHome:
		tabs := r.alive()
		if len(tabs) > 0 {
			r.focus = tabs[0]
		}
		return true
	case daifuku.KeyEnd:
		tabs := r.alive()
		if len(tabs) > 0 {
			r.focus = tabs[len(tabs)-1]
		}
		return true
	default:
		return false
	}
}

func (r *Reel) move(delta int) *Tablet {
	tabs := r.alive()
	if len(tabs) == 0 {
		r.focus = nil
		return nil
	}
	i := 0
	found := false
	for n, t := range tabs {
		if t == r.focus {
			i = n
			found = true
			break
		}
	}
	if found {
		i += delta
	}
	if i < 0 || i >= len(tabs) {
		if r.opts.Circular {
			i = (i%len(tabs) + len(tabs)) % len(tabs)
		} else if i < 0 {
			i = 0
		} else {
			i = len(tabs) - 1
		}
	}
	r.focus = tabs[i]
	return r.focus
}

func (r *Reel) offerMouse(me daifuku.MouseEvent) bool {
	x, y, inside := local(r.plane, me.X, me.Y)
	if !inside {
		return false
	}
	if me.Action == daifuku.MouseWheel {
		switch me.Button {
		case daifuku.ButtonWheelUp:
			r.move(-1)
			return true
		case daifuku.ButtonWheelDown:
			r.move(1)
			return true
		default:
			return false
		}
	}
	if me.Action != daifuku.MousePress {
		return false
	}
	for i, h := range r.hits {
		if inRect(h, x, y) {
			r.focus = r.hitTab[i]
			return true
		}
	}
	return false
}

// Draw lays out the visible tablets and calls each one's draw function.
func (r *Reel) Draw() {
	if r == nil || r.plane == nil {
		return
	}
	r.closeKids()
	w, h := r.plane.Size()
	fillRect(r.plane, 0, 0, w, h, r.opts.Body)
	r.hits = r.hits[:0]
	r.hitTab = r.hitTab[:0]
	x, y, iw, ih := 0, 0, w, h
	if r.opts.Border && w >= 4 && h >= 4 {
		drawBox(r.plane, 0, 0, w, h, r.opts.BorderStyle, "")
		x, y, iw, ih = 1, 1, w-2, h-2
	}
	tabs := r.alive()
	if len(tabs) == 0 || iw < 1 || ih < 1 {
		return
	}
	if r.focus == nil || r.focus.dead {
		r.focus = tabs[0]
	}
	fi := 0
	for i, t := range tabs {
		if t == r.focus {
			fi = i
			break
		}
	}
	fh := tabs[fi].height(r.opts.TabletBorder)
	fy := 0
	if fh < ih && (r.opts.Circular || fi != 0) {
		fy = (ih - fh) / 2
	}
	spots := []reelSpot{{t: tabs[fi], y: fy, h: fh}}
	seen := map[*Tablet]bool{tabs[fi]: true}
	ycur := fy
	for step := 1; step < len(tabs); step++ {
		idx := fi - step
		if idx < 0 {
			if !r.opts.Circular {
				break
			}
			idx += len(tabs)
		}
		t := tabs[idx]
		if seen[t] {
			break
		}
		th := t.height(r.opts.TabletBorder)
		ycur -= th
		if ycur+th <= 0 {
			break
		}
		seen[t] = true
		spots = append(spots, reelSpot{t: t, y: ycur, h: th})
		if ycur <= 0 {
			break
		}
	}
	ycur = fy + fh
	for step := 1; step < len(tabs); step++ {
		idx := fi + step
		if idx >= len(tabs) {
			if !r.opts.Circular {
				break
			}
			idx -= len(tabs)
		}
		t := tabs[idx]
		if seen[t] {
			break
		}
		if ycur >= ih {
			break
		}
		th := t.height(r.opts.TabletBorder)
		seen[t] = true
		spots = append(spots, reelSpot{t: t, y: ycur, h: th})
		ycur += th
	}
	for _, s := range spots {
		r.paint(s.t, x, y+s.y, iw, s.h, s.t == r.focus)
	}
}

type reelSpot struct {
	t    *Tablet
	y, h int
}

func (r *Reel) paint(t *Tablet, x, y, w, h int, focused bool) {
	if t == nil || w < 1 || h < 1 {
		return
	}
	r.hits = append(r.hits, cellRect{x: x, y: y, w: w, h: h})
	r.hitTab = append(r.hitTab, t)
	bx, by, bw, bh := x, y, w, h
	if r.opts.TabletBorder && w >= 2 && h >= 2 {
		st := r.opts.TabletStyle
		if focused {
			st = r.opts.FocusStyle
		}
		drawBox(r.plane, x, y, w, h, st, "")
		bx, by, bw, bh = x+1, y+1, w-2, h-2
	}
	if bw < 1 || bh < 1 {
		return
	}
	child := r.plane.NewPlane(bx, by, bw, bh)
	if child == nil {
		return
	}
	r.kids = append(r.kids, child)
	if t.draw != nil {
		t.draw(t.data, child, focused)
	}
}

func (r *Reel) closeKids() {
	for _, c := range r.kids {
		if c != nil {
			c.Close()
		}
	}
	r.kids = nil
}

func (r *Reel) alive() []*Tablet {
	var out []*Tablet
	for _, t := range r.order {
		if t != nil && !t.dead {
			out = append(out, t)
		}
	}
	return out
}
