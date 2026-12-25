# FileExplorer

## 用途

组合文件夹树、文件列表、导航历史与多选。

## 最小示例

```go
current, selection := ui.NewSignal(""), ui.NewSet[string]()
opts := files.FileExplorerOptions{
	Roots:   []string{"/court"},
	Folders: func(string) []string { return nil },
	Entries: func(string) []files.FileEntry {
		return []files.FileEntry{{Path: "/court/seal.go", Name: "seal.go", Size: 1024}}
	},
}
view := func() {
	core.Use(nil, func() {
		files.FileExplorer(current, selection, opts).Style(s.Height(240))
	})
}
ui.Render(view, 600, 300, 1)
```

## 参数

以下为源码中的签名与选项结构体；函数类型的选项为 nil 时取零值。

```go
func FileExplorer(current *ui.Signal[string], selection *ui.Set[string], opts FileExplorerOptions) ui.Element

type FileExplorerOptions struct {
	// Roots are the top folders of the tree.
	Roots []string
	// Folders returns subfolders; required, nil means a leaf. It follows the signals it reads.
	Folders func(dir string) []string
	// Entries returns a folder's files and folders; required. It follows the signals it reads.
	Entries func(dir string) []FileEntry
	// OnOpen gets a file the user opened.
	OnOpen func(e FileEntry)
}
```

Roots、Folders、Entries 必填；Disabled 默认 false；Revision 用于原地更新条目。

禁用整个组件：对返回的元素调用 `.Disabled(v)`。

## 状态

默认、焦点、禁用；空数据按组件内容展示。

## 事件

用户的编辑由返回元素的 `.OnChange` 报告，程序直接设置 signal 不触发。

交互动作由选项中的回调处理：`OnOpen`。

## 键盘操作

Tab 切换；方向键选择；Enter 打开；macOS Command+[ / ] / ↑，其他平台 Alt+← / → / ↑。

## 限制

文件及目录由调用方提供，读取与打开由调用方执行。条目 Path 必须唯一且非空；切片地址、长度或 Revision 变化时重建索引并清理已删除的选择。
