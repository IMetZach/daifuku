package caps

import "testing"

func TestXTermEnterExit(t *testing.T) {
	set := XTerm()
	if got, want := set.Enter(), "\x1b[?1049h\x1b[?25l\x1b[0m\x1b[2J\x1b[H"; got != want {
		t.Fatalf("enter %q", got)
	}
	if got, want := set.Exit(), "\x1b[0m\x1b[?25h\x1b[?1049l"; got != want {
		t.Fatalf("exit %q", got)
	}
	if got, want := set.FullClear(), "\x1b[0m\x1b[2J\x1b[H"; got != want {
		t.Fatalf("clear %q", got)
	}
}

func TestCursorMoves(t *testing.T) {
	if got, want := CUP(1, 1), "\x1b[1;1H"; got != want {
		t.Fatalf("cup %q", got)
	}
	if got, want := CUF(1), "\x1b[C"; got != want {
		t.Fatalf("cuf1 %q", got)
	}
	if got, want := CUF(4), "\x1b[4C"; got != want {
		t.Fatalf("cuf %q", got)
	}
	if CUF(0) != "" || CUB(0) != "" || CUD(0) != "" || CUU(0) != "" {
		t.Fatal("zero move should be empty")
	}
	if got, want := CUB(1), "\x1b[D"; got != want {
		t.Fatalf("cub %q", got)
	}
	if got, want := CUD(1), "\x1b[B"; got != want {
		t.Fatalf("cud %q", got)
	}
	if got, want := CUU(2), "\x1b[2A"; got != want {
		t.Fatalf("cuu %q", got)
	}
}
