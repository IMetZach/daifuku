package widgets

import (
	"image"
	"image/draw"
)

// ScaleMode selects how a picture maps onto a plane.
type ScaleMode int

const (
	// ScaleNone keeps one image pixel per terminal pixel and clips the
	// rest. The bitmap is padded out to a whole number of cells so the
	// terminal does not rescale it when the cell size is known.
	ScaleNone ScaleMode = iota
	// ScaleFit fits the picture inside the plane and keeps the aspect
	// ratio. Empty cells stay transparent.
	ScaleFit
	// ScaleStretch fills the plane, ignoring the aspect ratio.
	ScaleStretch
	// ScaleCells fits the picture to a whole-cell rectangle, as large as
	// it can be without changing the aspect ratio more than the cell grid
	// forces, and centers that rectangle.
	ScaleCells
)

func layoutImage(src image.Image, cols, rows, cellW, cellH int, mode ScaleMode) (dst *image.NRGBA, ox, oy, dw, dh int) {
	if cols < 1 {
		cols = 1
	}
	if rows < 1 {
		rows = 1
	}
	if cellW < 1 {
		cellW = 8
	}
	if cellH < 1 {
		cellH = 16
	}
	sb := src.Bounds()
	sw, sh := sb.Dx(), sb.Dy()
	if sw < 1 {
		sw = 1
	}
	if sh < 1 {
		sh = 1
	}
	maxW, maxH := cols*cellW, rows*cellH
	switch mode {
	case ScaleStretch:
		return resizeNearest(src, maxW, maxH), 0, 0, cols, rows
	case ScaleFit:
		fw, fh := fitBox(sw, sh, maxW, maxH)
		scaled := resizeNearest(src, fw, fh)
		dst = image.NewNRGBA(image.Rect(0, 0, maxW, maxH))
		oxp := (maxW - fw) / 2
		oyp := (maxH - fh) / 2
		draw.Draw(dst, image.Rect(oxp, oyp, oxp+fw, oyp+fh), scaled, scaled.Bounds().Min, draw.Over)
		return dst, 0, 0, cols, rows
	case ScaleCells:
		cw, ch := fitCells(sw, sh, cols, rows)
		dst = resizeNearest(src, cw*cellW, ch*cellH)
		return dst, (cols - cw) / 2, (rows - ch) / 2, cw, ch
	default:
		pw, ph := sw, sh
		if pw > maxW {
			pw = maxW
		}
		if ph > maxH {
			ph = maxH
		}
		cw := (pw + cellW - 1) / cellW
		ch := (ph + cellH - 1) / cellH
		if cw < 1 {
			cw = 1
		}
		if ch < 1 {
			ch = 1
		}
		if cw > cols {
			cw = cols
		}
		if ch > rows {
			ch = rows
		}
		dst = image.NewNRGBA(image.Rect(0, 0, cw*cellW, ch*cellH))
		for y := 0; y < ph && y < ch*cellH; y++ {
			for x := 0; x < pw && x < cw*cellW; x++ {
				dst.Set(x, y, src.At(sb.Min.X+x, sb.Min.Y+y))
			}
		}
		return dst, 0, 0, cw, ch
	}
}

func resizeNearest(src image.Image, w, h int) *image.NRGBA {
	if w < 1 {
		w = 1
	}
	if h < 1 {
		h = 1
	}
	dst := image.NewNRGBA(image.Rect(0, 0, w, h))
	sb := src.Bounds()
	sw, sh := sb.Dx(), sb.Dy()
	if sw < 1 {
		sw = 1
	}
	if sh < 1 {
		sh = 1
	}
	for y := 0; y < h; y++ {
		sy := sb.Min.Y + y*sh/h
		for x := 0; x < w; x++ {
			sx := sb.Min.X + x*sw/w
			dst.Set(x, y, src.At(sx, sy))
		}
	}
	return dst
}

func fitBox(sw, sh, maxW, maxH int) (int, int) {
	if sw < 1 {
		sw = 1
	}
	if sh < 1 {
		sh = 1
	}
	if sw*maxH <= sh*maxW {
		h := maxH
		w := sw * maxH / sh
		if w < 1 {
			w = 1
		}
		if w > maxW {
			w = maxW
		}
		return w, h
	}
	w := maxW
	h := sh * maxW / sw
	if h < 1 {
		h = 1
	}
	if h > maxH {
		h = maxH
	}
	return w, h
}

func fitCells(sw, sh, cols, rows int) (int, int) {
	bestC, bestR := 1, 1
	bestErr := 1e9
	bestArea := 0
	aspect := float64(sw) / float64(sh)
	for c := 1; c <= cols; c++ {
		r := int(float64(c)/aspect + 0.5)
		if r < 1 {
			r = 1
		}
		if r > rows {
			r = rows
		}
		err := float64(c)/float64(r) - aspect
		if err < 0 {
			err = -err
		}
		area := c * r
		if err < bestErr-1e-9 || (err <= bestErr+1e-9 && area > bestArea) {
			bestErr = err
			bestArea = area
			bestC, bestR = c, r
		}
	}
	return bestC, bestR
}
