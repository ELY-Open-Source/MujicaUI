package files

import (
	"fmt"
	"log/slog"
	"slices"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/code"
	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/data"
	"github.com/ELY-Open-Source/MujicaUI/display"
	"github.com/ELY-Open-Source/MujicaUI/icons"
	"github.com/ELY-Open-Source/MujicaUI/input"
	"github.com/ELY-Open-Source/MujicaUI/layout"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

// PreviewFile holds caller-provided preview content.
type PreviewFile struct {
	Name string
	Size int64
	// Image previews a picture; Text previews text or code.
	Image ui.ImageSource
	Text  string
	// Language highlights code; empty guesses it from the extension.
	Language string
}

// FilePreviewOptions configure a FilePreview.
type FilePreviewOptions struct {
	// Status follows and shows the caller's read in progress or failed.
	Status func() data.DataStatus
	Error  func() string
	// OnClose, OnOpen and OnRetry run as the user asks for them.
	OnClose, OnOpen, OnRetry func()
}

var filePreviewLanguages = map[string]string{"go": "go", "js": "javascript", "ts": "typescript", "py": "python", "json": "json", "sh": "shell", "sql": "sql"}

// previewLook is what decides the body of a preview.
type previewLook struct {
	status         data.DataStatus
	name, language string
	image          ui.ImageSource
	code, text     bool
}

func previewKind(f PreviewFile) previewLook {
	lang := f.Language
	if lang == "" {
		lang = filePreviewLanguages[fileExt(f.Name)]
	}
	l := previewLook{name: f.Name, image: f.Image}
	switch {
	case f.Image != nil:
	case lang != "" || FileKindOf(f.Name) == FileCode:
		if lang == "" {
			lang = fileExt(f.Name)
		}
		l.code, l.language = true, lang
	case f.Text != "" || FileKindOf(f.Name) == FileText:
		l.text = true
	}
	return l
}

// FilePreview presents images, text, code or unsupported-type copy; file follows.
func FilePreview(file func() PreviewFile, opts FilePreviewOptions) ui.Element {
	if file == nil {
		panic("mujica: FilePreview requires non-nil file")
	}
	read := func() PreviewFile {
		f := file()
		if f.Name == "" {
			panic("mujica: FilePreview needs a Name")
		}
		return f
	}
	u := core.Density().Unit()
	label := core.Msg("file_preview.label")
	name := func() string { return read().Name }
	root := code.CodePanel().Role(ui.RoleGroup).Label(func() string { return fmt.Sprintf(label, name()) })
	run := func(action string, fn func()) func() {
		return func() {
			slog.Debug("mujica: file_preview action", "closed", action == "close", "opened", action == "open")
			if fn != nil {
				fn()
			}
		}
	}
	closing := run("close", opts.OnClose)
	root.OnShortcut(0, ui.KeyEscape, closing)
	look := ui.NewMemoFunc(func() previewLook {
		l := previewKind(read())
		if opts.Status != nil {
			l.status = opts.Status()
		}
		return l
	}, func(a, b previewLook) bool { return a == b })
	viewer := ui.NewSignalFunc(code.CodeViewerState{Line: -1}, nil)
	return root.Children(func() {
		code.CodeHeader(func() {
			FileIcon(name, FileIconOptions{})
			ui.Text(name).Style(s.FontWeight(600), s.SingleLine(true), s.MinWidth(0), s.Shrink(1))
			ui.Show(func() bool { return read().Size > 0 }, func() {
				ui.Text(func() string { return code.ProcessListBytes(uint64(max(read().Size, 0))) }).
					Style(s.FontSize(core.FontSize(theme.CaptionSize)), s.TextColor(core.Tokens().TextMuted), s.NoShrink(true))
			})
			ui.Spacer()
			input.Button(core.Msg("file_preview.open"), run("open", opts.OnOpen),
				input.ButtonOptions{Variant: func() input.ButtonVariant { return input.Ghost }}).Style(s.MinHeight(theme.MinHitSize))
			core.IconAction(icons.Must("x"), core.Msg("file_preview.close"), closing)
		})
		ui.Column().Style(s.Grow(1), s.MinHeight(u*40), s.Padding(u*3)).Children(func() {
			ui.DynamicOn(look.Get, func(l previewLook) {
				if l.status != data.DataReady {
					data.DataPlaceholder(opts.Status, opts.Error, nil, "", opts.OnRetry)
					return
				}
				previewBody(l, read, viewer)
			})
		})
	})
}

// previewBody shows a file that was read.
func previewBody(l previewLook, read func() PreviewFile, viewer *ui.Signal[code.CodeViewerState]) {
	u := core.Density().Unit()
	text := func() string { return read().Text }
	switch {
	case l.image != nil:
		ui.Box().Style(s.Grow(1), s.Align(s.Center), s.Justify(s.Center), s.Overflow(s.Clip)).Children(func() {
			display.Image(func() ui.ImageSource { return l.image }, display.ImageOptions{Alt: l.name}).Style(s.MaxWidth(s.Percent(100)), s.MaxHeight(s.Percent(100)))
		})
	case l.code:
		previewCode(l, text, viewer)
	case l.text:
		layout.ScrollArea(nil, layout.ScrollAreaOptions{Label: l.name}, func() {
			ui.Text(text).Style(s.Font(theme.MonoFont), s.FontSize(core.FontSize(code.CodeSize))).Selectable()
		}).Style(s.Grow(1))
	default:
		ui.Column().Style(s.Grow(1), s.Align(s.Center), s.Justify(s.Center), s.Gap(u*2)).Children(func() {
			FileIcon(l.name, FileIconOptions{Size: 48})
			ui.Text(fmt.Sprintf(core.Msg("file_preview.unsupported"), strings.ToUpper(fileExt(l.name)))).
				Style(s.TextColor(core.Tokens().TextMuted)).Role(ui.RoleStatus)
		})
	}
}

// previewCode shows text as highlighted lines, split again as it changes.
func previewCode(l previewLook, text func() string, state *ui.Signal[code.CodeViewerState]) {
	lines := ui.NewMemoFunc(func() []string { return strings.Split(text(), "\n") }, slices.Equal)
	code.CodeViewer(lines, state, code.CodeViewerOptions{Language: func() string { return l.language }, Label: l.name}).Style(s.Grow(1))
}
