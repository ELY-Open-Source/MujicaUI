package input

import (
	"errors"
	"fmt"
	"io/fs"
	"log/slog"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/icons"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

// DroppedFile is a file a FileDropZone accepted.
type DroppedFile struct {
	Path string
	Size int64
}

// FileDropZoneOptions configure a FileDropZone. Zero limits accept anything.
type FileDropZoneOptions struct {
	// Extensions lists the accepted extensions without the dot, matched case-insensitively.
	Extensions []string
	// MaxFiles caps how many files the list holds.
	MaxFiles int
	// MaxSize caps each file's size in bytes.
	MaxSize int64
	// Hint replaces the built-in "Drop files here".
	Hint string
}

// fileDropZoneReject is a file that failed a check, shown until dismissed; the same path can fail twice.
type fileDropZoneReject struct {
	id           int
	path, reason string
}

type fileDropZoneStat struct {
	path string
	size int64
	dir  bool
	err  error
}

type fileDropZoneState struct {
	c        *ui.Context
	root     ui.Element
	opts     FileDropZoneOptions
	files    *ui.Signal[[]DroppedFile]
	pending  *ui.Signal[[]string]
	rejected *ui.Signal[[]fileDropZoneReject]
	msg      map[string]string
	rejects  int
	checking bool
	gone     bool
}

// FileDropZone checks dropped or browsed files and lists them; it never reads or uploads them.
func FileDropZone(files *ui.Signal[[]DroppedFile], opts FileDropZoneOptions) ui.Element {
	if files == nil {
		panic("mujica: FileDropZone requires non-nil value signal")
	}
	if opts.MaxFiles < 0 || opts.MaxSize < 0 {
		panic("mujica: FileDropZone limits must not be negative")
	}
	filePickerExtensions("FileDropZone", opts.Extensions)
	k, u, caption := core.Tokens(), core.Density().Unit(), s.FontSize(core.FontSize(theme.CaptionSize))
	st := &fileDropZoneState{c: ui.Current(), root: ui.Column().Style(s.Gap(u * 2)), opts: opts, files: files,
		pending: ui.NewSignalFunc[[]string](nil, nil), rejected: ui.NewSignalFunc[[]fileDropZoneReject](nil, nil), msg: map[string]string{}}
	for _, key := range []string{"file_drop_zone.type", "file_drop_zone.unreadable", "file_drop_zone.folder", "file_drop_zone.size", "file_drop_zone.count", "file_picker.failed"} {
		st.msg[key] = core.Msg(key)
	}
	ui.OnCleanup(func() { st.gone = true })
	over, browsing := ui.NewSignal(false), ui.NewSignal(false)
	ask := filePickerAsk(func(paths []string, err error) {
		browsing.Set(false)
		if err != nil {
			st.reject("", "file_picker.failed", err)
			return
		}
		st.take(paths)
	})
	hint := opts.Hint
	if hint == "" {
		hint = core.Msg("file_drop_zone.hint")
	}
	browse := func() {
		browsing.Set(true)
		dlg := mygo.OpenDialogOptions{Multiple: opts.MaxFiles != 1}
		if len(opts.Extensions) > 0 {
			dlg.Filters = []mygo.FileFilter{{Name: hint, Extensions: opts.Extensions}}
		}
		ask(dlg)
	}
	return st.root.Children(func() {
		zone := ui.Column().Style(s.Align(s.Center), s.Justify(s.Center), s.Gap(u*2), s.MinHeight(140), s.Padding(u*5), s.Radius(theme.CardRadius),
			s.Background(k.Surface), s.When(over, s.Background(k.Selection)), s.Disabled(s.Background(k.Surface)))
		zone.OnFileDragOver(func(on bool) { over.Set(on) }).OnFileDrop(func(paths []string) {
			slog.Debug("mujica: file drop zone dropped", "count", len(paths))
			st.take(paths)
		}).Draw(func(p *ui.Painter, r ui.Rect) {
			border := k.ControlBorder
			if over.Peek() && !p.Disabled() {
				border = k.AccentText
			}
			p.StrokeDashed(r, border, theme.CardRadius, theme.BorderWidth*1.5)
		})
		ui.Effect(func() {
			over.Get()
			zone.Repaint()
		})
		zone.Children(func() {
			ui.Icon(icons.Must("upload")).Style(iconSize(24), s.TextColor(k.AccentText))
			ui.Text(hint).Style(s.TextAlign(s.Center))
			ui.Text(fileDropZoneRules(opts)).Style(s.TextColor(k.TextMuted), caption, s.TextAlign(s.Center))
			Button(core.Msg("file_drop_zone.browse"), browse, ButtonOptions{Variant: func() ButtonVariant { return Outline }, Loading: browsing.Get})
		})
		st.list()
	})
}

func (st *fileDropZoneState) reject(path, key string, args ...any) {
	st.rejects++
	st.rejected.Set(append(slices.Clone(st.rejected.Peek()), fileDropZoneReject{st.rejects, path, fmt.Sprintf(st.msg[key], args...)}))
	slog.Debug("mujica: file drop zone rejected", "reason", key)
}

// take checks types now and sizes off the UI thread.
func (st *fileDropZoneState) take(paths []string) {
	var ok []string
	for _, p := range paths {
		ext := strings.TrimPrefix(strings.ToLower(filepath.Ext(p)), ".")
		switch {
		case slices.ContainsFunc(st.files.Peek(), func(f DroppedFile) bool { return f.Path == p }), slices.Contains(st.pending.Peek(), p), slices.Contains(ok, p):
		case len(st.opts.Extensions) > 0 && !slices.ContainsFunc(st.opts.Extensions, func(e string) bool { return strings.EqualFold(e, ext) }):
			st.reject(p, "file_drop_zone.type", strings.Join(st.opts.Extensions, ", "))
		default:
			ok = append(ok, p)
		}
	}
	if len(ok) == 0 {
		return
	}
	st.pending.Set(append(slices.Clone(st.pending.Peek()), ok...))
	if !st.checking { // else the running check picks them up next
		st.check()
	}
}

// check stats the pending files on a goroutine.
func (st *fileDropZoneState) check() {
	st.checking = true
	paths := slices.Clone(st.pending.Peek())
	go func() {
		res := make([]fileDropZoneStat, len(paths))
		for i, p := range paths {
			info, err := os.Stat(p)
			res[i] = fileDropZoneStat{path: p, err: err}
			if err == nil {
				res[i].size, res[i].dir = info.Size(), info.IsDir()
			}
		}
		st.c.Post(func() {
			if !st.gone {
				st.checked(res)
			}
		})
	}()
}

// checked accepts or rejects the files a check looked at, and checks those that came meanwhile.
func (st *fileDropZoneState) checked(res []fileDropZoneStat) {
	st.checking = false
	st.pending.Set(slices.Clone(st.pending.Peek()[len(res):]))
	files, limit := slices.Clone(st.files.Peek()), st.opts.MaxFiles
	before := len(files)
	for _, f := range res {
		switch {
		case f.err != nil:
			err := f.err
			if pe, ok := errors.AsType[*fs.PathError](err); ok {
				err = pe.Err
			}
			st.reject(f.path, "file_drop_zone.unreadable", err)
		case f.dir:
			st.reject(f.path, "file_drop_zone.folder")
		case st.opts.MaxSize > 0 && f.size > st.opts.MaxSize:
			st.reject(f.path, "file_drop_zone.size", fileDropZoneSize(st.opts.MaxSize))
		case limit > 0 && len(files) >= limit:
			st.reject(f.path, "file_drop_zone.count", limit)
		default:
			files = append(files, DroppedFile{f.path, f.size})
		}
	}
	if len(files) > before {
		st.files.Set(files)
		st.root.SetChanged()
	}
	if len(st.pending.Peek()) > 0 {
		st.check()
	}
}

// list shows accepted, checking and rejected files.
func (st *fileDropZoneState) list() {
	k, checking, dialog := core.Tokens(), core.Msg("file_drop_zone.checking"), core.Msg("file_drop_zone.dialog")
	files := ui.NewMemoFunc(func() []DroppedFile {
		now := st.files.Get()
		core.Unique(now, func(f DroppedFile) string { return f.Path }, "mujica: FileDropZone")
		return now
	}, nil)
	ui.Column().Children(func() {
		ui.For(files, func(f DroppedFile) string { return f.Path }, func(f DroppedFile) {
			fileDropZoneRow("file", k.TextMuted, filepath.Base(f.Path), fileDropZoneSize(f.Size), func() {
				left := slices.DeleteFunc(slices.Clone(st.files.Peek()), func(o DroppedFile) bool { return o.Path == f.Path })
				st.files.Set(left)
				slog.Debug("mujica: file drop zone removed", "count", len(left))
				st.root.SetChanged()
			})
		})
		ui.For(st.pending, func(p string) string { return p }, func(p string) {
			fileDropZoneRow("loader-circle", k.TextMuted, filepath.Base(p), checking, nil)
		})
		ui.For(st.rejected, func(r fileDropZoneReject) int { return r.id }, func(r fileDropZoneReject) {
			name := dialog
			if r.path != "" {
				name = filepath.Base(r.path)
			}
			fileDropZoneRow("circle-alert", k.Danger, name, r.reason, func() {
				st.rejected.Set(slices.DeleteFunc(slices.Clone(st.rejected.Peek()), func(o fileDropZoneReject) bool { return o.id == r.id }))
			})
		})
	})
}

// fileDropZoneRow is one file; a nil remove shows no button.
func fileDropZoneRow(icon string, color s.Color, name, detail string, remove func()) {
	k, d := core.Tokens(), core.Density()
	ui.Row().Style(s.Gap(d.Unit()*2), s.Align(s.Center), s.MinHeight(d.ControlHeight()), s.Padding(0, d.Unit()*2),
		s.BorderWidth(0, 0, theme.BorderWidth, 0), s.BorderColor(k.Border)).Children(func() {
		ui.Icon(icons.Must(icon)).Style(iconSize(16), s.TextColor(color))
		ui.Text(name).Style(s.SingleLine(true))
		ui.Text(detail).Style(s.TextColor(color), s.FontSize(core.FontSize(theme.CaptionSize)), s.SingleLine(true), s.Grow(1))
		if remove != nil {
			ui.ButtonBase().OnClick(remove).Label(fmt.Sprintf(core.Msg("file_drop_zone.remove"), name)).
				Style(iconSize(28), s.Radius(theme.ControlRadius), s.TextColor(k.TextMuted), s.Hover(s.Background(k.SurfaceHover), s.TextColor(k.Text))).
				Children(func() { ui.Icon(icons.Must("x")).Style(iconSize(14)) })
		}
	})
}

// fileDropZoneRules describes the limits, such as "PDF, PNG · up to 3 files · 2 MB each".
func fileDropZoneRules(opts FileDropZoneOptions) string {
	var rules []string
	if len(opts.Extensions) > 0 {
		rules = append(rules, strings.ToUpper(strings.Join(opts.Extensions, ", ")))
	}
	if opts.MaxFiles > 0 {
		rules = append(rules, fmt.Sprintf(core.Msg("file_drop_zone.max_files"), opts.MaxFiles))
	}
	if opts.MaxSize > 0 {
		rules = append(rules, fmt.Sprintf(core.Msg("file_drop_zone.max_size"), fileDropZoneSize(opts.MaxSize)))
	}
	if len(rules) == 0 {
		return core.Msg("file_drop_zone.any")
	}
	return strings.Join(rules, " · ")
}

// fileDropZoneSize formats n bytes in binary units.
func fileDropZoneSize(n int64) string {
	const unit = 1024
	if n < unit {
		return fmt.Sprintf("%d B", n)
	}
	v, i := float64(n)/unit, 0
	for v >= unit && i < 3 {
		v /= unit
		i++
	}
	return fmt.Sprintf("%.1f %s", v, []string{"KB", "MB", "GB", "TB"}[i])
}
