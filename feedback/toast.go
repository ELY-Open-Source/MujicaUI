package feedback

import (
	"log/slog"
	"slices"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/icons"
	"github.com/ELY-Open-Source/MujicaUI/input"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

// Toast timing and stacking per window.
const (
	ToastDuration = 5 * time.Second
	ToastVisible  = 3
)

// ToastMessage is one toast. Message is required.
type ToastMessage struct {
	// ID dedupes: showing an ID already queued replaces it. Empty uses Message.
	ID       string
	Severity core.Severity
	Message  string
	// Action labels a button; Toaster reports its click by ID.
	Action string
	// Duration is ToastDuration when zero; errors then stay until closed.
	Duration time.Duration
}

// ToasterOptions configure a Toaster.
type ToasterOptions struct {
	// OnAction runs with the ID of the toast whose button was clicked.
	OnAction func(id string)
	// OnClose runs with the ID of the toast the user closed.
	OnClose func(id string)
}

// toastItem is a queued toast; shown ones count down while neither hovered nor focused.
type toastItem struct {
	msg     ToastMessage
	life    time.Duration // zero stays until closed
	spent   time.Duration
	runFrom time.Time // zero while paused or queued
	visible bool
	held    bool
	mygoID  string
	stop    func()
}

// toastQueue holds a window's toasts in order shown.
type toastQueue struct {
	c     *ui.Context
	items []*toastItem
	// mounted are the options of the Toasters in the view.
	mounted []*ToasterOptions
}

// toastQueues are the windows with a Toaster or waiting toasts.
var toastQueues = map[*ui.Context]*toastQueue{}

func toastLife(m ToastMessage) time.Duration {
	switch {
	case m.Duration < 0:
		panic("mujica: negative toast Duration")
	case m.Duration > 0:
		return m.Duration
	case m.Severity == core.SeverityError:
		return 0
	}
	return ToastDuration
}

func (q *toastQueue) find(id string) *toastItem {
	for _, it := range q.items {
		if it.msg.ID == id {
			return it
		}
	}
	return nil
}

func (q *toastQueue) push(m ToastMessage) {
	if m.Message == "" {
		panic("mujica: toast needs a Message")
	}
	_ = m.Severity.String() // panics on an unknown Severity
	if m.ID == "" {
		m.ID = m.Message
	}
	life := toastLife(m)
	if it := q.find(m.ID); it != nil {
		it.msg, it.life, it.spent = m, life, 0
		slog.Debug("mujica: toast replaced", "id", m.ID)
		if it.visible {
			it.cancel()
			it.held = false
			q.show(it)
		}
		return
	}
	q.items = append(q.items, &toastItem{msg: m, life: life})
	slog.Debug("mujica: toast queued", "id", m.ID)
	q.promote()
}

// promote shows queued toasts while fewer than ToastVisible show.
func (q *toastQueue) promote() {
	n := 0
	for _, it := range q.items {
		if !it.visible && n < ToastVisible {
			it.visible = true
			slog.Debug("mujica: toast shown", "id", it.msg.ID)
			q.show(it)
		}
		if it.visible {
			n++
		}
	}
}

// show hands it to MyGo's layer, which keeps it until it is closed, and starts its time.
func (q *toastQueue) show(it *toastItem) {
	it.mygoID = q.c.AddToast(ui.Toast{ID: it.mygoID, Title: it.msg.Message, Type: it.msg.Severity.String(), Action: it.msg.Action, Timeout: -1})
	q.run(it)
}

func (it *toastItem) cancel() {
	if it.stop != nil {
		it.stop()
		it.stop = nil
	}
}

func (q *toastQueue) run(it *toastItem) {
	it.runFrom = q.c.Now()
	if it.life > 0 {
		it.stop = q.c.After(it.life-it.spent, func() {
			slog.Debug("mujica: toast expired", "id", it.msg.ID)
			q.remove(it.msg.ID)
		})
	}
}

// hide takes the toasts off screen; their time runs on.
func (q *toastQueue) hide() {
	for _, it := range q.items {
		it.cancel()
		if it.mygoID != "" {
			q.c.CloseToast(it.mygoID)
			it.mygoID = ""
		}
	}
	if len(q.items) == 0 && toastQueues[q.c] == q {
		delete(toastQueues, q.c)
	}
}

// restore shows again the toasts that have time left.
func (q *toastQueue) restore() {
	now := q.c.Now()
	elapsed := func(it *toastItem) time.Duration {
		if it.held {
			return it.spent
		}
		return it.spent + now.Sub(it.runFrom)
	}
	off := func(it *toastItem) bool { return it.visible && it.mygoID == "" }
	q.items = slices.DeleteFunc(q.items, func(it *toastItem) bool {
		expired := off(it) && it.life > 0 && elapsed(it) >= it.life
		if expired {
			slog.Debug("mujica: toast expired", "id", it.msg.ID)
		}
		return expired
	})
	for _, it := range q.items {
		if off(it) {
			it.spent, it.held = elapsed(it), false
			q.show(it)
		}
	}
	q.promote()
}

// report calls the func of the newest mounted Toaster that has one.
func (q *toastQueue) report(pick func(*ToasterOptions) func(string), id string) {
	for _, o := range slices.Backward(q.mounted) {
		if fn := pick(o); fn != nil {
			fn(id)
			return
		}
	}
}

// hold pauses or resumes the time of a shown toast.
func (q *toastQueue) hold(mygoID string, held bool) {
	for _, it := range q.items {
		if it.mygoID != mygoID || it.held == held {
			continue
		}
		it.held = held
		if held {
			it.spent += q.c.Now().Sub(it.runFrom)
			it.cancel()
			slog.Debug("mujica: toast paused", "id", it.msg.ID)
		} else {
			q.run(it)
			slog.Debug("mujica: toast resumed", "id", it.msg.ID)
		}
	}
}

func (q *toastQueue) remove(id string) {
	it := q.find(id)
	if it == nil {
		return
	}
	it.cancel()
	q.items = slices.DeleteFunc(q.items, func(o *toastItem) bool { return o == it })
	if it.mygoID != "" {
		q.c.CloseToast(it.mygoID)
	}
	q.promote()
}

// ShowToast queues m in the window, which needs a Toaster. Call it from a handler on the UI thread.
func ShowToast(m ToastMessage) {
	q := toastQueues[ui.Current()]
	if q == nil || len(q.mounted) == 0 {
		panic("mujica: ShowToast requires a Toaster in this window")
	}
	q.push(m)
}

// DismissToast closes the toast with id, shown or queued.
func DismissToast(id string) {
	q := toastQueues[ui.Current()]
	if q == nil || len(q.mounted) == 0 {
		panic("mujica: DismissToast requires a Toaster in this window")
	}
	q.remove(id)
}

// Toaster shows the window's toasts, never taking the focus; call it once in the view.
func Toaster(opts ToasterOptions) {
	c := ui.Current()
	q := toastQueues[c]
	if q == nil {
		q = &toastQueue{c: c}
		toastQueues[c] = q
	}
	q.mounted = append(q.mounted, &opts)
	ui.OnCleanup(func() {
		q.mounted = slices.DeleteFunc(q.mounted, func(o *ToasterOptions) bool { return o == &opts })
		// Posted: a view made anew mounts again before this runs.
		c.Post(func() {
			if len(q.mounted) == 0 {
				q.hide()
			}
		})
	})
	if len(q.items) > 0 {
		c.Post(q.restore)
	}
	k := core.Tokens()
	u := core.Density().Unit()
	region, closeLabel := core.Msg("toast.region"), core.Msg("toast.close")
	tall := core.Density().ControlHeight()
	ui.ToastViewportBase(func(v ui.Element) {
		v.Style(s.Position(s.Absolute), s.Right(s.Length(u*4)), s.Bottom(s.Length(u*4)), s.Gap(u*2), s.Align(s.End)).
			PassThrough(true).Role(ui.RoleGroup).Label(region)
	}, func(t ui.ToastParts) {
		at := slices.IndexFunc(q.items, func(it *toastItem) bool { return it.mygoID == t.ID })
		if at < 0 {
			// One of MyGo's own: it has no ID to report.
			toastCard(t, ToastMessage{Message: t.Title, Action: t.Action}, k, u, tall, closeLabel, q, t.Dismiss, func() {
				t.Dismiss()
				if t.OnAction != nil {
					t.OnAction()
				}
			})
			return
		}
		m := q.items[at].msg
		toastCard(t, m, k, u, tall, closeLabel, q, func() {
			slog.Debug("mujica: toast closed", "id", m.ID)
			q.remove(m.ID)
			q.report(func(o *ToasterOptions) func(string) { return o.OnClose }, m.ID)
		}, func() {
			slog.Debug("mujica: toast action", "id", m.ID)
			q.remove(m.ID)
			q.report(func(o *ToasterOptions) func(string) { return o.OnAction }, m.ID)
		})
	})
}

// toastCard is one toast; hover or focus holds its time.
func toastCard(t ui.ToastParts, m ToastMessage, k theme.Tokens, u, tall float32, closeLabel string, q *toastQueue, closed, act func()) {
	tone, icon := core.SeverityLook(k, m.Severity)
	c := ui.Current()
	hovered := ui.NewSignal(false)
	root := t.Root
	root.OnHover(func(in bool) { hovered.Set(in) })
	ui.Watch(func() bool { return hovered.Get() || root.FocusWithin() }, func(held, _ bool) { q.hold(t.ID, held) })
	root.OnKey(func(ev ui.KeyEvent) bool {
		if ev.Key != ui.KeyEscape || ev.Mods != 0 {
			return false
		}
		closed()
		return true
	})
	root.Label(m.Message)
	card := ui.Row().Style(s.Align(s.Center), s.Gap(u*3), s.Padding(u*2, u*2, u*2, u*4),
		s.Radius(theme.PopupRadius), s.Background(k.Surface), s.BorderWidth(theme.BorderWidth), s.BorderColor(k.ControlBorder),
		s.Shadow(s.BoxShadow{Y: 4, Blur: 12, Color: s.RGBA(0, 0, 0, 0.14)}),
		s.Enter(s.Y(8), s.Opacity(0)), s.Exit(s.Opacity(0)),
		ui.Animate(&ui.Transition{Pose: true, Opacity: true, Animation: ui.Animation{Duration: theme.PopupDuration}}))
	ui.Watch(func() float32 { return min(360, c.Size().Get().Width-u*8) }, func(w, _ float32) {
		card.Style(s.Width(s.Length(w)))
	})
	card.Draw(func(p *ui.Painter, r ui.Rect) {
		p.Fill(ui.Rect{X: r.X, Y: r.Y + theme.PopupRadius, W: 3, H: r.H - 2*theme.PopupRadius}, tone, 0)
	})
	card.Children(func() {
		ui.Icon(icon).Style(s.Size(20, 20), s.TextColor(tone))
		ui.Text(m.Message).Style(s.TextColor(k.Text), s.Grow(1), s.Shrink(1), s.LineHeight(theme.LineHeight))
		if m.Action != "" {
			input.Button(m.Action, act, input.ButtonOptions{Variant: func() input.ButtonVariant { return input.Ghost }})
		}
		core.IconAction(icons.Must("x"), closeLabel, closed).Style(s.Height(s.Length(tall)))
	})
}
