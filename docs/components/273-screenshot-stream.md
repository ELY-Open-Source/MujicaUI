# 273 ScreenshotStream Agent 画面流

## 用途

查看 Agent 的画面帧序列：默认跟随最新帧，可暂停并逐帧前后查看。帧由调用方提供。

## 最小示例

```go
st := ui.NewSignal(agent.ScreenshotStreamState{})
frames := ui.NewSignalFunc([]agent.ScreenshotFrame(nil), nil) // appended as the agent captures them
view := func() {
	agent.ScreenshotStream(st, frames, agent.ScreenshotStreamOptions{})
}
ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)
```

## 参数

以下为源码中的签名与选项结构体；函数类型的选项为 nil 时取零值。

```go
func ScreenshotStream[V ui.ListValue[ScreenshotFrame]](st *ui.Signal[ScreenshotStreamState], frames V, opts ScreenshotStreamOptions) ui.Element

type ScreenshotStreamOptions struct {
	// Height of the viewport; 280 DIPs when zero.
	Height float32
}
```

| 字段 | 类型 | 默认值 | 含义 |
| --- | --- | --- | --- |
| `Height` | `float32` | 280 | 画面区高度。 |

禁用整个组件：对返回的元素调用 `.Disabled(v)`。

## 状态

- `ScreenshotFrame` 字段：`Image`（`ui.ImageSource`）、`Caption`、`At`。
- `ScreenshotStreamState` 字段：`Index`、`Paused`；未暂停时 `Index` 总是最后一帧。
- 逐帧操作会自动暂停；“回到实时”恢复跟随。
- 没有帧时显示“等待画面”。

## 事件

用户的编辑由返回元素的 `.OnChange` 报告，程序直接设置 signal 不触发。

## 键盘操作

- Tab 到画面区：← → 逐帧，Space 暂停或恢复；上一帧、下一帧按钮同样可用。

## 限制

- 不解码视频，帧图像由调用方提供。
