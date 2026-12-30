package widgets

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/IMetZach/daifuku"
)

func TestFileBrowserNilPlane(t *testing.T) {
	if _, err := NewFileBrowser(nil, FileBrowserOptions{}); err != ErrNilPlane {
		t.Fatalf("nil plane: %v", err)
	}
}

func TestFileBrowserEmptyDir(t *testing.T) {
	dir := t.TempDir()
	_, p, _ := openWidgets(t, 40, 10, false)
	b, err := NewFileBrowser(p, FileBrowserOptions{Root: dir, HideMeta: true})
	if err != nil {
		t.Fatal(err)
	}
	b.Draw()
	text := planeText(p)
	if !strings.Contains(text, "..") {
		t.Fatalf("empty dir missing parent\n%s", text)
	}
	if strings.Contains(text, "(empty)") {
		t.Fatalf("parent row should keep the listing from looking empty\n%s", text)
	}
	if _, ok := b.Selected(); !ok {
		t.Fatal("expected a highlight")
	}
}

func TestFileBrowserHiddenAndToggle(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, filepath.Join(dir, "visible.txt"), "v")
	writeFile(t, filepath.Join(dir, ".secret"), "s")
	_, p, _ := openWidgets(t, 40, 10, false)
	b, err := NewFileBrowser(p, FileBrowserOptions{Root: dir, HideMeta: true})
	if err != nil {
		t.Fatal(err)
	}
	b.Draw()
	text := planeText(p)
	if !strings.Contains(text, "visible.txt") || strings.Contains(text, ".secret") {
		t.Fatalf("hidden default\n%s", text)
	}
	if !b.Offer(keyRune('.', 0)) || !b.ShowHidden() {
		t.Fatal("period should show hidden names")
	}
	b.Draw()
	if !strings.Contains(planeText(p), ".secret") {
		t.Fatalf("hidden shown\n%s", planeText(p))
	}
}

func TestFileBrowserFilters(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, filepath.Join(dir, "keep.go"), "g")
	writeFile(t, filepath.Join(dir, "skip.txt"), "t")
	if err := os.Mkdir(filepath.Join(dir, "pkg"), 0o755); err != nil {
		t.Fatal(err)
	}
	_, p, _ := openWidgets(t, 48, 12, false)
	b, err := NewFileBrowser(p, FileBrowserOptions{
		Root:       dir,
		HideMeta:   true,
		Extensions: []string{"go"},
		Filter: func(e FileEntry) bool {
			return e.Name != "pkg"
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	b.Draw()
	text := planeText(p)
	if !strings.Contains(text, "keep.go") || strings.Contains(text, "skip.txt") || strings.Contains(text, "pkg") {
		t.Fatalf("static filters\n%s", text)
	}
	if !b.Offer(keyRune('/', 0)) || !b.Filtering() {
		t.Fatal("slash")
	}
	b.Offer(keyRune('k', 0))
	b.Offer(keyRune('e', 0))
	if b.Query() != "ke" {
		t.Fatalf("query %q", b.Query())
	}
	b.Offer(keyCode(daifuku.KeyEnter))
	if b.Filtering() || b.Query() != "ke" {
		t.Fatalf("filter closed query %q", b.Query())
	}
	b.Draw()
	text = planeText(p)
	if !strings.Contains(text, "keep.go") || !strings.Contains(text, "/ke") {
		t.Fatalf("live filter\n%s", text)
	}
	b.Offer(keyCode(daifuku.KeyEscape))
	if b.Query() != "" {
		t.Fatal("escape should clear the query first")
	}
	if _, _, done := b.Result(); done {
		t.Fatal("clearing the filter cancelled the picker")
	}
}

func TestFileBrowserDirsFirstAndNavigation(t *testing.T) {
	dir := t.TempDir()
	if err := os.Mkdir(filepath.Join(dir, "zeta"), 0o755); err != nil {
		t.Fatal(err)
	}
	writeFile(t, filepath.Join(dir, "alpha.txt"), "a")
	writeFile(t, filepath.Join(dir, "zeta", "inside.txt"), "i")
	_, p, _ := openWidgets(t, 40, 10, false)
	b, err := NewFileBrowser(p, FileBrowserOptions{Root: dir, HideMeta: true})
	if err != nil {
		t.Fatal(err)
	}
	b.Draw()
	text := planeText(p)
	zi := strings.Index(text, "zeta")
	ai := strings.Index(text, "alpha.txt")
	if zi < 0 || ai < 0 || zi > ai {
		t.Fatalf("directories should sort first\n%s", text)
	}
	b.Offer(keyCode(daifuku.KeyHome))
	if e, _ := b.Selected(); e.Name != ".." {
		t.Fatalf("home %s", e.Name)
	}
	b.Offer(keyRune('j', 0))
	if e, _ := b.Selected(); e.Name != "zeta" {
		t.Fatalf("j %s", e.Name)
	}
	b.Offer(keyCode(daifuku.KeyRight))
	if filepath.Base(b.Path()) != "zeta" {
		t.Fatalf("entered %s", b.Path())
	}
	b.Draw()
	if !strings.Contains(planeText(p), "inside.txt") {
		t.Fatalf("subdir\n%s", planeText(p))
	}
	b.Offer(keyCode(daifuku.KeyLeft))
	if b.Path() != dir {
		t.Fatalf("parent %s", b.Path())
	}
	if e, _ := b.Selected(); e.Name != "zeta" {
		t.Fatalf("parent should highlight the directory just left, got %s", e.Name)
	}
	b.Offer(keyCode(daifuku.KeyBackspace))
	if b.Path() == dir {
		t.Fatal("backspace should open the parent of the temp dir")
	}
}

func TestFileBrowserSelectionModes(t *testing.T) {
	dir := t.TempDir()
	if err := os.Mkdir(filepath.Join(dir, "sub"), 0o755); err != nil {
		t.Fatal(err)
	}
	writeFile(t, filepath.Join(dir, "note.txt"), "n")

	_, p, _ := openWidgets(t, 40, 10, false)
	files, err := NewFileBrowser(p, FileBrowserOptions{Root: dir, Mode: FileSelectFiles, HideMeta: true})
	if err != nil {
		t.Fatal(err)
	}
	focusName(t, files, "sub")
	files.Offer(keyCode(daifuku.KeyEnter))
	if filepath.Base(files.Path()) != "sub" {
		t.Fatal("file mode should open a directory")
	}
	if _, _, done := files.Result(); done {
		t.Fatal("opening a directory confirmed")
	}
	files.Offer(keyCode(daifuku.KeyLeft))
	focusName(t, files, "note.txt")
	files.Offer(keyCode(daifuku.KeyEnter))
	path, confirmed, done := files.Result()
	if !done || !confirmed || filepath.Base(path) != "note.txt" {
		t.Fatalf("file confirm %s %v %v", path, confirmed, done)
	}

	dirs, err := NewFileBrowser(p, FileBrowserOptions{Root: dir, Mode: FileSelectDirs, HideMeta: true})
	if err != nil {
		t.Fatal(err)
	}
	focusName(t, dirs, "note.txt")
	dirs.Offer(keyCode(daifuku.KeyEnter))
	if _, _, done := dirs.Result(); done {
		t.Fatal("directory mode confirmed a file")
	}
	focusName(t, dirs, "sub")
	dirs.Offer(keyCode(daifuku.KeyEnter))
	path, confirmed, done = dirs.Result()
	if !done || !confirmed || filepath.Base(path) != "sub" {
		t.Fatalf("dir confirm %s %v %v", path, confirmed, done)
	}

	both, err := NewFileBrowser(p, FileBrowserOptions{Root: dir, Mode: FileSelectBoth, HideMeta: true})
	if err != nil {
		t.Fatal(err)
	}
	if !both.Offer(keyRune(' ', 0)) {
		t.Fatal("space")
	}
	path, confirmed, done = both.Result()
	if !done || !confirmed || path != dir {
		t.Fatalf("space cwd %s %v %v", path, confirmed, done)
	}

	cancel, err := NewFileBrowser(p, FileBrowserOptions{Root: dir, HideMeta: true})
	if err != nil {
		t.Fatal(err)
	}
	cancel.Offer(keyCode(daifuku.KeyEscape))
	path, confirmed, done = cancel.Result()
	if !done || confirmed || path != "" {
		t.Fatalf("cancel %s %v %v", path, confirmed, done)
	}
	if cancel.Offer(keyCode(daifuku.KeyDown)) {
		t.Fatal("events after done should be ignored")
	}
	cancel.Reset()
	if _, _, done := cancel.Result(); done {
		t.Fatal("reset")
	}
}

func TestFileBrowserScrolling(t *testing.T) {
	dir := t.TempDir()
	for i := 0; i < 30; i++ {
		writeFile(t, filepath.Join(dir, sprintfName(i)), "x")
	}
	_, p, _ := openWidgets(t, 32, 8, false)
	b, err := NewFileBrowser(p, FileBrowserOptions{Root: dir, HideMeta: true})
	if err != nil {
		t.Fatal(err)
	}
	b.Offer(keyCode(daifuku.KeyEnd))
	b.Draw()
	text := planeText(p)
	if !strings.Contains(text, sprintfName(29)) {
		t.Fatalf("end\n%s", text)
	}
	if strings.Contains(text, sprintfName(0)) {
		t.Fatalf("first row still visible after End\n%s", text)
	}
	b.Offer(keyCode(daifuku.KeyHome))
	b.Offer(keyCode(daifuku.KeyPgDown))
	b.Draw()
	if e, _ := b.Selected(); e.Name == ".." || e.Name == sprintfName(0) {
		t.Fatalf("page down stayed at %s", e.Name)
	}
}

func TestFileBrowserNarrowAndMeta(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, filepath.Join(dir, "wide-name.txt"), "hello world")
	_, wide, _ := openWidgets(t, 56, 8, false)
	b, err := NewFileBrowser(wide, FileBrowserOptions{Root: dir})
	if err != nil {
		t.Fatal(err)
	}
	focusName(t, b, "wide-name.txt")
	b.Draw()
	text := planeText(wide)
	if !strings.Contains(text, "wide-name.txt") || !strings.Contains(text, "11B") {
		t.Fatalf("wide meta\n%s", text)
	}

	_, mid, _ := openWidgets(t, 32, 8, false)
	m, err := NewFileBrowser(mid, FileBrowserOptions{Root: dir})
	if err != nil {
		t.Fatal(err)
	}
	focusName(t, m, "wide-name.txt")
	m.Draw()
	text = planeText(mid)
	if !strings.Contains(text, "11B") {
		t.Fatalf("mid size\n%s", text)
	}
	if strings.Contains(listingText(mid), ":") {
		t.Fatalf("time column should drop on a medium pane\n%s", text)
	}

	_, narrow, _ := openWidgets(t, 12, 6, false)
	n, err := NewFileBrowser(narrow, FileBrowserOptions{Root: dir})
	if err != nil {
		t.Fatal(err)
	}
	n.Draw()
	text = planeText(narrow)
	if strings.Contains(text, "11B") {
		t.Fatalf("narrow pane kept the size column\n%s", text)
	}
	if daifuku.StringWidth(strings.TrimRight(planeRow(narrow, 0), " ")) > 12 {
		t.Fatalf("path overflow %q", planeRow(narrow, 0))
	}

	_, tiny, _ := openWidgets(t, 1, 1, false)
	tb, err := NewFileBrowser(tiny, FileBrowserOptions{Root: dir})
	if err != nil {
		t.Fatal(err)
	}
	tb.Draw()
}

func TestFileBrowserUnicodeNames(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, filepath.Join(dir, "日本語.txt"), "u")
	writeFile(t, filepath.Join(dir, "café"), "c")
	_, p, _ := openWidgets(t, 40, 8, false)
	b, err := NewFileBrowser(p, FileBrowserOptions{Root: dir, HideMeta: true})
	if err != nil {
		t.Fatal(err)
	}
	b.Draw()
	text := planeText(p)
	if !strings.Contains(text, "日本語.txt") || !strings.Contains(text, "café") {
		t.Fatalf("unicode\n%s", text)
	}
	b.Offer(keyRune('/', 0))
	for _, r := range "日本" {
		b.Offer(keyRune(r, 0))
	}
	b.Draw()
	text = planeText(p)
	if !strings.Contains(text, "日本語.txt") || strings.Contains(text, "café") {
		t.Fatalf("unicode filter\n%s", text)
	}
}

func TestFileBrowserErrors(t *testing.T) {
	dir := t.TempDir()
	missing := filepath.Join(dir, "no-such")
	_, p, _ := openWidgets(t, 40, 8, false)
	b, err := NewFileBrowser(p, FileBrowserOptions{Root: missing, HideMeta: true})
	if err != nil {
		t.Fatal(err)
	}
	if b.Err() == nil {
		t.Fatal("missing root should set Err")
	}
	b.Draw()

	secret := filepath.Join(dir, "secret")
	if err := os.Mkdir(secret, 0o755); err != nil {
		t.Fatal(err)
	}
	writeFile(t, filepath.Join(secret, "hidden.txt"), "x")
	denyRead(t, secret)

	ok, err := NewFileBrowser(p, FileBrowserOptions{Root: dir, HideMeta: true})
	if err != nil {
		t.Fatal(err)
	}
	focusName(t, ok, "secret")
	ok.Offer(keyCode(daifuku.KeyRight))
	if ok.Err() == nil {
		t.Fatal("entering an unreadable directory should set Err")
	}
	if ok.Path() != dir {
		t.Fatalf("failed enter moved to %s", ok.Path())
	}
	ok.Draw()

	if err := ok.SetPath(filepath.Join(dir, "absent")); err == nil {
		t.Fatal("SetPath missing")
	}
}

func TestFileBrowserUnreadableEntry(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "locked.txt")
	writeFile(t, path, "z")
	denyRead(t, path)
	_, p, _ := openWidgets(t, 40, 8, false)
	b, err := NewFileBrowser(p, FileBrowserOptions{Root: dir, HideMeta: true})
	if err != nil {
		t.Fatal(err)
	}
	b.Draw()
	text := planeText(p)
	if !strings.Contains(text, "locked.txt") {
		t.Fatalf("unreadable entry omitted\n%s", text)
	}
}

func TestFileBrowserMouse(t *testing.T) {
	dir := t.TempDir()
	if err := os.Mkdir(filepath.Join(dir, "sub"), 0o755); err != nil {
		t.Fatal(err)
	}
	writeFile(t, filepath.Join(dir, "a.txt"), "a")
	writeFile(t, filepath.Join(dir, "b.txt"), "b")
	_, p, _ := openWidgets(t, 40, 10, true)
	b, err := NewFileBrowser(p, FileBrowserOptions{Root: dir, Mode: FileSelectFiles, HideMeta: true})
	if err != nil {
		t.Fatal(err)
	}
	b.Draw()
	// Path is row 0; ".." is row 1; "sub" is row 2.
	if !b.Offer(mouseAt(2, 2, daifuku.ButtonLeft, daifuku.MousePress)) {
		t.Fatal("click")
	}
	if e, _ := b.Selected(); e.Name != "sub" {
		t.Fatalf("click selected %s", e.Name)
	}
	if !b.Offer(mouseAt(2, 2, daifuku.ButtonLeft, daifuku.MousePress)) {
		t.Fatal("second click")
	}
	if filepath.Base(b.Path()) != "sub" {
		t.Fatalf("second click entered %s", b.Path())
	}
	b.Offer(keyCode(daifuku.KeyLeft))
	b.Draw()
	if !b.Offer(mouseAt(2, 3, daifuku.ButtonWheelDown, daifuku.MouseWheel)) {
		t.Fatal("wheel")
	}
}

func TestFileBrowserIgnoresMouseWhenDisabled(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, filepath.Join(dir, "a.txt"), "a")
	_, p, _ := openWidgets(t, 40, 8, false)
	b, err := NewFileBrowser(p, FileBrowserOptions{Root: dir, HideMeta: true})
	if err != nil {
		t.Fatal(err)
	}
	b.Draw()
	before, _ := b.Selected()
	if b.Offer(mouseAt(1, 2, daifuku.ButtonLeft, daifuku.MousePress)) {
		t.Fatal("mouse handled while tracking is off")
	}
	after, _ := b.Selected()
	if before.Name != after.Name {
		t.Fatal("click moved the highlight")
	}
}

func TestFileBrowserKeysAndStartFile(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, filepath.Join(dir, "one.txt"), "1")
	writeFile(t, filepath.Join(dir, "two.txt"), "2")
	_, p, _ := openWidgets(t, 40, 8, false)
	b, err := NewFileBrowser(p, FileBrowserOptions{Root: filepath.Join(dir, "two.txt"), HideMeta: true})
	if err != nil {
		t.Fatal(err)
	}
	if e, _ := b.Selected(); e.Name != "two.txt" {
		t.Fatalf("start file highlight %s", e.Name)
	}
	b.Offer(keyRune('k', 0))
	if e, _ := b.Selected(); e.Name != "one.txt" {
		t.Fatalf("k %s", e.Name)
	}
	if b.Offer(keyRune('x', 0)) {
		t.Fatal("plain letter consumed outside the filter")
	}
}

func listingText(p *daifuku.Plane) string {
	_, h := p.Size()
	var b strings.Builder
	for y := 1; y < h; y++ {
		b.WriteString(planeRow(p, y))
		b.WriteByte('\n')
	}
	return b.String()
}

func writeFile(t *testing.T, path, body string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
}

func sprintfName(i int) string {
	return "file-" + string(rune('a'+i/10)) + string(rune('0'+i%10)) + ".txt"
}

func TestFileBrowserFocus(t *testing.T) {
	dir := t.TempDir()
	if err := os.Mkdir(filepath.Join(dir, "pkg"), 0o755); err != nil {
		t.Fatal(err)
	}
	writeFile(t, filepath.Join(dir, "note.txt"), "n")
	_, p, _ := openWidgets(t, 40, 10, false)
	b, err := NewFileBrowser(p, FileBrowserOptions{Root: dir, HideMeta: true})
	if err != nil {
		t.Fatal(err)
	}
	if !b.Focus("..") {
		t.Fatal("parent entry")
	}
	if e, _ := b.Selected(); e.Name != ".." {
		t.Fatalf("focused %s", e.Name)
	}
	if !b.Focus("pkg") {
		t.Fatal("directory row")
	}
	if e, _ := b.Selected(); e.Name != "pkg" || !e.IsDir {
		t.Fatalf("dir %+v", e)
	}
	if !b.Focus("note.txt") {
		t.Fatal("file row")
	}
	if e, _ := b.Selected(); e.Name != "note.txt" {
		t.Fatalf("file %s", e.Name)
	}
	if b.Focus("missing") {
		t.Fatal("missing name")
	}
	if e, _ := b.Selected(); e.Name != "note.txt" {
		t.Fatalf("missing should leave selection, got %s", e.Name)
	}
	if !b.Offer(keyRune('/', 0)) {
		t.Fatal("slash")
	}
	b.Offer(keyRune('z', 0))
	if b.Focus("note.txt") {
		t.Fatal("filtered-out name")
	}
	if !b.Focus("..") {
		t.Fatal("parent stays listed while filtering")
	}
	var nilBrowser *FileBrowser
	if nilBrowser.Focus("..") {
		t.Fatal("nil focus")
	}
}

func focusName(t *testing.T, b *FileBrowser, name string) {
	t.Helper()
	if !b.Focus(name) {
		t.Fatalf("could not focus %s", name)
	}
}

func denyRead(t *testing.T, path string) {
	t.Helper()
	if err := os.Chmod(path, 0); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(path, 0o700) })
	f, err := os.Open(path)
	if err == nil {
		f.Close()
		t.Skip("chmod did not deny access")
	}
}
