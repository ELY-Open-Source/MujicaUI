# 374 LabelManager · 标签管理

## 用途

标签管理用于项目管理界面。

## 最小示例

```go
labels := ui.NewSignalFunc([]project.TaskLabel{{ID: "ui", Name: "UI", Color: datetime.EventInfo}}, nil)
selected := ui.NewSignalFunc([]string{}, nil)
view := func() {
	core.Use(nil, func() {
		project.LabelManager(labels, selected, project.LabelManagerOptions{}).OnChange(func() {
			log.Println("labels changed", len(labels.Peek()), selected.Peek())
		})
	})
}
ui.Render(view, 1000, 700, 1)
```

## 参数

以下为源码中的签名与选项结构体；函数类型的选项为 nil 时取零值。

```go
func LabelManager(labels *ui.Signal[[]TaskLabel], selected *ui.Signal[[]string], opts LabelManagerOptions) ui.Element

type LabelManagerOptions struct {
	Label string
}
```

禁用整个组件：对返回的元素调用 `.Disabled(v)`。

## 状态

业务状态由调用方持有；主题、密度与文本缩放遵循窗口设置。交互控件提供焦点、悬停和禁用状态；展示组件保留语义名称。

## 事件

用户的编辑由返回元素的 `.OnChange` 报告，程序直接设置 signal 不触发。

删除同步移除已选 ID。

## 键盘操作

Tab 移动；Space 勾选；新增输入 Enter 创建；编辑颜色按钮打开编辑；Enter 保存名称；Escape 结束编辑。

## 限制

名称去除首尾空白并按大小写折叠检测重复；颜色选中立即提交。列表虚拟化，最多显示八行高度。
