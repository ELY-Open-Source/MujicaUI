package main

import (
	"cmp"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/data"
	"github.com/ELY-Open-Source/MujicaUI/feedback"
	"github.com/ELY-Open-Source/MujicaUI/icons"
	"github.com/ELY-Open-Source/MujicaUI/input"
	"github.com/ELY-Open-Source/MujicaUI/layout"
	"github.com/ELY-Open-Source/MujicaUI/navigation"
	"github.com/ELY-Open-Source/MujicaUI/overlay"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

const filesID = "c-files"

type fileEntry struct {
	ID       int
	Name     string
	Size     int64
	Modified time.Time
}

type filesDemo struct {
	entries   *ui.Signal[[]fileEntry]
	next      int
	query     *ui.Signal[string]
	row       *ui.Signal[int]
	selection *ui.Set[int]
	sort      *ui.Signal[ui.SortOrder]
	dropped   *ui.Signal[[]input.DroppedFile]
	picked    *ui.Signal[[]string]
	renaming  *ui.Signal[bool]
	renameID  int
	newName   *ui.Signal[string]
	deleting  *ui.Signal[bool]
	doomed    []int
}

func filesSample() []fileEntry {
	at := func(m time.Month, d, h int) time.Time { return time.Date(2026, m, d, h, 0, 0, 0, time.UTC) }
	return []fileEntry{
		{1, "setlist-masquerade.pdf", 182_400, at(9, 28, 21)},
		{2, "rehearsal-0412.wav", 48_211_968, at(4, 12, 19)},
		{3, "stage-plot.png", 2_406_400, at(8, 3, 14)},
		{4, "lyrics-draft.md", 6_912, at(10, 1, 23)},
		{5, "venue-contract.docx", 96_256, at(7, 19, 10)},
		{6, "overture-score.musicxml", 731_136, at(9, 30, 2)},
		{7, "press-kit.zip", 18_874_368, at(6, 6, 16)},
		{8, "budget-2026.xlsx", 41_984, at(5, 22, 9)},
	}
}

func newFilesDemo() filesDemo {
	return filesDemo{entries: ui.NewSignalFunc(filesSample(), nil), next: 9, query: ui.NewSignal(""), row: ui.NewSignal(0),
		selection: ui.NewSet[int](), sort: ui.NewSignal(ui.SortOrder{}), dropped: ui.NewSignalFunc([]input.DroppedFile(nil), nil),
		picked: ui.NewSignalFunc([]string(nil), nil), renaming: ui.NewSignal(false), newName: ui.NewSignal(""), deleting: ui.NewSignal(false)}
}

// fileSize writes a byte count the way a file manager does.
func fileSize(n int64) string {
	switch {
	case n < 1<<10:
		return fmt.Sprintf("%d B", n)
	case n < 1<<20:
		return fmt.Sprintf("%.1f KB", float64(n)/(1<<10))
	default:
		return fmt.Sprintf("%.1f MB", float64(n)/(1<<20))
	}
}

func (g *gallery) fileColumns() []data.DataColumn[fileEntry] {
	return []data.DataColumn[fileEntry]{
		{ID: "name", Title: g.t("Name", "名称"), MinWidth: 200, Sortable: true,
			Text:    func(f fileEntry) string { return f.Name },
			Compare: func(a, b fileEntry) int { return cmp.Compare(a.Name, b.Name) },
			Cell: func(f fileEntry) {
				ui.Row().Style(s.Gap(8), s.Align(s.Center), s.MinWidth(0)).Children(func() {
					ui.Icon(icons.Must("file")).Style(s.Size(16, 16), s.TextColor(core.Tokens().TextMuted))
					ui.Text(f.Name).Style(s.SingleLine(true))
				})
			}},
		{ID: "size", Title: g.t("Size", "大小"), Width: 110, Align: s.End, Sortable: true,
			Text:    func(f fileEntry) string { return fileSize(f.Size) },
			Compare: func(a, b fileEntry) int { return cmp.Compare(a.Size, b.Size) }},
		{ID: "modified", Title: g.t("Modified", "修改时间"), Width: 170, Sortable: true,
			Text:    func(f fileEntry) string { return f.Modified.Format("2006-01-02 15:04") },
			Compare: func(a, b fileEntry) int { return a.Modified.Compare(b.Modified) }},
	}
}

// targets are the checked rows, or else the focused row.
func (st *filesDemo) targets() []int {
	if st.selection.Len() > 0 {
		keys := st.selection.Keys()
		slices.Sort(keys)
		return keys
	}
	id := st.row.Get()
	if slices.ContainsFunc(st.entries.Get(), func(f fileEntry) bool { return f.ID == id }) {
		return []int{id}
	}
	return nil
}

func (st *filesDemo) entry(id int) fileEntry {
	all := st.entries.Peek()
	i := slices.IndexFunc(all, func(f fileEntry) bool { return f.ID == id })
	if i < 0 {
		panic(fmt.Sprintf("gallery: no file %d", id))
	}
	return all[i]
}

// add appends a file unless one with its name is listed; it reports whether it did.
func (st *filesDemo) add(path string, size int64, at time.Time) bool {
	name := filepath.Base(path)
	all := st.entries.Peek()
	if slices.ContainsFunc(all, func(f fileEntry) bool { return f.Name == name }) {
		return false
	}
	st.entries.Set(append(slices.Clone(all), fileEntry{st.next, name, size, at}))
	st.next++
	return true
}

// filesShows is what stands where the table is.
type filesShows int

const (
	filesEmpty filesShows = iota
	filesNoMatch
	filesTable
)

func (g *gallery) filesView(log func(string)) {
	st := &g.cFiles
	cols := g.fileColumns()
	shown := func() int {
		return len(data.DataTableRows(st.entries.Get(), cols, st.sort.Get(), st.query.Get()))
	}
	ui.Row().Style(s.Width(s.Fill), s.Gap(12), s.Align(s.Center)).Children(func() {
		navigation.Toolbar(navigation.ToolbarOptions{Label: g.t("File actions", "文件操作")}, func() {
			g.fileActions(log, func(m *overlay.PopupMenu) { g.fileMenu(m, log) })
		}).Style(s.Grow(1))
		root, _ := input.SearchInput(st.query, input.SearchInputOptions{Placeholder: g.t("Filter files", "筛选文件")})
		root.Style(s.Width(240)).OnChange(func() { log(fmt.Sprintf("filter %q", st.query.Peek())) })
	})
	ui.DynamicOn(func() filesShows {
		switch {
		case len(st.entries.Get()) == 0:
			return filesEmpty
		case shown() == 0:
			return filesNoMatch
		}
		return filesTable
	}, func(what filesShows) {
		switch what {
		case filesEmpty:
			feedback.EmptyState(feedback.EmptyStateOptions{Kind: feedback.EmptyNoData, Title: g.t("No files", "没有文件"),
				Description: g.t("Drop files below or choose some to add them.", "将文件拖到下方，或选取文件以添加。"),
				Action:      g.t("Restore samples", "恢复示例"), OnAction: func() { g.restoreFiles(log) }})
		case filesNoMatch:
			feedback.EmptyState(feedback.EmptyStateOptions{Kind: feedback.EmptyNoResults, Query: st.query.Get, Action: g.t("Clear filter", "清除筛选"),
				OnAction: func() {
					st.query.Set("")
					log("filter cleared")
				}})
		default:
			g.fileTable(log, cols)
		}
	})
	g.fileStatus(shown)
	g.fileAdders(log)
	g.renameDialog(log)
	g.deleteDialog(log)
}

func (g *gallery) fileTable(log func(string), cols []data.DataColumn[fileEntry]) {
	st := &g.cFiles
	table := data.DataTable(st.row, st.entries, data.DataTableOptions[fileEntry, int]{
		Columns: cols, Key: func(f fileEntry) int { return f.ID }, Selection: st.selection, Sort: st.sort, Filter: st.query.Get,
		OnSort: func(o ui.SortOrder) { log(fmt.Sprintf("sort %s descending=%v", o.Column, o.Descending)) },
		OnSubmit: func(fileEntry) {
			if targets := st.targets(); len(targets) == 1 {
				g.startRename(log, targets[0])
			}
		},
	})
	table.Style(s.Width(s.Fill), s.Height(430)).OnChange(func() { log(fmt.Sprintf("selection %d checked", st.selection.PeekLen())) })
	overlay.ContextMenu(table, overlay.ContextMenuOptions{}, func(m *overlay.PopupMenu) { g.fileMenu(m, log) })
}

func (g *gallery) fileStatus(shown func() int) {
	st := &g.cFiles
	k := core.Tokens()
	layout.StatusBar(layout.StatusBarOptions{
		Left: func() []layout.StatusItem {
			var size int64
			for _, f := range st.entries.Get() {
				size += f.Size
			}
			return []layout.StatusItem{
				{ID: "count", Icon: icons.Must("folder"), Text: fmt.Sprintf(g.t("%d files · %s", "%d 个文件 · %s"), len(st.entries.Get()), fileSize(size))},
				{ID: "shown", Text: fmt.Sprintf(g.t("%d shown", "显示 %d 个"), shown()), Secondary: true},
			}
		},
		Right: func() []layout.StatusItem {
			return []layout.StatusItem{{ID: "selected", Text: fmt.Sprintf(g.t("%d selected", "已选 %d 个"), st.selection.Len())}}
		},
	}).Style(s.Radius(theme.CardRadius), s.BorderWidth(theme.BorderWidth), s.BorderColor(k.Border))
}

// fileActions fills the toolbar; menu fills the More dropdown, shared with the context menu.
func (g *gallery) fileActions(log func(string), menu func(m *overlay.PopupMenu)) {
	st := &g.cFiles
	navigation.ToolbarGroup(func() {
		navigation.ToolbarButton(g.t("Rename", "重命名"), func() { g.startRename(log, st.targets()[0]) },
			navigation.ToolbarButtonOptions{Icon: icons.Must("file-text"), ShowLabel: true}).
			Disabled(func() bool { return len(st.targets()) != 1 })
		navigation.ToolbarButton(g.t("Delete", "删除"), func() { g.startDelete(log, st.targets()) },
			navigation.ToolbarButtonOptions{Icon: icons.Must("trash-2"), ShowLabel: true}).
			Disabled(func() bool { return len(st.targets()) == 0 })
	})
	navigation.ToolbarSeparator()
	overlay.DropdownMenu(g.t("Actions", "操作"), overlay.DropdownMenuOptions{Icon: icons.Must("ellipsis")}, menu)
}

// fileMenu holds every file action; the dropdown and the context menu share it.
func (g *gallery) fileMenu(m *overlay.PopupMenu, log func(string)) {
	st := &g.cFiles
	m.Item(g.t("Rename…", "重命名…"), overlay.PopupMenuItemOptions{Disabled: func() bool { return len(st.targets()) != 1 }},
		func() { g.startRename(log, st.targets()[0]) })
	m.Item(g.t("Delete…", "删除…"), overlay.PopupMenuItemOptions{Disabled: func() bool { return len(st.targets()) == 0 }},
		func() { g.startDelete(log, st.targets()) })
	m.Item(g.t("Select all", "全选"), overlay.PopupMenuItemOptions{Disabled: func() bool { return len(st.entries.Get()) == 0 }}, func() {
		for _, f := range st.entries.Peek() {
			st.selection.Add(f.ID)
		}
		log(fmt.Sprintf("selected all %d", len(st.entries.Peek())))
	})
	m.Item(g.t("Clear selection", "清除选择"), overlay.PopupMenuItemOptions{Disabled: func() bool { return st.selection.Len() == 0 }}, func() {
		st.selection.Clear()
		log("selection cleared")
	})
	m.Item(g.t("Restore samples", "恢复示例"), overlay.PopupMenuItemOptions{}, func() { g.restoreFiles(log) })
}

func (g *gallery) restoreFiles(log func(string)) {
	st := &g.cFiles
	st.next = 9
	st.query.Set("")
	st.selection.Clear()
	st.entries.Set(filesSample())
	log("samples restored")
}

// fileAdders are the drop zone and the picker; both only list files, nothing is uploaded.
func (g *gallery) fileAdders(log func(string)) {
	st := &g.cFiles
	data.Card(data.CardOptions{Title: g.t("Add files", "添加文件")}, func() {
		ui.Text(g.t("Files are checked and listed, never read or uploaded.", "文件只做校验并列出，不会读取或上传。")).Style(s.TextColor(core.Tokens().TextMuted))
		input.FileDropZone(st.dropped, input.FileDropZoneOptions{MaxFiles: 8, MaxSize: 50 << 20,
			Hint: g.t("Drop files here to list them", "将文件拖到此处以列出")}).OnChange(func() {
			for _, f := range st.dropped.Peek() {
				g.addFile(log, f.Path, f.Size, g.win.Now())
			}
			st.dropped.Set(nil)
		})
		input.FilePicker(st.picked, input.FilePickerOptions{Multiple: true, Label: g.t("Choose files…", "选取文件…"),
			OnCancel: func() { log("picker canceled") }}).OnChange(func() {
			for _, path := range st.picked.Peek() {
				info, err := os.Stat(path)
				if err != nil {
					feedback.ShowToast(feedback.ToastMessage{Severity: core.SeverityError, Message: err.Error()})
					log("stat failed: " + err.Error())
					continue
				}
				g.addFile(log, path, info.Size(), info.ModTime())
			}
			st.picked.Set(nil)
		})
	})
}

func (g *gallery) addFile(log func(string), path string, size int64, at time.Time) {
	if g.cFiles.add(path, size, at) {
		log("added " + filepath.Base(path))
		return
	}
	log("skipped duplicate " + filepath.Base(path))
	feedback.ShowToast(feedback.ToastMessage{ID: "dup-" + path, Severity: core.SeverityWarning,
		Message: fmt.Sprintf(g.t("%s is already listed", "%s 已在列表中"), filepath.Base(path))})
}

func (g *gallery) startRename(log func(string), id int) {
	st := &g.cFiles
	st.renameID = id
	st.newName.Set(st.entry(id).Name)
	st.renaming.Set(true)
	log("rename " + st.newName.Peek())
}

// renameError checks a new name against the others in the list.
func (g *gallery) renameError() string {
	st := &g.cFiles
	name := strings.TrimSpace(st.newName.Get())
	switch {
	case name == "":
		return g.t("Enter a name.", "请输入名称。")
	case strings.ContainsAny(name, `/\`):
		return g.t("A name cannot contain / or \\.", "名称不能包含 / 或 \\。")
	case slices.ContainsFunc(st.entries.Get(), func(f fileEntry) bool { return f.Name == name && f.ID != st.renameID }):
		return g.t("Another file has this name.", "已有同名文件。")
	}
	return ""
}

func (g *gallery) renameDialog(log func(string)) {
	st := &g.cFiles
	commit := func() {
		if g.renameError() != "" {
			return
		}
		name := strings.TrimSpace(st.newName.Peek())
		log(fmt.Sprintf("renamed %s to %s", st.entry(st.renameID).Name, name))
		all := slices.Clone(st.entries.Peek())
		all[slices.IndexFunc(all, func(f fileEntry) bool { return f.ID == st.renameID })].Name = name
		st.entries.Set(all)
		st.renaming.Set(false)
	}
	title := g.t("Rename file", "重命名文件")
	overlay.Dialog(st.renaming, overlay.DialogOptions{Title: func() string { return title }, Actions: func() {
		input.Button(g.t("Cancel", "取消"), func() {
			st.renaming.Set(false)
			log("rename canceled")
		}, input.ButtonOptions{Variant: func() input.ButtonVariant { return input.Secondary }})
		input.Button(g.t("Rename", "重命名"), commit, input.ButtonOptions{}).Disabled(func() bool { return g.renameError() != "" })
	}}, func() {
		input.FormField(g.t("New name", "新名称"), input.FormFieldOptions{Error: g.renameError}, func() ui.Element {
			_, in := input.TextInput(st.newName, input.TextInputOptions{Error: g.renameError, OnSubmit: commit})
			return in.AutoFocus()
		})
	})
}

func (g *gallery) startDelete(log func(string), ids []int) {
	st := &g.cFiles
	st.doomed = ids
	st.deleting.Set(true)
	log(fmt.Sprintf("delete asked for %d", len(ids)))
}

func (g *gallery) deleteDialog(log func(string)) {
	st := &g.cFiles
	title, confirm := g.t("Delete files?", "删除文件？"), g.t("Delete permanently", "永久删除")
	many, one := g.t("%d files will be removed from the list.", "将从列表中移除 %d 个文件。"), g.t("“%s” will be removed from the list.", "将从列表中移除“%s”。")
	done := g.t("Deleted %d files", "已删除 %d 个文件")
	desc := func() string {
		if !st.deleting.Get() {
			return ""
		}
		all := st.entries.Get()
		if len(st.doomed) == 1 {
			if i := slices.IndexFunc(all, func(f fileEntry) bool { return f.ID == st.doomed[0] }); i >= 0 {
				return fmt.Sprintf(one, all[i].Name)
			}
		}
		return fmt.Sprintf(many, len(st.doomed))
	}
	overlay.AlertDialog(st.deleting, overlay.AlertDialogOptions{Title: func() string { return title }, Description: desc,
		ConfirmLabel: func() string { return confirm },
		OnAction: func(string) {
			n := len(st.doomed)
			st.entries.Set(slices.DeleteFunc(slices.Clone(st.entries.Peek()), func(f fileEntry) bool { return slices.Contains(st.doomed, f.ID) }))
			for _, id := range st.doomed {
				st.selection.Delete(id)
			}
			log(fmt.Sprintf("deleted %d", n))
			feedback.ShowToast(feedback.ToastMessage{ID: "files-deleted", Severity: core.SeveritySuccess, Message: fmt.Sprintf(done, n)})
			st.doomed = nil
		},
		OnClose: func() {
			st.doomed = nil
			log("delete canceled")
		}})
}
