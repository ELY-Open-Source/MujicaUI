# 356 ScreenRecorderControls 录屏控制

## 用途

开始、暂停、继续、停止录制并显示计时；录制本身由调用方实现。

## 最小示例

```go
st := ui.NewSignal(media.RecorderState{})
status := func(s media.RecorderStatus) { v := st.Peek(); v.Status = s; st.Set(v) }
view := func() {
	media.ScreenRecorderControls(st.Get, media.ScreenRecorderControlsOptions{
		OnStart:  func() { status(media.RecorderRecording) },
		OnPause:  func() { status(media.RecorderPaused) },
		OnResume: func() { status(media.RecorderRecording) },
		OnStop:   func() { st.Set(media.RecorderState{}) },
	})
}
ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)
```

## 参数

以下为源码中的签名与选项结构体；函数类型的选项为 nil 时取零值。

```go
func ScreenRecorderControls(state func() RecorderState, opts ScreenRecorderControlsOptions) ui.Element

type ScreenRecorderControlsOptions struct {
	OnStart, OnPause, OnResume, OnStop func()
}
```

`RecorderState`：`Status`（`RecorderIdle`、`RecorderRecording`、`RecorderPaused`）、`Elapsed`。

| 字段 | 类型 | 默认值 | 含义 |
| --- | --- | --- | --- |
| `OnStart / OnPause / OnResume / OnStop` | `func()` | 必填 | 缺少任一回调时 panic。 |

禁用整个组件：对返回的元素调用 `.Disabled(v)`。

## 状态

就绪、录制中（红点）、已暂停；状态同时用文字表示，不只靠圆点颜色。录制中的圆点不闪烁。

## 事件

交互动作由选项中的回调处理：`OnStart`、`OnPause`、`OnResume`、`OnStop`。

全部通过回调报告。

## 键盘操作

| 按键 | 作用 |
| --- | --- |
| Tab | 在按钮间移动 |
| Enter / Space | 按下 |

## 限制

- 计时由调用方更新 `Elapsed`。
