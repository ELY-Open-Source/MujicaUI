package agent

import (
	"fmt"
	"log/slog"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/icons"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

// ArtifactKind is what an artifact holds; zero is code.
type ArtifactKind int

const (
	ArtifactCode ArtifactKind = iota
	ArtifactDocument
	ArtifactWeb
)

// Artifact is something an agent made; the caller owns it.
type Artifact struct {
	Title string
	Kind  ArtifactKind
	// Language highlights code, as "go" or "json".
	Language string
	Content  string
}

// ArtifactPanelOptions configure an ArtifactPanel.
type ArtifactPanelOptions struct {
	// Preview renders documents and web pages; the caller supplies it.
	Preview func()
	// Height of the body; 320 DIPs when zero.
	Height float32
	// OnCopy hears that the content went to the clipboard.
	OnCopy func()
	// OnExport asks the caller to export the artifact.
	OnExport func()
}

// ArtifactPanel shows an artifact, with copy and export.
func ArtifactPanel(art func() Artifact, opts ArtifactPanelOptions) ui.Element {
	if art == nil {
		panic("mujica: ArtifactPanel requires non-nil art")
	}
	if opts.Height < 0 {
		panic("mujica: ArtifactPanel Height is negative")
	}
	h := opts.Height
	if h == 0 {
		h = 320
	}
	checked := ui.NewMemo(func() Artifact {
		v := art()
		if v.Title == "" {
			panic("mujica: ArtifactPanel needs a Title")
		}
		if v.Kind < ArtifactCode || v.Kind > ArtifactWeb {
			panic(fmt.Sprintf("mujica: unknown ArtifactKind %d", int(v.Kind)))
		}
		if v.Kind != ArtifactCode && opts.Preview == nil {
			panic("mujica: ArtifactPanel needs a Preview for documents and web pages")
		}
		return v
	})
	k := core.Tokens()
	u := core.Density().Unit()
	c := ui.Current()
	title := func() string { return checked.Get().Title }
	source := ui.NewSignal(ui.Untrack(checked.Get).Kind == ArtifactCode)
	copied := ui.NewSignal(false)
	stop := func() {}
	ui.OnCleanup(func() { stop() })
	copyLabel, copiedLabel := core.Msg("artifact_panel.copy"), core.Msg("artifact_panel.copied")
	label := func() string {
		if copied.Get() {
			return copiedLabel
		}
		return copyLabel
	}
	icon := func() string {
		if copied.Get() {
			return "check"
		}
		return "copy"
	}
	root := AgentCard().Label(title)
	return root.Children(func() {
		ui.Row().Style(s.Gap(u*2), s.Align(s.Center)).Children(func() {
			ui.Text(title).Style(s.Font(theme.SerifFont), s.FontSize(core.FontSize(theme.H3Size)), s.FontWeight(600),
				s.SingleLine(true), s.Grow(1), s.Shrink(1))
			if opts.Preview != nil {
				artifactViewSwitch(source)
			}
			AgentToggle(label, icon, func() {
				c.WriteClipboard(checked.Peek().Content)
				copied.Set(true)
				stop()
				stop = c.After(2*time.Second, func() { copied.Set(false) })
				slog.Debug("mujica: artifact_panel event", "title", checked.Peek().Title, "copied", true)
				if opts.OnCopy != nil {
					opts.OnCopy()
				}
			})
			AgentToggle(core.Msg("artifact_panel.export"), "upload", func() {
				slog.Debug("mujica: artifact_panel event", "title", checked.Peek().Title, "exported", true)
				if opts.OnExport != nil {
					opts.OnExport()
				}
			})
		})
		ui.Column().Style(s.Height(h), s.NoShrink(true)).Children(func() {
			type body struct {
				source   bool
				language string
			}
			ui.DynamicOn(func() body {
				return body{source.Get() || opts.Preview == nil, checked.Get().Language}
			}, func(b body) {
				if b.source {
					AgentCode(b.language, func() string { return checked.Get().Content }, h).Style(s.Grow(1))
					return
				}
				ui.ScrollView().Style(s.Grow(1), s.Padding(u*3), s.Radius(theme.ControlRadius), s.Background(k.Background),
					s.BorderWidth(theme.BorderWidth), s.BorderColor(k.Border)).Focusable().FocusRingOffset(-2).Label(title).
					Children(opts.Preview)
			})
		})
	})
}

// artifactViewSwitch is the Preview / Source segmented switch.
func artifactViewSwitch(source *ui.Signal[bool]) {
	k := core.Tokens()
	u := core.Density().Unit()
	ui.Row().Style(s.NoShrink(true), s.BorderWidth(theme.BorderWidth), s.BorderColor(k.ControlBorder), s.Radius(theme.ControlRadius)).
		FocusGroup(ui.Horizontal).Role(ui.RoleRadioGroup).Children(func() {
		for _, src := range []bool{false, true} {
			label, icon := core.Msg("artifact_panel.preview"), "eye"
			if src {
				label, icon = core.Msg("artifact_panel.source"), "file-text"
			}
			on := func() bool { return source.Get() == src }
			b := ui.ButtonBase().Style(s.MinHeight(theme.MinHitSize), s.Padding(0, u*2), s.Gap(u), s.Radius(theme.ControlRadius),
				s.Hover(s.Background(k.SurfaceHover)), s.When(on, s.Background(k.Selection))).Role(ui.RoleRadio).Label(label).Checked(on)
			b.OnClick(func() {
				if source.Peek() != src {
					source.Set(src)
					slog.Debug("mujica: artifact_panel view", "source", src)
				}
			})
			b.Children(func() {
				ui.Show(on, func() { ui.Icon(icons.Must("check")).Style(s.Size(12, 12), s.TextColor(k.AccentText)) })
				ui.Icon(icons.Must(icon)).Style(s.Size(14, 14))
				ui.Text(label).Style(s.FontSize(core.FontSize(theme.CaptionSize + 1)))
			})
		}
	})
}
