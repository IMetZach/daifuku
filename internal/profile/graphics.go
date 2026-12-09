package profile

// ApplyGraphics merges a graphics probe into p. A Kitty OK selects Kitty.
// Sixel (DA1 feature 4 or XTSMGRAPHICS) selects Sixel only when the profile
// did not already name a protocol, so an iTerm2 row stays on OSC 1337 when
// the terminal also answers Sixel. Silence never clears a profile default.
// Cell size and the Sixel register count are recorded whenever the reply
// carries them.
//
// tmux with a positive protocol wraps sequences and, for Kitty, uses
// Unicode placeholders. Those cells survive a tmux redraw; a cursor
// placement does not. GNU screen is left alone: this function does not
// turn graphics on for it unless a reply actually arrived, and Open does
// not probe screen.
func ApplyGraphics(p Profile, r Replies) Profile {
	if r.Kitty {
		p.Graphics = GraphicsKitty
	} else if r.Sixel && p.Graphics == GraphicsNone {
		p.Graphics = GraphicsSixel
	}
	if r.SixelColors > 0 {
		p.SixelColors = r.SixelColors
	}
	if r.CellW > 0 && r.CellH > 0 {
		p.CellPxW, p.CellPxH = r.CellW, r.CellH
	}
	if p.Name == "tmux" && p.Graphics != GraphicsNone {
		p.Passthrough = true
		p.Placeholders = p.Graphics == GraphicsKitty
	}
	return p
}

// ForceGraphics is the explicit override. It wins over the profile and
// over a probe. GraphicsNone clears a detected protocol. A Kitty override
// inside tmux uses placeholders and passthrough; Sixel and iTerm2 inside
// tmux use passthrough only. Other profiles emit the protocol directly.
func ForceGraphics(p Profile, g Graphics) Profile {
	switch g {
	case GraphicsNone:
		p.Graphics = GraphicsNone
		p.Placeholders = false
		p.Passthrough = false
	case GraphicsKitty:
		p.Graphics = GraphicsKitty
		if p.Name == "tmux" {
			p.Passthrough = true
			p.Placeholders = true
		} else {
			p.Passthrough = false
			p.Placeholders = false
		}
	case GraphicsSixel, GraphicsITerm2:
		p.Graphics = g
		p.Placeholders = false
		p.Passthrough = p.Name == "tmux"
	}
	return p
}
