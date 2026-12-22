package ui

import (
	"strings"
	"testing"

	"github.com/IMetZach/daifuku"
)

type stubField struct {
	plane   *daifuku.Plane
	value   string
	def     string
	focused bool
	err     string
}

func (s *stubField) Bind(plane *daifuku.Plane) error {
	if plane == nil {
		return ErrNilPlane
	}
	s.plane = plane
	return nil
}

func (s *stubField) Plane() *daifuku.Plane { return s.plane }
func (s *stubField) Value() string         { return s.value }
func (s *stubField) SetValue(v string)     { s.value = v }

func (s *stubField) Validate() error {
	if s.value == "" {
		s.err = "required"
		return errString("required")
	}
	s.err = ""
	return nil
}

func (s *stubField) Error() string { return s.err }
func (s *stubField) Reset()        { s.value = s.def; s.err = "" }

func (s *stubField) Draw() {
	if s.plane != nil {
		put(s.plane, 0, 0, s.value, daifuku.Style{})
	}
}

func (s *stubField) Offer(daifuku.Event) bool { return false }
func (s *stubField) SetFocused(f bool)        { s.focused = f }
func (s *stubField) Focused() bool            { return s.focused }

type errString string

func (e errString) Error() string { return string(e) }

func sampleForm() FormOptions {
	return FormOptions{
		LabelWidth: 8,
		Fields: []FormField{
			{Name: "name", Label: "Name", Text: TextInputOptions{Placeholder: "Ada", Validate: Required()}},
			{Name: "age", Label: "Age", Text: TextInputOptions{Value: "3", Validate: Int(1, 120)}},
			{Name: "color", Label: "Color", Kind: FieldSelect, Select: SelectOptions{Values: []string{"red", "green"}}, Validate: OneOf("red", "green")},
			{Name: "ok", Label: "OK", Kind: FieldToggle, Toggle: ToggleOptions{Checked: true}},
			{Name: "note", Label: "Note", Kind: FieldCustom, Custom: &stubField{value: "hi", def: "hi"}},
		},
	}
}

func TestFormNil(t *testing.T) {
	if _, err := NewForm(nil, FormOptions{}); err != ErrNilPlane {
		t.Fatalf("nil plane: %v", err)
	}
}

func TestFormTraverseSubmitReset(t *testing.T) {
	_, p, _ := openUI(t, 40, 10, false)
	form, err := NewForm(p, sampleForm())
	if err != nil {
		t.Fatal(err)
	}
	defer form.Close()
	form.Draw()
	text := planeText(p)
	namePlane := form.Field(0).Plane()
	if !strings.Contains(text, "Name") || namePlane == nil || !strings.Contains(planeText(namePlane), "Ada") {
		t.Fatalf("draw\n%s\nfield %s", text, planeText(namePlane))
	}
	if form.Focused() != 0 {
		t.Fatalf("focus %d", form.Focused())
	}
	form.Offer(keyCode(daifuku.KeyTab))
	if form.Focused() != 1 {
		t.Fatalf("tab %d", form.Focused())
	}
	form.Offer(daifuku.KeyEvent{Key: daifuku.Key{Code: daifuku.KeyTab, Mod: daifuku.ModShift}})
	if form.Focused() != 0 {
		t.Fatalf("shift-tab %d", form.Focused())
	}
	form.Offer(keyCode(daifuku.KeyDown))
	if form.Focused() != 1 {
		t.Fatalf("down %d", form.Focused())
	}
	form.Offer(keyCode(daifuku.KeyUp))
	if form.Focused() != 0 {
		t.Fatalf("up %d", form.Focused())
	}

	if _, err := form.Submit(); err == nil {
		t.Fatal("expected required name")
	}
	form.Draw()
	if !strings.Contains(planeText(p), "required") {
		t.Fatalf("inline error\n%s", planeText(p))
	}

	form.Offer(keyRune('A'))
	form.Offer(keyRune('d'))
	form.Offer(keyRune('a'))
	vals, err := form.Submit()
	if err != nil {
		t.Fatal(err)
	}
	if vals["name"] != "Ada" || vals["age"] != "3" || vals["color"] != "red" || vals["ok"] != "true" || vals["note"] != "hi" {
		t.Fatalf("values %+v", vals)
	}

	form.Field(1).SetValue("9")
	form.Reset()
	if form.Values()["age"] != "3" || form.Values()["name"] != "" {
		t.Fatalf("reset %+v", form.Values())
	}
}

func TestFormEnterSubmitsFromAnyField(t *testing.T) {
	_, p, _ := openUI(t, 32, 6, false)
	form, err := NewForm(p, FormOptions{
		Fields: []FormField{
			{Name: "a", Label: "A", Text: TextInputOptions{Value: "x"}},
			{Name: "b", Label: "B", Kind: FieldSelect, Select: SelectOptions{Values: []string{"one", "two"}}},
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	defer form.Close()
	form.Offer(keyCode(daifuku.KeyEnter))
	if form.Values()["b"] != "one" {
		t.Fatal("enter should submit, not cycle")
	}
	form.SetFocused(1)
	form.Offer(keyRune(' '))
	if form.Values()["b"] != "two" {
		t.Fatalf("space cycle %s", form.Values()["b"])
	}
}

func TestFormResizeNoLeakOrGhost(t *testing.T) {
	scr, p, _ := openUI(t, 40, 10, false)
	form, err := NewForm(p, sampleForm())
	if err != nil {
		t.Fatal(err)
	}
	form.Draw()
	planes := make([]*daifuku.Plane, 5)
	for i := 0; i < 5; i++ {
		planes[i] = form.Field(i).Plane()
	}
	p.Resize(20, 4)
	form.Resize()
	form.Draw()
	for i := 0; i < 5; i++ {
		if form.Field(i).Plane() != planes[i] {
			t.Fatal("resize replaced a plane")
		}
	}
	p.Resize(8, 2)
	form.Resize()
	form.Draw()
	text := planeText(p)
	if strings.Contains(text, "required") {
		t.Fatalf("ghost error\n%s", text)
	}
	probe := scr.NewPlane(0, 0, 1, 1)
	// openUI plane + 5 field planes + probe
	if probe.Z() > 7 {
		t.Fatalf("leaked planes z=%d", probe.Z())
	}
	probe.Close()
	form.Close()
	if _, ok := planes[0].Cell(0, 0); ok {
		t.Fatal("close left a plane")
	}
	probe = scr.NewPlane(0, 0, 1, 1)
	if probe.Z() > 2 {
		t.Fatalf("ghost plane z=%d", probe.Z())
	}
	probe.Close()
}

func TestFormMouse(t *testing.T) {
	_, p, _ := openUI(t, 40, 8, false)
	form, err := NewForm(p, sampleForm())
	if err != nil {
		t.Fatal(err)
	}
	defer form.Close()
	form.Draw()
	if form.Offer(mouseAt(10, 3, daifuku.ButtonLeft, daifuku.MousePress)) {
		t.Fatal("mouse without tracking")
	}

	_, p, _ = openUI(t, 40, 8, true)
	form, err = NewForm(p, sampleForm())
	if err != nil {
		t.Fatal(err)
	}
	defer form.Close()
	form.Draw()
	if !form.Offer(mouseAt(12, 3, daifuku.ButtonLeft, daifuku.MousePress)) {
		t.Fatal("click")
	}
	if form.Focused() != 3 {
		t.Fatalf("click focus %d text\n%s", form.Focused(), planeText(p))
	}
	if form.Values()["ok"] != "false" {
		t.Fatalf("click toggle %s", form.Values()["ok"])
	}
}
