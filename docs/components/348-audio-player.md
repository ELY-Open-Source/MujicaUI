# 348 AudioPlayer 音频播放器

## 用途

音频播放外壳：播放、暂停、进度与时长，播放本身由调用方驱动。

## 最小示例

```go
st := ui.NewSignal(media.AudioState{Title: "Overture", Duration: 3 * time.Minute})
set := func(change func(*media.AudioState)) { v := st.Peek(); change(&v); st.Set(v) }
view := func() {
	media.AudioPlayer(st.Get, media.AudioPlayerOptions{
		OnPlay:  func() { set(func(v *media.AudioState) { v.Playing = true }) },
		OnPause: func() { set(func(v *media.AudioState) { v.Playing = false }) },
		OnSeek:  func(d time.Duration) { set(func(v *media.AudioState) { v.Position = d }) },
	})
}
ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)
```

## 参数

以下为源码中的签名与选项结构体；函数类型的选项为 nil 时取零值。

```go
func AudioPlayer(state func() AudioState, opts AudioPlayerOptions) ui.Element

type AudioPlayerOptions struct {
	OnPlay, OnPause func()
	OnSeek          func(time.Duration)
}
```

`AudioState`：`Title`、`Position`、`Duration`、`Playing`。

| 字段 | 类型 | 默认值 | 含义 |
| --- | --- | --- | --- |
| `OnPlay / OnPause / OnSeek` | `func` | 必填 | 缺少任一回调时 panic。 |

禁用整个组件：对返回的元素调用 `.Disabled(v)`。

## 状态

播放中显示暂停按钮，暂停时显示播放按钮；`Duration` 为 0 时不显示进度条。

## 事件

交互动作由选项中的回调处理：`OnPlay`、`OnPause`、`OnSeek`。

## 键盘操作

| 按键 | 作用 |
| --- | --- |
| Tab | 播放按钮、进度条 |
| Space | 组件内任意位置播放或暂停（按钮聚焦时由按钮处理） |
| ← / → | 进度条聚焦时跳转 5 秒 |

## 限制

- 组件不播放声音。
