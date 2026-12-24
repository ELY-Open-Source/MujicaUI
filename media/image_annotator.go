package media

import (
	"encoding/json"
	"fmt"
	"image"
	"log/slog"
	"math"
	"slices"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/data"
	"github.com/ELY-Open-Source/MujicaUI/icons"
	"github.com/ELY-Open-Source/MujicaUI/input"
	"github.com/ELY-Open-Source/MujicaUI/internal"
	"github.com/ELY-Open-Source/MujicaUI/navigation"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

// AnnotationKind is the shape of an Annotation.
type AnnotationKind int

const (
	AnnotateRect AnnotationKind = iota
	AnnotateArrow
	AnnotateText
)

// Annotation is a mark in image pixels; text at From.
type Annotation struct {
	Kind     AnnotationKind
	From, To image.Point
	Text     string
}

// annotationJSON is the exported form of an Annotation.
type annotationJSON struct {
	Kind string `json:"kind"`
	X0   int    `json:"x0"`
	Y0   int    `json:"y0"`
	X1   int    `json:"x1"`
	Y1   int    `json:"y1"`
	Text string `json:"text,omitempty"`
}

// ExportAnnotations writes notes as JSON: kind, corners and text.
func ExportAnnotations(notes []Annotation) ([]byte, error) {
	out := make([]annotationJSON, len(notes))
	for i, n := range notes {
		out[i] = annotationJSON{[]string{"rect", "arrow", "text"}[n.Kind], n.From.X, n.From.Y, n.To.X, n.To.Y, n.Text}
	}
	return json.Marshal(out)
}

// ImageAnnotatorOptions configure an ImageAnnotator.
type ImageAnnotatorOptions struct {
	// Height is the stage's height; zero means 320.
	Height float32
	Label  string
}

// annotator is one editor's signals and drag.
type annotator struct {
	root     ui.Element
	notes    *ui.Signal[[]Annotation]
	tool     *ui.Signal[string]
	selected *ui.Signal[int]
	draft    *ui.Signal[string]
	// preview is the shape being drawn, if any.
	preview    *ui.Signal[Annotation]
	drawing    *ui.Signal[bool]
	pressing   bool
	start, now image.Point
}

var annotatorTools = []string{"select", "rect", "arrow", "text"}

// ImageAnnotator draws, selects, moves and deletes marks over src.
func ImageAnnotator(src ui.ImageSource, notes *ui.Signal[[]Annotation], opts ImageAnnotatorOptions) ui.Element {
	iw, ih := data.ViewerSize(src)
	size := image.Pt(int(iw), int(ih))
	need(notes, "mujica: ImageAnnotator requires non-nil value signal")
	all := checked(notes.Get, func(list []Annotation) {
		for _, n := range list {
			if n.Kind < AnnotateRect || n.Kind > AnnotateText || (n.Kind == AnnotateText && n.Text == "") {
				panic(fmt.Sprintf("mujica: ImageAnnotator bad annotation %+v", n))
			}
		}
	})
	ui.Untrack(all.Get)
	if opts.Height < 0 {
		panic("mujica: ImageAnnotator Height must not be negative")
	}
	h := opts.Height
	if h == 0 {
		h = 320
	}
	k := core.Tokens()
	a := &annotator{notes: notes, tool: ui.NewSignal("select"), selected: ui.NewSignal(-1),
		draft: ui.NewSignal(core.Msg("image_annotator.note")), preview: ui.NewSignal(Annotation{}), drawing: ui.NewSignal(false)}
	ui.Watch(func() bool { return a.selected.Get() >= len(all.Get()) }, func(out, _ bool) {
		if out {
			a.selected.Set(-1)
		}
	})
	a.root = ui.Column().Style(s.Gap(core.Density().Unit() * 2))
	label := opts.Label
	if label == "" {
		label = core.Msg("image_annotator.label")
	}
	chosen := core.Msg("image_annotator.selected")
	kinds := []string{core.Msg("image_annotator.rect"), core.Msg("image_annotator.arrow"), core.Msg("image_annotator.text")}
	return a.root.Children(func() {
		a.toolbar(k, all)
		stage := ui.Box().Focusable().Label(label).Description(func() string {
			if i, list := a.selected.Get(), all.Get(); i >= 0 && i < len(list) {
				return fmt.Sprintf(chosen, i+1, len(list), kinds[list[i].Kind])
			}
			return ""
		})
		stage.Style(s.Width(s.Fill), s.Height(h), s.Overflow(s.Clip), s.Radius(theme.ControlRadius), s.Background(VideoBlack), s.Cursor(s.CursorCrosshair))
		a.pointer(stage, size)
		stage.OnKey(a.keys(size))
		font := core.FontSize(theme.BodySize)
		stage.Draw(func(p *ui.Painter, r ui.Rect) {
			scale, ox, oy := cropperPlace(r, size)
			p.Image(src, ui.Rect{X: ox, Y: oy, W: iw * scale, H: ih * scale}, ui.FillBox)
			at := func(pt image.Point) (float32, float32) {
				return ox + float32(pt.X)*scale, oy + float32(pt.Y)*scale
			}
			list, sel := all.Peek(), a.selected.Peek()
			if a.drawing.Peek() {
				list = append(slices.Clone(list), a.preview.Peek())
			}
			for i, n := range list {
				annotatorPaint(p, k, n, at, font, i == sel)
			}
		})
		ui.Effect(func() {
			all.Get()
			a.selected.Get()
			a.preview.Get()
			a.drawing.Get()
			stage.Repaint()
		})
	})
}

// set stores list as the user's edit.
func (a *annotator) set(list []Annotation) {
	if slices.Equal(list, a.notes.Peek()) {
		return
	}
	a.notes.Set(list)
	slog.Debug("mujica: image_annotator changed", "count", len(list))
	a.root.SetChanged()
}

func (a *annotator) remove() {
	if i := a.selected.Peek(); i >= 0 {
		a.selected.Set(-1)
		a.set(slices.Delete(slices.Clone(a.notes.Peek()), i, i+1))
	}
}

func (a *annotator) add(n Annotation) {
	a.set(append(slices.Clone(a.notes.Peek()), n))
	a.selected.Set(len(a.notes.Peek()) - 1)
}

// move shifts the selected mark by d.
func (a *annotator) move(d image.Point) {
	if i := a.selected.Peek(); i >= 0 {
		list := slices.Clone(a.notes.Peek())
		list[i].From, list[i].To = list[i].From.Add(d), list[i].To.Add(d)
		a.set(list)
	}
}

// toolbar picks tools, edits text and deletes the selection.
func (a *annotator) toolbar(k theme.Tokens, all *ui.Memo[[]Annotation]) {
	u := core.Density().Unit()
	row := ui.Row().Style(s.Gap(u*2), s.Align(s.Center), s.Wrap(true))
	row.Children(func() {
		marks := []*ui.SVG{core.MediaPointer, core.MediaRect, core.MediaArrow, core.MediaText}
		segments := make([]navigation.Segment, len(annotatorTools))
		for i, id := range annotatorTools {
			segments[i] = navigation.Segment{ID: id, Label: core.Msg("image_annotator." + id), Icon: marks[i], HideLabel: true}
		}
		navigation.SegmentedControl(a.tool, segments, navigation.SegmentedControlOptions{Label: core.Msg("image_annotator.tool")})
		// editing is the selected text mark, or nothing.
		editing := func() (string, bool) {
			i, list := a.selected.Get(), all.Get()
			if i < 0 || i >= len(list) || list[i].Kind != AnnotateText {
				return "", false
			}
			return list[i].Text, true
		}
		ui.Watch(func() string { text, _ := editing(); return text }, func(text, _ string) {
			if text != "" {
				a.draft.Set(text)
			}
		})
		ui.Show(func() bool { _, on := editing(); return on || a.tool.Get() == "text" }, func() {
			field, _ := input.TextInput(a.draft, input.TextInputOptions{Label: core.Msg("image_annotator.textLabel")})
			field.Style(s.Width(180))
			field.OnChange(func() {
				i, text := a.selected.Peek(), a.draft.Peek()
				if i >= 0 && a.notes.Peek()[i].Kind == AnnotateText && text != "" {
					list := slices.Clone(a.notes.Peek())
					list[i].Text = text
					a.set(list)
				}
			})
		})
		core.IconAction(icons.Must("trash-2"), core.Msg("image_annotator.delete"), a.remove).
			Disabled(func() bool { return a.selected.Get() < 0 })
		count := core.Msg("image_annotator.count")
		ui.Text(func() string { return fmt.Sprintf(count, len(all.Get())) }).
			Style(s.FontSize(core.FontSize(theme.CaptionSize)), s.TextColor(k.TextMuted))
	})
}

// pointer draws shapes, selects by click, drags the selection.
func (a *annotator) pointer(stage ui.Element, size image.Point) {
	stage.OnPointer(func(ev ui.PointerEvent) {
		box := stage.Bounds()
		scale, ox, oy := cropperPlace(ui.Rect{W: box.W, H: box.H}, size)
		if ev.Button != 0 || scale <= 0 {
			return
		}
		pt := image.Pt(int(math.Round(float64((ev.X-ox)/scale))), int(math.Round(float64((ev.Y-oy)/scale))))
		pt = image.Pt(max(0, min(size.X, pt.X)), max(0, min(size.Y, pt.Y)))
		tool := slices.Index(annotatorTools, a.tool.Peek())
		switch ev.Kind {
		case ui.PointerPress:
			a.pressing, a.start, a.now = true, pt, pt
			if tool == 0 {
				a.selected.Set(annotatorHit(a.notes.Peek(), pt, int(8/scale)+1))
			}
		case ui.PointerMove:
			if !a.pressing {
				return
			}
			if tool == 0 {
				a.move(pt.Sub(a.now))
			}
			a.now = pt
			if tool == 1 || tool == 2 {
				a.preview.Set(Annotation{Kind: AnnotationKind(tool - 1), From: a.start, To: a.now})
				a.drawing.Set(true)
			}
		case ui.PointerRelease:
			if !a.pressing {
				return
			}
			a.pressing = false
			a.drawing.Set(false)
			big := absInt(a.now.X-a.start.X) >= 4 || absInt(a.now.Y-a.start.Y) >= 4
			switch {
			case tool == 3 && a.draft.Peek() != "":
				a.add(Annotation{Kind: AnnotateText, From: a.start, To: a.start, Text: a.draft.Peek()})
			case (tool == 1 || tool == 2) && big:
				a.add(Annotation{Kind: AnnotationKind(tool - 1), From: a.start, To: a.now})
			}
		case ui.PointerCancel:
			a.pressing = false
			a.drawing.Set(false)
		}
	})
}

// keys: [ ] select, arrows move, Delete removes, Escape clears.
func (a *annotator) keys(size image.Point) func(ui.KeyEvent) bool {
	step := max(1, size.X/100)
	arrows := map[ui.Key]image.Point{ui.KeyLeft: {-step, 0}, ui.KeyRight: {step, 0}, ui.KeyUp: {0, -step}, ui.KeyDown: {0, step}}
	return func(ev ui.KeyEvent) bool {
		if ev.Mods != 0 {
			return false
		}
		n, i := len(a.notes.Peek()), a.selected.Peek()
		d, arrow := arrows[ev.Key]
		switch {
		case n > 0 && ev.Key == ui.KeyBracketRight:
			a.selected.Set((i + 1) % n)
		case n > 0 && ev.Key == ui.KeyBracketLeft:
			a.selected.Set((i - 1 + n) % n)
		case i >= 0 && (ev.Key == ui.KeyDelete || ev.Key == ui.KeyBackspace):
			a.remove()
		case ev.Key == ui.KeyEscape:
			a.selected.Set(-1)
		case arrow:
			a.move(d)
		default:
			return false
		}
		return true
	}
}

// annotatorHit is the topmost mark near pt, or -1.
func annotatorHit(notes []Annotation, pt image.Point, slop int) int {
	for i := len(notes) - 1; i >= 0; i-- {
		n := notes[i]
		b := image.Rectangle{Min: n.From, Max: n.To}.Canon()
		if n.Kind == AnnotateText {
			b = image.Rectangle{Min: n.From, Max: n.From.Add(image.Pt(len(n.Text)*8, 18))}
		}
		if pt.In(b.Inset(-slop)) {
			return i
		}
	}
	return -1
}

func absInt(v int) int { return max(v, -v) }

// annotatorPaint draws a mark with a halo for any picture.
func annotatorPaint(p *ui.Painter, k theme.Tokens, n Annotation, at func(image.Point) (float32, float32), size float32, selected bool) {
	x0, y0 := at(n.From)
	x1, y1 := at(n.To)
	halo, ink := s.Hex("#FBF7EF"), s.Hex("#A12635")
	switch n.Kind {
	case AnnotateRect:
		b := ui.Rect{X: min(x0, x1), Y: min(y0, y1), W: core.Abs32(x1 - x0), H: core.Abs32(y1 - y0)}
		p.Border(b, halo, 4, 0)
		p.Border(b, ink, 2, 0)
	case AnnotateArrow:
		var path ui.Path
		path.MoveTo(x0, y0).LineTo(x1, y1)
		a := math.Atan2(float64(y1-y0), float64(x1-x0))
		for _, d := range []float64{2.6, -2.6} {
			path.MoveTo(x1, y1).LineTo(x1+12*float32(math.Cos(a+d)), y1+12*float32(math.Sin(a+d)))
		}
		p.StrokePath(&path, 4, halo)
		p.StrokePath(&path, 2, ink)
	case AnnotateText:
		text := p.ShapeText(n.Text, s.FontSize(size), 0)
		w, h := text.Width, text.Height
		p.Fill(ui.Rect{X: x0, Y: y0, W: w + 8, H: h + 4}, halo, theme.ControlRadius)
		p.Text(text, x0+4, y0+2, ink)
		x1, y1 = x0+w+8, y0+h+4
	}
	if selected {
		b := ui.Rect{X: min(x0, x1) - 4, Y: min(y0, y1) - 4, W: core.Abs32(x1-x0) + 8, H: core.Abs32(y1-y0) + 8}
		p.StrokeDashed(b, k.Focus, 0, 1)
		p.FillPath(internal.Diamond(b.X, b.Y, 8), k.Focus)
	}
}
