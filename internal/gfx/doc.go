// Package gfx encodes terminal graphics protocols and parses their replies.
//
// The three protocols are the Kitty graphics protocol (transmit, place,
// delete, z-index, chunked base64, and Unicode placeholders), DEC Sixel
// with a pure-Go palette quantizer, and iTerm2 inline images (OSC 1337),
// which WezTerm also accepts. Nothing here touches the terminal. The screen
// writes the bytes and decides which protocol to use.
//
// Encoders are deterministic: the same input produces the same bytes, which
// is what the golden tests lock in.
package gfx
