# ArchiveViewer

## 用途

展示调用方条目树、大小和压缩率。

## 最小示例

```go
entries := []files.ArchiveEntry{{Path: "court/seal.go", Size: 4000, Packed: 1000}}
selected := ui.NewSignal("")
view := func() {
	core.Use(nil, func() {
		files.ArchiveViewer(selected, entries, files.ArchiveViewerOptions{}).Style(s.Height(240))
	})
}
ui.Render(view, 600, 300, 1)
```

## 参数

以下为源码中的签名与选项结构体；函数类型的选项为 nil 时取零值。

```go
func ArchiveViewer[V ui.ListValue[ArchiveEntry]](selected *ui.Signal[string], entries V, opts ArchiveViewerOptions) ui.Element

type ArchiveViewerOptions struct {
	// Open holds the folders that show their members; nil keeps them in the viewer.
	Open *ui.Set[string]
	// Status follows and shows the caller's listing in progress or failed.
	Status func() data.DataStatus
	Error  func() string
	// OnOpen gets the file the user opened.
	OnOpen func(e ArchiveEntry)
	// OnRetry runs on a click on a failed listing's retry.
	OnRetry func()
}
```

Path 唯一；Size、Packed 非负；Status、Error 为加载状态；Revision 原地更新时递增。

禁用整个组件：对返回的元素调用 `.Disabled(v)`。

## 状态

条目树、加载、失败、空列表。

## 事件

用户的编辑由返回元素的 `.OnChange` 报告，程序直接设置 signal 不触发。

交互动作由选项中的回调处理：`OnOpen`、`OnRetry`。

## 键盘操作

上下选择；左右展开折叠；Enter 打开；Tab 到列操作。

## 限制

压缩包解码由调用方完成；祖先目录自动补齐，文件与目录身份冲突会 panic。
