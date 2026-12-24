package account

import (
	"fmt"
	"log/slog"
	"strings"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/feedback"
	"github.com/ELY-Open-Source/MujicaUI/icons"
	"github.com/ELY-Open-Source/MujicaUI/input"
	"github.com/ELY-Open-Source/MujicaUI/overlay"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

// APIKey contains public metadata and the visible prefix.
type APIKey struct {
	ID, Name, Prefix  string
	Created, LastUsed time.Time
}

// ApiKeyManagerState holds creation, confirmation and one-time reveal state.
type ApiKeyManagerState struct {
	creating, pending           ui.Signal[bool]
	name, secret, err, revoking ui.Signal[string]
}

// Reveal presents the generated secret until dismissal.
func (st *ApiKeyManagerState) Reveal(secret string) {
	if !st.pending.Peek() || secret == "" {
		panic("mujica: ApiKeyManagerState.Reveal needs a create in progress and a secret")
	}
	st.pending.Set(false)
	st.secret.Set(secret)
	st.err.Set("")
	slog.Debug("mujica: api_key_manager revealed")
}

// Fail displays a caller-provided creation error.
func (st *ApiKeyManagerState) Fail(err string) {
	if !st.pending.Peek() {
		panic("mujica: ApiKeyManagerState.Fail needs a create in progress")
	}
	st.creating.Set(true)
	st.pending.Set(false)
	st.err.Set(err)
}

// dismiss wipes the one-time secret and the draft, unless a create is in progress.
func (st *ApiKeyManagerState) dismiss() {
	if st.pending.Peek() {
		return
	}
	st.creating.Set(false)
	st.secret.Set("")
	st.name.Set("")
}

// ApiKeyManager masks stored keys and confirms revocation; finish onCreate with Reveal or Fail.
func ApiKeyManager[V ui.ListValue[APIKey]](st *ApiKeyManagerState, keys V, onCreate func(name string), onRevoke func(id string)) ui.Element {
	if st == nil {
		panic(fmt.Sprintf("mujica: %s requires non-nil %s", "ApiKeyManager", "state"))
	}
	if onCreate == nil {
		panic(fmt.Sprintf("mujica: %s requires non-nil %s", "ApiKeyManager", "onCreate"))
	}
	if onRevoke == nil {
		panic(fmt.Sprintf("mujica: %s requires non-nil %s", "ApiKeyManager", "onRevoke"))
	}
	var read func() []APIKey
	if !core.IsNil(keys) {
		read = core.List[APIKey](keys)
	}
	items := ui.NewMemoFunc(func() []APIKey {
		if read == nil {
			return nil
		}
		all, seen := read(), map[string]bool{}
		for _, key := range all {
			if key.ID == "" || key.Name == "" || key.Prefix == "" {
				panic("mujica: APIKey needs an ID, a Name and a Prefix")
			}
			if seen[key.ID] {
				panic("mujica: APIKey IDs must be unique")
			}
			seen[key.ID] = true
		}
		return all
	}, nil)
	k, d := core.Tokens(), core.Density()
	root := ui.Column().Style(s.Gap(d.Unit()*3), s.MinWidth(460), s.Align(s.Stretch))
	// No signal tells that the manager turned off, so each frame looks.
	off, probe := ui.NewSignal(false), core.Disabled(root)
	ui.AfterFrame(func() {
		now := probe()
		if now != off.Peek() {
			off.Set(now)
		}
		// A disabled manager keeps only a request in progress or its failure.
		if now && (st.secret.Peek() != "" || st.revoking.Peek() != "" || st.creating.Peek()) {
			st.creating.Set(st.creating.Peek() && (st.pending.Peek() || st.err.Peek() != ""))
			st.revoking.Set("")
			st.secret.Set("")
		}
	})
	root.Children(func() {
		ui.Row().Children(func() {
			input.Button(core.Msg("api_key_manager.create"), func() {
				st.name.Set("")
				st.err.Set("")
				st.creating.Set(true)
			}, input.ButtonOptions{Icon: func() *ui.SVG { return icons.Must("plus") }})
		})
		ui.Show(func() bool { return len(items.Get()) == 0 }, func() {
			feedback.EmptyState(feedback.EmptyStateOptions{Title: core.Msg("api_key_manager.empty")})
		})
		accountRows(items.Get, func(key APIKey) string { return key.ID }, func(key APIKey) {
			ui.Row().Style(s.MinHeight(d.ControlHeight()+d.Unit()*4), s.Gap(d.Unit()*3), s.Align(s.Center),
				s.BorderWidth(0, 0, theme.BorderWidth, 0), s.BorderColor(k.Border)).Children(func() {
				ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(2)).Children(func() {
					ui.Text(key.Name).Style(s.FontWeight(600), s.SingleLine(true))
					ui.Text(apiKeyMasked(key.Prefix)).Style(s.Font(theme.MonoFont), s.TextColor(k.TextMuted), s.SingleLine(true))
					ui.Text(apiKeyDates(key)).Style(s.TextColor(k.TextMuted), s.FontSize(core.FontSize(theme.CaptionSize)))
				})
				input.Button(core.Msg("api_key_manager.revoke"), func() { st.revoking.Set(key.ID) }, input.ButtonOptions{
					Variant: func() input.ButtonVariant { return input.Secondary }, Label: fmt.Sprintf(core.Msg("api_key_manager.revoke_named"), key.Name)})
			})
		})
		apiKeyCreateDialog(st, off.Get, onCreate)
		apiKeyRevokeDialog(st, off.Get, items.Get, onRevoke)
	})
	return root
}

// apiKeyMasked shows the prefix and hides the rest.
func apiKeyMasked(prefix string) string { return prefix + strings.Repeat("•", 12) }

// apiKeyDates says when a key was made and last used.
func apiKeyDates(key APIKey) string {
	used := core.Msg("api_key_manager.never")
	if !key.LastUsed.IsZero() {
		used = key.LastUsed.Format("2006-01-02")
	}
	return fmt.Sprintf(core.Msg("api_key_manager.dates"), key.Created.Format("2006-01-02"), used)
}

func apiKeyRevokeDialog(st *ApiKeyManagerState, off func() bool, items func() []APIKey, onRevoke func(id string)) {
	var victim APIKey
	name, open := ui.NewSignal(""), ui.NewSignal(false)
	find := func() (APIKey, bool) {
		id := st.revoking.Get()
		for _, key := range items() {
			if id != "" && key.ID == id {
				return key, true
			}
		}
		return APIKey{}, false
	}
	ui.Watch(func() bool { _, ok := find(); return ok && !off() }, func(ok, _ bool) {
		if ok {
			victim, _ = find()
			name.Set(victim.Name)
		} else {
			st.revoking.Set("")
		}
		open.Set(ok)
	})
	title, confirm := core.Msg("api_key_manager.revoke_title"), core.Msg("api_key_manager.revoke")
	text := core.Msg("api_key_manager.revoke_text")
	overlay.AlertDialog(open, overlay.AlertDialogOptions{
		Title:        func() string { return fmt.Sprintf(title, name.Get()) },
		Description:  func() string { return text },
		ConfirmLabel: func() string { return confirm },
		OnAction: func(string) {
			st.revoking.Set("")
			slog.Debug("mujica: api_key_manager revoke")
			onRevoke(victim.ID)
		},
		OnClose: func() { st.revoking.Set("") },
	})
}

// apiKeyCreateDialog collects a name and reveals the generated secret.
func apiKeyCreateDialog(st *ApiKeyManagerState, off func() bool, onCreate func(name string)) {
	want := func() bool { return !off() && (st.creating.Get() || st.pending.Get() || st.secret.Get() != "") }
	open := ui.NewSignal(ui.Untrack(want))
	ui.Watch(want, func(on, _ bool) { open.Set(on) })
	named := func() bool { return strings.TrimSpace(st.name.Get()) != "" }
	ask := func() {
		if !named() || st.pending.Peek() {
			return
		}
		st.creating.Set(true)
		st.pending.Set(true)
		st.err.Set("")
		slog.Debug("mujica: api_key_manager create")
		onCreate(strings.TrimSpace(st.name.Peek()))
	}
	revealed := func() bool { return st.secret.Get() != "" }
	create, secretTitle := core.Msg("api_key_manager.create_title"), core.Msg("api_key_manager.secret_title")
	secondary := func() input.ButtonVariant { return input.Secondary }
	overlay.Dialog(open, overlay.DialogOptions{
		Title: func() string {
			if revealed() {
				return secretTitle
			}
			return create
		},
		KeepOnBackdrop: func() bool { return true }, KeepOnEscape: st.pending.Get, HideClose: st.pending.Get, OnClose: st.dismiss,
		Actions: func() {
			ui.Show(revealed, func() {
				input.Button(core.Msg("api_key_manager.done"), st.dismiss, input.ButtonOptions{})
			}, func() {
				input.Button(core.Msg("api_key_manager.cancel"), st.dismiss, input.ButtonOptions{Variant: secondary}).AccessDisabled(st.pending.Get)
				input.Button(core.Msg("api_key_manager.create"), ask, input.ButtonOptions{Loading: st.pending.Get}).
					Disabled(func() bool { return !named() })
			})
		},
	}, func() {
		ui.Show(revealed, func() { apiKeySecret(st) }, func() {
			label := core.Msg("api_key_manager.name")
			_, in := input.TextInput(&st.name, input.TextInputOptions{Label: label, Placeholder: label, ReadOnly: st.pending.Get,
				Error: st.err.Get, OnSubmit: ask})
			in.AutoFocus()
		})
	})
}

func apiKeySecret(st *ApiKeyManagerState) {
	k, d, c := core.Tokens(), core.Density(), ui.Current()
	ui.Row().Style(s.Gap(d.Unit()*2), s.Align(s.Start), s.Padding(d.Unit()*3), s.Radius(theme.ControlRadius),
		s.Background(k.Warning.Alpha(0.12))).Children(func() {
		ui.Icon(icons.Must("triangle-alert")).Style(s.Size(16, 16), s.TextColor(k.Warning), s.NoShrink(true), s.AlignSelf(s.Start))
		ui.Text(core.Msg("api_key_manager.once")).Style(s.Grow(1), s.Shrink(1))
	})
	ui.Row().Style(s.Gap(d.Unit()*2), s.Align(s.Center), s.Padding(d.Unit()*2, d.Unit()*3), s.Radius(theme.ControlRadius),
		s.Background(k.Background), s.BorderWidth(theme.BorderWidth), s.BorderColor(k.Border)).Children(func() {
		ui.Text(st.secret.Get).Selectable().Label(core.Msg("api_key_manager.secret_title")).Style(s.Font(theme.MonoFont), s.Grow(1), s.MinWidth(0))
		copied := core.Msg("api_key_manager.copied")
		core.IconAction(icons.Must("copy"), core.Msg("api_key_manager.copy"), func() {
			c.WriteClipboard(st.secret.Peek())
			c.Announce(copied)
		})
	})
}
