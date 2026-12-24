package files

import (
	"path"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/icons"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

// FileKind is the family a file belongs to.
type FileKind int

const (
	FileOther FileKind = iota
	FileFolder
	FileImage
	FileText
	FileCode
	FileDocument
	FileArchive
	FileAudio
	FileVideo
)

var fileKinds = map[string]FileKind{
	"png": FileImage, "jpg": FileImage, "jpeg": FileImage, "gif": FileImage, "svg": FileImage, "webp": FileImage, "bmp": FileImage, "heic": FileImage,
	"txt": FileText, "md": FileText, "log": FileText, "csv": FileText, "rtf": FileText,
	"go": FileCode, "js": FileCode, "ts": FileCode, "py": FileCode, "json": FileCode, "sh": FileCode, "sql": FileCode, "html": FileCode, "css": FileCode, "rs": FileCode, "c": FileCode, "h": FileCode, "java": FileCode, "yaml": FileCode, "yml": FileCode, "toml": FileCode,
	"pdf": FileDocument, "doc": FileDocument, "docx": FileDocument, "xls": FileDocument, "xlsx": FileDocument, "ppt": FileDocument, "pptx": FileDocument, "pages": FileDocument, "key": FileDocument,
	"zip": FileArchive, "tar": FileArchive, "gz": FileArchive, "tgz": FileArchive, "7z": FileArchive, "rar": FileArchive, "xz": FileArchive,
	"mp3": FileAudio, "wav": FileAudio, "flac": FileAudio, "aac": FileAudio, "ogg": FileAudio, "m4a": FileAudio,
	"mp4": FileVideo, "mov": FileVideo, "mkv": FileVideo, "avi": FileVideo, "webm": FileVideo,
}

// FileKindOf classifies a filename by its extension.
func FileKindOf(name string) FileKind {
	return fileKinds[fileExt(name)]
}

// fileExt is the lower-case extension without the dot.
func fileExt(name string) string {
	return strings.ToLower(strings.TrimPrefix(path.Ext(name), "."))
}

// FileIconOptions configure a FileIcon.
type FileIconOptions struct {
	// Folder draws a folder.
	Folder bool
	// Open follows and draws the folder opened; nil is false.
	Open func() bool
	// Size is the icon's edge in DIPs; zero is 20.
	Size float32
}

// fileFolderOpen is an opened folder glyph in Lucide's style.
var fileFolderOpen = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="m6 14 1.5-2.9A2 2 0 0 1 9.24 10H20a2 2 0 0 1 1.94 2.5l-1.54 6a2 2 0 0 1-1.95 1.5H4a2 2 0 0 1-2-2V5a2 2 0 0 1 2-2h3.9a2 2 0 0 1 1.69.9l.81 1.2a2 2 0 0 0 1.67.9H18a2 2 0 0 1 2 2v2"/></svg>`))

// fileKindColor is a kind's tint, readable on Surface.
func fileKindColor(k theme.Tokens, kind FileKind) s.Color {
	switch kind {
	case FileFolder:
		return k.Warning
	case FileImage, FileVideo:
		return k.Info
	case FileCode:
		return k.AccentText
	case FileArchive, FileAudio:
		return k.Warning
	case FileDocument:
		return k.Success
	}
	return k.TextMuted
}

// FileIcon shows file type or folder opening state; name follows.
func FileIcon[N ui.StringValue](name N, opts FileIconOptions) ui.Element {
	if core.IsNil(name) {
		panic("mujica: FileIcon requires non-nil name")
	}
	if opts.Size < 0 {
		panic("mujica: FileIcon Size is negative")
	}
	if opts.Open != nil && !opts.Folder {
		panic("mujica: FileIcon Open needs Folder")
	}
	size := opts.Size
	if size == 0 {
		size = 20
	}
	read := core.Str(name)
	open := func() bool { return opts.Open != nil && opts.Open() }
	file, folder, opened := core.Msg("file_icon.file"), core.Msg("file_icon.folder"), core.Msg("file_icon.open")
	label := func() string {
		if opts.Folder {
			if open() {
				return opened
			}
			return folder
		}
		if ext := fileExt(read()); ext != "" {
			return strings.ToUpper(ext) + " " + file
		}
		return file
	}
	box := ui.Box().Style(s.Size(s.Length(size), s.Length(size)), s.NoShrink(true)).Role(ui.RoleImage).Label(label)
	return box.Children(func() {
		ui.DynamicOn(func() fileLook {
			if opts.Folder {
				return fileLook{kind: FileFolder, open: open()}
			}
			n := read()
			ext := strings.ToUpper(fileExt(n))
			// The extension tag fits only a large enough page.
			if len(ext) > 3 {
				ext = ext[:3]
			}
			if size < 20 {
				ext = ""
			}
			return fileLook{kind: FileKindOf(n), ext: ext}
		}, func(l fileLook) { fileGlyph(l, size) })
	})
}

// fileLook is what decides a FileIcon's drawing.
type fileLook struct {
	kind FileKind
	open bool
	ext  string
}

func fileGlyph(l fileLook, size float32) {
	k := core.Tokens()
	col := fileKindColor(k, l.kind)
	look := s.Of(s.Size(s.Length(size), s.Length(size)), s.TextColor(col))
	switch {
	case l.open:
		ui.Icon(fileFolderOpen).Style(look)
	case l.kind == FileFolder:
		ui.Icon(icons.Must("folder")).Style(look)
	case l.kind == FileImage:
		ui.Icon(icons.Must("image")).Style(look)
	case l.kind == FileText:
		ui.Icon(icons.Must("file-text")).Style(look)
	default:
		ui.Icon(icons.Must("file")).Style(look)
		if l.ext == "" {
			return
		}
		// The extension tag sits across the page's lower half.
		ui.Text(l.ext).Style(s.Font(theme.MonoFont), s.FontSize(core.FontSize(size*0.3)), s.FontWeight(700), s.TextColor(k.Surface),
			s.Background(col), s.Radius(1), s.Padding(0, 1), s.Position(s.Absolute), s.Bottom(size*0.12), s.Left(0)).Role(ui.RoleNone)
	}
}
