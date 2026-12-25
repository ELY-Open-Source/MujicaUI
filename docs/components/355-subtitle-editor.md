# 355 SubtitleEditor 字幕编辑器

## 用途

逐条编辑字幕的开始、结束时间和文本，校验时间先后与重叠。

## 最小示例

```go
cues := ui.NewSignalFunc([]media.SubtitleCue{{ID: "1", Start: 0, End: 2 * time.Second, Text: "The curtain rises."}}, nil)
view := func() {
	media.SubtitleEditor(cues, media.SubtitleEditorOptions{}).OnChange(func() {
		if len(media.CheckSubtitles(cues.Peek())) > 0 {
			_ = cues // block saving until the issues are fixed
		}
	})
}
ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)
```

## 参数

以下为源码中的签名与选项结构体；函数类型的选项为 nil 时取零值。

```go
func SubtitleEditor(cues *ui.Signal[[]SubtitleCue], opts SubtitleEditorOptions) ui.Element

type SubtitleEditorOptions struct {
	// Height is the visible list's height; zero means 360.
	Height float32
}
```

`func CheckSubtitles(cues []SubtitleCue) []SubtitleIssue` 返回结束早于开始（`SubtitleEndBeforeStart`）和与上一条重叠（`SubtitleOverlap`）的条目，供调用方阻止保存。时间格式为 `m:ss.mmm` 或 `h:mm:ss.mmm`。

| 字段 | 类型 | 默认值 | 含义 |
| --- | --- | --- | --- |
| `Height` | `float32` | 0（即 360） | 列表高度。 |

禁用整个组件：对返回的元素调用 `.Disabled(v)`。

## 状态

- 无法解析的时间保留在输入框中，并显示格式提示；有效后才写回。
- 时间问题在该行下方用错误色说明，并报告给辅助技术。
- 只构建可见行，10 万条也保持流畅。

## 事件

用户的编辑由返回元素的 `.OnChange` 报告，程序直接设置 signal 不触发。

## 键盘操作

| 按键 | 作用 |
| --- | --- |
| Tab | 在一行的开始、结束、文本、删除之间移动 |
| Enter | 提交输入 |

## 限制

- 虚拟化只构建可见行，Tab 不会跳到未显示的行；请先滚动。
- 组件不排序字幕；顺序由调用方决定。
