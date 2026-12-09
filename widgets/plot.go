package widgets

import "github.com/IMetZach/daifuku"

const maxPlotSamples = 4096

// Blitter selects the characters a plot uses for each cell.
type Blitter int

const (
	// BlitterEighth is a bottom-aligned block, eight steps per cell.
	// A line plot uses the same bars, because an eighth cannot sit in the
	// middle of a cell with empty space below it.
	BlitterEighth Blitter = iota
	// BlitterHalf is the upper and lower half blocks, two steps per cell.
	BlitterHalf
	// BlitterQuad is the 2 by 2 quadrant blocks.
	BlitterQuad
	// BlitterBraille is the 2 by 4 braille pattern.
	BlitterBraille
	// BlitterSextant is the 2 by 3 block sextants. A full cell is U+2588,
	// and the left and right halves stay U+258C and U+2590.
	BlitterSextant
	// BlitterPixel draws the plot with the screen's pixel protocol.
	// When the screen has none, Draw uses sextants.
	BlitterPixel
)

// PlotKind selects bars from the baseline or a line through the samples.
type PlotKind int

const (
	// PlotBars fills from the baseline up to each sample.
	PlotBars PlotKind = iota
	// PlotLine draws the samples and the segments between them.
	PlotLine
)

// PlotOptions configures a Plot or an IntPlot. FixedRange uses Min and Max
// instead of the visible samples. Slots is how many samples are on screen;
// zero means one sample per horizontal pixel. A zero Style selects the
// widget default.
type PlotOptions struct {
	Title      string
	Min        float64
	Max        float64
	FixedRange bool
	Slots      int
	Blitter    Blitter
	Kind       PlotKind
	Style      daifuku.Style
	TitleStyle daifuku.Style
}

// Plot is a sliding window of float64 samples drawn with block or braille
// characters.
//
// Left and Right pan the window. End follows the newest sample and Home
// shows the oldest. Up and '+' zoom in. Down and '-' zoom out. '0' restores
// the data range. The wheel zooms, and a horizontal wheel pans, when mouse
// tracking is on.
type Plot struct {
	s *series
}

// IntPlot is a Plot that stores int64 samples. They are mapped through
// float64 for drawing, which is exact for integers up to 2^53.
type IntPlot struct {
	s *series
}

type series struct {
	plane     *daifuku.Plane
	opts      PlotOptions
	samples   []float64
	ints      []int64
	integer   bool
	view      int
	follow    bool
	zoom      float64
	lastSlots int
	image     daifuku.ImageID
}

// NewPlot builds a float plot on plane.
func NewPlot(plane *daifuku.Plane, opts PlotOptions) (*Plot, error) {
	s, err := newSeries(plane, opts, false)
	if err != nil {
		return nil, err
	}
	return &Plot{s: s}, nil
}

// NewIntPlot builds an integer plot on plane.
func NewIntPlot(plane *daifuku.Plane, opts PlotOptions) (*IntPlot, error) {
	s, err := newSeries(plane, opts, true)
	if err != nil {
		return nil, err
	}
	return &IntPlot{s: s}, nil
}

func newSeries(plane *daifuku.Plane, opts PlotOptions, integer bool) (*series, error) {
	if plane == nil {
		return nil, ErrNilPlane
	}
	s := &series{plane: plane, opts: opts, integer: integer, follow: true, zoom: 1}
	s.opts.Style = defaultStyle(opts.Style, daifuku.Style{}.WithFG(daifuku.Indexed(daifuku.Cyan)))
	s.opts.TitleStyle = defaultStyle(opts.TitleStyle, daifuku.Style{}.WithAttr(daifuku.Bold))
	return s, nil
}

// Plane is the plane the plot draws on.
func (p *Plot) Plane() *daifuku.Plane { return planeOf(p.s) }

// Plane is the plane the plot draws on.
func (p *IntPlot) Plane() *daifuku.Plane { return planeOf(p.s) }

func planeOf(s *series) *daifuku.Plane {
	if s == nil {
		return nil
	}
	return s.plane
}

// Close drops a pixel-blitter picture. The caller's plane stays open.
func (p *Plot) Close() {
	if p != nil {
		p.s.clearImage()
	}
}

// Close drops a pixel-blitter picture. The caller's plane stays open.
func (p *IntPlot) Close() {
	if p != nil {
		p.s.clearImage()
	}
}

// Add appends a sample and follows it when the window is pinned to the tail.
func (p *Plot) Add(sample float64) {
	if p != nil {
		p.s.add(sample, 0)
	}
}

// Add appends a sample and follows it when the window is pinned to the tail.
func (p *IntPlot) Add(sample int64) {
	if p != nil {
		p.s.add(float64(sample), sample)
	}
}

// Set replaces one stored sample by index into the whole history.
func (p *Plot) Set(i int, sample float64) bool {
	if p == nil {
		return false
	}
	return p.s.set(i, sample, 0)
}

// Set replaces one stored sample by index into the whole history.
func (p *IntPlot) Set(i int, sample int64) bool {
	if p == nil {
		return false
	}
	return p.s.set(i, float64(sample), sample)
}

// Samples returns a copy of the stored samples.
func (p *Plot) Samples() []float64 {
	if p == nil || p.s == nil {
		return nil
	}
	return append([]float64(nil), p.s.samples...)
}

// Samples returns a copy of the stored samples.
func (p *IntPlot) Samples() []int64 {
	if p == nil || p.s == nil {
		return nil
	}
	return append([]int64(nil), p.s.ints...)
}

// Offer handles pan and zoom keys, and the wheel when mouse tracking is on.
func (p *Plot) Offer(ev daifuku.Event) bool {
	if p == nil {
		return false
	}
	return p.s.offer(ev)
}

// Offer handles pan and zoom keys, and the wheel when mouse tracking is on.
func (p *IntPlot) Offer(ev daifuku.Event) bool {
	if p == nil {
		return false
	}
	return p.s.offer(ev)
}

// Draw paints the title and the visible samples.
func (p *Plot) Draw() {
	if p != nil {
		p.s.draw()
	}
}

// Draw paints the title and the visible samples.
func (p *IntPlot) Draw() {
	if p != nil {
		p.s.draw()
	}
}

func (s *series) add(v float64, iv int64) {
	if s == nil {
		return
	}
	s.samples = append(s.samples, v)
	if s.integer {
		s.ints = append(s.ints, iv)
	}
	if len(s.samples) > maxPlotSamples {
		drop := len(s.samples) - maxPlotSamples
		s.samples = append([]float64(nil), s.samples[drop:]...)
		if s.integer {
			s.ints = append([]int64(nil), s.ints[drop:]...)
		}
		s.view -= drop
		if s.view < 0 {
			s.view = 0
		}
	}
	if s.follow {
		s.pinTail()
	}
}

func (s *series) set(i int, v float64, iv int64) bool {
	if s == nil || i < 0 || i >= len(s.samples) {
		return false
	}
	s.samples[i] = v
	if s.integer {
		s.ints[i] = iv
	}
	return true
}

func (s *series) offer(ev daifuku.Event) bool {
	if s == nil {
		return false
	}
	if key, ok := keyOf(ev); ok {
		return s.offerKey(key)
	}
	me, ok := ev.(daifuku.MouseEvent)
	if !ok || !mouseEnabled(s.plane) {
		return false
	}
	return s.offerMouse(me)
}

func (s *series) offerKey(k daifuku.Key) bool {
	switch k.Code {
	case daifuku.KeyLeft:
		s.pan(-1)
		return true
	case daifuku.KeyRight:
		s.pan(1)
		return true
	case daifuku.KeyPgUp:
		s.pan(-s.page())
		return true
	case daifuku.KeyPgDown:
		s.pan(s.page())
		return true
	case daifuku.KeyHome:
		s.follow = false
		s.view = 0
		return true
	case daifuku.KeyEnd:
		s.follow = true
		s.pinTail()
		return true
	case daifuku.KeyUp:
		s.zoomIn()
		return true
	case daifuku.KeyDown:
		s.zoomOut()
		return true
	case daifuku.KeyRune:
		switch k.Rune {
		case '+', '=':
			s.zoomIn()
			return true
		case '-', '_':
			s.zoomOut()
			return true
		case '0':
			s.zoom = 1
			return true
		default:
			return false
		}
	default:
		return false
	}
}

func (s *series) offerMouse(me daifuku.MouseEvent) bool {
	if me.Action != daifuku.MouseWheel {
		return false
	}
	if _, _, inside := local(s.plane, me.X, me.Y); !inside {
		return false
	}
	switch me.Button {
	case daifuku.ButtonWheelUp:
		s.zoomIn()
		return true
	case daifuku.ButtonWheelDown:
		s.zoomOut()
		return true
	case daifuku.ButtonWheelLeft:
		s.pan(-1)
		return true
	case daifuku.ButtonWheelRight:
		s.pan(1)
		return true
	default:
		return false
	}
}

func (s *series) zoomIn() {
	if s.zoom < 1 {
		s.zoom = 1
	}
	s.zoom *= 1.5
}

func (s *series) zoomOut() {
	s.zoom /= 1.5
	if s.zoom < 1 {
		s.zoom = 1
	}
}

func (s *series) page() int {
	n := s.lastSlots
	if n < 2 {
		n = s.opts.Slots
	}
	if n < 2 {
		n = 2
	}
	return n / 2
}

func (s *series) pan(delta int) {
	s.follow = false
	s.view += delta
	if s.view < 0 {
		s.view = 0
	}
	maxStart := len(s.samples) - 1
	if maxStart < 0 {
		maxStart = 0
	}
	if s.view > maxStart {
		s.view = maxStart
	}
	slots := s.lastSlots
	if slots < 1 {
		slots = s.opts.Slots
	}
	if slots < 1 {
		slots = 1
	}
	if s.view >= len(s.samples)-slots {
		s.follow = true
	}
}

func (s *series) pinTail() {
	slots := s.lastSlots
	if slots < 1 {
		slots = s.opts.Slots
	}
	if slots < 1 {
		slots = 1
	}
	s.view = len(s.samples) - slots
	if s.view < 0 {
		s.view = 0
	}
}

func (s *series) draw() {
	if s == nil || s.plane == nil {
		return
	}
	w, h := s.plane.Size()
	fillRect(s.plane, 0, 0, w, h, daifuku.Style{})
	gx, gy, gw, gh := 0, 0, w, h
	if s.opts.Title != "" && h > 1 {
		put(s.plane, 0, 0, pad(s.opts.Title, w), s.opts.TitleStyle)
		gy = 1
		gh = h - 1
	}
	if gw < 1 || gh < 1 {
		s.clearImage()
		return
	}
	b := s.opts.Blitter
	if b == BlitterPixel {
		if s.drawPixel(gx, gy, gw, gh) {
			return
		}
		b = BlitterSextant
	} else {
		s.clearImage()
	}
	cw, ch := blitterCell(b)
	pixW, pixH := gw*cw, gh*ch
	slots := s.opts.Slots
	if slots < 1 {
		slots = pixW
	}
	if slots < 1 {
		slots = 1
	}
	s.lastSlots = slots
	vis := s.window(slots)
	pix := make([]bool, pixW*pixH)
	if len(vis) > 0 {
		min, max := s.valueRange(vis)
		line := s.opts.Kind == PlotLine && s.opts.Blitter != BlitterEighth
		if line {
			stroke(pix, pixW, pixH, vis, min, max)
		} else {
			bars(pix, pixW, pixH, vis, min, max)
		}
	}
	for cy := 0; cy < gh; cy++ {
		for cx := 0; cx < gw; cx++ {
			r := cellGlyph(b, pix, pixW, pixH, cx*cw, cy*ch, cw, ch)
			s.plane.SetCell(gx+cx, gy+cy, r, s.opts.Style)
		}
	}
}

func (s *series) window(slots int) []float64 {
	if s.follow {
		s.view = len(s.samples) - slots
		if s.view < 0 {
			s.view = 0
		}
	}
	if s.view < 0 {
		s.view = 0
	}
	if s.view > len(s.samples) {
		s.view = len(s.samples)
	}
	end := s.view + slots
	if end > len(s.samples) {
		end = len(s.samples)
	}
	if s.view >= end {
		return nil
	}
	return append([]float64(nil), s.samples[s.view:end]...)
}

func (s *series) valueRange(vis []float64) (float64, float64) {
	min, max := vis[0], vis[0]
	for _, v := range vis[1:] {
		if v < min {
			min = v
		}
		if v > max {
			max = v
		}
	}
	if s.opts.FixedRange {
		min, max = s.opts.Min, s.opts.Max
	}
	if max < min {
		min, max = max, min
	}
	if s.zoom < 1 {
		s.zoom = 1
	}
	if s.zoom > 1 {
		mid := (min + max) / 2
		half := (max - min) / 2 / s.zoom
		if half < 1e-9 {
			half = 0.5
		}
		min, max = mid-half, mid+half
	}
	if max == min {
		max = min + 1
	}
	return min, max
}

func bars(pix []bool, pixW, pixH int, vis []float64, min, max float64) {
	n := len(vis)
	for i, v := range vis {
		x0 := i * pixW / n
		x1 := (i + 1) * pixW / n
		if x1 <= x0 {
			x1 = x0 + 1
		}
		if x1 > pixW {
			x1 = pixW
		}
		top := valueRow(v, min, max, pixH)
		for x := x0; x < x1; x++ {
			for y := top; y < pixH; y++ {
				setPix(pix, pixW, pixH, x, y)
			}
		}
	}
}

func stroke(pix []bool, pixW, pixH int, vis []float64, min, max float64) {
	n := len(vis)
	xs := make([]int, n)
	ys := make([]int, n)
	for i, v := range vis {
		x0 := i * pixW / n
		x1 := (i + 1) * pixW / n
		if x1 <= x0 {
			x1 = x0 + 1
		}
		xs[i] = (x0 + x1 - 1) / 2
		ys[i] = valueRow(v, min, max, pixH)
	}
	for i := 0; i < n; i++ {
		setPix(pix, pixW, pixH, xs[i], ys[i])
		if i+1 < n {
			linePix(pix, pixW, pixH, xs[i], ys[i], xs[i+1], ys[i+1])
		}
	}
}

func valueRow(v, min, max float64, pixH int) int {
	if pixH < 1 {
		return 0
	}
	span := max - min
	if span == 0 {
		span = 1
	}
	t := (v - min) / span
	if t < 0 {
		t = 0
	}
	if t > 1 {
		t = 1
	}
	row := int(float64(pixH-1) * (1 - t))
	if row < 0 {
		return 0
	}
	if row >= pixH {
		return pixH - 1
	}
	return row
}

func setPix(pix []bool, w, h, x, y int) {
	if x < 0 || y < 0 || x >= w || y >= h {
		return
	}
	pix[y*w+x] = true
}

func linePix(pix []bool, w, h, x0, y0, x1, y1 int) {
	dx := x1 - x0
	if dx < 0 {
		dx = -dx
	}
	dy := y1 - y0
	if dy < 0 {
		dy = -dy
	}
	sx, sy := 1, 1
	if x0 > x1 {
		sx = -1
	}
	if y0 > y1 {
		sy = -1
	}
	err := dx - dy
	for {
		setPix(pix, w, h, x0, y0)
		if x0 == x1 && y0 == y1 {
			break
		}
		e2 := 2 * err
		if e2 > -dy {
			err -= dy
			x0 += sx
		}
		if e2 < dx {
			err += dx
			y0 += sy
		}
	}
}

func blitterCell(b Blitter) (cw, ch int) {
	switch b {
	case BlitterHalf:
		return 1, 2
	case BlitterQuad:
		return 2, 2
	case BlitterBraille:
		return 2, 4
	case BlitterSextant, BlitterPixel:
		return 2, 3
	default:
		return 1, 8
	}
}

func cellGlyph(b Blitter, pix []bool, pixW, pixH, x, y, cw, ch int) rune {
	switch b {
	case BlitterHalf:
		return halfGlyph(pix, pixW, pixH, x, y)
	case BlitterQuad:
		return quadGlyph(pix, pixW, pixH, x, y)
	case BlitterBraille:
		return brailleGlyph(pix, pixW, pixH, x, y)
	case BlitterSextant:
		return sextantGlyph(pix, pixW, pixH, x, y)
	default:
		return eighthGlyph(pix, pixW, pixH, x, y, ch)
	}
}

func pixAt(pix []bool, w, h, x, y int) bool {
	if x < 0 || y < 0 || x >= w || y >= h {
		return false
	}
	return pix[y*w+x]
}

func eighthGlyph(pix []bool, w, h, x, y, ch int) rune {
	height := 0
	for dy := 0; dy < ch; dy++ {
		if pixAt(pix, w, h, x, y+dy) {
			height = ch - dy
			break
		}
	}
	if height <= 0 {
		return ' '
	}
	if height >= 8 {
		return '█'
	}
	return []rune("▁▂▃▄▅▆▇")[height-1]
}

func halfGlyph(pix []bool, w, h, x, y int) rune {
	top := pixAt(pix, w, h, x, y)
	bot := pixAt(pix, w, h, x, y+1)
	switch {
	case top && bot:
		return '█'
	case top:
		return '▀'
	case bot:
		return '▄'
	default:
		return ' '
	}
}

func quadGlyph(pix []bool, w, h, x, y int) rune {
	var bits int
	if pixAt(pix, w, h, x, y) {
		bits |= 1
	}
	if pixAt(pix, w, h, x+1, y) {
		bits |= 2
	}
	if pixAt(pix, w, h, x, y+1) {
		bits |= 4
	}
	if pixAt(pix, w, h, x+1, y+1) {
		bits |= 8
	}
	return quadRunes[bits]
}

var quadRunes = [16]rune{
	' ', '▘', '▝', '▀',
	'▖', '▌', '▞', '▛',
	'▗', '▚', '▐', '▜',
	'▄', '▙', '▟', '█',
}

func sextantGlyph(pix []bool, w, h, x, y int) rune {
	var bits int
	if pixAt(pix, w, h, x, y) {
		bits |= 1
	}
	if pixAt(pix, w, h, x+1, y) {
		bits |= 2
	}
	if pixAt(pix, w, h, x, y+1) {
		bits |= 4
	}
	if pixAt(pix, w, h, x+1, y+1) {
		bits |= 8
	}
	if pixAt(pix, w, h, x, y+2) {
		bits |= 16
	}
	if pixAt(pix, w, h, x+1, y+2) {
		bits |= 32
	}
	return sextantRune(bits)
}

// sextantRune maps a 6-bit mask to the Symbols for Legacy Computing sextant.
// Bit 0 is the upper left and bit 5 the lower right. Masks that Unicode
// unified with older blocks use those blocks: 21 is the left half, 42 the
// right half, and 63 the full block. The rest sit at U+1FB00 in binary
// order, skipping those three holes.
func sextantRune(bits int) rune {
	switch bits {
	case 0:
		return ' '
	case 21:
		return '▌'
	case 42:
		return '▐'
	case 63:
		return '█'
	}
	if bits < 1 || bits > 62 {
		return ' '
	}
	hole := 0
	if bits > 21 {
		hole++
	}
	if bits > 42 {
		hole++
	}
	return 0x1FB00 + rune(bits-1-hole)
}

func brailleGlyph(pix []bool, w, h, x, y int) rune {
	var bits rune
	dots := [2][4]rune{
		{0x01, 0x02, 0x04, 0x40},
		{0x08, 0x10, 0x20, 0x80},
	}
	for dx := 0; dx < 2; dx++ {
		for dy := 0; dy < 4; dy++ {
			if pixAt(pix, w, h, x+dx, y+dy) {
				bits |= dots[dx][dy]
			}
		}
	}
	if bits == 0 {
		return ' '
	}
	return 0x2800 + bits
}
