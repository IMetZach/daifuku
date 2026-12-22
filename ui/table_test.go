package ui

import (
	"fmt"
	"strconv"
	"strings"
	"testing"

	"github.com/IMetZach/daifuku"
)

func sampleTable() TableOptions {
	return TableOptions{
		Header:   true,
		Sortable: true,
		Columns: []Column{
			{Title: "Name", Width: Fixed(8)},
			{Title: "Qty", Width: Fixed(5), Align: AlignRight},
			{Title: "Note", Width: Flex(1)},
		},
		Rows: [][]Cell{
			{{Text: "pear"}, {Text: "2"}, {Text: "green"}},
			{{Text: "apple"}, {Text: "10"}, {Text: "red"}},
			{{Text: "plum"}, {Text: "7"}, {Text: "dark"}},
		},
	}
}

func TestTableNil(t *testing.T) {
	if _, err := NewTable(nil, TableOptions{}); err != ErrNilPlane {
		t.Fatalf("nil plane: %v", err)
	}
}

func TestTableColumnSizing(t *testing.T) {
	_, p, _ := openUI(t, 20, 4, false)
	tbl, err := NewTable(p, TableOptions{
		Header: true,
		Columns: []Column{
			{Title: "A", Width: Fixed(4)},
			{Title: "B", Width: Flex(1)},
			{Title: "C", Width: Flex(1).Min(3).Max(6)},
		},
		Rows: [][]Cell{
			{{Text: "aaaa"}, {Text: "bbbbbbbb"}, {Text: "cccc"}},
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	tbl.Draw()
	if tbl.widths[0] != 4 {
		t.Fatalf("fixed %v", tbl.widths)
	}
	if tbl.widths[2] < 3 || tbl.widths[2] > 6 {
		t.Fatalf("min/max %v", tbl.widths)
	}
	sum := tbl.widths[0] + tbl.widths[1] + tbl.widths[2] + 2*tableGap
	if sum != 20 {
		t.Fatalf("flex fill %d widths %v", sum, tbl.widths)
	}
	row := planeRow(p, 1)
	if !strings.HasPrefix(row, "aaaa") {
		t.Fatalf("fixed cell %q", row)
	}

	_, p, _ = openUI(t, 8, 3, false)
	tbl, err = NewTable(p, TableOptions{
		Header: true,
		Columns: []Column{
			{Title: "Left", Width: Fixed(10)},
			{Title: "Right", Width: Fixed(10)},
		},
		Rows: [][]Cell{
			{{Text: "abcdefghij"}, {Text: "klmnopqrst"}},
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	tbl.Draw()
	if tbl.widths[0] != 10 || tbl.widths[1] != 10 {
		t.Fatalf("overflow widths %v", tbl.widths)
	}
	if tbl.contentW <= 8 {
		t.Fatalf("content %d", tbl.contentW)
	}
	if strings.Contains(planeRow(p, 1), "klmn") {
		t.Fatalf("second column should be off view %q", planeRow(p, 1))
	}
	tbl.ScrollBy(12, 0)
	tbl.Draw()
	x, _ := tbl.Offset()
	if x == 0 {
		t.Fatal("horizontal scroll")
	}
	if !strings.Contains(planeText(p), "lmn") && !strings.Contains(planeRow(p, 0), "Right") {
		t.Fatalf("panned\n%s", planeText(p))
	}
}

func TestTableAlignment(t *testing.T) {
	_, p, _ := openUI(t, 24, 3, false)
	tbl, err := NewTable(p, TableOptions{
		Header: true,
		Columns: []Column{
			{Title: "L", Width: Fixed(6), Align: AlignLeft},
			{Title: "C", Width: Fixed(6), Align: AlignCenter},
			{Title: "R", Width: Fixed(6), Align: AlignRight},
		},
		Rows: [][]Cell{
			{{Text: "ab"}, {Text: "cd"}, {Text: "ef"}},
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	tbl.Draw()
	row := planeRow(p, 1)
	if !strings.HasPrefix(row, "ab") {
		t.Fatalf("left %q", row)
	}
	// columns: 0-5, gap 6, 7-12, gap 13, 14-19
	center := []rune(row)
	if len(center) < 13 || center[7] != ' ' || center[8] != ' ' || center[9] != 'c' {
		t.Fatalf("center %q", row)
	}
	if !strings.Contains(row[14:], "    ef") && (len(center) < 20 || center[18] != 'e' || center[19] != 'f') {
		t.Fatalf("right %q", row)
	}
}

func TestTableStickyHeader(t *testing.T) {
	_, p, _ := openUI(t, 16, 4, false)
	var rows [][]Cell
	for i := 0; i < 8; i++ {
		rows = append(rows, []Cell{{Text: fmt.Sprintf("row-%d", i)}})
	}
	tbl, err := NewTable(p, TableOptions{
		Header:  true,
		Columns: []Column{{Title: "Item", Width: Flex(1)}},
		Rows:    rows,
	})
	if err != nil {
		t.Fatal(err)
	}
	tbl.Draw()
	if !strings.Contains(planeRow(p, 0), "Item") {
		t.Fatalf("header\n%s", planeText(p))
	}
	tbl.Offer(keyCode(daifuku.KeyEnd))
	tbl.Draw()
	if !strings.Contains(planeRow(p, 0), "Item") {
		t.Fatalf("sticky\n%s", planeText(p))
	}
	if strings.Contains(planeText(p), "row-0") {
		t.Fatalf("body did not scroll\n%s", planeText(p))
	}
	if !strings.Contains(planeText(p), "row-7") {
		t.Fatalf("last row\n%s", planeText(p))
	}
}

func TestTableSortCycle(t *testing.T) {
	_, p, _ := openUI(t, 20, 5, false)
	opts := sampleTable()
	opts.Columns[1].Less = func(a, b Cell) bool {
		ai, _ := strconv.Atoi(a.Text)
		bi, _ := strconv.Atoi(b.Text)
		return ai < bi
	}
	tbl, err := NewTable(p, opts)
	if err != nil {
		t.Fatal(err)
	}
	tbl.Draw()
	if tbl.CursorRow() != 0 || tbl.Rows()[tbl.CursorRow()][0].Text != "pear" {
		t.Fatalf("initial %v", tbl.CursorRow())
	}
	if !tbl.Offer(keyRune(']')) {
		t.Fatal("]")
	}
	if !tbl.Offer(keyRune('s')) {
		t.Fatal("s asc")
	}
	if tbl.SortColumn() != 1 || tbl.SortOrder() != SortAsc {
		t.Fatalf("asc col=%d ord=%d", tbl.SortColumn(), tbl.SortOrder())
	}
	tbl.Draw()
	if !strings.Contains(planeRow(p, 1), "pear") {
		t.Fatalf("qty asc\n%s", planeText(p))
	}
	tbl.Offer(keyRune('s'))
	if tbl.SortOrder() != SortDesc {
		t.Fatalf("desc %d", tbl.SortOrder())
	}
	tbl.Draw()
	if !strings.Contains(planeRow(p, 1), "apple") {
		t.Fatalf("qty desc\n%s", planeText(p))
	}
	tbl.Offer(keyRune('s'))
	if tbl.SortOrder() != SortOff {
		t.Fatalf("off %d", tbl.SortOrder())
	}
	tbl.Draw()
	if !strings.Contains(planeRow(p, 1), "pear") {
		t.Fatalf("restored\n%s", planeText(p))
	}
}

func TestTableSortHeaderClick(t *testing.T) {
	_, p, _ := openUI(t, 24, 5, true)
	tbl, err := NewTable(p, sampleTable())
	if err != nil {
		t.Fatal(err)
	}
	tbl.Draw()
	if !tbl.Offer(mouseAt(0, 0, daifuku.ButtonLeft, daifuku.MousePress)) {
		t.Fatal("header click")
	}
	if tbl.SortOrder() != SortAsc || tbl.SortColumn() != 0 {
		t.Fatalf("click asc col=%d ord=%d", tbl.SortColumn(), tbl.SortOrder())
	}
	tbl.Draw()
	if !strings.Contains(planeRow(p, 1), "apple") {
		t.Fatalf("name asc\n%s", planeText(p))
	}
	tbl.Offer(mouseAt(0, 0, daifuku.ButtonLeft, daifuku.MousePress))
	if tbl.SortOrder() != SortDesc {
		t.Fatalf("click desc %d", tbl.SortOrder())
	}
	tbl.Offer(mouseAt(0, 0, daifuku.ButtonLeft, daifuku.MousePress))
	if tbl.SortOrder() != SortOff {
		t.Fatalf("click off %d", tbl.SortOrder())
	}
}

func TestTableSelectionModes(t *testing.T) {
	_, p, _ := openUI(t, 20, 5, false)
	opts := sampleTable()
	opts.Selection = SelectNone
	tbl, err := NewTable(p, opts)
	if err != nil {
		t.Fatal(err)
	}
	tbl.Offer(keyRune(' '))
	if got := tbl.SelectedRows(); len(got) != 0 {
		t.Fatalf("none %v", got)
	}
	tbl.Offer(keyCode(daifuku.KeyDown))
	if tbl.Cursor() != 1 {
		t.Fatalf("cursor %d", tbl.Cursor())
	}

	opts.Selection = SelectRow
	tbl, err = NewTable(p, opts)
	if err != nil {
		t.Fatal(err)
	}
	if got := tbl.SelectedRows(); len(got) != 1 || got[0] != 0 {
		t.Fatalf("row initial %v", got)
	}
	tbl.Offer(keyRune('j'))
	if got := tbl.SelectedRows(); len(got) != 1 || got[0] != 1 {
		t.Fatalf("row follow %v", got)
	}

	opts.Selection = SelectMulti
	tbl, err = NewTable(p, opts)
	if err != nil {
		t.Fatal(err)
	}
	tbl.Offer(keyRune(' '))
	tbl.Offer(keyRune('j'))
	tbl.Offer(keyCode(daifuku.KeyEnter))
	got := tbl.SelectedRows()
	if len(got) != 2 {
		t.Fatalf("multi %v", got)
	}
	tbl.Offer(keyRune('a'))
	if len(tbl.SelectedRows()) != 3 {
		t.Fatalf("all %v", tbl.SelectedRows())
	}
	tbl.Offer(keyRune('n'))
	if len(tbl.SelectedRows()) != 0 {
		t.Fatalf("clear %v", tbl.SelectedRows())
	}
}

func TestTableScrollKeys(t *testing.T) {
	_, p, _ := openUI(t, 12, 4, false)
	var rows [][]string
	for i := 0; i < 10; i++ {
		rows = append(rows, []string{fmt.Sprintf("line-%d", i), "abcdefghijklmnop"})
	}
	tbl, err := NewTable(p, TableOptions{
		Header:  true,
		Columns: []Column{{Title: "A", Width: Fixed(8)}, {Title: "B", Width: Fixed(16)}},
	})
	if err != nil {
		t.Fatal(err)
	}
	tbl.SetStringRows(rows)
	tbl.Draw()
	if !strings.Contains(planeText(p), "line-0") || strings.Contains(planeText(p), "line-6") {
		t.Fatalf("top\n%s", planeText(p))
	}
	tbl.Offer(keyRune('j'))
	tbl.Offer(keyCode(daifuku.KeyDown))
	if tbl.Cursor() != 2 {
		t.Fatalf("cursor %d", tbl.Cursor())
	}
	tbl.Offer(keyCode(daifuku.KeyPgDown))
	tbl.Draw()
	_, y := tbl.Offset()
	if y < 1 {
		t.Fatalf("pgdn y=%d", y)
	}
	tbl.Offer(keyRune('G'))
	tbl.Draw()
	if !strings.Contains(planeText(p), "line-9") {
		t.Fatalf("G\n%s", planeText(p))
	}
	tbl.Offer(keyRune('g'))
	_, y = tbl.Offset()
	if y != 0 {
		t.Fatalf("g %d", y)
	}
	tbl.Offer(keyRune('l'))
	tbl.Offer(keyCode(daifuku.KeyRight))
	x, _ := tbl.Offset()
	if x != 2 {
		t.Fatalf("pan %d", x)
	}
	tbl.Offer(daifuku.KeyEvent{Key: daifuku.Key{Code: daifuku.KeyRight, Mod: daifuku.ModShift}})
	x, _ = tbl.Offset()
	if x != 3 {
		t.Fatalf("shift-right %d", x)
	}
	tbl.Offer(keyRune('h'))
	tbl.Offer(keyCode(daifuku.KeyLeft))
	x, _ = tbl.Offset()
	if x != 1 {
		t.Fatalf("left %d", x)
	}
}

func TestTableZebra(t *testing.T) {
	_, p, _ := openUI(t, 12, 4, false)
	tbl, err := NewTable(p, TableOptions{
		Header:  true,
		Zebra:   true,
		Columns: []Column{{Title: "N", Width: Flex(1)}},
		Rows: [][]Cell{
			{{Text: "one"}},
			{{Text: "two"}},
			{{Text: "three"}},
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	tbl.Draw()
	c0, _ := p.Cell(0, 1)
	c1, _ := p.Cell(0, 2)
	if c0.Style.Attr&daifuku.Reverse == 0 {
		t.Fatal("cursor row")
	}
	if c1.Style.Attr&daifuku.Dim == 0 {
		t.Fatalf("zebra %+v", c1.Style)
	}
}

func TestTableStyledCell(t *testing.T) {
	_, p, _ := openUI(t, 10, 3, false)
	bold := daifuku.Style{}.WithAttr(daifuku.Bold)
	tbl, err := NewTable(p, TableOptions{
		Columns: []Column{{Title: "N", Width: Flex(1)}},
		Rows: [][]Cell{
			{{Text: "aa"}},
			{{Text: "bb", Style: bold}},
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	tbl.Draw()
	c, _ := p.Cell(0, 1)
	if c.Style.Attr&daifuku.Bold == 0 {
		t.Fatal("styled cell")
	}
}

func TestTableResizeNoGhosting(t *testing.T) {
	scr, p, _ := openUI(t, 16, 6, false)
	var rows [][]Cell
	for i := 0; i < 8; i++ {
		rows = append(rows, []Cell{{Text: fmt.Sprintf("row-%d-xxxx", i)}})
	}
	tbl, err := NewTable(p, TableOptions{
		Header:  true,
		Columns: []Column{{Title: "Item", Width: Flex(1)}},
		Rows:    rows,
	})
	if err != nil {
		t.Fatal(err)
	}
	tbl.Offer(keyCode(daifuku.KeyEnd))
	tbl.Draw()
	p.Resize(8, 3)
	tbl.Resize()
	tbl.Draw()
	text := planeText(p)
	if strings.Contains(text, "row-0-xxxx") {
		t.Fatalf("ghost\n%s", text)
	}
	_, y := tbl.Offset()
	if y < 0 {
		t.Fatalf("offset %d", y)
	}
	w, h := p.Size()
	if w != 8 || h != 3 {
		t.Fatalf("size %dx%d", w, h)
	}
	probe := scr.NewPlane(0, 0, 1, 1)
	if probe.Z() > 3 {
		t.Fatalf("table leaked planes z=%d", probe.Z())
	}
	probe.Close()
}

func TestTableMouseOptIn(t *testing.T) {
	_, p, _ := openUI(t, 20, 5, false)
	tbl, err := NewTable(p, sampleTable())
	if err != nil {
		t.Fatal(err)
	}
	tbl.Draw()
	if tbl.Offer(mouseAt(0, 0, daifuku.ButtonLeft, daifuku.MousePress)) {
		t.Fatal("mouse without tracking")
	}
	if tbl.Offer(mouseAt(0, 2, daifuku.ButtonWheelDown, daifuku.MouseWheel)) {
		t.Fatal("wheel without tracking")
	}

	_, p, _ = openUI(t, 20, 5, true)
	tbl, err = NewTable(p, sampleTable())
	if err != nil {
		t.Fatal(err)
	}
	tbl.Draw()
	if !tbl.Offer(mouseAt(1, 2, daifuku.ButtonLeft, daifuku.MousePress)) {
		t.Fatal("body click")
	}
	if tbl.Cursor() != 1 {
		t.Fatalf("click cursor %d", tbl.Cursor())
	}
	if !tbl.Offer(mouseAt(1, 2, daifuku.ButtonWheelDown, daifuku.MouseWheel)) {
		t.Fatal("wheel")
	}
}

func TestTableScrollbars(t *testing.T) {
	_, p, _ := openUI(t, 10, 5, false)
	var rows [][]Cell
	for i := 0; i < 12; i++ {
		rows = append(rows, []Cell{{Text: fmt.Sprintf("r%d-xxxxxx", i)}, {Text: "yyyyyyyy"}})
	}
	tbl, err := NewTable(p, TableOptions{
		Header:     true,
		Scrollbars: true,
		Columns:    []Column{{Title: "A", Width: Fixed(10)}, {Title: "B", Width: Fixed(8)}},
		Rows:       rows,
	})
	if err != nil {
		t.Fatal(err)
	}
	tbl.Draw()
	found := false
	for y := 0; y < 5; y++ {
		r := cellRune(p, 9, y)
		if r == '█' || r == '│' {
			found = true
		}
	}
	if !found {
		t.Fatalf("no vertical scrollbar\n%s", planeText(p))
	}
	bottom := planeRow(p, 4)
	if !strings.ContainsRune(bottom, '─') && !strings.ContainsRune(bottom, '█') {
		t.Fatalf("no horizontal scrollbar %q", bottom)
	}
}

func TestTableZeroStyleFallback(t *testing.T) {
	_, p, _ := openUI(t, 8, 2, false)
	tbl, err := NewTable(p, TableOptions{
		Columns: []Column{{Title: "N", Width: Flex(1)}},
		Rows:    [][]Cell{{{Text: "hi"}}},
	})
	if err != nil {
		t.Fatal(err)
	}
	tbl.Offer(keyCode(daifuku.KeyDown))
	tbl.Draw()
	// cursor uses reverse; a non-cursor paint needs a second row
	tbl.SetRows([][]Cell{{{Text: "hi"}}, {{Text: "zz"}}})
	tbl.SetCursor(1)
	tbl.Draw()
	c, ok := p.Cell(0, 0)
	if !ok || c.Style != (daifuku.Style{}) {
		t.Fatalf("zero style %+v", c.Style)
	}
}

func TestTableSortableOff(t *testing.T) {
	_, p, _ := openUI(t, 16, 4, false)
	opts := sampleTable()
	opts.Sortable = false
	tbl, err := NewTable(p, opts)
	if err != nil {
		t.Fatal(err)
	}
	if tbl.Offer(keyRune('s')) {
		t.Fatal("s without sortable")
	}
	if tbl.SortOrder() != SortOff {
		t.Fatal("sorted")
	}
}
