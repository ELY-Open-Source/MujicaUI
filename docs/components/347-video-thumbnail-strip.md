# 347 VideoThumbnailStrip 缩略帧条

## 用途

横向缩略帧条：标出当前帧，点击或按键跳转。

## 最小示例

```go
frames := []media.StripFrame{{ID: "a", At: 0}, {ID: "b", At: 10 * time.Second}, {ID: "c", At: 20 * time.Second}}
current := ui.NewSignal(0)
view := func() {
	media.VideoThumbnailStrip(current, frames, media.VideoThumbnailStripOptions{}).OnChange(func() {
		_ = frames[current.Peek()].At // seek the player there
	})
}
ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)
```

## 参数

以下为源码中的签名与选项结构体；函数类型的选项为 nil 时取零值。

```go
func VideoThumbnailStrip[V ui.ListValue[StripFrame]](current *ui.Signal[int], frames V, opts VideoThumbnailStripOptions) ui.Element

type VideoThumbnailStripOptions struct {
	// FrameWidth is each cell's width; zero means 96.
	FrameWidth float32
}
```

`StripFrame` 有 `Image`（可为 nil）和 `At`。

| 字段 | 类型 | 默认值 | 含义 |
| --- | --- | --- | --- |
| `FrameWidth` | `float32` | 0（即 96） | 每格宽度，高度按 16:9。 |

禁用整个组件：对返回的元素调用 `.Disabled(v)`。

## 状态

- 只构建放得下的那几格，窗口跟随当前帧移动；10 万帧也只建十几个元素。
- 当前帧：强调边框加菱形；每格左下角显示时间。

## 事件

用户的编辑由返回元素的 `.OnChange` 报告，程序直接设置 signal 不触发。

## 键盘操作

| 按键 | 作用 |
| --- | --- |
| Tab | 聚焦帧条 |
| ← / → | 上一帧 / 下一帧 |
| Home / End | 第一帧 / 最后一帧 |

## 限制

- 不提供横向滚动条，用两侧按钮或键盘移动。
