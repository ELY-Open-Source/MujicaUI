package main

import (
	"fmt"
	"maps"
	"slices"
	"strings"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/chat"
	"github.com/ELY-Open-Source/MujicaUI/icons"
	"github.com/ELY-Open-Source/MujicaUI/input"
)

// chatHistory is the gallery's sample conversations, dated from now.
func chatHistory(now time.Time) []chat.ChatConversation {
	day := 24 * time.Hour
	return []chat.ChatConversation{
		{ID: "a", Title: "Court etiquette notes", Updated: now.Add(-2 * time.Hour)},
		{ID: "b", Title: "Ballroom seating plan", Updated: now.Add(-day)},
		{ID: "c", Title: "Harpsichord repair", Updated: now.Add(-4 * day)},
		{ID: "d", Title: "Coronation menu", Updated: now.Add(-40 * day)},
		{ID: "e", Title: "Royal letters", Updated: now.Add(-90 * day), Pinned: true},
		{ID: "f", Title: "Garden maze", Updated: now.Add(-time.Hour)},
	}
}

func chatSampleMessages(now time.Time) []chat.SessionMessage {
	return []chat.SessionMessage{
		{Role: chat.SessionUser, Text: "How should guests be seated at the banquet?", Time: now.Add(-10 * time.Minute)},
		{Role: chat.SessionAssistant, Text: "Seat by rank: the host at the head, honored guests to the right.", Time: now.Add(-9 * time.Minute)},
		{Role: chat.SessionUser, Author: "Lady Ann", Text: "And the musicians?", Time: now.Add(-5 * time.Minute)},
		{Role: chat.SessionAssistant, Text: "Place the quartet behind a screen near the gallery.", Time: now.Add(-4 * time.Minute)},
	}
}

func chatSampleCards() []chat.CapabilityCard {
	return []chat.CapabilityCard{
		{ID: "write", Title: "Write", Description: "Letters, speeches and verse.", Icon: icons.Must("file-text"), Examples: []string{"Draft a royal decree", "Write a sonnet"}},
		{ID: "plan", Title: "Plan", Description: "Banquets, seating and schedules.", Icon: icons.Must("calendar"), Examples: []string{"Plan a ball for 200 guests"}},
		{ID: "research", Title: "Research", Description: "History, heraldry and music.", Icon: icons.Must("search"), Examples: []string{"Explain the minuet"}},
	}
}

func chatDemoConversationList(log func(string)) {
	now := ui.Current().Now()
	selected := ui.NewSignal("")
	items := ui.NewSignalFunc(chatHistory(now), nil)
	many, rich, disabled := ui.NewSignal(false), ui.NewSignal(false), ui.NewSignal(false)
	choiceDemo(func() {
		input.Switch(many, "100,000 conversations", input.SwitchOptions{}).OnChange(func() {
			list := chatHistory(now)
			if many.Peek() {
				for i := range 100000 {
					list = append(list, chat.ChatConversation{ID: fmt.Sprint("n", i), Title: fmt.Sprintf("Archive %d", i), Updated: now.Add(-time.Duration(i) * 7 * time.Minute)})
				}
			}
			items.Set(list)
			log(fmt.Sprintf("conversations = %d", len(list)))
		})
		choiceFlag(rich, "ConversationItem rows", log)
		choiceFlag(disabled, "Disabled", log)
	}, func() {
		ui.DynamicOn(rich.Get, func(on bool) {
			var row func(conv chat.ChatConversation)
			if on {
				row = func(conv chat.ChatConversation) {
					chat.ConversationItem(ui.NewSignal(conv), chat.ConversationItemOptions{
						Selected: func() bool { return conv.ID == selected.Get() },
						OnOpen: func() {
							selected.Set(conv.ID)
							log("open " + conv.Title)
						}})
				}
			}
			chat.ConversationList(selected, items, chat.ConversationListOptions{Label: "History",
				OnSubmit: func(id string) { log("open " + id) }}, row).
				Style(s.Size(380, 380)).Disabled(disabled).OnChange(func() { log("select " + selected.Peek()) })
		})
	})
}

func chatDemoConversationItem(log func(string)) {
	var convs []*ui.Signal[chat.ChatConversation]
	for _, conv := range chatHistory(ui.Current().Now())[:3] {
		convs = append(convs, ui.NewSignal(conv))
	}
	selected, disabled := ui.NewSignal(false), ui.NewSignal(false)
	choiceDemo(func() {
		choiceFlag(selected, "Selected", log)
		choiceFlag(disabled, "Disabled", log)
	}, func() {
		ui.Column().Style(s.Width(420), s.Gap(4)).Disabled(disabled).Children(func() {
			for i, conv := range convs {
				title := func() string { return conv.Peek().Title }
				chat.ConversationItem(conv, chat.ConversationItemOptions{
					Selected: func() bool { return selected.Get() && i == 0 },
					OnOpen:   func() { log("open " + title()) },
					OnRename: func(string) { log("rename to " + title()) },
					OnPin: func() {
						v := conv.Peek()
						v.Pinned = !v.Pinned
						conv.Set(v)
						log(fmt.Sprintf("pinned %s = %v", v.Title, v.Pinned))
					},
					OnExport: func() { log("export " + title()) },
					OnDelete: func() { log("delete " + title()) },
				})
			}
		})
	})
}

func chatDemoConversationSearch(log func(string)) {
	c := ui.Current()
	query := ui.NewSignal("")
	asked := ui.NewSignal("")
	hits := ui.NewSignalFunc([]chat.ConversationSearchHit(nil), nil)
	fail, slow, disabled := ui.NewSignal(false), ui.NewSignal(false), ui.NewSignal(false)
	answer := func() {
		q := query.Peek()
		var found []chat.ConversationSearchHit
		for _, conv := range chatHistory(c.Now()) {
			if low := strings.ToLower(q); low != "" && strings.Contains(strings.ToLower(conv.Title), low) {
				found = append(found, chat.ConversationSearchHit{ID: conv.ID, Title: conv.Title, Snippet: "…mentions " + strings.ToLower(conv.Title) + "…"})
			}
		}
		hits.Set(found)
		asked.Set(q)
		log(fmt.Sprintf("results for %q: %d", q, len(found)))
	}
	cancel := func() {}
	ui.OnCleanup(func() { cancel() })
	type request struct {
		query, asked string
		slow         bool
	}
	ui.Watch(func() request { return request{query.Get(), asked.Get(), slow.Get()} }, func(now, prev request) {
		if now.query == now.asked {
			cancel()
			return
		}
		if !now.slow {
			cancel()
			answer()
		} else if now.query != prev.query || now.asked != prev.asked {
			cancel()
			cancel = c.After(choiceDelay, answer)
		}
	})
	choiceDemo(func() {
		choiceFlag(slow, "Slow server", log)
		choiceFlag(fail, "Fail searches", log)
		choiceFlag(disabled, "Disabled", log)
	}, func() {
		ui.Column().Style(s.Width(420)).Children(func() {
			chat.ConversationSearch(query, hits, func(id string) { log("open " + id) }, chat.ConversationSearchOptions{
				Loading: func() bool { return asked.Get() != query.Get() },
				Error: func() string {
					if fail.Get() && query.Get() != "" {
						return "The archive did not answer."
					}
					return ""
				},
				OnRetry: func() {
					fail.Set(false)
					asked.Set("")
					log("retry")
				},
				Label: "Search conversations"}).
				Disabled(disabled).OnChange(func() { log(fmt.Sprintf("query %q", query.Peek())) })
		})
	})
}

func chatDemoProjectList(log func(string)) {
	now := ui.Current().Now()
	list := &chat.ProjectListState{Selected: ui.NewSignal("")}
	owner := ui.NewSignalFunc(map[string]string{"a": "p1", "b": "p1", "c": "p3", "f": "p2"}, nil)
	disabled := ui.NewSignal(false)
	projects := []chat.ChatProject{{ID: "p1", Name: "Coronation", Folder: "Court"}, {ID: "p2", Name: "Gardens", Folder: "Court"}, {ID: "p3", Name: "Music"}}
	choiceDemo(func() {
		choiceFlag(disabled, "Disabled", log)
	}, func() {
		ui.Row().Style(s.Gap(24), s.Align(s.Start)).Children(func() {
			ui.Column().Style(s.Width(380)).Children(func() {
				convs := func(id string) []chat.ChatConversation {
					var out []chat.ChatConversation
					for _, conv := range chatHistory(now) {
						if owner.Get()[conv.ID] == id {
							out = append(out, conv)
						}
					}
					return out
				}
				chat.ProjectList(list, projects, convs, chat.ProjectListOptions{Label: "Projects",
					OnOpen: func(id string) { log("open " + id) },
					OnMove: func(conversation, project string) {
						next := maps.Clone(owner.Peek())
						next[conversation] = project
						owner.Set(next)
						log(fmt.Sprintf("move %s to %s", conversation, project))
					}}).Disabled(disabled).OnChange(func() { log("project " + list.Selected.Peek()) })
			})
			choiceLabeled("Drag onto a project", func() {
				conv := chatHistory(now)[3]
				chat.ConversationItem(ui.NewSignal(conv), chat.ConversationItemOptions{Draggable: true,
					OnOpen: func() { log("open " + conv.Title) }}).Style(s.Width(300))
			})
		})
	})
}

func chatDemoProjectKnowledgePanel(log func(string)) {
	files := ui.NewSignalFunc([]chat.KnowledgeFile{{ID: "1", Name: "etiquette.pdf", Tokens: 120000}, {ID: "2", Name: "menu.md", Tokens: 30000}}, nil)
	next := 0
	small, disabled := ui.NewSignal(false), ui.NewSignal(false)
	choiceDemo(func() {
		choiceFlag(small, "Capacity 150,000", log)
		choiceFlag(disabled, "Disabled", log)
	}, func() {
		ui.Column().Style(s.Width(440)).Disabled(disabled).Children(func() {
			ui.DynamicOn(small.Get, func(on bool) {
				capacity := 400000
				if on {
					capacity = 150000
				}
				chat.ProjectKnowledgePanel(files, func() {
					next++
					files.Set(append(slices.Clone(files.Peek()), chat.KnowledgeFile{ID: fmt.Sprint("n", next), Name: fmt.Sprintf("notes-%d.txt", next), Tokens: 15000}))
					log("add (the demo invents a file)")
				}, func(id string) {
					all := files.Peek()
					if i := slices.IndexFunc(all, func(f chat.KnowledgeFile) bool { return f.ID == id }); i >= 0 {
						name := all[i].Name
						files.Set(slices.Delete(slices.Clone(all), i, i+1))
						log("remove " + name)
					}
				}, chat.ProjectKnowledgePanelOptions{Capacity: capacity})
			})
		})
	})
}
