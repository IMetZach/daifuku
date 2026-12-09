package gfx

import (
	"errors"
	"sort"
	"strconv"
	"strings"
)

// errSize is returned when a pixel buffer does not match its dimensions.
var errSize = errors.New("gfx: pixel buffer size")

// MaxSixelColors is the encoder's default palette size when the terminal
// did not report a smaller XTSMGRAPHICS register count.
const MaxSixelColors = 256

// EncodeSixel quantizes rgba to at most maxColors and emits a DEC Sixel
// picture. rgba is non-premultiplied, row-major, length w*h*4. A pixel
// with alpha below 128 is left transparent so the cell underneath shows
// through. maxColors below 2 is raised to 2, and above MaxSixelColors is
// capped.
//
// The introducer is DCS "q". Raster attributes set a 1:1 pixel aspect and
// the bitmap size. Colors are HLS-free RGB percentages (selector 2). Each
// band is six pixels tall, bit 0 at the top. A run of three or more identical
// sixels uses DECGRI ("!n").
func EncodeSixel(rgba []byte, w, h, maxColors int) ([]byte, error) {
	if w < 1 || h < 1 || len(rgba) != w*h*4 {
		return nil, errSize
	}
	if maxColors < 2 {
		maxColors = 2
	}
	if maxColors > MaxSixelColors {
		maxColors = MaxSixelColors
	}
	pal, idx := quantize(rgba, w*h, maxColors)
	var b strings.Builder
	b.WriteString("\x1bPq")
	b.WriteString(`"1;1;`)
	b.WriteString(strconv.Itoa(w))
	b.WriteByte(';')
	b.WriteString(strconv.Itoa(h))
	for i, c := range pal {
		b.WriteByte('#')
		b.WriteString(strconv.Itoa(i))
		b.WriteString(";2;")
		b.WriteString(strconv.Itoa(int(c[0]) * 100 / 255))
		b.WriteByte(';')
		b.WriteString(strconv.Itoa(int(c[1]) * 100 / 255))
		b.WriteByte(';')
		b.WriteString(strconv.Itoa(int(c[2]) * 100 / 255))
	}
	for band := 0; band*6 < h; band++ {
		// Colors in one band are separated by '$' (carriage return). The
		// band ends with '-' and no '$'. Foot keeps only the last band
		// when a '$' sits immediately before the '-'.
		type bandColor struct {
			id   int
			cols []byte
		}
		var used []bandColor
		for color := range pal {
			cols := make([]byte, w)
			any := false
			for x := 0; x < w; x++ {
				var bits byte
				for dy := 0; dy < 6; dy++ {
					y := band*6 + dy
					if y >= h {
						break
					}
					if idx[y*w+x] == color {
						bits |= 1 << dy
						any = true
					}
				}
				cols[x] = 0x3F + bits
			}
			if any {
				used = append(used, bandColor{id: color, cols: cols})
			}
		}
		for i, c := range used {
			b.WriteByte('#')
			b.WriteString(strconv.Itoa(c.id))
			writeSixelRLE(&b, c.cols)
			if i+1 < len(used) {
				b.WriteByte('$')
			}
		}
		b.WriteByte('-')
	}
	b.WriteString("\x1b\\")
	return []byte(b.String()), nil
}

func writeSixelRLE(b *strings.Builder, cols []byte) {
	for i := 0; i < len(cols); {
		j := i + 1
		for j < len(cols) && cols[j] == cols[i] {
			j++
		}
		n := j - i
		if n >= 3 {
			b.WriteByte('!')
			b.WriteString(strconv.Itoa(n))
			b.WriteByte(cols[i])
		} else {
			for k := 0; k < n; k++ {
				b.WriteByte(cols[i])
			}
		}
		i = j
	}
}

type rgb [3]byte

func quantize(pix []byte, n, maxColors int) (pal []rgb, idx []int) {
	idx = make([]int, n)
	type key struct{ r, g, b byte }
	order := make([]key, 0, 16)
	seen := make(map[key]int, 16)
	opaque := make([]int, 0, n)
	for i := 0; i < n; i++ {
		o := i * 4
		if pix[o+3] < 128 {
			idx[i] = -1
			continue
		}
		k := key{pix[o], pix[o+1], pix[o+2]}
		id, ok := seen[k]
		if !ok {
			id = len(order)
			seen[k] = id
			order = append(order, k)
			if len(order) > maxColors {
				// Too many to keep exactly. Fall through to median cut
				// after the scan so transparency is fully marked.
			}
		}
		idx[i] = id
		opaque = append(opaque, i)
	}
	if len(order) <= maxColors {
		pal = make([]rgb, len(order))
		for i, k := range order {
			pal[i] = rgb{k.r, k.g, k.b}
		}
		return pal, idx
	}
	return medianCut(pix, opaque, idx, maxColors)
}

func medianCut(pix []byte, opaque []int, idx []int, maxColors int) ([]rgb, []int) {
	for _, i := range opaque {
		idx[i] = 0
	}
	boxes := [][]int{append([]int(nil), opaque...)}
	for len(boxes) < maxColors {
		bi := -1
		best := 0
		for i, box := range boxes {
			if len(box) < 2 {
				continue
			}
			if span := channelSpan(pix, box); span > best {
				best = span
				bi = i
			}
		}
		if bi < 0 || best == 0 {
			break
		}
		left, right := splitBox(pix, boxes[bi])
		boxes[bi] = left
		boxes = append(boxes, right)
	}
	pal := make([]rgb, len(boxes))
	for color, box := range boxes {
		if len(box) == 0 {
			continue
		}
		var r, g, b, n int
		for _, i := range box {
			o := i * 4
			r += int(pix[o])
			g += int(pix[o+1])
			b += int(pix[o+2])
			n++
			idx[i] = color
		}
		pal[color] = rgb{byte(r / n), byte(g / n), byte(b / n)}
	}
	return pal, idx
}

func channelSpan(pix []byte, box []int) int {
	min := [3]int{255, 255, 255}
	max := [3]int{0, 0, 0}
	for _, i := range box {
		o := i * 4
		for c := 0; c < 3; c++ {
			v := int(pix[o+c])
			if v < min[c] {
				min[c] = v
			}
			if v > max[c] {
				max[c] = v
			}
		}
	}
	best := max[0] - min[0]
	for c := 1; c < 3; c++ {
		if d := max[c] - min[c]; d > best {
			best = d
		}
	}
	return best
}

func splitBox(pix []byte, box []int) (left, right []int) {
	min := [3]int{255, 255, 255}
	max := [3]int{0, 0, 0}
	for _, i := range box {
		o := i * 4
		for c := 0; c < 3; c++ {
			v := int(pix[o+c])
			if v < min[c] {
				min[c] = v
			}
			if v > max[c] {
				max[c] = v
			}
		}
	}
	ch := 0
	best := max[0] - min[0]
	for c := 1; c < 3; c++ {
		if d := max[c] - min[c]; d > best {
			best = d
			ch = c
		}
	}
	sort.SliceStable(box, func(a, b int) bool {
		return pix[box[a]*4+ch] < pix[box[b]*4+ch]
	})
	mid := len(box) / 2
	if mid < 1 {
		mid = 1
	}
	left = append([]int(nil), box[:mid]...)
	right = append([]int(nil), box[mid:]...)
	return left, right
}
