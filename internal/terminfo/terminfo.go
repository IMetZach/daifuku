// Package terminfo reads key strings from a compiled terminfo entry.
//
// The overlay is optional. A missing file, a short read, or an unfamiliar
// magic number leaves the built-in parser's sequences in place. String
// capabilities other than keys are ignored. In particular sgr0 is never
// loaded: published sgr0 strings contain SGR 10 and ACS resets (quirks
// Q-SGR-1).
package terminfo

import (
	"encoding/binary"
	"errors"
	"os"
	"path/filepath"
	"strings"

	"github.com/IMetZach/daifuku/internal/input"
)

// String capability indexes from the ncurses Caps file (string section).
// Checked against the system xterm-256color, linux, and screen entries.
const (
	capDelete = 59
	capDown   = 61
	capF1     = 66
	capF10    = 67
	capF2     = 68
	capF3     = 69
	capF4     = 70
	capF5     = 71
	capF6     = 72
	capF7     = 73
	capF8     = 74
	capF9     = 75
	capHome   = 76
	capInsert = 77
	capLeft   = 79
	capPgDown = 81
	capPgUp   = 82
	capRight  = 83
	capUp     = 87
	capEnd    = 164
	capF11    = 216
	capF12    = 217
)

// Sequence is one extra byte string the input parser should recognize.
type Sequence struct {
	Bytes string
	Key   input.Key
}

// Load reads key strings for term. A missing description returns nil, nil.
func Load(term string) ([]Sequence, error) {
	if term == "" || strings.ContainsAny(term, `/\`) {
		return nil, nil
	}
	path, err := find(term)
	if err != nil || path == "" {
		return nil, err
	}
	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, err
	}
	return parse(data)
}

func find(term string) (string, error) {
	var dirs []string
	if d := os.Getenv("TERMINFO"); d != "" {
		dirs = append(dirs, d)
	}
	if home, err := os.UserHomeDir(); err == nil {
		dirs = append(dirs, filepath.Join(home, ".terminfo"))
	}
	if d := os.Getenv("TERMINFO_DIRS"); d != "" {
		dirs = append(dirs, strings.Split(d, ":")...)
	}
	dirs = append(dirs, "/usr/share/terminfo", "/lib/terminfo", "/usr/lib/terminfo")
	subs := []string{term[:1], hexByte(term[0])}
	for _, dir := range dirs {
		if dir == "" {
			continue
		}
		for _, sub := range subs {
			p := filepath.Join(dir, sub, term)
			if st, err := os.Stat(p); err == nil && !st.IsDir() {
				return p, nil
			}
		}
	}
	return "", nil
}

func hexByte(b byte) string {
	const digits = "0123456789abcdef"
	return string([]byte{digits[b>>4], digits[b&0x0f]})
}

func parse(data []byte) ([]Sequence, error) {
	if len(data) < 12 {
		return nil, errors.New("terminfo: short header")
	}
	magic := int16(binary.LittleEndian.Uint16(data[0:2]))
	nameSize := int(int16(binary.LittleEndian.Uint16(data[2:4])))
	nBool := int(int16(binary.LittleEndian.Uint16(data[4:6])))
	nNum := int(int16(binary.LittleEndian.Uint16(data[6:8])))
	nStr := int(int16(binary.LittleEndian.Uint16(data[8:10])))
	strSize := int(int16(binary.LittleEndian.Uint16(data[10:12])))
	if nameSize < 0 || nBool < 0 || nNum < 0 || nStr < 0 || strSize < 0 {
		return nil, errors.New("terminfo: negative count")
	}
	off := 12 + nameSize + nBool
	if off%2 == 1 {
		off++
	}
	numWidth := 2
	if magic == 0x021e {
		numWidth = 4
	} else if magic != 0x011a {
		return nil, errors.New("terminfo: bad magic")
	}
	off += nNum * numWidth
	if off%2 == 1 {
		off++
	}
	if off+nStr*2+strSize > len(data) {
		return nil, errors.New("terminfo: truncated")
	}
	offs := make([]int, nStr)
	for i := 0; i < nStr; i++ {
		offs[i] = int(int16(binary.LittleEndian.Uint16(data[off+i*2:])))
	}
	off += nStr * 2
	table := data[off : off+strSize]
	get := func(i int) string {
		if i < 0 || i >= len(offs) || offs[i] < 0 || offs[i] >= len(table) {
			return ""
		}
		end := offs[i]
		for end < len(table) && table[end] != 0 {
			end++
		}
		return string(table[offs[i]:end])
	}
	type pair struct {
		idx  int
		code input.Code
	}
	pairs := []pair{
		{capUp, input.KeyUp},
		{capDown, input.KeyDown},
		{capLeft, input.KeyLeft},
		{capRight, input.KeyRight},
		{capHome, input.KeyHome},
		{capEnd, input.KeyEnd},
		{capInsert, input.KeyInsert},
		{capDelete, input.KeyDelete},
		{capPgUp, input.KeyPgUp},
		{capPgDown, input.KeyPgDown},
		{capF1, input.KeyF1},
		{capF2, input.KeyF2},
		{capF3, input.KeyF3},
		{capF4, input.KeyF4},
		{capF5, input.KeyF5},
		{capF6, input.KeyF6},
		{capF7, input.KeyF7},
		{capF8, input.KeyF8},
		{capF9, input.KeyF9},
		{capF10, input.KeyF10},
		{capF11, input.KeyF11},
		{capF12, input.KeyF12},
	}
	var out []Sequence
	for _, p := range pairs {
		s := get(p.idx)
		if s == "" {
			continue
		}
		out = append(out, Sequence{Bytes: s, Key: input.Key{Code: p.code}})
	}
	return out, nil
}
