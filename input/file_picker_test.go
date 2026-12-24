package input

import (
	"errors"
	"slices"
	"testing"
	"time"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

type filePickerProbe struct {
	paths            *ui.Signal[[]string]
	changes, cancels int
	got              mygo.OpenDialogOptions
	reply            []string
	err              error
	release          chan struct{}
}

func newFilePickerProbe(paths ...string) *filePickerProbe {
	return &filePickerProbe{paths: ui.NewSignalFunc(paths, nil)}
}

func (p *filePickerProbe) stub(t *testing.T) {
	saved := filePickerOpen
	t.Cleanup(func() { filePickerOpen = saved })
	filePickerOpen = func(o mygo.OpenDialogOptions) ([]string, error) {
		p.got = o
		if p.release != nil {
			<-p.release
		}
		return p.reply, p.err
	}
}

func (p *filePickerProbe) tester(t *testing.T, opts FilePickerOptions, off bool) *ui.Tester {
	t.Helper()
	opts.OnCancel = func() { p.cancels++ }
	return open(t, 500, 200, func() {
		FilePicker(p.paths, opts).Disabled(off).OnChange(func() { p.changes++ })
	})
}

// filePickerWait draws frames until done holds.
func filePickerWait(t *testing.T, tt *ui.Tester, done func() bool) {
	t.Helper()
	for range 200 {
		tt.Frame()
		if done() {
			return
		}
		time.Sleep(5 * time.Millisecond) // the dialog's goroutine, not the window's clock
	}
	t.Fatal("dialog result never arrived")
}

func TestFilePickerPicksFiles(t *testing.T) {
	p := newFilePickerProbe()
	p.reply, p.release = []string{"/court/score.pdf", "/court/cast.png"}, make(chan struct{})
	p.stub(t)
	filters := []mygo.FileFilter{{Name: "Docs", Extensions: []string{"pdf", "png"}}}
	tt := p.tester(t, FilePickerOptions{Multiple: true, Filters: filters, Title: "Score"}, false)
	must(t, tt.Click("Choose file…"))
	if !onlyButton(t, tt).Busy {
		t.Fatal("not busy while the dialog is open")
	}
	_ = tt.Click("Choose file…")
	close(p.release)
	filePickerWait(t, tt, func() bool { return p.changes > 0 })
	if !slices.Equal(p.paths.Peek(), p.reply) || p.changes != 1 || !tt.HasText("score.pdf") {
		t.Fatalf("paths %q changes %d", p.paths.Peek(), p.changes)
	}
	if !p.got.Multiple || p.got.Directory || p.got.Title != "Score" || p.got.Filters[0].Extensions[1] != "png" {
		t.Fatalf("dialog options %+v", p.got)
	}
}

func TestFilePickerCancelIsNotAnError(t *testing.T) {
	p := newFilePickerProbe("/kept")
	p.stub(t)
	tt := p.tester(t, FilePickerOptions{Directory: true}, false)
	must(t, tt.Click("Choose folder…"))
	filePickerWait(t, tt, func() bool { return p.cancels > 0 })
	if p.changes != 0 || p.cancels != 1 || p.paths.Peek()[0] != "/kept" || !p.got.Directory {
		t.Fatalf("cancel changed paths: %q", p.paths.Peek())
	}
}

func TestFilePickerReportsDialogError(t *testing.T) {
	p := newFilePickerProbe()
	p.err = errors.New("no display")
	p.stub(t)
	tt := p.tester(t, FilePickerOptions{}, false)
	must(t, tt.Click("Choose file…"))
	want := "Could not open the file dialog: no display"
	filePickerWait(t, tt, func() bool { return tt.HasText(want) })
	if p.changes != 0 || p.cancels != 0 {
		t.Fatalf("error counted as result")
	}
}

func TestFilePickerDisabledAndBadFilter(t *testing.T) {
	p := newFilePickerProbe()
	p.stub(t)
	called := false
	filePickerOpen = func(mygo.OpenDialogOptions) ([]string, error) { called = true; return nil, nil }
	tt := p.tester(t, FilePickerOptions{}, true)
	_ = tt.Click("Choose file…")
	for range 5 {
		tt.Frame()
		time.Sleep(time.Millisecond) // a dialog would open on a goroutine
	}
	if called || onlyButton(t, tt).Busy {
		t.Fatal("disabled picker opened the dialog")
	}
	panics(t, `mujica: FilePicker extension ".pdf": give it without the dot`, func() {
		FilePicker(p.paths, FilePickerOptions{Filters: []mygo.FileFilter{{Name: "PDF", Extensions: []string{".pdf"}}}})
	})
}

func TestFilePickerFollowsPaths(t *testing.T) {
	p := newFilePickerProbe()
	tt := p.tester(t, FilePickerOptions{Label: "Scores"}, false)
	if !tt.HasText("Nothing chosen") {
		t.Fatalf("texts %q", tt.Texts())
	}
	p.paths.Set([]string{"/court/mask.svg"})
	tt.Frame()
	if !tt.HasText("mask.svg") || tt.HasText("Nothing chosen") || p.changes != 0 {
		t.Fatalf("texts %q, %d changes", tt.Texts(), p.changes)
	}
	panicsLater(t, tt, `mujica: FilePicker "Scores" duplicate key /a (keys must be unique)`, func() { p.paths.Set([]string{"/a", "/a"}) })
	panics(t, `mujica: FilePicker "Scores" requires non-nil value signal`, func() { FilePicker(nil, FilePickerOptions{Label: "Scores"}) })
}

// A result that comes after the picker is gone reaches nobody.
func TestFilePickerGoneBeforeTheResult(t *testing.T) {
	p, shown := newFilePickerProbe(), ui.NewSignal(true)
	p.reply, p.release = []string{"/late"}, make(chan struct{})
	p.stub(t)
	answered := make(chan struct{})
	ask := filePickerOpen
	filePickerOpen = func(o mygo.OpenDialogOptions) ([]string, error) {
		defer close(answered)
		return ask(o)
	}
	tt := open(t, 500, 200, func() {
		ui.Show(shown.Get, func() { FilePicker(p.paths, FilePickerOptions{}).OnChange(func() { p.changes++ }) })
	})
	must(t, tt.Click("Choose file…"))
	shown.Set(false)
	tt.Frame()
	close(p.release)
	<-answered
	for range 5 {
		time.Sleep(time.Millisecond) // the goroutine still has to post
		tt.Frame()
	}
	if p.changes != 0 || len(p.paths.Peek()) != 0 {
		t.Fatalf("late result kept: %q, %d changes", p.paths.Peek(), p.changes)
	}
}

func TestFilePickerSnapshot(t *testing.T) {
	a := ui.NewSignalFunc([]string{"/Users/sakiko/scores/Imprisoned XII.pdf", "/Users/sakiko/scores/Ave Mujica.mid"}, nil)
	b := ui.NewSignalFunc([]string{}, nil)
	snapshot(t, "file_picker", 460, 190, func() {
		ui.Column().Style(s.Padding(20), s.Gap(20)).Children(func() {
			FilePicker(a, FilePickerOptions{Multiple: true})
			FilePicker(b, FilePickerOptions{Directory: true}).Disabled(true)
		})
	})
}
