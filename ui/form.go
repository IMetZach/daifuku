package ui

import (
	"fmt"
	"strings"

	"github.com/IMetZach/daifuku"
)

// FieldKind selects which built-in control a FormField constructs.
// FieldCustom uses Custom. The zero value is FieldText.
type FieldKind int

const (
	// FieldText builds a TextInput.
	FieldText FieldKind = iota
	// FieldSelect builds a Select.
	FieldSelect
	// FieldToggle builds a Toggle.
	FieldToggle
	// FieldCustom uses FormField.Custom.
	FieldCustom
)

// FormField is one row of a Form. Name is the Submit key. Label is drawn
// in the label column. Validate, when set, runs after the control's own
// validator.
type FormField struct {
	Name     string
	Label    string
	Kind     FieldKind
	Text     TextInputOptions
	Select   SelectOptions
	Toggle   ToggleOptions
	Custom   Field
	Validate Validator
}

// FormStyles holds Form chrome. A zero Style selects the widget default.
type FormStyles struct {
	Style      daifuku.Style
	Label      daifuku.Style
	FocusLabel daifuku.Style
	Error      daifuku.Style
}

// FormOptions configures a Form. LabelWidth of 0 picks a width from the
// longest label. Fields are TextInput, Select, Toggle, or a custom Field.
type FormOptions struct {
	Fields     []FormField
	LabelWidth int
	Styles     FormStyles
}

// FieldError is one failed field from Submit.
type FieldError struct {
	Index int
	Name  string
	Label string
	Err   error
}

// Error implements error.
func (e FieldError) Error() string {
	name := e.Name
	if name == "" {
		name = e.Label
	}
	if name == "" {
		name = fmt.Sprintf("field %d", e.Index)
	}
	if e.Err == nil {
		return name
	}
	return name + ": " + e.Err.Error()
}

// FieldErrors is the Submit error when one or more fields fail.
type FieldErrors []FieldError

// Error implements error.
func (e FieldErrors) Error() string {
	if len(e) == 0 {
		return ""
	}
	parts := make([]string, len(e))
	for i, fe := range e {
		parts[i] = fe.Error()
	}
	return strings.Join(parts, "; ")
}

type formRow struct {
	spec  FormField
	field Field
	plane *daifuku.Plane
	name  string
	label string
	err   string
}

// Form is a vertical stack of labeled fields on a plane the caller owns.
//
// NewForm creates one child plane per field. Resize moves and resizes
// those planes in place and hides a collapsed row by clipping it outside
// the parent. Close closes the child planes. Draw never calls NewPlane.
//
// Tab and Down move to the next field. Shift-Tab and Up move to the
// previous field. Enter submits the form from any field, including the
// last one. Space still toggles a focused Toggle and cycles a focused
// Select. Inline errors appear under the field after a failed Submit or
// Validate. Reset restores the defaults captured at construction.
//
// A click focuses a field and is then offered to that control when mouse
// tracking is on.
type Form struct {
	plane  *daifuku.Plane
	opts   FormOptions
	rows   []formRow
	index  int
	top    int
	labelW int
}

// NewForm builds a form on plane and mounts one child plane per field.
// The parent plane is not closed.
func NewForm(plane *daifuku.Plane, opts FormOptions) (*Form, error) {
	if plane == nil {
		return nil, ErrNilPlane
	}
	f := &Form{plane: plane, opts: opts}
	f.opts.Styles.Style = defaultStyle(opts.Styles.Style, daifuku.Style{})
	f.opts.Styles.Label = defaultStyle(opts.Styles.Label, daifuku.Style{})
	f.opts.Styles.FocusLabel = defaultStyle(opts.Styles.FocusLabel, daifuku.Style{}.WithAttr(daifuku.Bold))
	f.opts.Styles.Error = defaultStyle(opts.Styles.Error, daifuku.Style{}.WithFG(daifuku.Indexed(daifuku.Red)))
	if err := f.mount(); err != nil {
		f.Close()
		return nil, err
	}
	f.Resize()
	f.applyFocus()
	return f, nil
}

func (f *Form) mount() error {
	f.rows = make([]formRow, len(f.opts.Fields))
	for i, spec := range f.opts.Fields {
		child := f.plane.NewPlane(0, 0, 1, 1)
		if child == nil {
			return ErrNilPlane
		}
		field, err := bindField(child, spec)
		if err != nil {
			child.Close()
			return err
		}
		name := spec.Name
		if name == "" {
			name = spec.Label
		}
		if name == "" {
			name = fmt.Sprintf("field%d", i)
		}
		label := spec.Label
		if label == "" {
			label = name
		}
		f.rows[i] = formRow{spec: spec, field: field, plane: child, name: name, label: label}
	}
	return nil
}

func bindField(plane *daifuku.Plane, spec FormField) (Field, error) {
	switch spec.Kind {
	case FieldSelect:
		s := newSelect(spec.Select)
		if spec.Validate != nil {
			s.SetValidate(spec.Validate)
		}
		if err := s.Bind(plane); err != nil {
			return nil, err
		}
		return s, nil
	case FieldToggle:
		t := newToggle(spec.Toggle)
		if spec.Validate != nil {
			t.SetValidate(spec.Validate)
		}
		if err := t.Bind(plane); err != nil {
			return nil, err
		}
		return t, nil
	case FieldCustom:
		if spec.Custom == nil {
			return nil, fmt.Errorf("ui: nil custom field")
		}
		if err := spec.Custom.Bind(plane); err != nil {
			return nil, err
		}
		return spec.Custom, nil
	default:
		opts := spec.Text
		if spec.Validate != nil && opts.Validate == nil {
			opts.Validate = spec.Validate
		} else if spec.Validate != nil && opts.Validate != nil {
			opts.Validate = All(opts.Validate, spec.Validate)
		}
		in := newTextInput(opts)
		if err := in.Bind(plane); err != nil {
			return nil, err
		}
		return in, nil
	}
}

// Plane is the parent plane the form draws labels on.
func (f *Form) Plane() *daifuku.Plane {
	if f == nil {
		return nil
	}
	return f.plane
}

// Close closes the child planes this form created. The parent stays open.
func (f *Form) Close() {
	if f == nil {
		return
	}
	for i := range f.rows {
		if f.rows[i].plane != nil {
			f.rows[i].plane.Close()
			f.rows[i].plane = nil
		}
	}
}

// Focused is the focused field index.
func (f *Form) Focused() int {
	if f == nil {
		return 0
	}
	return f.index
}

// SetFocused moves focus to i when that field exists.
func (f *Form) SetFocused(i int) {
	if f == nil || len(f.rows) == 0 {
		return
	}
	f.index = clamp(i, 0, len(f.rows)-1)
	f.applyFocus()
}

// Field returns the live control at i, or nil.
func (f *Form) Field(i int) Field {
	if f == nil || i < 0 || i >= len(f.rows) {
		return nil
	}
	return f.rows[i].field
}

// Values returns the current field values keyed by Name.
func (f *Form) Values() map[string]string {
	out := make(map[string]string, len(f.rows))
	if f == nil {
		return out
	}
	for _, row := range f.rows {
		if row.field != nil {
			out[row.name] = row.field.Value()
		}
	}
	return out
}

// Validate runs every field validator and stores inline errors.
func (f *Form) Validate() error {
	if f == nil {
		return nil
	}
	_, err := f.collect(true)
	return err
}

// Submit validates every field. On success it returns the values.
// On failure it returns FieldErrors and leaves inline errors on the form.
func (f *Form) Submit() (map[string]string, error) {
	if f == nil {
		return nil, nil
	}
	return f.collect(true)
}

func (f *Form) collect(store bool) (map[string]string, error) {
	values := f.Values()
	var errs FieldErrors
	for i := range f.rows {
		row := &f.rows[i]
		var err error
		if row.field != nil {
			err = row.field.Validate()
		}
		if err == nil && row.spec.Kind != FieldText {
			err = runValidate(row.spec.Validate, values[row.name])
		}
		if store {
			if err != nil {
				row.err = err.Error()
			} else if row.field != nil {
				row.err = row.field.Error()
			} else {
				row.err = ""
			}
		}
		if err != nil {
			errs = append(errs, FieldError{Index: i, Name: row.name, Label: row.label, Err: err})
		}
	}
	if len(errs) > 0 {
		return nil, errs
	}
	return values, nil
}

// Reset restores every field default and clears inline errors.
func (f *Form) Reset() {
	if f == nil {
		return
	}
	for i := range f.rows {
		if f.rows[i].field != nil {
			f.rows[i].field.Reset()
		}
		f.rows[i].err = ""
	}
	f.index = 0
	f.top = 0
	f.applyFocus()
}

// Resize reflows child planes for the current parent size. Call this
// after the parent plane changes size.
func (f *Form) Resize() {
	if f == nil || f.plane == nil {
		return
	}
	w, h := f.plane.Size()
	f.labelW = f.opts.LabelWidth
	if f.labelW <= 0 {
		f.labelW = f.autoLabelWidth()
	}
	if f.labelW > w-1 && w > 1 {
		f.labelW = w / 3
	}
	if f.labelW < 0 {
		f.labelW = 0
	}
	f.top = f.revealTop(h)
	rects := f.fieldRects(w, h)
	planes := make([]*daifuku.Plane, len(f.rows))
	for i := range f.rows {
		planes[i] = f.rows[i].plane
	}
	SyncPlanes(planes, rects)
}

func (f *Form) autoLabelWidth() int {
	n := 0
	for _, row := range f.rows {
		lw := daifuku.StringWidth(row.label)
		if lw > n {
			n = lw
		}
	}
	if n > 0 {
		n++
	}
	return n
}

func (f *Form) fieldHeight(i int) int {
	if i < 0 || i >= len(f.rows) {
		return 1
	}
	if f.rows[i].err != "" {
		return 2
	}
	return 1
}

func (f *Form) contentHeight() int {
	n := 0
	for i := range f.rows {
		n += f.fieldHeight(i)
	}
	return n
}

func (f *Form) fieldY(i int) int {
	y := 0
	for j := 0; j < i && j < len(f.rows); j++ {
		y += f.fieldHeight(j)
	}
	return y
}

func (f *Form) revealTop(h int) int {
	if len(f.rows) == 0 {
		return 0
	}
	if h < 1 {
		h = 1
	}
	y := f.fieldY(f.index)
	fh := f.fieldHeight(f.index)
	top := f.top
	if y < top {
		top = y
	}
	if y+fh > top+h {
		top = y + fh - h
	}
	maxTop := f.contentHeight() - h
	if maxTop < 0 {
		maxTop = 0
	}
	if top > maxTop {
		top = maxTop
	}
	if top < 0 {
		top = 0
	}
	return top
}

func (f *Form) fieldRects(w, h int) []Rect {
	rects := make([]Rect, len(f.rows))
	fw := w - f.labelW
	if fw < 1 {
		fw = 1
	}
	if f.labelW >= w {
		fw = 0
	}
	for i := range f.rows {
		y := f.fieldY(i) - f.top
		if y < 0 || y >= h || fw < 1 {
			rects[i] = Rect{}
			continue
		}
		rects[i] = Rect{X: f.labelW, Y: y, W: fw, H: 1}
	}
	return rects
}

func (f *Form) applyFocus() {
	for i := range f.rows {
		if f.rows[i].field != nil {
			f.rows[i].field.SetFocused(i == f.index)
		}
	}
}

func (f *Form) move(delta int) {
	if len(f.rows) == 0 {
		return
	}
	n := len(f.rows)
	f.index = (f.index + delta%n + n) % n
	f.applyFocus()
	if f.plane != nil {
		_, h := f.plane.Size()
		f.top = f.revealTop(h)
	}
}

// Offer handles traversal, submit, and field input. Enter submits the
// form from any field.
func (f *Form) Offer(ev daifuku.Event) bool {
	if f == nil {
		return false
	}
	if key, ok := keyOf(ev); ok {
		return f.offerKey(key)
	}
	me, ok := ev.(daifuku.MouseEvent)
	if !ok || !mouseEnabled(f.plane) {
		return false
	}
	return f.offerMouse(me)
}

func (f *Form) offerKey(k daifuku.Key) bool {
	switch k.Code {
	case daifuku.KeyTab:
		if k.Mod&daifuku.ModShift != 0 {
			f.move(-1)
		} else {
			f.move(1)
		}
		return true
	case daifuku.KeyUp:
		f.move(-1)
		return true
	case daifuku.KeyDown:
		f.move(1)
		return true
	case daifuku.KeyEnter:
		_, _ = f.Submit()
		return true
	}
	if len(f.rows) == 0 || f.rows[f.index].field == nil {
		return false
	}
	return f.rows[f.index].field.Offer(daifuku.KeyEvent{Key: k})
}

func (f *Form) offerMouse(me daifuku.MouseEvent) bool {
	_, y, inside := local(f.plane, me.X, me.Y)
	if !inside {
		return false
	}
	if me.Action != daifuku.MousePress || me.Button != daifuku.ButtonLeft {
		return false
	}
	_, h := f.plane.Size()
	for i := range f.rows {
		fy := f.fieldY(i) - f.top
		if fy < 0 || fy >= h {
			continue
		}
		span := f.fieldHeight(i)
		if y >= fy && y < fy+span {
			f.index = i
			f.applyFocus()
			if f.rows[i].field != nil {
				f.rows[i].field.Offer(me)
			}
			return true
		}
	}
	return true
}

// Draw paints labels, inline errors, and each field. It clears the
// parent first so a shrink leaves no ghost cells.
func (f *Form) Draw() {
	if f == nil || f.plane == nil {
		return
	}
	f.Resize()
	w, h := f.plane.Size()
	f.plane.Clear()
	fillPlane(f.plane, f.opts.Styles.Style)
	if w < 1 || h < 1 {
		return
	}
	for i := range f.rows {
		y := f.fieldY(i) - f.top
		if y < 0 || y >= h {
			if f.rows[i].field != nil {
				f.rows[i].field.SetFocused(i == f.index)
			}
			continue
		}
		st := f.opts.Styles.Label
		if i == f.index {
			st = f.opts.Styles.FocusLabel
		}
		if f.labelW > 0 {
			put(f.plane, 0, y, pad(clip(f.rows[i].label, f.labelW), f.labelW), st)
		}
		if f.rows[i].field != nil {
			f.rows[i].field.Draw()
		}
		if f.rows[i].err != "" && y+1 < h {
			put(f.plane, 0, y+1, pad(f.rows[i].err, w), f.opts.Styles.Error)
		}
	}
}
