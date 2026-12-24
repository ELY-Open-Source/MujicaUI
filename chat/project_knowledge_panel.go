package chat

import (
	"fmt"
	"log/slog"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/icons"
	"github.com/ELY-Open-Source/MujicaUI/input"
	"github.com/ELY-Open-Source/MujicaUI/internal"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

// KnowledgeFile is a project knowledge file, sized in tokens.
type KnowledgeFile struct {
	ID, Name string
	Tokens   int
}

// ProjectKnowledgePanelOptions configure a ProjectKnowledgePanel. Capacity is required.
type ProjectKnowledgePanelOptions struct {
	// Capacity is how many tokens the project's knowledge holds.
	Capacity int
	// Title replaces the built-in "Project knowledge".
	Title string
}

// ProjectKnowledgePanel lists knowledge files with add, remove and usage; onAdd asks the caller to pick files, onRemove takes a file's ID.
func ProjectKnowledgePanel[V ui.ListValue[KnowledgeFile]](files V, onAdd func(), onRemove func(id string), opts ProjectKnowledgePanelOptions) ui.Element {
	if core.IsNil(files) {
		panic("mujica: ProjectKnowledgePanel requires non-nil files")
	}
	if onAdd == nil {
		panic("mujica: ProjectKnowledgePanel requires non-nil onAdd")
	}
	if onRemove == nil {
		panic("mujica: ProjectKnowledgePanel requires non-nil onRemove")
	}
	if opts.Capacity <= 0 {
		panic("mujica: ProjectKnowledgePanel needs a positive Capacity")
	}
	read := core.List[KnowledgeFile](files)
	key := func(f KnowledgeFile) string { return f.ID }
	shown := func() []KnowledgeFile {
		all := read()
		for _, f := range all {
			if f.Tokens < 0 {
				panic("mujica: KnowledgeFile with negative Tokens")
			}
		}
		core.Unique(all, key, "mujica: ProjectKnowledgePanel")
		return all
	}
	used := ui.NewMemo(func() int {
		n := 0
		for _, f := range shown() {
			n += f.Tokens
		}
		return n
	})
	k := core.Tokens()
	d := core.Density()
	root := ui.Column().Style(s.Gap(d.Unit()*2), s.Padding(d.Unit()*3), s.Background(k.Surface), s.BorderWidth(theme.BorderWidth), s.BorderColor(k.Border),
		s.Radius(theme.CardRadius))
	return root.Children(func() {
		ui.Row().Style(s.Gap(d.Unit()*2), s.Align(s.Center)).Children(func() {
			title := opts.Title
			if title == "" {
				title = core.Msg("project_knowledge_panel.title")
			}
			ui.Text(title).Style(s.Font(theme.SerifFont), s.FontSize(core.FontSize(theme.H3Size)), s.TextColor(k.Text), s.Grow(1))
			input.Button(core.Msg("project_knowledge_panel.add"), func() {
				slog.Debug("mujica: project_knowledge_panel action", "add", true)
				onAdd()
			}, input.ButtonOptions{Variant: func() input.ButtonVariant { return input.Secondary }, Icon: func() *ui.SVG { return icons.Must("plus") }})
		})
		ui.Box().Style(s.Width(s.Fill), s.Height(9)).Draw(func(p *ui.Painter, r ui.Rect) {
			internal.RuleDiamond(p, r, 6, 5, k.Ornament)
		})
		projectKnowledgeMeter(used.Get, opts.Capacity)
		ui.Show(func() bool { return len(shown()) == 0 }, func() {
			ui.Text(core.Msg("project_knowledge_panel.empty")).Style(s.TextColor(k.TextMuted), s.Padding(d.Unit()*2, 0))
		}, func() {
			ui.Column().Style(s.Gap(2)).FocusGroup(ui.Vertical).Children(func() {
				ui.For(shown, key, func(f KnowledgeFile) {
					ui.Row().Style(s.MinHeight(d.ControlHeight()), s.Gap(d.Unit()*2), s.Align(s.Center), s.Padding(0, d.Unit())).Children(func() {
						ui.Icon(icons.Must("file-text")).Style(s.Size(16, 16), s.TextColor(k.TextMuted))
						ui.Text(f.Name).Style(s.SingleLine(true), s.Grow(1), s.MinWidth(0))
						ui.Text(fmt.Sprintf(core.Msg("project_knowledge_panel.tokens"), f.Tokens)).
							Style(s.FontSize(core.FontSize(theme.CaptionSize)), s.TextColor(k.TextMuted))
						core.IconAction(icons.Must("x"), fmt.Sprintf(core.Msg("project_knowledge_panel.remove"), f.Name), func() {
							slog.Debug("mujica: project_knowledge_panel action", "remove", f.ID)
							onRemove(f.ID)
						})
					})
				})
			})
		})
	})
}

// projectKnowledgeMeter shows usage; limits get words and icons.
func projectKnowledgeMeter(used func() int, capacity int) {
	k := core.Tokens()
	d := core.Density()
	frac := func() float64 { return float64(used()) / float64(capacity) }
	label := func() string {
		return fmt.Sprintf(core.Msg("project_knowledge_panel.usage"), used(), capacity, int(frac()*100))
	}
	level := ui.NewMemo(func() int {
		switch {
		case used() > capacity:
			return 2
		case frac() >= 0.8:
			return 1
		}
		return 0
	})
	ui.Column().Style(s.Gap(d.Unit())).Role(ui.RoleMeter).Label(label).Children(func() {
		bar := ui.Box().Style(s.Width(s.Fill), s.Height(6))
		bar.Draw(func(p *ui.Painter, r ui.Rect) {
			ink := [3]s.Color{k.AccentText, k.Warning, k.Danger}[level.Peek()]
			p.Fill(r, k.Border, 3)
			p.Fill(ui.Rect{X: r.X, Y: r.Y, W: r.W * float32(min(frac(), 1)), H: r.H}, ink, 3)
		})
		ui.Effect(func() {
			used()
			bar.Repaint()
		})
		ui.DynamicOn(level.Get, func(n int) {
			ink := [3]s.Color{k.AccentText, k.Warning, k.Danger}[n]
			note := [3]string{"", "project_knowledge_panel.near", "project_knowledge_panel.over"}[n]
			icon := [3]string{"", "triangle-alert", "circle-alert"}[n]
			ui.Row().Style(s.Gap(d.Unit()), s.Align(s.Center)).Children(func() {
				if icon != "" {
					ui.Icon(icons.Must(icon)).Style(s.Size(14, 14), s.TextColor(ink))
				}
				text := ui.Text(label).Style(s.FontSize(core.FontSize(theme.CaptionSize)), s.TextColor(k.TextMuted))
				if note != "" {
					text.Style(s.TextColor(ink))
					ui.Text(core.Msg(note)).Style(s.FontSize(core.FontSize(theme.CaptionSize)), s.TextColor(ink)).Role(ui.RoleStatus)
				}
			})
		})
	})
}
