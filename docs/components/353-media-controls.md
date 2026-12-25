# 353 MediaControls 媒体控制

## 用途

上一首、播放/暂停、下一首、循环、随机，一组可用方向键切换焦点的按钮。

## 最小示例

```go
st := ui.NewSignal(media.MediaControlsState{})
set := func(change func(*media.MediaControlsState)) { v := st.Peek(); change(&v); st.Set(v) }
view := func() {
	media.MediaControls(st.Get, media.MediaControlsOptions{
		OnPrevious: func() {}, OnNext: func() {},
		OnPlay:    func() { set(func(v *media.MediaControlsState) { v.Playing = true }) },
		OnPause:   func() { set(func(v *media.MediaControlsState) { v.Playing = false }) },
		OnLoop:    func(m media.LoopMode) { set(func(v *media.MediaControlsState) { v.Loop = m }) },
		OnShuffle: func(on bool) { set(func(v *media.MediaControlsState) { v.Shuffle = on }) },
	})
}
ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)
```

## 参数

以下为源码中的签名与选项结构体；函数类型的选项为 nil 时取零值。

```go
func MediaControls(state func() MediaControlsState, opts MediaControlsOptions) ui.Element

type MediaControlsOptions struct {
	OnPrevious, OnPlay, OnPause, OnNext func()
	OnLoop                              func(LoopMode)
	OnShuffle                           func(bool)
}
```

`MediaControlsState`：`Playing`、`Loop`（`LoopOff`、`LoopAll`、`LoopOne`）、`Shuffle`、`NoPrevious`、`NoNext`。

| 字段 | 类型 | 默认值 | 含义 |
| --- | --- | --- | --- |
| `OnPrevious / OnPlay / OnPause / OnNext` | `func()` | 必填 | 按钮回调。 |
| `OnLoop` | `func(LoopMode)` | 必填 | 收到下一个循环模式：不循环 → 列表 → 单曲。 |
| `OnShuffle` | `func(bool)` | 必填 | 随机开关。 |

禁用整个组件：对返回的元素调用 `.Disabled(v)`。

## 状态

循环与随机开启时有选中底色和下划线，单曲循环换用带“1”的图标；循环按钮的名称说明当前模式。

## 事件

交互动作由选项中的回调处理：`OnPrevious`、`OnPlay`、`OnPause`、`OnNext`、`OnLoop`、`OnShuffle`。

全部通过回调报告。

## 键盘操作

| 按键 | 作用 |
| --- | --- |
| Tab | 进入按钮组 |
| ← / → | 在按钮间移动焦点 |
| Enter / Space | 按下 |

## 限制

- 无。
