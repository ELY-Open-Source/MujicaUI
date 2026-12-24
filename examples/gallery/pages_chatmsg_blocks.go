package main

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/chat"
	"github.com/ELY-Open-Source/MujicaUI/input"
)

const chatmsgMarkdown = "## The Decree\n\nBy order of **the Queen**, *all* guests use `the east door`. See [the protocol](https://example.com/protocol).\n\n" +
	"1. Arrive at nine\n2. Bow to the throne\n   - dukes first\n\n> Silence in the Hall of Mirrors.\n\n" +
	"```python\ndef bow(guest):\n    return f\"{guest} bows\"  # deeply\n```\n\n| Guest | Seat |\n|---|--:|\n| Marie | 1 |\n| Axel | 14 |\n\n---\n\nVive la reine."

// chatmsgPicture is a flat colored picture for image demos.
func chatmsgPicture(color string) ui.ImageSource {
	return ui.MustParseSVG([]byte(fmt.Sprintf(`<svg xmlns="http://www.w3.org/2000/svg" width="240" height="180"><rect width="240" height="180" fill="%s"/><circle cx="120" cy="90" r="40" fill="#FBF7EF" opacity="0.5"/></svg>`, color)))
}

var chatmsgColors = []string{"#7D2034", "#AD9164", "#355E80", "#326247", "#805714", "#6A5B55", "#9C3C53", "#D2C3AF", "#211C1D"}

var chatmsgBlockPages = []page{
	{ID: "206", Name: "MarkdownView", ZhName: "Markdown 视图", Category: chatmsgCategory, Keys: "Tab 到链接，Enter 激活；代码块与表格按钮按 Tab 顺序访问。",
		Code: `chat.MarkdownView("# Decree\n\nSee **the guide** at [the court](https://example.com).",
	chat.MarkdownViewOptions{OnLink: func(url string) { fmt.Println("open", url) }})`,
		Demo: func(log func(string)) {
			src := ui.NewSignal(chatmsgMarkdown)
			stream := ui.NewSignal(false)
			inputSection("Parameters", func() {
				ui.Row().Children(func() {
					input.Button("Stream it again", func() {
						src.Set("")
						stream.Set(true)
						log("streaming started")
					}, input.ButtonOptions{Variant: func() input.ButtonVariant { return input.Secondary }})
				})
				input.TextArea(src, input.TextAreaOptions{Label: "Markdown source", MaxHeight: 160})
			})
			chatTick(func() bool { return stream.Get() && len(src.Get()) < len(chatmsgMarkdown) }, 40*time.Millisecond, func() {
				src.Set(chatmsgMarkdown[:min(len(chatmsgMarkdown), len(src.Peek())+6)])
				if len(src.Peek()) == len(chatmsgMarkdown) {
					stream.Set(false)
					log("streaming finished; finished blocks were never parsed again")
				}
			})
			inputSection("Live", func() {
				chat.MarkdownView(src, chat.MarkdownViewOptions{OnLink: func(url string) { log("link " + url) }})
			})
		}},
	{ID: "207", Name: "CodeBlock", ZhName: "代码块", Category: chatmsgCategory, Keys: "Tab 到换行、复制、折叠按钮；Space 或 Enter 触发。",
		Code: `chat.CodeBlock("func bow() {}", chat.CodeBlockOptions{Language: "go", LineNumbers: true})`,
		Demo: func(log func(string)) {
			lang := ui.NewSignal("go")
			numbers, wrap := ui.NewSignal(true), ui.NewSignal(false)
			samples := map[string]string{
				"go":     "// greet the court\nfunc greet(name string) int {\n\treturn len(\"Your Majesty, \" + name + \", the ball awaits you in the Hall of Mirrors\") + 42\n}",
				"python": "def bow(guest):\n    # deeply, always\n    return f\"{guest} bows\" * 3",
				"sql":    "SELECT name, seat FROM guests WHERE rank > 2 ORDER BY seat LIMIT 10; -- the envoys",
			}
			inputSection("Parameters", func() {
				langs := []input.RadioItem[string]{{Value: "go", Label: "Go"}, {Value: "python", Label: "Python"}, {Value: "sql", Label: "SQL"}}
				input.RadioGroup(lang, langs, input.RadioGroupOptions{Horizontal: true, Label: "Language"}).
					OnChange(func() { log("language " + lang.Peek()) })
				inputFlags(log, map[string]*ui.Signal[bool]{"LineNumbers": numbers, "Wrap at first": wrap}, "LineNumbers", "Wrap at first")
			})
			inputSection("Live", func() {
				type look struct {
					lang          string
					numbers, wrap bool
				}
				ui.DynamicOn(func() look { return look{lang.Get(), numbers.Get(), wrap.Get()} }, func(l look) {
					chat.CodeBlock(samples[l.lang], chat.CodeBlockOptions{Language: l.lang, LineNumbers: l.numbers, Wrap: l.wrap,
						OnCopy: func() { log("code copied") }})
				})
			})
			inputSection("States", func() {
				chat.CodeBlock(samples["go"], chat.CodeBlockOptions{Language: "go", Collapsed: true})
			})
		}},
	{ID: "208", Name: "TableBlock", ZhName: "表格块", Category: chatmsgCategory, Keys: "Tab 到复制按钮，Enter 或 Space 复制为 TSV。",
		Code: `chat.TableBlock([]string{"Guest", "Seat"}, [][]string{{"Marie", "1"}}, chat.TableBlockOptions{
	OnCopy: func() { fmt.Println("copied as TSV") },
})`,
		Demo: func(log func(string)) {
			wide := ui.NewSignal(false)
			inputSection("Parameters", func() {
				inputFlags(log, map[string]*ui.Signal[bool]{"Wide table": wide}, "Wide table")
			})
			inputSection("Live", func() {
				ui.Column().Style(s.MaxWidth(520)).Children(func() {
					ui.DynamicOn(wide.Get, func(on bool) {
						header := []string{"Guest", "Title", "Seat"}
						rows := [][]string{{"Marie", "Queen of France", "1"}, {"Axel", "Count of Fersen", "14"}}
						if on {
							header = append(header, "Arrival", "Carriage", "Retinue", "Notes")
							for i := range rows {
								rows[i] = append(rows[i], "21:00", "Gilded coach", "Twelve", "Seated near the orchestra, away from the draughts")
							}
						}
						chat.TableBlock(header, rows, chat.TableBlockOptions{Align: []s.Alignment{s.Start, s.Start, s.End},
							OnCopy: func() { log("table copied as TSV") }})
					})
				})
			})
		}},
	{ID: "209", Name: "ImageGrid", ZhName: "图片网格", Category: chatmsgCategory, Keys: "Tab 聚焦图片，Enter 打开查看器；查看器内 Left/Right 切换，Escape 关闭。",
		Code: `chat.ImageGrid([]chat.GridImage{{ID: "portrait", Source: pic, Alt: "Portrait"}}, chat.ImageGridOptions{
	OnRetry: func(id string) { fmt.Println("reload", id) },
})`,
		Demo: func(log func(string)) {
			n := ui.NewSignal(5.0)
			loading, fail := ui.NewSignal(false), ui.NewSignal(false)
			pictures := make([]ui.ImageSource, len(chatmsgColors))
			for i, col := range chatmsgColors {
				pictures[i] = chatmsgPicture(col)
			}
			inputSection("Parameters", func() {
				root, _ := input.NumberInput(n, input.NumberInputOptions{Min: 1, Max: 9, Label: "Images", StepperOnly: true})
				root.OnChange(func() { log(fmt.Sprintf("%v images", n.Peek())) })
				inputFlags(log, map[string]*ui.Signal[bool]{"Last loading": loading, "Second failed": fail}, "Last loading", "Second failed")
			})
			inputSection("Live", func() {
				chat.ImageGrid(func() []chat.GridImage {
					imgs := make([]chat.GridImage, int(n.Get()))
					for i := range imgs {
						imgs[i] = chat.GridImage{ID: strconv.Itoa(i), Source: pictures[i], Alt: fmt.Sprintf("Portrait %d", i+1)}
					}
					if loading.Get() {
						imgs[len(imgs)-1] = chat.GridImage{ID: strconv.Itoa(len(imgs) - 1), Alt: "Loading portrait", Loading: true}
					}
					if fail.Get() && len(imgs) > 1 {
						imgs[1] = chat.GridImage{ID: "1", Alt: "Lost portrait", Err: errors.New("404")}
					}
					return imgs
				}, chat.ImageGridOptions{OnRetry: func(id string) {
					fail.Set(false)
					log("retry image " + id)
				}})
			})
		}},
	{ID: "210", Name: "FileMessage", ZhName: "文件消息", Category: chatmsgCategory, Keys: "Tab 到文件与下载按钮，Enter 或 Space 触发。",
		Code: `chat.FileMessage(chat.FileMessageOptions{Name: "treaty.pdf", Size: 2621440,
	OnDownload: func() { fmt.Println("save treaty.pdf") }})`,
		Demo: func(log func(string)) {
			disabled := ui.NewSignal(false)
			inputSection("Parameters", func() {
				inputFlags(log, map[string]*ui.Signal[bool]{"Disabled": disabled}, "Disabled")
			})
			inputSection("Live", func() {
				ui.Column().Style(s.Gap(8)).Disabled(disabled).Children(func() {
					for _, f := range []chat.FileMessageOptions{{Name: "treaty.pdf", Size: 2621440}, {Name: "portrait.png", Size: 812000},
						{Name: "ledger.zip", Size: 73400320}, {Name: "decree.go", Size: 1840}, {Name: "notes", Size: 12}} {
						f.OnOpen = func() { log("open " + f.Name) }
						f.OnDownload = func() { log("download " + f.Name) }
						chat.FileMessage(f)
					}
				})
			})
		}},
}

// chatmsgWave is a fixed waveform for the voice demo.
var chatmsgWave = func() []float32 {
	w := make([]float32, 48)
	for i := range w {
		w[i] = float32(0.25 + 0.7*float64((i*37)%11)/10)
		if w[i] > 1 {
			w[i] = 1
		}
	}
	return w
}()

// chatmsgSnippet trims s to n runes for logs.
func chatmsgSnippet(text string, n int) string {
	r := []rune(strings.TrimSpace(text))
	if len(r) > n {
		return string(r[:n]) + "…"
	}
	return string(r)
}
