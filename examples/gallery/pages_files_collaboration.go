package main

import (
	"fmt"
	"slices"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/files"
	"github.com/ELY-Open-Source/MujicaUI/input"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

var filesPeople = []files.Collaborator{
	{ID: "a", Name: "Ada Lovelace"}, {ID: "b", Name: "Blaise Pascal", Away: true},
	{ID: "c", Name: "Carl Gauss"}, {ID: "d", Name: "Dora Maar"}, {ID: "e", Name: "Emmy Noether"},
}

func presenceAvatarsDemo(log func(string)) {
	following := ui.NewSignal("")
	disabled, empty, limit := ui.NewSignal(false), ui.NewSignal(false), ui.NewSignal(3.0)
	mediaCheck(log, disabled, "Disabled")
	mediaCheck(log, empty, "Empty")
	number, _ := input.NumberInput(limit, input.NumberInputOptions{Min: 1, Max: 5, Step: 1, Label: "Visible avatars"})
	number.OnChange(func() { log(fmt.Sprintf("Visible: %.0f", limit.Peek())) })
	people := func() []files.Collaborator {
		if empty.Get() {
			return nil
		}
		return filesPeople
	}
	ui.DynamicOn(func() int { return int(limit.Get()) }, func(n int) {
		files.PresenceAvatars(people, files.PresenceAvatarsOptions{Following: following.Get, Max: n,
			OnFollow: func(id string) {
				following.Set(id)
				log("Follow: " + id)
			},
			OnUnfollow: func() {
				following.Set("")
				log("Following stopped")
			},
		}).Disabled(disabled)
	})
}

var filesReactionChoices = []string{"\U0001f44d", "\u2764\ufe0f", "\U0001f389", "\U0001f440", "\U0001f64f"}

func reactionsDemo(log func(string)) {
	items := ui.NewSignalFunc([]files.Reaction{{Emoji: filesReactionChoices[0], Count: 3, Mine: true}, {Emoji: filesReactionChoices[2], Count: 1}}, nil)
	disabled := ui.NewSignal(false)
	mediaCheck(log, disabled, "Disabled")
	filesButton("Clear reactions", func() {
		items.Set(nil)
		log("Reactions cleared")
	})
	react := func(emoji string) {
		all := slices.Clone(items.Peek())
		i := slices.IndexFunc(all, func(r files.Reaction) bool { return r.Emoji == emoji })
		if i < 0 {
			items.Set(append(all, files.Reaction{Emoji: emoji, Count: 1, Mine: true}))
			log("Reaction added")
			return
		}
		if all[i].Mine {
			all[i].Mine = false
			all[i].Count--
		} else {
			all[i].Mine = true
			all[i].Count++
		}
		if all[i].Count == 0 {
			all = slices.Delete(all, i, i+1)
		}
		items.Set(all)
		log("Reaction toggled")
	}
	files.Reactions(items, react, react, files.ReactionsOptions{Choices: filesReactionChoices}).Disabled(disabled)
}

func shareDialogDemo(log func(string)) {
	members := ui.NewSignalFunc([]files.ShareMember{
		{ID: "owner", Name: "Ada Lovelace", Email: "ada@court.org", Owner: true, Permission: files.PermissionEdit},
		{ID: "b", Name: "Blaise Pascal", Email: "blaise@court.org", Permission: files.PermissionView},
	}, nil)
	open, disabled, next := ui.NewSignal(false), ui.NewSignal(false), 0
	mediaCheck(log, disabled, "Disabled")
	filesButton("Share Ledger", func() {
		open.Set(true)
		log("Share dialog opened")
	}).Disabled(disabled)
	c := ui.Current()
	files.ShareDialog(open, members, files.ShareDialogOptions{Title: "Ledger", Link: "https://court.org/ledger", Disabled: disabled.Get,
		OnCopy: func(link string) {
			c.WriteClipboard(link)
			log("Copy callback")
		},
		OnCopied: func() { log("Link copied") },
		OnInvite: func(i files.ShareInvite) {
			next++
			members.Set(append(slices.Clone(members.Peek()), files.ShareMember{ID: fmt.Sprintf("invite-%d", next), Name: i.Email, Email: i.Email, Permission: i.Permission}))
			log("Member invited")
		},
		OnPermission: func(id string) { log("Permission changed: " + id) },
		OnRemove:     func(id string) { log("Member removed: " + id) },
		OnClose:      func() { log("Share dialog closed") },
	})
}

func permissionSelectDemo(log func(string)) {
	value, disabled := ui.NewSignal(files.Permission(0)), ui.NewSignal(false)
	mediaCheck(log, disabled, "Disabled")
	files.PermissionSelect(value, files.PermissionSelectOptions{}).Disabled(disabled).OnChange(func() {
		log(fmt.Sprintf("Permission: %d", value.Peek()))
	})
}

func liveIndicatorDemo(log func(string)) {
	status, showTime := ui.NewSignal(files.LiveStatus(0)), ui.NewSignal(true)
	states := []input.SelectOption[files.LiveStatus]{{Value: files.LiveSynced, Label: "Synced"}, {Value: files.LiveSyncing, Label: "Syncing"}, {Value: files.LiveReconnecting, Label: "Reconnecting"}, {Value: files.LiveOffline, Label: "Offline"}, {Value: files.LiveError, Label: "Error"}}
	input.Select(status, states, input.SelectOptions{Label: "Sync status"}).OnChange(func() { log(fmt.Sprintf("Sync status: %d", status.Peek())) })
	mediaCheck(log, showTime, "Last sync time")
	now := time.Date(2026, 10, 5, 12, 0, 0, 0, time.UTC)
	files.LiveIndicator(status.Get, files.LiveIndicatorOptions{
		Error: func() string { return "Server unavailable" },
		Now:   func() time.Time { return now },
		LastSynced: func() time.Time {
			if showTime.Get() {
				return now.Add(-3 * time.Minute)
			}
			return time.Time{}
		},
		OnRetry: func() {
			status.Set(files.LiveReconnecting)
			log("Sync retried")
		},
	})
}

func remoteCursorDemo(log func(string)) {
	offset, selection, second := ui.NewSignal(48.0), ui.NewSignal(true), ui.NewSignal(true)
	number, _ := input.NumberInput(offset, input.NumberInputOptions{Min: 0, Max: 79, Step: 1, Label: "Remote text offset"})
	number.OnChange(func() { log(fmt.Sprintf("Offset: %.0f", offset.Peek())) })
	mediaCheck(log, selection, "Selection")
	mediaCheck(log, second, "Second collaborator")
	carets := func() []files.RemoteCaret {
		at := int(offset.Get())
		out := []files.RemoteCaret{{ID: "ada", Name: "Ada", Offset: at, Anchor: at}}
		if selection.Get() {
			out[0].Anchor = max(0, at-5)
		}
		if second.Get() {
			out = append(out, files.RemoteCaret{ID: "blaise", Name: "Blaise", Offset: 8, Anchor: 8})
		}
		return out
	}
	ui.Box().Style(s.Height(140), s.Width(s.Fill), s.Background(core.Tokens().Surface)).Children(func() {
		ui.Column().Children(func() {
			for _, line := range []string{"The seal of the court is kept", "by the chancellor, who answers"} {
				ui.Text(line).Style(s.Font(theme.MonoFont), s.FontSize(core.FontSize(13)), s.Height(20))
			}
		})
		at := func(o int) (float32, float32) { return float32(o%40) * 8, float32(o/40) * 20 }
		files.RemoteCursor(carets, files.RemoteCursorOptions{
			Caret: func(o int) ui.Rect { x, y := at(o); return ui.Rect{X: x, Y: y, H: 20} },
			Selection: func(from, to int) []ui.Rect {
				var out []ui.Rect
				for o := from; o < to; o++ {
					x, y := at(o)
					out = append(out, ui.Rect{X: x, Y: y, W: 8, H: 20})
				}
				return out
			},
		})
	})
}
