# 376 IssueIdBadge · 任务编号

## 用途

任务编号用于项目管理界面。

## 最小示例

```go
id := "ENG-123"
view := func() {
	core.Use(nil, func() {
		project.IssueIdBadge(id, project.IssueIdBadgeOptions{
			Copyable: true,
			OnCopy:   func() { log.Println("copied", id) },
		})
	})
}
ui.Render(view, 1000, 700, 1)
```

## 参数

以下为源码中的签名与选项结构体；函数类型的选项为 nil 时取零值。

```go
func IssueIdBadge(id string, opts IssueIdBadgeOptions) ui.Element

type IssueIdBadgeOptions struct {
	// Copyable makes a click or Enter copy the key.
	Copyable bool
	// OnCopy runs after the key is copied.
	OnCopy func()
}
```

禁用整个组件：对返回的元素调用 `.Disabled(v)`。

## 状态

业务状态由调用方持有；主题、密度与文本缩放遵循窗口设置。交互控件提供焦点、悬停和禁用状态；展示组件保留语义名称。

## 事件

交互动作由选项中的回调处理：`OnCopy`。

## 键盘操作

Copyable 开启时 Tab 聚焦，Enter/Space 复制。

## 限制

编号匹配大写项目名、连字符、正整数，例如 ENG-123。复制提示保持 1500 ms。
