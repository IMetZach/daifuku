package caps

import "fmt"

// CUP is cursor position, 1-based row and column, matching ECMA-48 CUP.
func CUP(row, col int) string {
	return fmt.Sprintf("\x1b[%d;%dH", row, col)
}

// CUF moves the cursor forward n columns. n <= 0 yields an empty string.
func CUF(n int) string {
	switch {
	case n <= 0:
		return ""
	case n == 1:
		return "\x1b[C"
	default:
		return fmt.Sprintf("\x1b[%dC", n)
	}
}

// CUB moves the cursor back n columns.
func CUB(n int) string {
	switch {
	case n <= 0:
		return ""
	case n == 1:
		return "\x1b[D"
	default:
		return fmt.Sprintf("\x1b[%dD", n)
	}
}

// CUD moves the cursor down n rows.
func CUD(n int) string {
	switch {
	case n <= 0:
		return ""
	case n == 1:
		return "\x1b[B"
	default:
		return fmt.Sprintf("\x1b[%dB", n)
	}
}

// CUU moves the cursor up n rows.
func CUU(n int) string {
	switch {
	case n <= 0:
		return ""
	case n == 1:
		return "\x1b[A"
	default:
		return fmt.Sprintf("\x1b[%dA", n)
	}
}
