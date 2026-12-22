package daifuku

import (
	"strings"
	"testing"
)

func TestPileOrderAndIndependence(t *testing.T) {
	s, out, _ := openTest(t, 8, 2)
	s.SetString(0, 0, "rootroot", Style{})
	def := s.NewPlane(0, 0, 4, 1)
	def.SetString(0, 0, "DEF!", Style{})
	pile := s.NewPile(2, 0, 4, 1)
	if pile == nil {
		t.Fatal("pile")
	}
	child := pile.NewPlane(0, 0, 4, 1)
	child.SetString(0, 0, "PILE", Style{})
	if err := s.Flush(); err != nil {
		t.Fatal(err)
	}
	body := strings.TrimPrefix(out.String(), enterSeq)
	if !strings.Contains(body, "PILE") {
		t.Fatalf("pile missing: %q", body)
	}
	if def.Pile() != nil {
		t.Fatal("default plane should report a nil pile")
	}
	if child.Pile() != pile {
		t.Fatal("child pile")
	}
	pile.Lower()
	out.Reset()
	if err := s.Flush(); err != nil {
		t.Fatal(err)
	}
	body = strings.TrimPrefix(out.String(), enterSeq)
	if strings.Contains(body, "PILE") {
		t.Fatalf("lowered pile still on top: %q", body)
	}
	if !strings.Contains(body, "F!") && !strings.Contains(body, "DEF!") {
		t.Fatalf("default plane missing after lower: %q", body)
	}
	pile.Raise()
	other := s.NewPile(0, 1, 3, 1)
	op := other.NewPlane(0, 0, 3, 1)
	op.SetBase(Style{})
	op.SetString(0, 0, "OTH", Style{})
	if len(pile.Planes()) < 2 {
		t.Fatalf("planes %d", len(pile.Planes()))
	}
	pile.Close()
	pile.Close()
	out.Reset()
	if err := s.Flush(); err != nil {
		t.Fatal(err)
	}
	body = strings.TrimPrefix(out.String(), enterSeq)
	if strings.Contains(body, "PILE") {
		t.Fatalf("closed pile still visible: %q", body)
	}
	if !strings.Contains(body, "OTH") {
		t.Fatalf("independent pile lost: %q", body)
	}
}

func TestPileResizeAndScreenResize(t *testing.T) {
	s, _, _ := openTest(t, 10, 4)
	pile := s.NewPile(1, 1, 4, 2)
	p := pile.NewPlane(0, 0, 4, 2)
	p.SetString(0, 0, "abcd", Style{})
	p.SetString(3, 0, "あ", Style{})
	pile.Resize(3, 2)
	w, h := pile.Size()
	if w != 3 || h != 2 {
		t.Fatalf("pile size %dx%d", w, h)
	}
	s.applyResize(6, 3)
	rw, rh := s.Size()
	if rw != 6 || rh != 3 {
		t.Fatalf("screen %dx%d", rw, rh)
	}
	if err := s.Flush(); err != nil {
		t.Fatal(err)
	}
	pile.Move(0, 0)
	if err := s.Flush(); err != nil {
		t.Fatal(err)
	}
	n := len(pile.Planes())
	pile.Close()
	if pile.Planes() != nil {
		t.Fatal("closed pile still lists planes")
	}
	if n < 2 {
		t.Fatal("expected pile planes before close")
	}
	if s.NewPlane(0, 0, 2, 1) == nil {
		t.Fatal("default pile broken after extra pile close")
	}
}

func TestPileNoLeakAfterClose(t *testing.T) {
	s, out, _ := openTest(t, 6, 2)
	s.SetString(0, 0, "keep", Style{})
	for i := 0; i < 8; i++ {
		pile := s.NewPile(0, 0, 4, 1)
		ch := pile.NewPlane(0, 0, 4, 1)
		ch.SetString(0, 0, "gone", Style{})
		pile.Close()
	}
	if err := s.Flush(); err != nil {
		t.Fatal(err)
	}
	body := strings.TrimPrefix(out.String(), enterSeq)
	if strings.Contains(body, "gone") {
		t.Fatalf("closed piles leaked: %q", body)
	}
	if !strings.Contains(body, "keep") {
		t.Fatalf("root lost: %q", body)
	}
	if len(s.piles) != 0 {
		t.Fatalf("piles left %d", len(s.piles))
	}
}
