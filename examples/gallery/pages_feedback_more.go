package main

import (
	"fmt"
	"slices"
	"strconv"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/feedback"
	"github.com/ELY-Open-Source/MujicaUI/input"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

func emptyStateDemo(log func(string)) {
	kind, query := ui.NewSignal(1), ui.NewSignal("quarterly")
	icon, action := ui.NewSignal(true), ui.NewSignal(true)
	type shape struct {
		kind         int
		icon, action bool
	}
	feedbackColumn(func() {
		feedbackSection("Parameters", func() {
			ui.Segmented(kind, "No data", "No results")
			feedbackRow(16, func() {
				ui.Checkbox(icon, "Icon")
				ui.Checkbox(action, "Action")
				ui.Show(func() bool { return kind.Get() == 1 }, func() {
					ui.TextInput(query).Style(s.Width(200))
				})
			})
		})
		feedbackSection("Live", func() {
			ui.DynamicOn(func() shape { return shape{kind.Get(), icon.Get(), action.Get()} }, func(sh shape) {
				opts := feedback.EmptyStateOptions{Kind: feedback.EmptyKind(sh.kind), NoIcon: !sh.icon}
				if sh.kind == 1 {
					opts.Query = query.Get
				}
				if sh.action {
					opts.Action = []string{"New project", "Clear search"}[sh.kind]
				}
				label := opts.Action
				opts.OnAction = func() {
					log("empty state: action " + label)
					query.Set("")
				}
				feedback.EmptyState(opts)
			})
		})
	})
}

func resultDemo(log func(string)) {
	kind := ui.NewSignal(2)
	descs := []string{"Your order has been placed.", "The payment was declined by the bank.", "You need the Editor role to change billing."}
	actions := [][]string{{"View order", "Keep shopping"}, {"Try again", "Back to cart"}, {"Request access", "Go back"}}
	feedbackColumn(func() {
		feedbackSection("Parameters", func() {
			ui.Segmented(kind, "Success", "Failure", "Forbidden")
		})
		ui.DynamicOn(kind.Get, func(k int) {
			var list []feedback.ResultAction
			for _, a := range actions[k] {
				list = append(list, feedback.ResultAction{ID: strconv.Itoa(len(list)), Label: a})
			}
			feedback.Result(feedback.ResultOptions{Kind: feedback.ResultKind(k), Description: descs[k], Actions: list,
				OnAction: func(id string) {
					i := slices.IndexFunc(list, func(a feedback.ResultAction) bool { return a.ID == id })
					log("result: action " + list[i].Label)
				}})
		})
	})
}

func statusDemo(log func(string)) {
	status, custom := ui.NewSignal(0), ui.NewSignal(false)
	feedbackColumn(func() {
		feedbackSection("Parameters", func() {
			ui.Segmented(status, "Success", "Warning", "Error", "Offline", "Busy").OnChange(func() {
				log("status: " + feedback.Status(status.Peek()).String())
			})
			ui.Checkbox(custom, "Custom label")
		})
		feedbackSection("Live", func() {
			feedback.StatusIndicator(func() feedback.Status { return feedback.Status(status.Get()) }, feedback.StatusIndicatorOptions{Label: func() string {
				if custom.Get() {
					return "Database replica"
				}
				return ""
			}})
		})
		feedbackSection("All states (shape and word, not color alone)", func() {
			ui.Row().Style(s.Gap(20), s.Wrap(true)).Children(func() {
				for st := feedback.StatusSuccess; st <= feedback.StatusBusy; st++ {
					feedback.StatusIndicator(func() feedback.Status { return st }, feedback.StatusIndicatorOptions{})
				}
			})
		})
	})
}

func notificationDemo(log func(string)) {
	items := ui.NewSignalFunc([]feedback.Notification{
		{ID: "a", Title: "Build failed", Body: "main · 3 tests failing", Time: "2 min ago", Action: "View log"},
		{ID: "b", Title: "Invite accepted", Body: "Mira joined the workspace", Time: "1 h ago"},
		{ID: "c", Title: "Backup complete", Time: "Yesterday", Read: true},
	}, nil)
	n := 0
	event := func(kind string) func(string) {
		return func(id string) { log("notifications: " + kind + " " + id) }
	}
	feedbackColumn(func() {
		feedbackSection("Caller-owned list", func() {
			input.Button("Add notification", func() {
				n++
				id := fmt.Sprintf("new-%d", n)
				added := feedback.Notification{ID: id, Title: fmt.Sprintf("Comment %d on the design doc", n), Time: "now"}
				items.Set(slices.Insert(slices.Clone(items.Peek()), 0, added))
				log("notifications: added " + id)
			}, input.ButtonOptions{Variant: feedbackSecondary})
		})
		ui.Column().Style(s.Width(520), s.Height(420)).Children(func() {
			feedback.NotificationCenter(items, feedback.NotificationCenterOptions{
				OnAction: event("action"), OnToggle: event("toggled"), OnOpen: event("opened"), OnRemove: event("removed"),
				OnMarkAllRead: func() { log("notifications: marked all read") },
				OnClearAll:    func() { log("notifications: cleared all") },
			})
		})
	})
}

func loadingOverlayDemo(log func(string)) {
	loading, cancel, saves := ui.NewSignal(true), ui.NewSignal(true), ui.NewSignal(0)
	feedbackColumn(func() {
		feedbackSection("Parameters", func() {
			ui.Row().Style(s.Gap(16)).Children(func() {
				ui.Checkbox(loading, "Loading").OnChange(func() { log(fmt.Sprintf("overlay: loading %v", loading.Peek())) })
				ui.Checkbox(cancel, "Cancel action")
			})
		})
		feedbackSection("Covered region", func() {
			ui.DynamicOn(cancel.Get, func(withCancel bool) {
				opts := feedback.LoadingOverlayOptions{Label: "Generating report…"}
				if withCancel {
					opts.Cancel = "Cancel"
					opts.OnCancel = func() {
						loading.Set(false)
						log("overlay: canceled")
					}
				}
				feedback.LoadingOverlay(loading, opts, func() {
					ui.Column().Style(s.Gap(8), s.Padding(16), s.Width(s.Fill), s.Align(s.Start), s.Background(core.Tokens().Surface), s.Radius(theme.CardRadius)).Children(func() {
						ui.Text("Quarterly report").Style(s.Font(theme.SerifFont), s.FontSize(theme.H3Size))
						ui.Text(func() string { return fmt.Sprintf("Exported %d times.", saves.Get()) })
						input.Button("Export", func() {
							saves.Set(saves.Peek() + 1)
							log("overlay: export clicked")
						}, input.ButtonOptions{})
					})
				}).Style(s.Width(420))
			})
		})
		feedbackSection("Outside the region (always usable)", func() {
			input.Button("Outside button", func() { log("overlay: outside clicked") }, input.ButtonOptions{Variant: feedbackSecondary}).
				Style(s.AlignSelf(s.Start))
		})
	})
}
