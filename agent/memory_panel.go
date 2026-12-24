package agent

import (
	"fmt"
	"log/slog"
	"slices"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/input"
	"github.com/ELY-Open-Source/MujicaUI/overlay"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

// MemoryEntry is one memory; the caller persists it.
type MemoryEntry struct {
	ID   string
	Text string
	// Source says where it came from, as "Chat, 3 Oct".
	Source string
}

// MemoryPanelOptions configure a MemoryPanel.
type MemoryPanelOptions struct {
	// MaxHeight caps the scrolling list; zero means 360.
	MaxHeight float32
	// OnEdit and OnDelete hear the ID the user changed.
	OnEdit, OnDelete func(id string)
}

type memoryPanelState struct {
	editing, draft *ui.Signal[string]
}

// MemoryPanel lists memories with search, inline edit and confirmed delete.
func MemoryPanel(entries *ui.Signal[[]MemoryEntry], opts MemoryPanelOptions) ui.Element {
	if entries == nil {
		panic("mujica: MemoryPanel needs entries")
	}
	if opts.MaxHeight < 0 {
		panic("mujica: MemoryPanel MaxHeight is negative")
	}
	maxH := opts.MaxHeight
	if maxH == 0 {
		maxH = 360
	}
	checked := ui.NewMemoFunc(func() []MemoryEntry {
		v := entries.Get()
		for i, e := range v {
			if e.ID == "" {
				panic(fmt.Sprintf("mujica: MemoryPanel entry %d needs an ID", i))
			}
		}
		core.Unique(v, func(e MemoryEntry) string { return e.ID }, "mujica: MemoryPanel")
		return v
	}, nil)
	_, at := agentByID(checked.Get, func(e MemoryEntry) string { return e.ID })
	query := ui.NewSignal("")
	st := memoryPanelState{ui.NewSignal(""), ui.NewSignal("")}
	shown := ui.NewMemoFunc(func() []string { return memoryFilter(query.Get(), checked.Get()) }, slices.Equal[[]string])
	u := core.Density().Unit()
	title := core.Msg("memory_panel.title")
	count := core.Msg("memory_panel.count")
	root := AgentCard().Label(title)
	change := func(event, id string, next []MemoryEntry, hear func(string)) {
		entries.Set(next)
		slog.Debug("mujica: memory_panel change", event, id)
		root.SetChanged()
		if hear != nil {
			hear(id)
		}
	}
	return root.Children(func() {
		ui.Row().Style(s.Gap(u*2), s.Align(s.Center)).Children(func() {
			ui.Text(title).Style(s.Font(theme.SerifFont), s.FontSize(core.FontSize(theme.H3Size)), s.FontWeight(600), s.Grow(1))
			AgentCaption(func() string { return fmt.Sprintf(count, len(checked.Get())) })
		})
		input.SearchInput(query, input.SearchInputOptions{Placeholder: core.Msg("memory_panel.search")})
		ui.Show(func() bool { return len(shown.Get()) == 0 }, func() {
			AgentCaption(core.Msg("memory_panel.empty"))
		}, func() {
			AgentRows(shown.Get, agentSame, func(id string) {
				memoryRow(id, at(id), st, func(text string) {
					next := slices.Clone(entries.Peek())
					for i := range next {
						if next[i].ID == id {
							next[i].Text = text
						}
					}
					change("edited", id, next, opts.OnEdit)
				}, func() {
					next := slices.DeleteFunc(slices.Clone(entries.Peek()), func(e MemoryEntry) bool { return e.ID == id })
					change("deleted", id, next, opts.OnDelete)
				})
			}).Style(s.Shrink(1), s.MaxHeight(maxH)).Dividers(s.Rule{Width: theme.BorderWidth, Color: core.Tokens().Border})
		})
	})
}

// memoryFilter returns the IDs of the entries that match query.
func memoryFilter(query string, entries []MemoryEntry) []string {
	q := strings.ToLower(strings.TrimSpace(query))
	ids := []string{}
	for _, e := range entries {
		if q == "" || strings.Contains(strings.ToLower(e.Text), q) || strings.Contains(strings.ToLower(e.Source), q) {
			ids = append(ids, e.ID)
		}
	}
	return ids
}

// memoryRow shows one entry or its editor.
func memoryRow(id string, entry func() MemoryEntry, st memoryPanelState, save func(string), remove func()) {
	u := core.Density().Unit()
	text := func() string { return entry().Text }
	row := ui.Column().Style(s.Gap(u), s.Padding(u*2, 0))
	locked := core.Disabled(row)
	row.Children(func() {
		ui.Show(func() bool { return st.editing.Get() == id && !locked() }, func() {
			_, in := input.TextArea(st.draft, input.TextAreaOptions{Label: core.Msg("memory_panel.edit"), MinHeight: 60})
			in.AutoFocus()
			ui.Row().Style(s.Gap(u*2), s.Justify(s.End)).Children(func() {
				blank := func() bool { return strings.TrimSpace(st.draft.Get()) == "" }
				input.Button(core.Msg("memory_panel.cancel"), func() { st.editing.Set("") },
					input.ButtonOptions{Variant: agentVariant(input.Secondary)})
				input.Button(core.Msg("memory_panel.save"), func() {
					next := strings.TrimSpace(st.draft.Peek())
					st.editing.Set("")
					save(next)
				}, input.ButtonOptions{}).Disabled(blank)
			})
		}, func() {
			ui.Text(text).Selectable()
			ui.Row().Style(s.Gap(u*2), s.Align(s.Center)).Children(func() {
				AgentCaption(func() string { return entry().Source }).Style(s.Grow(1))
				AgentToggle(core.Msg("memory_panel.edit"), "", func() {
					st.draft.Set(entry().Text)
					st.editing.Set(id)
				})
				open := ui.NewSignal(false)
				del := ui.Row()
				del.Children(func() {
					AgentToggle(core.Msg("memory_panel.delete"), "trash-2", func() { open.Set(true) })
				})
				title, label := core.Msg("memory_panel.confirm"), core.Msg("memory_panel.delete")
				overlay.Popconfirm(del, open, overlay.PopconfirmOptions{Title: func() string { return title }, Description: text,
					ConfirmLabel: func() string { return label }, Danger: true, OnAction: func(string) { remove() }})
			})
		})
	})
}
