// Package widgets is the companion widget set for daifuku.
//
// The core module does not import this package. Widgets are built only on
// the public screen and plane API, the same way ncurses ships libmenu,
// libform, and libpanel beside libcurses, and the way notcurses builds its
// widgets on ncplane without putting them in notcurses-core.
//
// Each widget draws into a plane the caller owns and takes input through
// Offer. The caller decides when to Flush. Mouse events are ignored unless
// the screen was opened with WithMouse; mouse tracking is opt-in.
//
// The set follows the widgets listed in notcurses(3): menu, selector,
// multiselector, reel, tree, tabbed, progress bar, plots, reader, and
// file-descriptor / subprocess planes, plus Visual for pictures.
// Subprocess can wait, signal, and optionally take stdin or separate stderr.
// Behavior matches those widgets. FileBrowser is an additional directory
// listing and path picker built on the same plane, Offer, and Draw rules.
// The implementation is original Go, not a translation of the C library.
package widgets
