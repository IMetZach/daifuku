package term

import (
	"testing"

	"github.com/IMetZach/daifuku/internal/input"
)

func TestEncodeKeysMatchParser(t *testing.T) {
	var enc Encoder
	cases := []struct {
		name string
		key  KeyRecord
		code input.Code
		mod  input.Mod
		r    rune
	}{
		{name: "letter", key: KeyRecord{Down: true, Rune: 'a'}, code: input.KeyRune, r: 'a'},
		{name: "ctrl-c", key: KeyRecord{Down: true, Rune: 'c', Ctrl: true}, code: input.KeyRune, r: 'c', mod: input.ModCtrl},
		{name: "up", key: KeyRecord{Down: true, VK: vkUp}, code: input.KeyUp},
		{name: "shift-up", key: KeyRecord{Down: true, VK: vkUp, Shift: true}, code: input.KeyUp, mod: input.ModShift},
		{name: "ctrl-left", key: KeyRecord{Down: true, VK: vkLeft, Ctrl: true}, code: input.KeyLeft, mod: input.ModCtrl},
		{name: "f5", key: KeyRecord{Down: true, VK: vkF1 + 4}, code: input.KeyF5},
		{name: "shift-tab", key: KeyRecord{Down: true, VK: vkTab, Shift: true}, code: input.KeyTab, mod: input.ModShift},
		{name: "cjk", key: KeyRecord{Down: true, Rune: 'あ'}, code: input.KeyRune, r: 'あ'},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			p := input.NewParser()
			got := p.PushReports(enc.Key(tc.key))
			if len(got) != 1 || got[0].Kind != input.ReportKey {
				t.Fatalf("%q → %#v", enc.Key(tc.key), got)
			}
			k := got[0].Key
			if k.Code != tc.code || k.Mod != tc.mod || k.Rune != tc.r {
				t.Fatalf("key %+v", k)
			}
		})
	}
	if enc.Key(KeyRecord{Down: false, Rune: 'a'}) != nil {
		t.Fatal("release should be silent")
	}
}

func TestEncodeMouseIsOptIn(t *testing.T) {
	var enc Encoder
	press := PointerRecord{X: 2, Y: 3, Buttons: buttonLeft}
	if enc.Pointer(press) != nil {
		t.Fatal("mouse off should not encode")
	}
	enc.Mouse = true
	b := enc.Pointer(press)
	p := input.NewParser()
	got := p.PushReports(b)
	if len(got) != 1 || got[0].Kind != input.ReportMouse {
		t.Fatalf("%q → %#v", b, got)
	}
	m := got[0].Mouse
	if m.X != 2 || m.Y != 3 || m.Button != input.ButtonLeft || m.Action != input.MousePress {
		t.Fatalf("%+v", m)
	}
	rel := enc.Pointer(PointerRecord{X: 2, Y: 3})
	got = p.PushReports(rel)
	if len(got) != 1 || got[0].Mouse.Action != input.MouseRelease {
		t.Fatalf("release %#v", got)
	}
	enc.Motion = true
	got = p.PushReports(enc.Pointer(PointerRecord{X: 1, Y: 1, Moved: true}))
	if len(got) != 1 || got[0].Mouse.Action != input.MouseMove {
		t.Fatalf("move %#v", got)
	}
	got = p.PushReports(enc.Pointer(PointerRecord{X: 4, Y: 0, Wheel: 1}))
	if len(got) != 1 || got[0].Mouse.Button != input.ButtonWheelUp {
		t.Fatalf("wheel %#v", got)
	}
}

func TestEncodeFocus(t *testing.T) {
	p := input.NewParser()
	got := p.PushReports(Focus(false))
	if len(got) != 1 || got[0].Kind != input.ReportFocus || got[0].Focused {
		t.Fatalf("%#v", got)
	}
}
