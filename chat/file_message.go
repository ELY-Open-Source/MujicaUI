package chat

import (
	"fmt"
	"log/slog"
	"path"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/icons"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

// FileMessageOptions describe a file sent in a chat.
type FileMessageOptions struct {
	// Name is the file name; required.
	Name string
	// Size is the length in bytes.
	Size int64
	// Type is the MIME type; empty guesses from the name's extension.
	Type string
	// OnOpen runs on a click or Enter on the file.
	OnOpen func()
	// OnDownload runs on a click on the download button.
	OnDownload func()
}

// FileMessage shows a file's type icon, name and size, with open and download actions.
func FileMessage(opts FileMessageOptions) ui.Element {
	if opts.Name == "" {
		panic("mujica: FileMessage needs a Name")
	}
	if opts.Size < 0 {
		panic("mujica: FileMessage Size must not be negative")
	}
	k := core.Tokens()
	u := core.Density().Unit()
	size := fileMessageSize(opts.Size)
	root := ui.Row().Style(s.Gap(u), s.Align(s.Center), s.Padding(u, u, u, u*2), s.MaxWidth(360),
		s.Radius(theme.CardRadius), s.Background(k.Surface), s.BorderWidth(theme.BorderWidth), s.BorderColor(k.Border))
	return root.Children(func() {
		open := ui.ButtonBase().Style(s.Direction(s.Horizontal), s.Align(s.Center), s.Grow(1), s.MinWidth(0), s.Gap(u*3), s.Padding(u),
			s.Justify(s.Start), s.Radius(theme.ControlRadius), s.Hover(s.Background(k.SurfaceHover))).Label(fmt.Sprintf(core.Msg("file_message.open"), opts.Name, size))
		open.OnClick(func() {
			slog.Debug("mujica: file_message open")
			if opts.OnOpen != nil {
				opts.OnOpen()
			}
		})
		open.Children(func() {
			ui.Icon(icons.Must(fileMessageIcon(opts.Name, opts.Type))).Style(s.Size(24, 24), s.NoShrink(true), s.TextColor(k.AccentText))
			ui.Column().Style(s.MinWidth(0), s.Grow(1)).Children(func() {
				ui.Text(opts.Name).Style(s.SingleLine(true), s.FontWeight(600))
				ui.Text(size).Style(s.FontSize(core.FontSize(theme.CaptionSize)), s.TextColor(k.TextMuted), s.SingleLine(true))
			})
		})
		core.IconAction(icons.Must("download"), fmt.Sprintf(core.Msg("file_message.download"), opts.Name), func() {
			slog.Debug("mujica: file_message download")
			if opts.OnDownload != nil {
				opts.OnDownload()
			}
		})
	})
}

// fileMessageSize formats n bytes in binary units.
func fileMessageSize(n int64) string {
	units := []string{"B", "KB", "MB", "GB", "TB"}
	v, i := float64(n), 0
	for v >= 1024 && i < len(units)-1 {
		v /= 1024
		i++
	}
	if i == 0 {
		return fmt.Sprintf(core.Msg("file_message.bytes"), n)
	}
	return fmt.Sprintf("%.1f %s", v, units[i])
}

// fileMessageKinds maps extensions to type icons.
var fileMessageKinds = func() map[string]string {
	m := map[string]string{}
	for icon, exts := range map[string]string{
		"image":        ".png .jpg .jpeg .gif .webp .svg",
		"file-archive": ".zip .tar .gz .tgz .7z .rar",
		"file-code":    ".go .js .ts .py .json .sh .sql .html .css .rs .java .c .h",
		"file-text":    ".txt .md .pdf .doc .docx .rtf",
	} {
		for _, e := range strings.Fields(exts) {
			m[e] = icon
		}
	}
	return m
}()

// fileMessageIcon picks a type icon from the MIME type, else the extension.
func fileMessageIcon(name, mime string) string {
	switch {
	case strings.HasPrefix(mime, "image/"):
		return "image"
	case strings.Contains(mime, "zip"):
		return "file-archive"
	case strings.HasPrefix(mime, "text/"):
		return "file-text"
	}
	if icon, ok := fileMessageKinds[strings.ToLower(path.Ext(name))]; ok {
		return icon
	}
	return "file"
}
