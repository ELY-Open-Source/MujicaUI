# 274 ArtifactPanel 产物面板

## 用途

展示 Agent 生成的产物：代码高亮显示，文档与网页由调用方的预览插槽渲染，可在预览与源码间切换，提供复制与导出。

## 最小示例

```go
art := agent.Artifact{Title: "seating.go", Language: "go", Content: "package court\n"}
view := func() {
	agent.ArtifactPanel(func() agent.Artifact { return art }, agent.ArtifactPanelOptions{
		OnExport: func() { fmt.Println("save the file") },
	})
}
ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)
```

## 参数

以下为源码中的签名与选项结构体；函数类型的选项为 nil 时取零值。

```go
func ArtifactPanel(art func() Artifact, opts ArtifactPanelOptions) ui.Element

type ArtifactPanelOptions struct {
	// Preview renders documents and web pages; the caller supplies it.
	Preview func()
	// Height of the body; 320 DIPs when zero.
	Height float32
	// OnCopy hears that the content went to the clipboard.
	OnCopy func()
	// OnExport asks the caller to export the artifact.
	OnExport func()
}
```

| 字段 | 类型 | 默认值 | 含义 |
| --- | --- | --- | --- |
| `Preview` | `func()` | `nil` | 预览插槽；文档与网页必填。 |
| `Height` | `float32` | 320 | 内容区高度。 |

禁用整个组件：对返回的元素调用 `.Disabled(v)`。

## 状态

- `Artifact` 字段：`Title`、`Kind`（`ArtifactCode`、`ArtifactDocument`、`ArtifactWeb`）、`Language`、`Content`。
- 预览与源码切换用选中底色加勾号标出当前项。
- 复制后两秒内按钮显示“已复制”。

## 事件

交互动作由选项中的回调处理：`OnCopy`、`OnExport`。

- `Copied`：内容已写入剪贴板。
- `Exported`：请求调用方导出。

## 键盘操作

- Tab 到切换组，← → 移动，Enter / Space 选择；Tab 到复制、导出。

## 限制

- 不内置网页渲染，网页预览须由调用方提供（无 WebView）。
