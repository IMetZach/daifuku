package input

import "testing"

func TestParserBytes(t *testing.T) {
	cases := []struct {
		name string
		in   string
		want []Key
	}{
		{name: "runes", in: "ab", want: []Key{{Code: KeyRune, Rune: 'a'}, {Code: KeyRune, Rune: 'b'}}},
		{name: "utf8", in: "あ", want: []Key{{Code: KeyRune, Rune: 'あ'}}},
		{name: "cr", in: "\r", want: []Key{{Code: KeyEnter}}},
		{name: "lf", in: "\n", want: []Key{{Code: KeyEnter}}},
		{name: "crlf", in: "\r\n", want: []Key{{Code: KeyEnter}}},
		{name: "tab", in: "\t", want: []Key{{Code: KeyTab}}},
		{name: "backspace del", in: "\x7f", want: []Key{{Code: KeyBackspace}}},
		{name: "backspace bs", in: "\x08", want: []Key{{Code: KeyBackspace}}},
		{name: "ctrl-c", in: "\x03", want: []Key{{Code: KeyRune, Rune: 'c', Mod: ModCtrl}}},
		{name: "ctrl-a", in: "\x01", want: []Key{{Code: KeyRune, Rune: 'a', Mod: ModCtrl}}},
		{name: "ctrl-space", in: "\x00", want: []Key{{Code: KeyRune, Rune: ' ', Mod: ModCtrl}}},
		{name: "up", in: "\x1b[A", want: []Key{{Code: KeyUp}}},
		{name: "down", in: "\x1b[B", want: []Key{{Code: KeyDown}}},
		{name: "right", in: "\x1b[C", want: []Key{{Code: KeyRight}}},
		{name: "left", in: "\x1b[D", want: []Key{{Code: KeyLeft}}},
		{name: "home", in: "\x1b[H", want: []Key{{Code: KeyHome}}},
		{name: "end", in: "\x1b[F", want: []Key{{Code: KeyEnd}}},
		{name: "ss3 up", in: "\x1bOA", want: []Key{{Code: KeyUp}}},
		{name: "ss3 f1", in: "\x1bOP", want: []Key{{Code: KeyF1}}},
		{name: "delete", in: "\x1b[3~", want: []Key{{Code: KeyDelete}}},
		{name: "pgup", in: "\x1b[5~", want: []Key{{Code: KeyPgUp}}},
		{name: "f5", in: "\x1b[15~", want: []Key{{Code: KeyF5}}},
		{name: "ctrl-up", in: "\x1b[1;5A", want: []Key{{Code: KeyUp, Mod: ModCtrl}}},
		{name: "shift-tab", in: "\x1b[Z", want: []Key{{Code: KeyTab, Mod: ModShift}}},
		{name: "alt-a", in: "\x1ba", want: []Key{{Code: KeyRune, Rune: 'a', Mod: ModAlt}}},
		{name: "alt-hiragana", in: "\x1bあ", want: []Key{{Code: KeyRune, Rune: 'あ', Mod: ModAlt}}},
		{name: "kitty a", in: "\x1b[97u", want: []Key{{Code: KeyRune, Rune: 'a'}}},
		{name: "mixed", in: "q\x1b[A", want: []Key{{Code: KeyRune, Rune: 'q'}, {Code: KeyUp}}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			p := NewParser()
			got := p.Push([]byte(tc.in))
			if p.Pending() {
				t.Fatal("parser still pending")
			}
			assertKeys(t, got, tc.want)
		})
	}
}

func TestParserSplitCSI(t *testing.T) {
	p := NewParser()
	if keys := p.Push([]byte{0x1b, '['}); len(keys) != 0 || !p.Pending() {
		t.Fatalf("keys %v pending %v", keys, p.Pending())
	}
	got := p.Push([]byte{'A'})
	assertKeys(t, got, []Key{{Code: KeyUp}})
	if p.Pending() {
		t.Fatal("pending after complete sequence")
	}
}

func TestParserPartialUTF8(t *testing.T) {
	p := NewParser()
	if keys := p.Push([]byte{0xe3}); len(keys) != 0 || !p.Pending() {
		t.Fatalf("keys %v pending %v", keys, p.Pending())
	}
	got := p.Push([]byte{0x81, 0x82})
	assertKeys(t, got, []Key{{Code: KeyRune, Rune: 'あ'}})
}

func TestParserFlushEscape(t *testing.T) {
	p := NewParser()
	if keys := p.Push([]byte{0x1b}); len(keys) != 0 || !p.Pending() {
		t.Fatal("lone ESC should wait")
	}
	got := p.Flush()
	assertKeys(t, got, []Key{{Code: KeyEscape}})
	if p.Pending() {
		t.Fatal("still pending")
	}

	p = NewParser()
	p.Push([]byte("\x1b["))
	got = p.Flush()
	assertKeys(t, got, []Key{{Code: KeyEscape}, {Code: KeyRune, Rune: '['}})
}

func TestParserDropsPrivateCSI(t *testing.T) {
	p := NewParser()
	got := p.Push([]byte("\x1b[<0;1;1M"))
	if len(got) != 0 || p.Pending() {
		t.Fatalf("mouse CSI should be dropped, got %v pending %v", got, p.Pending())
	}
	got = p.Push([]byte("x"))
	assertKeys(t, got, []Key{{Code: KeyRune, Rune: 'x'}})
}

func TestTerminfoSequenceOverrides(t *testing.T) {
	p := NewParser()
	// Linux console home is CSI 1 ~, which the built-in decoder already
	// maps. A description-specific string still has to win when it differs.
	p.AddSequence("\x1b[[A", Key{Code: KeyF1})
	got := p.Push([]byte("\x1b[[A"))
	assertKeys(t, got, []Key{{Code: KeyF1}})
}

func TestKittyGraphicsReplyIsNotAKey(t *testing.T) {
	p := NewParser()
	got := p.Push([]byte("a\x1b_Gi=1;OK\x1b\\b"))
	assertKeys(t, got, []Key{{Code: KeyRune, Rune: 'a'}, {Code: KeyRune, Rune: 'b'}})
	// An unfinished APC waits, and flush turns it into Alt-_.
	p = NewParser()
	if keys := p.Push([]byte("\x1b_")); len(keys) != 0 || !p.Pending() {
		t.Fatalf("pending APC keys %#v pending %v", keys, p.Pending())
	}
	flushed := p.Flush()
	assertKeys(t, flushed, []Key{{Code: KeyRune, Rune: '_', Mod: ModAlt}})
}

func TestKeyHelpers(t *testing.T) {
	k := Key{Code: KeyRune, Rune: 'c', Mod: ModCtrl}
	if !k.IsCtrl('c') || !k.IsCtrl('C') {
		t.Fatal("IsCtrl")
	}
	if k.String() != "ctrl-c" {
		t.Fatalf("string %q", k.String())
	}
	up := Key{Code: KeyUp, Mod: ModShift | ModAlt}
	if up.String() != "alt-shift-up" {
		t.Fatalf("string %q", up.String())
	}
	if (Key{Code: KeyRune, Rune: ' '}).String() != "space" {
		t.Fatal("space")
	}
	if KeyF5.String() != "f5" || KeyEnter.String() != "enter" {
		t.Fatal("code string")
	}
}

func assertKeys(t *testing.T, got, want []Key) {
	t.Helper()
	if len(got) != len(want) {
		t.Fatalf("got %#v want %#v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("key %d got %#v want %#v", i, got[i], want[i])
		}
	}
}
