# 379 TimeTracker · 工时计时

## 用途

工时计时用于项目管理界面。

## 最小示例

```go
state := ui.NewSignalFunc(project.TimeTrackerState{}, nil)
view := func() {
	core.Use(nil, func() {
		c := ui.Current()
		project.TimeTracker(state, project.TimeTrackerOptions{}).OnChange(func() {
			log.Println("tracked", state.Peek().Total(c.Now()))
		})
	})
}
ui.Render(view, 1000, 700, 1)
```

## 参数

以下为源码中的签名与选项结构体；函数类型的选项为 nil 时取零值。

```go
func TimeTracker(state *ui.Signal[TimeTrackerState], opts TimeTrackerOptions) ui.Element

type TimeTrackerOptions struct {
	// Now follows and fixes the clock; nil or zero uses the window's clock.
	Now   func() time.Time
	Label string
}
```

禁用整个组件：对返回的元素调用 `.Disabled(v)`。

## 状态

业务状态由调用方持有；主题、密度与文本缩放遵循窗口设置。交互控件提供焦点、悬停和禁用状态；展示组件保留语义名称。

## 事件

用户的编辑由返回元素的 `.OnChange` 报告，程序直接设置 signal 不触发。

## 键盘操作

Tab 移动；Enter/Space 开始停止；停止后打开修正，编辑时长，Apply 提交。

## 限制

只有最后一项可处于运行态；时段按顺序且互不重叠；累计时长非负。隐藏时保留计时状态。
