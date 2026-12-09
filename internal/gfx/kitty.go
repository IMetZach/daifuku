package gfx

import (
	"encoding/base64"
	"strconv"
	"strings"
)

// KittyChunk is the maximum base64 payload of one Kitty graphics APC.
// Every chunk but the last is this size, and this size is a multiple of 4.
const KittyChunk = 4096

// Placeholder is the Kitty Unicode placeholder for image id at cell column
// and row inside the virtual placement (both zero-based). The returned
// color is the 24-bit id: R is the high byte, B is the low byte. ok is
// false when col, row, or the id's high byte is outside the diacritic table.
//
// The cluster is U+10EEEE plus the row diacritic, the column diacritic, and
// a third diacritic when the id does not fit in 24 bits. Kitty draws that
// cluster as one cell. Callers must store it as width 1; the Unicode width
// tables call U+10EEEE wide.
func Placeholder(id uint32, col, row int) (cluster string, r, g, b uint8, ok bool) {
	if col < 0 || row < 0 || col >= len(diacritics) || row >= len(diacritics) {
		return "", 0, 0, 0, false
	}
	hi := int(id >> 24)
	if hi >= len(diacritics) {
		return "", 0, 0, 0, false
	}
	var bld strings.Builder
	bld.WriteRune(0x10EEEE)
	bld.WriteRune(diacritics[row])
	bld.WriteRune(diacritics[col])
	if hi != 0 {
		bld.WriteRune(diacritics[hi])
	}
	low := id & 0xFFFFFF
	return bld.String(), uint8(low >> 16), uint8(low >> 8), uint8(low), true
}

// KittyTransmit encodes an RGBA image (8 bits per channel, non-premultiplied)
// as one or more direct-transmission APCs. quiet 2 suppresses terminal
// replies. The image is not placed; call KittyPlace or KittyVirtual.
func KittyTransmit(id uint32, pixW, pixH int, rgba []byte, quiet int) ([]byte, error) {
	if pixW < 1 || pixH < 1 || len(rgba) != pixW*pixH*4 {
		return nil, errSize
	}
	keys := joinKeys(
		"a=t",
		"f=32",
		"s="+strconv.Itoa(pixW),
		"v="+strconv.Itoa(pixH),
		"i="+strconv.FormatUint(uint64(id), 10),
		quietKey(quiet),
	)
	return writeChunks(keys, rgba), nil
}

// KittyPlace displays an already transmitted image at the current cursor,
// in a cols-by-rows cell rectangle, at z. Negative z is under text.
// C=1 keeps the cursor where it is. quiet 2 suppresses the acknowledgement.
func KittyPlace(id, placement uint32, cols, rows, z, quiet int) []byte {
	keys := joinKeys(
		"a=p",
		"i="+strconv.FormatUint(uint64(id), 10),
		"p="+strconv.FormatUint(uint64(placement), 10),
		quietKey(quiet),
		"C=1",
		"c="+strconv.Itoa(cols),
		"r="+strconv.Itoa(rows),
		"z="+strconv.Itoa(z),
	)
	return writeSimple(keys)
}

// KittyVirtual creates a Unicode-placeholder placement. The image is shown
// where the screen prints Placeholder cells, not at the cursor.
func KittyVirtual(id uint32, cols, rows, quiet int) []byte {
	keys := joinKeys(
		"a=p",
		"U=1",
		"i="+strconv.FormatUint(uint64(id), 10),
		quietKey(quiet),
		"c="+strconv.Itoa(cols),
		"r="+strconv.Itoa(rows),
	)
	return writeSimple(keys)
}

// KittyDelete removes one image. free also releases the stored pixels.
func KittyDelete(id uint32, free bool, quiet int) []byte {
	which := "d=i"
	if free {
		which = "d=I"
	}
	return writeSimple(joinKeys(
		"a=d",
		which,
		"i="+strconv.FormatUint(uint64(id), 10),
		quietKey(quiet),
	))
}

// KittyDeleteAll removes every visible placement. free also releases pixels.
func KittyDeleteAll(free bool, quiet int) []byte {
	which := "d=a"
	if free {
		which = "d=A"
	}
	return writeSimple(joinKeys("a=d", which, quietKey(quiet)))
}

// KittyDeleteZ removes placements on one z-index. free also releases pixels
// that no longer have a placement.
func KittyDeleteZ(z int, free bool, quiet int) []byte {
	which := "d=z"
	if free {
		which = "d=Z"
	}
	return writeSimple(joinKeys(
		"a=d",
		which,
		"z="+strconv.Itoa(z),
		quietKey(quiet),
	))
}

// KittyQuery is the support query (a=q) with a 1x1 RGB payload. A terminal
// that implements the protocol answers before DA1. The image is not stored.
func KittyQuery() []byte {
	return []byte("\x1b_Gi=31,s=1,v=1,a=q,t=d,f=24;AAAA\x1b\\")
}

// KittyPlaceholderQuery asks whether transmit-and-display supports Unicode
// placeholders (e=T,U=1). A reply that echoes U=1 means it does.
func KittyPlaceholderQuery() []byte {
	return []byte("\x1b_Ga=q,i=32,e=T,U=1\x1b\\")
}

func quietKey(quiet int) string {
	if quiet <= 0 {
		return ""
	}
	return "q=" + strconv.Itoa(quiet)
}

func joinKeys(parts ...string) string {
	var b strings.Builder
	for _, p := range parts {
		if p == "" {
			continue
		}
		if b.Len() > 0 {
			b.WriteByte(',')
		}
		b.WriteString(p)
	}
	return b.String()
}

func writeSimple(keys string) []byte {
	var b strings.Builder
	b.WriteString("\x1b_G")
	b.WriteString(keys)
	b.WriteString("\x1b\\")
	return []byte(b.String())
}

func writeChunks(keys string, raw []byte) []byte {
	enc := base64.StdEncoding.EncodeToString(raw)
	var b strings.Builder
	if len(enc) <= KittyChunk {
		b.WriteString("\x1b_G")
		b.WriteString(keys)
		b.WriteString(",m=0;")
		b.WriteString(enc)
		b.WriteString("\x1b\\")
		return []byte(b.String())
	}
	b.WriteString("\x1b_G")
	b.WriteString(keys)
	b.WriteString(",m=1;")
	b.WriteString(enc[:KittyChunk])
	b.WriteString("\x1b\\")
	rest := enc[KittyChunk:]
	for len(rest) > KittyChunk {
		b.WriteString("\x1b_Gm=1;")
		b.WriteString(rest[:KittyChunk])
		b.WriteString("\x1b\\")
		rest = rest[KittyChunk:]
	}
	b.WriteString("\x1b_Gm=0;")
	b.WriteString(rest)
	b.WriteString("\x1b\\")
	return []byte(b.String())
}
