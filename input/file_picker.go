package input

import (
	"fmt"
	"log/slog"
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

// FilePickerOptions configure a FilePicker.
type FilePickerOptions struct {
	// Directory picks folders instead of files.
	Directory bool
	Multiple  bool
	// Filters limit the files offered by extension, without the dot.
	Filters []mygo.FileFilter
	// Title is the system dialog's title.
	Title string
	// Label is the button text; empty uses the built-in "Choose file…" or "Choose folder…".
	Label string
	// Parent attaches the dialog to a window, as a sheet on macOS.
	Parent *mygo.Window
	// OnCancel runs when the user closes the dialog without picking, which is not an error.
	OnCancel func()
}

// filePickerOpen shows the system dialog; tests replace it.
var filePickerOpen = mygo.Dialog.Open

// filePickerAsk returns a func that shows the dialog off the UI thread and hands its result to done, unless the component is gone.
func filePickerAsk(done func(paths []string, err error)) func(mygo.OpenDialogOptions) {
	c, gone := ui.Current(), false
	ui.OnCleanup(func() { gone = true })
	return func(dlg mygo.OpenDialogOptions) {
		show := filePickerOpen
		go func() {
			paths, err := show(dlg)
			c.Post(func() {
				if !gone {
					done(paths, err)
				}
			})
		}()
	}
}

// filePickerExtensions panics on an extension given with its dot.
func filePickerExtensions(component string, extensions []string) {
	for _, ext := range extensions {
		if ext == "" || strings.HasPrefix(ext, ".") {
			panic(fmt.Sprintf("mujica: %s extension %q: give it without the dot", component, ext))
		}
	}
}

// FilePicker opens the system file dialog off the UI thread and stores the chosen paths.
func FilePicker(paths *ui.Signal[[]string], opts FilePickerOptions) ui.Element {
	if paths == nil {
		panic(titled("FilePicker", opts.Label) + " requires non-nil value signal")
	}
	for _, f := range opts.Filters {
		filePickerExtensions("FilePicker", f.Extensions)
	}
	k, u, caption := core.Tokens(), core.Density().Unit(), s.FontSize(core.FontSize(theme.CaptionSize))
	label, icon := core.Msg("file_picker.choose_file"), icons.Must("file")
	if opts.Directory {
		label, icon = core.Msg("file_picker.choose_folder"), icons.Must("folder")
	}
	if opts.Label != "" {
		label = opts.Label
	}
	failed, none := core.Msg("file_picker.failed"), core.Msg("file_picker.none")
	busy, problem := ui.NewSignal(false), ui.NewSignal("")
	root := ui.Column().Style(s.Gap(u*2), s.Align(s.Start))
	ask := filePickerAsk(func(picked []string, err error) {
		busy.Set(false)
		switch {
		case err != nil:
			problem.Set(fmt.Sprintf(failed, err))
			slog.Debug("mujica: file picker failed", "err", err)
		case picked == nil:
			slog.Debug("mujica: file picker canceled")
			if opts.OnCancel != nil {
				opts.OnCancel()
			}
		case !slices.Equal(picked, paths.Peek()):
			paths.Set(picked)
			slog.Debug("mujica: file picker picked", "count", len(picked))
			root.SetChanged()
		}
	})
	shown := ui.NewMemoFunc(func() []string {
		now := paths.Get()
		core.Unique(now, func(p string) string { return p }, titled("FilePicker", opts.Label))
		return now
	}, nil)
	return root.Children(func() {
		Button(label, func() {
			problem.Set("")
			busy.Set(true)
			slog.Debug("mujica: file picker opened", "directory", opts.Directory, "multiple", opts.Multiple)
			ask(mygo.OpenDialogOptions{Parent: opts.Parent, Title: opts.Title, Filters: opts.Filters,
				Directory: opts.Directory, Multiple: opts.Multiple})
		}, ButtonOptions{Variant: func() ButtonVariant { return Secondary }, Icon: func() *ui.SVG { return icon }, Loading: busy.Get})
		ui.Show(func() bool { return problem.Get() != "" }, func() {
			ui.Text(problem).Style(s.TextColor(k.Danger), caption).Role(ui.RoleStatus)
		})
		ui.Show(func() bool { return problem.Get() == "" && len(shown.Get()) == 0 }, func() {
			ui.Text(none).Style(s.TextColor(k.TextMuted), caption)
		})
		ui.Show(func() bool { return problem.Get() == "" && len(shown.Get()) > 0 }, func() {
			ui.Column().Style(s.Gap(u), s.MaxWidth(s.Percent(100))).Children(func() {
				ui.For(shown, func(p string) string { return p }, func(p string) {
					ui.Row().Style(s.Gap(u*2), s.Align(s.Center)).Children(func() {
						ui.Icon(icon).Style(iconSize(14), s.TextColor(k.TextMuted))
						ui.Text(filepath.Base(p)).Style(s.SingleLine(true))
						ui.Text(filepath.Dir(p)).Style(s.TextColor(k.TextMuted), caption, s.SingleLine(true))
					})
				})
			})
		})
	})
}
