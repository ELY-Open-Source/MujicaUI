package main

import (
	"errors"
	"fmt"
	"path/filepath"
	"strings"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/chat"
	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/input"
)

// chatTick runs step every d for as long as on holds; a change of on restarts the wait.
func chatTick(on func() bool, d time.Duration, step func()) {
	c := ui.Current()
	cancel := func() {}
	var arm func()
	arm = func() {
		cancel = c.After(d, func() {
			step()
			if on() {
				cancel()
				arm()
			}
		})
	}
	ui.Watch(on, func(v, _ bool) {
		cancel()
		if v {
			arm()
		}
	})
	ui.OnCleanup(func() { cancel() })
}

func chatinputDemoPromptComposer(log func(string)) {
	text := ui.NewSignal("")
	disabled, cmd, composing := ui.NewSignal(false), ui.NewSignal(false), ui.NewSignal(false)
	attached, web, streaming := ui.NewSignal(true), ui.NewSignal(false), ui.NewSignal(false)
	choiceDemo(func() {
		choiceFlag(disabled, "Disabled", log)
		choiceFlag(cmd, "Cmd+Enter sends", log)
		choiceFlag(composing, "Composition guard", log)
		choiceFlag(attached, "Attachment", log)
	}, func() {
		ui.Column().Style(s.Width(520)).Children(func() {
			ui.DynamicOn(cmd.Get, func(cmdEnter bool) {
				root, _ := chat.PromptComposer(text, func() {
					text.Set("")
					streaming.Set(true)
					log("submit")
				}, chat.PromptComposerOptions{Label: "Prompt", Placeholder: "Ask the herald", CmdEnterSends: cmdEnter, Composing: composing.Get,
					Attachments: func() {
						ui.Show(attached, func() {
							chat.AttachmentChip(func() chat.Attachment { return chat.Attachment{Name: "guests.csv", Size: 4096} },
								chat.AttachmentChipOptions{OnRemove: func() {
									attached.Set(false)
									log("remove attachment")
								}})
						})
					},
					Tools: func() {
						chat.ToolToggleMenu([]chat.ToolItem{{ID: "web", Label: "Web search", On: web}}, chat.ToolToggleMenuOptions{}).
							OnChange(func() { log("toggle web search") })
					},
					Actions: func() {
						chat.SendButton(func() {
							streaming.Set(true)
							text.Set("")
							log("send")
						}, chat.SendButtonOptions{Streaming: streaming.Get, Shortcut: "Enter",
							Disabled: func() bool { return strings.TrimSpace(text.Get()) == "" || composing.Get() },
							OnStop: func() {
								streaming.Set(false)
								log("stop")
							}})
					},
				})
				root.Disabled(disabled).OnChange(func() { log(fmt.Sprintf("edit %d characters", len(text.Peek()))) })
			})
		})
	})
}

func chatinputDemoAttachmentChip(log func(string)) {
	upload, fail := ui.NewSignal(true), ui.NewSignal(false)
	disabled, removed := ui.NewSignal(false), ui.NewSignal(false)
	progress := ui.NewSignal(0.4)
	choiceDemo(func() {
		choiceFlag(upload, "Uploading", log)
		choiceFlag(fail, "Failed", log)
		choiceFlag(disabled, "Disabled", log)
		input.Slider(progress, input.SliderOptions{Min: 0, Max: 1, Step: 0.1, Label: "Upload progress"}).
			OnChange(func() { log(fmt.Sprint("progress ", progress.Peek())) })
		input.Button("Restore attachment", func() {
			removed.Set(false)
			log("restore")
		}, input.ButtonOptions{})
	}, func() {
		ui.Column().Disabled(disabled).Children(func() {
			ui.Show(removed, func() { ui.Text("Attachment removed") }, func() {
				chat.AttachmentChip(func() chat.Attachment {
					a := chat.Attachment{Name: "guests.csv", Size: 4096, Uploading: upload.Get(), Progress: progress.Get()}
					if fail.Get() {
						a.Err = errors.New("upload rejected")
					}
					return a
				}, chat.AttachmentChipOptions{
					OnRemove: func() {
						removed.Set(true)
						log("remove")
					},
					OnRetry: func() {
						fail.Set(false)
						upload.Set(true)
						progress.Set(0)
						log("retry")
					},
				})
			})
		})
	})
}

func chatinputPictures() []chat.PastedImage {
	var out []chat.PastedImage
	for i, col := range []string{"#7D2034", "#355E80"} {
		svg := fmt.Sprintf(`<svg xmlns="http://www.w3.org/2000/svg" width="72" height="72"><rect width="72" height="72" fill="%s"/><circle cx="36" cy="36" r="18" fill="#F2EBDD"/></svg>`, col)
		out = append(out, chat.PastedImage{ID: fmt.Sprint(i), Name: fmt.Sprintf("Picture %d", i+1), Source: ui.MustParseSVG([]byte(svg))})
	}
	return out
}

func chatinputDemoPasteImagePreview(log func(string)) {
	images := ui.NewSignalFunc(chatinputPictures(), nil)
	disabled := ui.NewSignal(false)
	choiceDemo(func() {
		choiceFlag(disabled, "Disabled", log)
		input.Button("Restore images", func() {
			images.Set(chatinputPictures())
			log("restore images")
		}, input.ButtonOptions{})
	}, func() {
		ui.Column().Style(s.Padding(12)).Disabled(disabled).Children(func() {
			chat.PasteImagePreview(images, func(id string) {
				var left []chat.PastedImage
				for _, im := range images.Peek() {
					if im.ID != id {
						left = append(left, im)
					}
				}
				images.Set(left)
				log("remove image " + id)
			})
		})
		ui.Text("Decoded images arrive from the caller's paste or drop handler.")
	})
}

func chatinputDemoDragDropOverlay(log func(string)) {
	imagesOnly, disabled := ui.NewSignal(true), ui.NewSignal(false)
	accepted, rejected := ui.NewSignal(0), ui.NewSignal(0)
	choiceDemo(func() {
		choiceFlag(imagesOnly, "PNG only", log)
		choiceFlag(disabled, "Disabled", log)
	}, func() {
		ui.Column().Style(s.Size(520, 180)).Disabled(disabled).Children(func() {
			accept := func(p string) bool { return !imagesOnly.Peek() || strings.EqualFold(filepath.Ext(p), ".png") }
			chat.DragDropOverlay(func(ok, no []string) {
				if n := len(ok); n > 0 {
					accepted.Set(accepted.Peek() + n)
					log(fmt.Sprintf("accept %d files", n))
				}
				if n := len(no); n > 0 {
					rejected.Set(rejected.Peek() + n)
					log(fmt.Sprintf("reject %d files", n))
				}
			}, chat.DragDropOverlayOptions{Accept: accept}, func() {
				ui.Box().Style(s.Size(s.Fill, s.Fill), s.BorderWidth(1), s.BorderColor(core.Tokens().ControlBorder), s.Align(s.Center), s.Justify(s.Center)).
					Children(func() { ui.Text("Drop files here") })
			}).Style(s.Size(s.Fill, s.Fill))
		})
		ui.Text(func() string { return fmt.Sprintf("Accepted %d · Rejected %d", accepted.Get(), rejected.Get()) })
	})
}

func chatinputDemoVoiceInputButton(log func(string)) {
	recording, denied, disabled := ui.NewSignal(false), ui.NewSignal(false), ui.NewSignal(false)
	started := ui.NewSignal(time.Time{})
	choiceDemo(func() {
		choiceFlag(disabled, "Disabled", log)
		input.Button("Permission failure", func() {
			recording.Set(false)
			denied.Set(true)
			log("permission denied")
		}, input.ButtonOptions{})
	}, func() {
		c := ui.Current()
		chat.VoiceInputButton(func() {
			started.Set(c.Now())
			recording.Set(!recording.Peek())
			denied.Set(false)
			log(fmt.Sprintf("recording %v", recording.Peek()))
		}, chat.VoiceInputOptions{Recording: recording.Get, Started: started.Get, Denied: denied.Get}).Disabled(disabled)
		ui.Text("The caller records audio; this demo changes recording state.")
	})
}

func chatinputDemoVoiceWaveform(log func(string)) {
	silent := ui.NewSignal(false)
	level := ui.NewSignal(0.6)
	choiceDemo(func() {
		choiceFlag(silent, "Silent", log)
		input.Slider(level, input.SliderOptions{Min: 0, Max: 1, Step: 0.1, Label: "Input level"}).
			OnChange(func() { log(fmt.Sprint("level ", level.Peek())) })
	}, func() {
		chat.VoiceWaveform(func() []float32 {
			levels := make([]float32, 40)
			for i := range levels {
				if !silent.Get() {
					levels[i] = float32(level.Get()) * float32(i%7+1) / 7
				}
			}
			return levels
		}, chat.VoiceWaveformOptions{})
	})
}
