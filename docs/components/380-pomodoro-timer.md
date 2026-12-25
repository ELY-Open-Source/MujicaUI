# 380 PomodoroTimer · 番茄钟

## 用途

番茄钟用于项目管理界面。

## 最小示例

```go
state := ui.NewSignalFunc(project.PomodoroState{}, nil)
view := func() {
	core.Use(nil, func() {
		timer := project.PomodoroTimer(state, project.PomodoroTimerOptions{
			Focus:    25 * time.Minute,
			OnFinish: func(phase project.PomodoroPhase) { log.Println("finished", phase) },
		})
		timer.OnChange(func() { log.Println("timer", state.Peek().Phase(), state.Peek().Running()) })
	})
}
ui.Render(view, 1000, 700, 1)
```

## 参数

以下为源码中的签名与选项结构体；函数类型的选项为 nil 时取零值。

```go
func PomodoroTimer(state *ui.Signal[PomodoroState], opts PomodoroTimerOptions) ui.Element

type PomodoroTimerOptions struct {
	// Focus/Break/LongBreak default to 25/5/15 minutes.
	Focus, Break, LongBreak time.Duration
	// LongEvery counts sessions per long break; zero means four.
	LongEvery int
	// Now follows and fixes the clock; nil or zero uses the window's clock.
	Now   func() time.Time
	Label string
	// OnFinish runs as a phase runs out.
	OnFinish func(phase PomodoroPhase)
}
```

禁用整个组件：对返回的元素调用 `.Disabled(v)`。

## 状态

业务状态由调用方持有；主题、密度与文本缩放遵循窗口设置。交互控件提供焦点、悬停和禁用状态；展示组件保留语义名称。

## 事件

用户的编辑由返回元素的 `.OnChange` 报告，程序直接设置 signal 不触发。

交互动作由选项中的回调处理：`OnFinish`。

## 键盘操作

Tab 移动；Enter/Space 开始、暂停、跳过与重置。

## 限制

时长为整秒；自然完成后等待用户启动下一阶段。隐藏组件停止请求帧，恢复显示时读取经过时间。
