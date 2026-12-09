package gfx

import (
	"bytes"
	"encoding/base64"
	"image"
	"image/png"
	"strings"
	"testing"
)

func TestITermGolden(t *testing.T) {
	// A 1x1 PNG with compression disabled is a stable payload.
	img := image.NewNRGBA(image.Rect(0, 0, 1, 1))
	img.Pix = []byte{255, 0, 0, 255}
	var buf bytes.Buffer
	enc := png.Encoder{CompressionLevel: png.NoCompression}
	if err := enc.Encode(&buf, img); err != nil {
		t.Fatal(err)
	}
	pngBytes := buf.Bytes()
	got := string(EncodeITerm(pngBytes, 3, 2, false))
	prefix := "\x1b]1337;File=inline=1;size=" + itoa(len(pngBytes)) + ";width=3;height=2;preserveAspectRatio=0:"
	if !strings.HasPrefix(got, prefix) || !strings.HasSuffix(got, "\x07") {
		t.Fatalf("osc %q", got)
	}
	payload := strings.TrimSuffix(strings.TrimPrefix(got, prefix), "\x07")
	raw, err := base64.StdEncoding.DecodeString(payload)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(raw, pngBytes) {
		t.Fatal("payload is not the PNG")
	}
	// The whole sequence, including the base64, is the golden.
	want := prefix + base64.StdEncoding.EncodeToString(pngBytes) + "\x07"
	if got != want {
		t.Fatalf("golden mismatch %d vs %d", len(got), len(want))
	}

	kept := string(EncodeITerm(pngBytes, 3, 2, true))
	if !strings.Contains(kept, "preserveAspectRatio=1:") {
		t.Fatalf("aspect %q", kept)
	}
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	var b [16]byte
	i := len(b)
	for n > 0 {
		i--
		b[i] = byte('0' + n%10)
		n /= 10
	}
	return string(b[i:])
}
