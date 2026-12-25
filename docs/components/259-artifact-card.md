# 259 ArtifactCard · 产物卡片

## 用途

消息中的产物卡片（代码、文档、网页），点击打开产物面板。

## 最小示例

```go
view := func() {
	chat.ArtifactCard(func() { log.Println("open artifact panel") },
		chat.ArtifactCardOptions{Title: "seating.go", Detail: func() string { return "Go · 120 lines" }})
}
ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)
```

## 参数

以下为源码中的签名与选项结构体；函数类型的选项为 nil 时取零值。

```go
func ArtifactCard(onOpen func(), opts ArtifactCardOptions) ui.Element

type ArtifactCardOptions struct {
	Kind  agent.ArtifactKind
	Title string
	// Detail is a short fact, such as "Go, 120 lines".
	Detail func() string
	// Streaming shows the artifact is still being written.
	Streaming func() bool
}
```

| 字段 | 类型 | 默认值 | 含义 |
| --- | --- | --- | --- |
| `Kind` | `agent.ArtifactKind` | `ArtifactCode` | `ArtifactCode`、`ArtifactDocument`、`ArtifactWeb`；越界 panic。 |
| `Title` | `string` | 必填 | 产物标题。 |
| `Detail` | `func() string` | "" | 简短说明，如“Go · 120 行”。 |
| `Streaming` | `func() bool` | false | 仍在生成，显示旋转标记。 |

禁用整个组件：对返回的元素调用 `.Disabled(v)`。

## 状态

默认、悬停、聚焦、生成中、禁用。种类同时用图标与文字表示。

## 事件

无。

## 键盘操作

- Tab 聚焦；Enter/Space 打开。

## 限制

- 卡片不渲染产物内容，面板由调用方实现。
