package messaging

import (
	"math"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/display"
	"github.com/ELY-Open-Source/MujicaUI/media"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

// CallParticipant supplies identity, frames and call state.
type CallParticipant struct {
	ID, Name string
	// Frame is their video; nil shows their avatar.
	Frame     ui.ImageSource
	Image     *ui.Bitmap
	Muted     bool
	CameraOff bool
	Speaking  bool
}

// VideoCallGridOptions configure a VideoCallGrid.
type VideoCallGridOptions struct {
	// Columns follows and fixes the column count; nil or zero fits a near-square grid.
	Columns func() int
}

// callPeople is the participants by ID, in order.
type callPeople struct {
	ids  []string
	byID map[string]CallParticipant
}

// VideoCallGrid displays participant frames and speaker marks.
func VideoCallGrid[V ui.ListValue[CallParticipant]](people V, opts VideoCallGridOptions) ui.Element {
	if core.IsNil(people) {
		panic("mujica: VideoCallGrid requires non-nil people")
	}
	read := core.List[CallParticipant](people)
	all := ui.NewMemoFunc(func() callPeople {
		list := read()
		out := callPeople{byID: make(map[string]CallParticipant, len(list))}
		for _, p := range list {
			if _, twin := out.byID[p.ID]; p.ID == "" || p.Name == "" || twin {
				panic("mujica: VideoCallGrid participants need unique IDs and names: " + p.ID)
			}
			out.byID[p.ID], out.ids = p, append(out.ids, p.ID)
		}
		return out
	}, func(_, _ callPeople) bool { return false })
	cols := ui.NewMemo(func() int {
		n := 0
		if opts.Columns != nil {
			n = opts.Columns()
		}
		if n < 0 {
			panic("mujica: VideoCallGrid Columns must not be negative")
		}
		if n == 0 {
			n = max(1, int(math.Ceil(math.Sqrt(float64(len(all.Get().ids))))))
		}
		return n
	})
	k := core.Tokens()
	u := core.Density().Unit()
	grid := ui.Box().Style(s.Columns(func() s.TrackList { return s.Repeat(cols.Get(), s.Fr(1)) }), s.Gap(u*2)).
		FocusGroup(ui.Horizontal | ui.Vertical).Role(ui.RoleGroup).Label(core.Msg("video_call_grid.label"))
	words := [3]string{core.Msg("video_call_grid.speaking"), core.Msg("video_call_grid.muted"), core.Msg("video_call_grid.cameraOff")}
	return grid.Children(func() {
		ui.For(func() []string { return all.Get().ids }, func(id string) string { return id }, func(id string) {
			callTile(k, words, func() CallParticipant { return all.Get().byID[id] })
		})
	})
}

// callTile is one participant; at reads them as they are now.
func callTile(k theme.Tokens, words [3]string, at func() CallParticipant) {
	u := core.Density().Unit()
	name := func() string { return at().Name }
	label := func() string {
		p := at()
		parts := []string{p.Name}
		for i, on := range [3]bool{p.Speaking, p.Muted, p.CameraOff} {
			if on {
				parts = append(parts, words[i])
			}
		}
		return strings.Join(parts, ", ")
	}
	speaking := ui.NewMemo(func() bool { return at().Speaking })
	tile := ui.Box().Style(s.AspectRatio(16.0/9), s.Radius(theme.CardRadius), s.Overflow(s.Clip), s.Background(media.VideoBlack),
		s.Align(s.Center), s.Justify(s.Center)).Focusable().Role(ui.RoleImage).Label(label)
	tile.DrawOver(func(p *ui.Painter, r ui.Rect) {
		if speaking.Peek() {
			p.Border(ui.Rect{X: r.X + 1.5, Y: r.Y + 1.5, W: r.W - 3, H: r.H - 3}, k.AccentText, 3, theme.CardRadius)
		}
	})
	ui.Effect(func() {
		speaking.Get()
		tile.Repaint()
	})
	tile.Children(func() {
		ui.Show(func() bool { return at().Frame != nil && !at().CameraOff }, func() {
			ui.Image(func() ui.ImageSource { return at().Frame }).Fit(ui.Cover).
				Style(s.Position(s.Absolute), s.Left(0), s.Top(0), s.Right(0), s.Bottom(0))
		}, func() {
			display.Avatar(name, display.AvatarOptions{Image: func() *ui.Bitmap { return at().Image }, Size: 56})
		})
		ui.Row().Style(s.Position(s.Absolute), s.Left(u*2), s.Bottom(u*2), s.Gap(u), s.Align(s.Center), s.Padding(2, u*1.5),
			s.Radius(theme.ControlRadius), s.Background(s.RGBA(0, 0, 0, 0.6)), s.TextColor(s.Hex("#F2EBDD"))).Children(func() {
			ui.Show(func() bool { return at().Muted }, func() {
				ui.Icon(msgMicOff).Style(s.Size(13, 13), s.TextColor(s.Hex("#F0A1AA")))
			})
			ui.Show(speaking.Get, func() { ui.Icon(msgSpeaking).Style(s.Size(13, 13)) })
			ui.Text(name).Style(s.FontSize(core.FontSize(theme.CaptionSize)), s.SingleLine(true))
		})
	})
}
