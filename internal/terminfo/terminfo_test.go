package terminfo

import (
	"os"
	"testing"

	"github.com/IMetZach/daifuku/internal/input"
)

func TestLoadXtermKeys(t *testing.T) {
	if _, err := os.Stat("/usr/share/terminfo/x/xterm-256color"); err != nil {
		t.Skip("no xterm-256color terminfo")
	}
	t.Setenv("TERMINFO", "")
	seqs, err := Load("xterm-256color")
	if err != nil {
		t.Fatal(err)
	}
	got := map[input.Code]string{}
	for _, s := range seqs {
		got[s.Key.Code] = s.Bytes
	}
	if got[input.KeyUp] != "\x1bOA" || got[input.KeyLeft] != "\x1bOD" || got[input.KeyF1] != "\x1bOP" {
		t.Fatalf("%q", got)
	}
	if got[input.KeyHome] != "\x1bOH" || got[input.KeyDelete] != "\x1b[3~" {
		t.Fatalf("editing keys %q", got)
	}
}

func TestLoadMissingIsEmpty(t *testing.T) {
	t.Setenv("TERMINFO", t.TempDir())
	t.Setenv("TERMINFO_DIRS", "")
	seqs, err := Load("not-a-real-terminal-name")
	if err != nil || len(seqs) != 0 {
		t.Fatalf("seqs %v err %v", seqs, err)
	}
}

func TestRejectsPathTerm(t *testing.T) {
	seqs, err := Load("../xterm")
	if err != nil || seqs != nil {
		t.Fatalf("seqs %v err %v", seqs, err)
	}
}
