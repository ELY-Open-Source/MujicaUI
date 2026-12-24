package devtools

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/code"
	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/icons"
	"github.com/ELY-Open-Source/MujicaUI/input"
	"github.com/ELY-Open-Source/MujicaUI/internal"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

// JsonEditorOptions configure a JsonEditor.
type JsonEditorOptions struct {
	// Label names the editor; empty uses "JSON".
	Label string
	// MinHeight and MaxHeight default to 160 and 400 DIPs.
	MinHeight, MaxHeight float32
	// OnCheck hears each parse: whether the text is one JSON value, else where it fails.
	OnCheck func(valid bool, line, column int)
}

type jsonEditorCheck struct {
	src          string
	err          string
	line, column int
}

// JsonEditor edits and formats JSON with error locations.
func JsonEditor(text *ui.Signal[string], opts JsonEditorOptions) ui.Element {
	if text == nil || opts.MinHeight < 0 || opts.MaxHeight < 0 {
		panic("mujica: JsonEditor needs text and non-negative heights")
	}
	label := opts.Label
	if label == "" {
		label = core.Msg("json_editor.label")
	}
	minH, maxH := opts.MinHeight, opts.MaxHeight
	if minH == 0 {
		minH = 160
	}
	if maxH == 0 {
		maxH = 400
	}
	if minH > maxH {
		panic("mujica: JsonEditor MinHeight exceeds MaxHeight")
	}
	k := core.Tokens()
	u := core.Density().Unit()
	chk := ui.NewMemo(func() jsonEditorCheck { return jsonEditorValidate(text.Get()) })
	report := func(v jsonEditorCheck) {
		if opts.OnCheck != nil {
			opts.OnCheck(v.err == "", v.line, v.column)
		}
	}
	report(jsonEditorValidate(text.Peek()))
	ui.Watch(chk.Get, func(v, _ jsonEditorCheck) { report(v) })
	root := ui.Column().Style(s.NoShrink(true), s.Gap(u*2))
	return root.Children(func() {
		ui.Row().Style(s.Gap(u*2), s.Align(s.Center)).Children(func() {
			ui.Text(label).Style(s.FontWeight(600), s.Grow(1))
			input.Button(core.Msg("json_editor.format"), func() {
				var b bytes.Buffer
				if src := text.Peek(); json.Indent(&b, []byte(src), "", "  ") == nil && b.String() != src {
					text.Set(b.String())
					root.SetChanged()
					slog.Debug("mujica: json_editor format")
				}
			}, input.ButtonOptions{Variant: func() input.ButtonVariant { return input.Secondary }}).
				Disabled(func() bool { return chk.Get().err != "" })
		})
		area, in := input.TextArea(text, input.TextAreaOptions{Label: label, MinHeight: minH, MaxHeight: maxH,
			Error: func() string { return chk.Get().err }})
		area.OnChange(func() { root.SetChanged() })
		in.Style(s.Font(theme.MonoFont), s.FontSize(core.FontSize(code.CodeSize)))
		ui.DynamicOn(chk.Get, func(v jsonEditorCheck) {
			if v.err != "" {
				lines := strings.Split(v.src, "\n")
				if v.line >= 1 && v.line <= len(lines) {
					jsonEditorExcerpt(lines[v.line-1], v.line, v.column)
				}
				return
			}
			ui.Row().Style(s.Gap(u), s.Align(s.Center)).Role(ui.RoleStatus).Children(func() {
				ui.Icon(icons.Must("circle-check")).Style(s.Size(14, 14), s.TextColor(k.Success))
				ui.Text(core.Msg("json_editor.valid")).Style(s.TextColor(k.Success), s.FontSize(core.FontSize(theme.CaptionSize+1)))
			})
		})
	})
}

// jsonEditorValidate parses text once per change and locates any error.
func jsonEditorValidate(text string) (chk jsonEditorCheck) {
	chk.src = text
	dec := json.NewDecoder(strings.NewReader(text))
	dec.UseNumber()
	var v any
	err := dec.Decode(&v)
	var offset int64
	if err == nil {
		rest := text[dec.InputOffset():]
		offset = dec.InputOffset() + int64(len(rest)-len(strings.TrimLeft(rest, " \t\r\n"))) + 1
		var trailing any
		if next := dec.Decode(&trailing); next != io.EOF {
			err = errors.New("unexpected data after the value")
			if next != nil {
				err = next
			}
		}
	}
	if err == nil {
		return chk
	}
	var syn *json.SyntaxError
	var typ *json.UnmarshalTypeError
	switch {
	case errors.As(err, &syn):
		offset = syn.Offset
	case errors.As(err, &typ):
		offset = typ.Offset
	case strings.TrimSpace(text) == "":
		err, offset = errors.New("empty document"), 0
	default:
		if offset == 0 {
			offset = int64(len(text))
		}
	}
	before := text[:min(int(offset), len(text))]
	chk.line = strings.Count(before, "\n") + 1
	chk.column = len([]rune(before[strings.LastIndex(before, "\n")+1:]))
	chk.column = max(chk.column, 1)
	chk.err = fmt.Sprintf("%d:%d %v", chk.line, chk.column, err)
	return chk
}

// jsonEditorExcerpt shows an error line and column caret.
func jsonEditorExcerpt(line string, n, col int) {
	k := core.Tokens()
	u := core.Density().Unit()
	ui.Column().Style(s.Padding(u*2, u*3), s.Radius(theme.ControlRadius), s.Background(k.Background),
		s.BorderWidth(theme.BorderWidth), s.BorderColor(k.Border)).
		Label(fmt.Sprintf(core.Msg("json_editor.at"), n, col)).Children(func() {
		spans := []ui.Span{{Text: fmt.Sprintf("%4d | ", n), Style: s.TextColor(k.TextMuted)}}
		toks, _ := internal.Highlight("json", line, false)
		for _, t := range toks {
			spans = append(spans, ui.Span{Text: t.Text, Style: s.TextColor(code.CodeTokenColor(k, t.Kind))})
		}
		ui.RichText(func() { ui.Spans(spans) }).Style(s.Font(theme.MonoFont), s.FontSize(core.FontSize(code.CodeSize)), s.SingleLine(true))
		code.CodeMono(strings.Repeat(" ", 7+col-1) + "^").Style(s.TextColor(k.Danger))
	})
}
