package chat

import (
	"cmp"
	"fmt"
	"log/slog"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/icons"
	"github.com/ELY-Open-Source/MujicaUI/internal"
	"github.com/ELY-Open-Source/MujicaUI/overlay"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

// ChatProject holds conversations; Folder groups projects, empty for none.
type ChatProject struct {
	ID, Name, Folder string
}

// ProjectListOptions configure a ProjectList.
type ProjectListOptions struct {
	Label string
	// OnOpen takes a conversation the user opened.
	OnOpen func(conversationID string)
	// OnMove asks the caller to move a conversation into a project.
	OnMove func(conversationID, projectID string)
}

// ProjectListState is the chosen project and open folders and projects.
type ProjectListState struct {
	// Selected is the chosen project's ID, empty for none; a nil signal is made at the first build.
	Selected *ui.Signal[string]
	folders  map[string]*ui.Signal[bool]
	open     map[string]*ui.Signal[bool]
}

func projectListFlag(m map[string]*ui.Signal[bool], id string, v bool) *ui.Signal[bool] {
	if m[id] == nil {
		m[id] = ui.NewSignal(v)
	}
	return m[id]
}

// projectListRow is a folder heading, a project or one of its conversations.
type projectListRow struct {
	key, folder string
	project     ChatProject
	conv        ChatConversation
	indent      float32
}

// ProjectList shows project folders and conversations; drops move them. It reports a newly chosen project through OnChange.
func ProjectList[V ui.ListValue[ChatProject]](st *ProjectListState, projects V, conversations func(projectID string) []ChatConversation, opts ProjectListOptions) ui.Element {
	if st == nil || conversations == nil {
		panic("mujica: ProjectList needs a state and conversations")
	}
	if core.IsNil(projects) {
		panic(chatName("ProjectList", opts.Label) + " requires non-nil projects")
	}
	if st.Selected == nil {
		st.Selected = ui.NewSignal("")
	}
	if st.folders == nil {
		st.folders, st.open = map[string]*ui.Signal[bool]{}, map[string]*ui.Signal[bool]{}
	}
	read := core.List[ChatProject](projects)
	all := func() []ChatProject {
		list := read()
		core.Unique(list, func(p ChatProject) string { return p.ID }, chatName("ProjectList", opts.Label))
		return list
	}
	d := core.Density()
	rows := ui.NewMemoFunc(func() []projectListRow {
		var out []projectListRow
		list := all()
		add := func(p ChatProject, indent float32) {
			out = append(out, projectListRow{key: "project:" + p.ID, project: p, indent: indent})
			if !projectListFlag(st.open, p.ID, false).Get() {
				return
			}
			convs := conversations(p.ID)
			core.Unique(convs, func(c ChatConversation) string { return c.ID }, chatName("ProjectList", opts.Label))
			for _, conv := range convs {
				out = append(out, projectListRow{key: "conv:" + conv.ID, project: p, conv: conv, indent: indent + d.Unit()*6})
			}
		}
		seen := map[string]bool{}
		for _, p := range list {
			if p.Folder == "" || seen[p.Folder] {
				continue
			}
			seen[p.Folder] = true
			out = append(out, projectListRow{key: "folder:" + p.Folder, folder: p.Folder})
			if !projectListFlag(st.folders, p.Folder, true).Get() {
				continue
			}
			for _, q := range list {
				if q.Folder == p.Folder {
					add(q, d.Unit()*6)
				}
			}
		}
		for _, p := range list {
			if p.Folder == "" {
				add(p, 0)
			}
		}
		return out
	}, func(_, _ []projectListRow) bool { return false })
	root := ui.Column().Style(s.Gap(2)).FocusGroup(ui.Vertical).Role(ui.RoleTree).Label(opts.Label)
	return root.Children(func() {
		ui.For(rows, func(r projectListRow) string { return r.key }, func(r projectListRow) {
			switch {
			case r.folder != "":
				projectListFolder(r.folder, st.folders[r.folder])
			case r.conv.ID != "":
				projectListConversation(r.conv, r.project, all, r.indent, opts)
			default:
				projectListProject(root, st, r.project, conversations, r.indent, opts)
			}
		})
	})
}

// projectListFolder is a folder heading on a CollapsibleBase trigger.
func projectListFolder(title string, open *ui.Signal[bool]) {
	k := core.Tokens()
	d := core.Density()
	tr := ui.CollapsibleBase(open).Trigger.Label(title)
	tr.Style(s.MinHeight(d.ControlHeight()), s.Padding(0, d.Unit()*2), s.Gap(d.Unit()*2), s.Align(s.Center), s.Radius(theme.ControlRadius),
		s.Hover(s.Background(k.SurfaceHover)))
	tr.Children(func() {
		ui.Icon(func() *ui.SVG {
			if open.Get() {
				return icons.Must("chevron-down")
			}
			return icons.Must("chevron-right")
		}).Style(s.Size(14, 14), s.TextColor(k.TextMuted))
		ui.Icon(icons.Must("folder")).Style(s.Size(16, 16), s.TextColor(func() s.Color {
			t := core.Resolved()
			return t.Ornament.Mix(t.Text, 0.3)
		}))
		ui.Text(title).Style(s.Font(theme.SerifFont), s.SingleLine(true))
	})
}

func projectListProject(root ui.Element, st *ProjectListState, p ChatProject, conversations func(string) []ChatConversation, indent float32, opts ProjectListOptions) {
	k := core.Tokens()
	d := core.Density()
	count := ui.NewMemo(func() int { return len(conversations(p.ID)) })
	open := projectListFlag(st.open, p.ID, false)
	chosen := func() bool { return st.Selected.Get() == p.ID }
	line := ui.Row().Style(s.Align(s.Center))
	line.Children(func() {
		b := ui.ButtonBase().Role(ui.RoleTreeItem).Label(p.Name).Selected(chosen)
		b.Style(s.Grow(1), s.MinWidth(0), s.MinHeight(d.ControlHeight()), s.Padding(0, d.Unit()*2, 0, d.Unit()*2+indent),
			s.Gap(d.Unit()*2), s.Justify(s.Start), s.Radius(theme.ControlRadius), s.TextColor(k.Text),
			s.Hover(s.Background(k.SurfaceHover)), s.Checked(s.Background(k.Selection), s.TextColor(k.AccentText)))
		b.Description(func() string {
			switch {
			case count.Get() == 0:
				return ""
			case open.Get():
				return core.Msg("project_list.expanded")
			}
			return core.Msg("project_list.collapsed")
		})
		over := ui.NewSignal(false)
		b.OnDragOver(func(_ ConversationDrag, on bool) { over.Set(on) })
		b.OnDrop(func(drag ConversationDrag, _ ui.Point) {
			projectListMove(drag.ID, p.ID, opts)
		})
		b.DrawOver(func(pt *ui.Painter, r ui.Rect) {
			if over.Peek() {
				internal.Frame(pt, r, 1, 5, k.AccentText)
			}
		})
		ui.Effect(func() {
			over.Get()
			chosen()
			b.Repaint()
		})
		b.OnClick(func() {
			if ui.Untrack(chosen) {
				return
			}
			st.Selected.Set(p.ID)
			slog.Debug("mujica: project_list select", "project", p.ID)
			root.SetChanged()
		})
		b.OnKey(func(e ui.KeyEvent) bool {
			if e.Mods != 0 || e.Key != ui.KeyRight && e.Key != ui.KeyLeft || ui.Untrack(count.Get) == 0 {
				return false
			}
			open.Set(e.Key == ui.KeyRight)
			return true
		})
		b.Children(func() {
			mark := ui.Box().Style(s.Size(8, 8), s.NoShrink(true))
			mark.Draw(func(pt *ui.Painter, r ui.Rect) {
				if ui.Untrack(chosen) {
					pt.FillPath(internal.Diamond(r.X+4, r.Y+4, 8), k.AccentText)
				}
			})
			ui.Effect(func() {
				chosen()
				mark.Repaint()
			})
			ui.Text(p.Name).Style(s.SingleLine(true), s.Grow(1), s.MinWidth(0))
			ui.Text(func() string { return fmt.Sprint(count.Get()) }).Style(s.FontSize(core.FontSize(theme.CaptionSize)), s.TextColor(k.TextMuted))
		})
		ui.Show(func() bool { return count.Get() > 0 }, func() {
			verb := func() string {
				if open.Get() {
					return "project_list.collapse"
				}
				return "project_list.expand"
			}
			core.IconAction(func() *ui.SVG {
				if open.Get() {
					return icons.Must("chevron-down")
				}
				return icons.Must("chevron-right")
			}, func() string { return fmt.Sprintf(core.Msg(verb()), p.Name) }, func() { open.Set(!open.Peek()) })
		})
	})
}

func projectListMove(conversationID, projectID string, opts ProjectListOptions) {
	slog.Debug("mujica: project_list move", "conversation", conversationID, "project", projectID)
	if opts.OnMove != nil {
		opts.OnMove(conversationID, projectID)
	}
}

func projectListConversation(conv ChatConversation, home ChatProject, all func() []ChatProject, indent float32, opts ProjectListOptions) {
	k := core.Tokens()
	d := core.Density()
	ui.Row().Style(s.Align(s.Center)).Children(func() {
		b := ui.ButtonBase().Label(conv.Title).Drag(ConversationDrag{ID: conv.ID})
		b.Style(s.Grow(1), s.MinWidth(0), s.MinHeight(d.ControlHeight()), s.Padding(0, d.Unit()*2, 0, d.Unit()*2+indent),
			s.Justify(s.Start), s.Radius(theme.ControlRadius), s.Hover(s.Background(k.SurfaceHover)))
		dragged := ui.NewSignal(false)
		b.OnDragging(dragged.Set)
		b.Style(s.When(dragged.Get, s.Opacity(0.4)))
		b.OnClick(func() {
			if opts.OnOpen != nil {
				opts.OnOpen(conv.ID)
			}
		})
		b.Children(func() {
			ui.Text(cmp.Or(conv.Title, core.Msg("conversation_list.untitled"))).Style(s.SingleLine(true), s.TextColor(k.TextMuted))
		})
		conversationItemMenu(fmt.Sprintf(core.Msg("project_list.move_to"), conv.Title), func(m *overlay.PopupMenu) {
			m.Group(core.Msg("project_list.move_group"), func() {
				for _, p := range all() {
					if p.ID != home.ID {
						m.Item(p.Name, overlay.PopupMenuItemOptions{}, func() { projectListMove(conv.ID, p.ID, opts) })
					}
				}
			})
		})
	})
}
