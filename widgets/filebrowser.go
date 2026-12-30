package widgets

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/IMetZach/daifuku"
)

// FileSelectMode is which listing entries a FileBrowser can confirm.
type FileSelectMode int

const (
	// FileSelectFiles confirms files. Enter on a directory opens it.
	FileSelectFiles FileSelectMode = iota
	// FileSelectDirs confirms directories. Right opens a directory.
	FileSelectDirs
	// FileSelectBoth confirms files or directories. Right opens a directory.
	FileSelectBoth
)

// FileEntry is one row of a FileBrowser listing.
//
// Err is set when the name was listed but the entry could not be fully
// read. The browser still shows the row and does not panic.
type FileEntry struct {
	Name    string
	Path    string
	IsDir   bool
	Size    int64
	Mode    os.FileMode
	ModTime time.Time
	Err     error
}

// FileFilter reports whether an entry should stay in the listing.
// Directories that fail the filter are omitted, so a caller that wants
// to keep navigation should return true for directories it still needs.
type FileFilter func(FileEntry) bool

// FileBrowserOptions configures a FileBrowser. Root is the starting
// directory; empty means the process working directory. If Root names a
// file, the browser opens that file's directory and highlights the file.
// A zero Style selects the widget default. HideMeta leaves out the size
// and time columns even when the plane is wide enough to show them.
type FileBrowserOptions struct {
	Root       string
	Mode       FileSelectMode
	ShowHidden bool
	HideMeta   bool
	Extensions []string
	Filter     FileFilter
	Body       daifuku.Style
	Focus      daifuku.Style
	Path       daifuku.Style
	Directory  daifuku.Style
	File       daifuku.Style
	Error      daifuku.Style
	FilterLine daifuku.Style
	Meta       daifuku.Style
}

// FileBrowser lists a directory and lets the caller confirm or cancel a
// path. It draws into a plane the caller owns.
//
// Up, Down, j, and k move the highlight. Page Up, Page Down, Home, and
// End scroll. Right opens a directory. Left and Backspace open the parent.
// Enter confirms according to Mode: in file mode a directory is opened
// instead, and Enter on ".." opens the parent. Space confirms the current
// directory in directory and both modes. Slash starts a live name filter.
// Period toggles hidden files when the filter is not accepting characters.
// Escape cancels, or clears an active filter first. Focus highlights a
// named row in the current listing, including directories and "..". A
// click selects a row, a second click on the same row activates it, and
// the wheel moves the highlight, when mouse tracking is on.
type FileBrowser struct {
	plane     *daifuku.Plane
	opts      FileBrowserOptions
	cwd       string
	all       []FileEntry
	view      []FileEntry
	index     int
	top       int
	query     string
	filtering bool
	showHid   bool
	err       error
	done      bool
	confirmed bool
	result    string
	rows      []cellRect
}

// NewFileBrowser builds a browser on plane. The plane is not closed.
// A missing or unreadable Root is reported by Err after construction;
// the constructor itself fails only when plane is nil.
func NewFileBrowser(plane *daifuku.Plane, opts FileBrowserOptions) (*FileBrowser, error) {
	if plane == nil {
		return nil, ErrNilPlane
	}
	b := &FileBrowser{plane: plane, opts: opts, showHid: opts.ShowHidden}
	b.opts.Body = defaultStyle(opts.Body, daifuku.Style{})
	b.opts.Focus = defaultStyle(opts.Focus, daifuku.Style{}.WithAttr(daifuku.Reverse))
	b.opts.Path = defaultStyle(opts.Path, daifuku.Style{}.WithAttr(daifuku.Bold).WithFG(daifuku.Indexed(daifuku.Cyan)))
	b.opts.Directory = defaultStyle(opts.Directory, daifuku.Style{}.WithFG(daifuku.Indexed(daifuku.Blue)))
	b.opts.File = defaultStyle(opts.File, daifuku.Style{})
	b.opts.Error = defaultStyle(opts.Error, daifuku.Style{}.WithFG(daifuku.Indexed(daifuku.Red)))
	b.opts.FilterLine = defaultStyle(opts.FilterLine, daifuku.Style{}.WithFG(daifuku.Indexed(daifuku.Cyan)))
	b.opts.Meta = defaultStyle(opts.Meta, daifuku.Style{}.WithAttr(daifuku.Dim))
	start := opts.Root
	if start == "" {
		wd, err := os.Getwd()
		if err != nil {
			b.err = err
			start = "."
		} else {
			start = wd
		}
	}
	abs, err := filepath.Abs(start)
	if err != nil {
		b.err = err
		abs = start
	}
	highlight := ""
	if info, statErr := os.Stat(abs); statErr == nil && !info.IsDir() {
		highlight = filepath.Base(abs)
		abs = filepath.Dir(abs)
	}
	b.cwd = abs
	b.reload()
	if highlight != "" {
		b.focusName(highlight)
	}
	return b, nil
}

// Plane is the plane the browser draws on.
func (b *FileBrowser) Plane() *daifuku.Plane {
	if b == nil {
		return nil
	}
	return b.plane
}

// Close drops hit-test geometry. The caller's plane stays open.
func (b *FileBrowser) Close() {
	if b == nil {
		return
	}
	b.rows = nil
}

// Path is the directory currently listed.
func (b *FileBrowser) Path() string {
	if b == nil {
		return ""
	}
	return b.cwd
}

// Focus highlights the named row in the current listing. Directory
// names and the ".." parent entry are included. It returns false when
// the name is not in the current view, including when a live filter
// hid that row. The listing is not reloaded.
func (b *FileBrowser) Focus(name string) bool {
	if b == nil {
		return false
	}
	for i, e := range b.view {
		if e.Name == name {
			b.index = i
			b.top = reveal(b.index, b.top, b.viewHeight(), len(b.view))
			return true
		}
	}
	return false
}

// Selected is the highlighted listing entry.
func (b *FileBrowser) Selected() (FileEntry, bool) {
	if b == nil || b.index < 0 || b.index >= len(b.view) {
		return FileEntry{}, false
	}
	return b.view[b.index], true
}

// Query is the live name filter, empty when none is applied.
func (b *FileBrowser) Query() string {
	if b == nil {
		return ""
	}
	return b.query
}

// Filtering reports whether slash-filter is still accepting characters.
func (b *FileBrowser) Filtering() bool {
	return b != nil && b.filtering
}

// ShowHidden reports whether names treated as hidden are listed.
func (b *FileBrowser) ShowHidden() bool {
	return b != nil && b.showHid
}

// SetShowHidden lists or hides hidden names and reloads the directory.
func (b *FileBrowser) SetShowHidden(show bool) {
	if b == nil {
		return
	}
	b.showHid = show
	keep := ""
	if e, ok := b.Selected(); ok {
		keep = e.Name
	}
	b.reload()
	if keep != "" {
		b.focusName(keep)
	}
}

// Err is the last listing or navigation error, or nil.
func (b *FileBrowser) Err() error {
	if b == nil {
		return nil
	}
	return b.err
}

// Result reports the picker outcome. done is true after confirm or cancel.
// confirmed is true on confirm; path is the chosen absolute path.
func (b *FileBrowser) Result() (path string, confirmed, done bool) {
	if b == nil {
		return "", false, false
	}
	return b.result, b.confirmed, b.done
}

// Reset clears a confirm or cancel so the browser can be used again.
func (b *FileBrowser) Reset() {
	if b == nil {
		return
	}
	b.done = false
	b.confirmed = false
	b.result = ""
}

// Reload rereads the current directory.
func (b *FileBrowser) Reload() {
	if b == nil {
		return
	}
	keep := ""
	if e, ok := b.Selected(); ok {
		keep = e.Name
	}
	b.reload()
	if keep != "" {
		b.focusName(keep)
	}
}

// SetPath lists dir. A file path opens the parent and highlights the file.
// Failure leaves the previous directory in place and sets Err.
func (b *FileBrowser) SetPath(path string) error {
	if b == nil {
		return ErrNilPlane
	}
	abs, err := filepath.Abs(path)
	if err != nil {
		b.err = err
		return err
	}
	highlight := ""
	info, err := os.Stat(abs)
	if err != nil {
		b.err = err
		return err
	}
	if !info.IsDir() {
		highlight = filepath.Base(abs)
		abs = filepath.Dir(abs)
	}
	if err := b.chdir(abs, ""); err != nil {
		return err
	}
	if highlight != "" {
		b.focusName(highlight)
	}
	return nil
}

// Offer handles one event. It returns true when the browser used it.
// After Result reports done, further events are ignored until Reset.
func (b *FileBrowser) Offer(ev daifuku.Event) bool {
	if b == nil || b.done {
		return false
	}
	if key, ok := keyOf(ev); ok {
		return b.offerKey(key)
	}
	me, ok := ev.(daifuku.MouseEvent)
	if !ok || !mouseEnabled(b.plane) {
		return false
	}
	return b.offerMouse(me)
}

func (b *FileBrowser) offerKey(k daifuku.Key) bool {
	if b.filtering {
		return b.offerFilter(k)
	}
	switch k.Code {
	case daifuku.KeyUp:
		b.move(-1)
		return true
	case daifuku.KeyDown:
		b.move(1)
		return true
	case daifuku.KeyPgUp:
		b.move(-b.viewHeight())
		return true
	case daifuku.KeyPgDown:
		b.move(b.viewHeight())
		return true
	case daifuku.KeyHome:
		b.move(-len(b.view))
		return true
	case daifuku.KeyEnd:
		b.move(len(b.view))
		return true
	case daifuku.KeyRight:
		b.openSelected()
		return true
	case daifuku.KeyLeft, daifuku.KeyBackspace:
		b.goParent()
		return true
	case daifuku.KeyEnter:
		b.activate()
		return true
	case daifuku.KeyEscape:
		if b.query != "" {
			b.query = ""
			b.applyView()
			return true
		}
		b.finish("", false)
		return true
	case daifuku.KeyRune:
		if k.Mod != 0 {
			return false
		}
		switch k.Rune {
		case 'j':
			b.move(1)
			return true
		case 'k':
			b.move(-1)
			return true
		case '/':
			b.filtering = true
			b.query = ""
			b.applyView()
			return true
		case '.':
			b.SetShowHidden(!b.showHid)
			return true
		case ' ':
			if b.opts.Mode == FileSelectFiles {
				return false
			}
			b.finish(b.cwd, true)
			return true
		default:
			return false
		}
	default:
		return false
	}
}

func (b *FileBrowser) offerFilter(k daifuku.Key) bool {
	switch k.Code {
	case daifuku.KeyEscape:
		b.filtering = false
		b.query = ""
		b.applyView()
		return true
	case daifuku.KeyEnter:
		b.filtering = false
		return true
	case daifuku.KeyBackspace:
		r := []rune(b.query)
		if len(r) == 0 {
			b.filtering = false
			return true
		}
		b.query = string(r[:len(r)-1])
		b.applyView()
		return true
	case daifuku.KeyUp:
		b.move(-1)
		return true
	case daifuku.KeyDown:
		b.move(1)
		return true
	case daifuku.KeyPgUp:
		b.move(-b.viewHeight())
		return true
	case daifuku.KeyPgDown:
		b.move(b.viewHeight())
		return true
	case daifuku.KeyHome:
		b.move(-len(b.view))
		return true
	case daifuku.KeyEnd:
		b.move(len(b.view))
		return true
	case daifuku.KeyRune:
		if k.Mod != 0 || k.Rune < 0x20 {
			return false
		}
		b.query += string(k.Rune)
		b.applyView()
		return true
	default:
		return false
	}
}

func (b *FileBrowser) offerMouse(me daifuku.MouseEvent) bool {
	x, y, inside := local(b.plane, me.X, me.Y)
	if !inside {
		return false
	}
	if me.Action == daifuku.MouseWheel {
		switch me.Button {
		case daifuku.ButtonWheelUp:
			b.move(-1)
			return true
		case daifuku.ButtonWheelDown:
			b.move(1)
			return true
		default:
			return false
		}
	}
	if me.Action != daifuku.MousePress {
		return false
	}
	for _, r := range b.rows {
		if !inRect(r, x, y) {
			continue
		}
		if r.index == b.index {
			b.activate()
			return true
		}
		b.index = r.index
		b.top = reveal(b.index, b.top, b.viewHeight(), len(b.view))
		return true
	}
	return false
}

func (b *FileBrowser) move(delta int) {
	if len(b.view) == 0 {
		b.index = 0
		b.top = 0
		return
	}
	b.index = clamp(b.index+delta, 0, len(b.view)-1)
	b.top = reveal(b.index, b.top, b.viewHeight(), len(b.view))
}

func (b *FileBrowser) activate() {
	e, ok := b.Selected()
	if !ok {
		if b.opts.Mode != FileSelectFiles {
			b.finish(b.cwd, true)
		}
		return
	}
	if e.Name == ".." {
		b.goParent()
		return
	}
	switch b.opts.Mode {
	case FileSelectFiles:
		if e.IsDir {
			b.enterDir(e)
			return
		}
		b.finish(e.Path, true)
	case FileSelectDirs:
		if e.IsDir {
			b.finish(e.Path, true)
		}
	default:
		b.finish(e.Path, true)
	}
}

func (b *FileBrowser) openSelected() {
	e, ok := b.Selected()
	if !ok {
		return
	}
	if e.Name == ".." {
		b.goParent()
		return
	}
	if e.IsDir {
		b.enterDir(e)
	}
}

func (b *FileBrowser) enterDir(e FileEntry) {
	if err := b.chdir(e.Path, ""); err != nil {
		return
	}
}

func (b *FileBrowser) goParent() {
	parent := filepath.Dir(b.cwd)
	if parent == b.cwd {
		return
	}
	leave := filepath.Base(b.cwd)
	if err := b.chdir(parent, leave); err != nil {
		return
	}
}

func (b *FileBrowser) chdir(path, highlight string) error {
	info, err := os.Stat(path)
	if err != nil {
		b.err = err
		return err
	}
	if !info.IsDir() {
		err = fmt.Errorf("widgets: not a directory: %s", path)
		b.err = err
		return err
	}
	f, err := os.Open(path)
	if err != nil {
		b.err = err
		return err
	}
	f.Close()
	b.cwd = path
	b.query = ""
	b.filtering = false
	b.reload()
	if highlight != "" {
		b.focusName(highlight)
	}
	return b.err
}

func (b *FileBrowser) finish(path string, confirmed bool) {
	b.done = true
	b.confirmed = confirmed
	b.result = path
}

func (b *FileBrowser) reload() {
	b.err = nil
	b.all = b.all[:0]
	parent := filepath.Dir(b.cwd)
	if parent != b.cwd {
		b.all = append(b.all, FileEntry{Name: "..", Path: parent, IsDir: true})
	}
	dirents, err := os.ReadDir(b.cwd)
	if err != nil {
		b.err = err
		b.applyView()
		return
	}
	var dirs, files []FileEntry
	for _, de := range dirents {
		e := readEntry(b.cwd, de)
		if e.Name == ".." || e.Name == "." {
			continue
		}
		if !b.showHid && fileHidden(e.Name, e.info) {
			continue
		}
		if !b.keep(e) {
			continue
		}
		if e.IsDir {
			dirs = append(dirs, e.FileEntry)
		} else {
			files = append(files, e.FileEntry)
		}
	}
	sortEntries(dirs)
	sortEntries(files)
	b.all = append(b.all, dirs...)
	b.all = append(b.all, files...)
	b.applyView()
}

func (b *FileBrowser) keep(e listedEntry) bool {
	if b.opts.Filter != nil && !b.opts.Filter(e.FileEntry) {
		return false
	}
	if e.IsDir || len(b.opts.Extensions) == 0 {
		return true
	}
	return matchExt(e.Name, b.opts.Extensions)
}

func (b *FileBrowser) applyView() {
	b.view = b.view[:0]
	q := strings.ToLower(b.query)
	for _, e := range b.all {
		if e.Name != ".." && q != "" && !strings.Contains(strings.ToLower(e.Name), q) {
			continue
		}
		b.view = append(b.view, e)
	}
	if len(b.view) == 0 {
		b.index = 0
		b.top = 0
		return
	}
	b.index = clamp(b.index, 0, len(b.view)-1)
	b.top = reveal(b.index, b.top, b.viewHeight(), len(b.view))
}

func (b *FileBrowser) focusName(name string) {
	b.Focus(name)
}

func (b *FileBrowser) viewHeight() int {
	_, listH, _, _ := b.layout()
	return listH
}

func (b *FileBrowser) layout() (listY, listH, errY, filterY int) {
	h := 1
	if b != nil && b.plane != nil {
		_, h = b.plane.Size()
	}
	if h < 1 {
		h = 1
	}
	listY = 0
	listH = h
	errY = -1
	filterY = -1
	if h >= 2 {
		listY = 1
		listH = h - 1
	}
	if b != nil && (b.filtering || b.query != "") && listH >= 2 {
		filterY = h - 1
		listH--
	}
	if b != nil && b.err != nil && listH >= 2 {
		if filterY >= 0 {
			errY = filterY - 1
		} else {
			errY = h - 1
		}
		listH--
	}
	if listH < 1 {
		listH = 1
	}
	return listY, listH, errY, filterY
}

// Draw paints the path, the visible rows, and an optional filter or error line.
func (b *FileBrowser) Draw() {
	if b == nil || b.plane == nil {
		return
	}
	w, h := b.plane.Size()
	fillRect(b.plane, 0, 0, w, h, b.opts.Body)
	b.rows = b.rows[:0]
	if w < 1 || h < 1 {
		return
	}
	if len(b.view) > 0 {
		b.index = clamp(b.index, 0, len(b.view)-1)
		b.top = reveal(b.index, b.top, b.viewHeight(), len(b.view))
	} else {
		b.index = 0
		b.top = 0
	}
	listY, listH, errY, filterY := b.layout()
	if h >= 2 {
		put(b.plane, 0, 0, pad(clipLeft(b.cwd, w), w), b.opts.Path)
	}
	sizeW, timeW := b.metaWidths(w)
	for i := 0; i < listH && b.top+i < len(b.view); i++ {
		e := b.view[b.top+i]
		st := b.rowStyle(e)
		if b.top+i == b.index {
			st = b.opts.Focus
		}
		put(b.plane, 0, listY+i, b.rowText(e, w, sizeW, timeW), st)
		if b.top+i != b.index && sizeW+timeW > 0 {
			b.paintMeta(e, listY+i, w, sizeW, timeW)
		}
		b.rows = append(b.rows, cellRect{x: 0, y: listY + i, w: w, h: 1, index: b.top + i})
	}
	if len(b.view) == 0 && listH > 0 {
		msg := "(empty)"
		if b.err != nil {
			msg = b.err.Error()
		}
		put(b.plane, 0, listY, pad(msg, w), b.opts.Error)
	}
	if errY >= 0 && len(b.view) > 0 {
		put(b.plane, 0, errY, pad(b.err.Error(), w), b.opts.Error)
	}
	if filterY >= 0 {
		prompt := "/" + b.query
		if b.filtering {
			prompt += " "
		}
		put(b.plane, 0, filterY, pad(prompt, w), b.opts.FilterLine)
	}
}

func (b *FileBrowser) rowStyle(e FileEntry) daifuku.Style {
	if e.Err != nil {
		return b.opts.Error
	}
	if e.IsDir {
		return b.opts.Directory
	}
	if b.opts.File != (daifuku.Style{}) {
		return b.opts.File
	}
	return b.opts.Body
}

func (b *FileBrowser) metaWidths(w int) (sizeW, timeW int) {
	if b.opts.HideMeta {
		return 0, 0
	}
	if w >= 48 {
		return 8, 16
	}
	if w >= 28 {
		return 8, 0
	}
	return 0, 0
}

func (b *FileBrowser) rowText(e FileEntry, w, sizeW, timeW int) string {
	name := e.Name
	if e.IsDir && e.Name != ".." {
		name += "/"
	}
	if e.Err != nil {
		name = "!" + name
	}
	meta := sizeW
	if timeW > 0 {
		meta += timeW + 1
	}
	if meta > 0 {
		meta++
	}
	nameW := w - meta
	if nameW < 1 {
		nameW = w
		sizeW, timeW = 0, 0
	}
	line := pad(name, nameW)
	if sizeW > 0 {
		line += " " + padLeft(entrySize(e), sizeW)
	}
	if timeW > 0 {
		line += " " + pad(entryTime(e), timeW)
	}
	return pad(line, w)
}

func (b *FileBrowser) paintMeta(e FileEntry, y, w, sizeW, timeW int) {
	meta := sizeW
	if timeW > 0 {
		meta += timeW + 1
	}
	if meta > 0 {
		meta++
	}
	x := w - meta
	if x < 1 {
		return
	}
	if sizeW > 0 {
		put(b.plane, x+1, y, padLeft(entrySize(e), sizeW), b.opts.Meta)
		x += 1 + sizeW
	}
	if timeW > 0 {
		put(b.plane, x+1, y, pad(entryTime(e), timeW), b.opts.Meta)
	}
}

type listedEntry struct {
	FileEntry
	info os.FileInfo
}

func readEntry(dir string, de os.DirEntry) listedEntry {
	name := de.Name()
	path := filepath.Join(dir, name)
	e := listedEntry{FileEntry: FileEntry{Name: name, Path: path, IsDir: de.IsDir()}}
	info, err := os.Stat(path)
	if err != nil {
		e.Err = err
		if li, lerr := os.Lstat(path); lerr == nil {
			e.info = li
			e.Mode = li.Mode()
			e.Size = li.Size()
			e.ModTime = li.ModTime()
			e.IsDir = li.IsDir()
		}
		return e
	}
	e.info = info
	e.IsDir = info.IsDir()
	e.Size = info.Size()
	e.Mode = info.Mode()
	e.ModTime = info.ModTime()
	return e
}

func sortEntries(in []FileEntry) {
	sort.SliceStable(in, func(i, j int) bool {
		a, b := strings.ToLower(in[i].Name), strings.ToLower(in[j].Name)
		if a != b {
			return a < b
		}
		return in[i].Name < in[j].Name
	})
}

func matchExt(name string, exts []string) bool {
	lower := strings.ToLower(name)
	for _, ext := range exts {
		ext = strings.ToLower(strings.TrimSpace(ext))
		if ext == "" {
			continue
		}
		if !strings.HasPrefix(ext, ".") {
			ext = "." + ext
		}
		if strings.HasSuffix(lower, ext) {
			return true
		}
	}
	return false
}

func entrySize(e FileEntry) string {
	if e.Name == ".." {
		return ""
	}
	if e.IsDir {
		return "-"
	}
	return formatSize(e.Size)
}

func entryTime(e FileEntry) string {
	if e.Name == ".." || e.ModTime.IsZero() {
		return ""
	}
	return e.ModTime.Format("2006-01-02 15:04")
}

func formatSize(n int64) string {
	if n < 0 {
		n = 0
	}
	const unit = 1024
	if n < unit {
		return fmt.Sprintf("%dB", n)
	}
	div, exp := int64(unit), 0
	for n/div >= unit && exp < 4 {
		div *= unit
		exp++
	}
	suffix := "KMGTPE"[exp]
	v := float64(n) / float64(div)
	if v >= 10 {
		return fmt.Sprintf("%.0f%c", v, suffix)
	}
	return fmt.Sprintf("%.1f%c", v, suffix)
}

func padLeft(s string, cols int) string {
	s = clip(s, cols)
	w := daifuku.StringWidth(s)
	if w < cols {
		s = strings.Repeat(" ", cols-w) + s
	}
	return s
}

func clipLeft(s string, cols int) string {
	if cols <= 0 || s == "" {
		return ""
	}
	if daifuku.StringWidth(s) <= cols {
		return s
	}
	ell := "…"
	ew := daifuku.StringWidth(ell)
	if cols <= ew {
		return clip(s, cols)
	}
	rs := []rune(s)
	for i := 0; i < len(rs); i++ {
		cand := ell + string(rs[i:])
		if daifuku.StringWidth(cand) <= cols {
			return cand
		}
	}
	return clip(ell, cols)
}
