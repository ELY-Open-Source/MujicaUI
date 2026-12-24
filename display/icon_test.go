package display

import (
	"bytes"
	"log/slog"
	"strings"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TestIconSizeAndLabel(t *testing.T) {
	var def, big ui.Element
	tt := open(t, 200, 100, func() {
		ui.Row().Style(s.Align(s.Start)).Children(func() {
			def = Icon("star", IconOptions{})
			big = Icon("bell", IconOptions{Size: 24, Tone: IconAccent, Label: "Alerts"})
		})
	})
	tt.Frame()
	if d, b := def.LayoutBounds(), big.LayoutBounds(); d.W != 16 || d.H != 16 || b.W != 24 || b.H != 24 {
		t.Fatalf("sizes %v %v", d, b)
	}
	if _, ok := tt.Find("Alerts"); !ok {
		t.Fatal("label not exposed")
	}
}

func TestIconMissingFallbackIsVisibleAndLogged(t *testing.T) {
	var buf bytes.Buffer
	old := slog.Default()
	slog.SetDefault(slog.New(slog.NewTextHandler(&buf, nil)))
	defer slog.SetDefault(old)
	var e ui.Element
	tt := open(t, 200, 100, func() {
		ui.Row().Style(s.Align(s.Start)).Children(func() { e = Icon("no-such-icon", IconOptions{Size: 20}) })
	})
	tt.Frame()
	tt.Frame()
	if r := e.LayoutBounds(); r.W != 20 || r.H != 20 {
		t.Fatalf("fallback size %v", r)
	}
	if _, ok := tt.Find("Missing icon: no-such-icon"); !ok {
		t.Fatal("fallback not labeled")
	}
	if n := strings.Count(buf.String(), "mujica: icon missing"); n != 1 {
		t.Fatalf("logged %d times: %s", n, buf.String())
	}
	if !strings.Contains(buf.String(), "name=no-such-icon") {
		t.Fatalf("log lacks name: %s", buf.String())
	}
}

func TestIconBadOptionsPanic(t *testing.T) {
	panics(t, "mujica: Icon needs a name", func() { Icon("", IconOptions{}) })
	panics(t, "mujica: Icon Size must not be negative", func() { Icon("star", IconOptions{Size: -1}) })
	panics(t, "mujica: unknown IconTone 99", func() { Icon("x", IconOptions{Tone: IconTone(99)}) })
}

func TestIconSnapshot(t *testing.T) {
	snapshot(t, "icon", 360, 80, func() {
		ui.Row().Style(s.Padding(24), s.Gap(14), s.Align(s.Center)).Children(func() {
			Icon("star", IconOptions{})
			Icon("star", IconOptions{Size: 20, Tone: IconMuted})
			Icon("star", IconOptions{Size: 24, Tone: IconAccent})
			Icon("circle-check", IconOptions{Size: 20, Tone: IconSuccess})
			Icon("triangle-alert", IconOptions{Size: 20, Tone: IconWarning})
			Icon("circle-x", IconOptions{Size: 20, Tone: IconDanger})
			Icon("info", IconOptions{Size: 20, Tone: IconInfo})
			Icon("no-such-icon", IconOptions{Size: 20})
		})
	})
}
