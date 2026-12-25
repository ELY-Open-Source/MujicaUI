# 048 FilePicker

文件选择。

## 用途

调用 MyGo 的系统文件或文件夹选择对话框（`mygo.Dialog.Open`），支持单选、多选与扩展名筛选，只返回所选路径。

## 最小示例

```go
paths := ui.NewSignalFunc[[]string](nil, nil)
view := func() {
	input.FilePicker(paths, input.FilePickerOptions{
		Multiple: true,
		Filters:  []mygo.FileFilter{{Name: "Scores", Extensions: []string{"pdf", "mid"}}},
	})
}
```

## 参数

以下为源码中的签名与选项结构体；函数类型的选项为 nil 时取零值。

```go
func FilePicker(paths *ui.Signal[[]string], opts FilePickerOptions) ui.Element

type FilePickerOptions struct {
	// Directory picks folders instead of files.
	Directory bool
	Multiple  bool
	// Filters limit the files offered by extension, without the dot.
	Filters []mygo.FileFilter
	// Title is the system dialog's title.
	Title string
	// Label is the button text; empty uses the built-in "Choose file…" or "Choose folder…".
	Label string
	// Parent attaches the dialog to a window, as a sheet on macOS.
	Parent *mygo.Window
	// OnCancel runs when the user closes the dialog without picking, which is not an error.
	OnCancel func()
}
```

| 字段 | 类型 | 默认值 | 含义 |
| --- | --- | --- | --- |
| `Directory` | `bool` | false | 选择文件夹。 |
| `Multiple` | `bool` | false | 允许多选。 |
| `Filters` | `[]mygo.FileFilter` | nil | 扩展名筛选，扩展名不带点；带点时 panic。 |
| `Title` | `string` | "" | 对话框标题。 |
| `Label` | `string` | 内置“Choose file…/选择文件…” | 按钮文字。 |
| `Parent` | `*mygo.Window` | nil | 附着的窗口（macOS 显示为表单）。 |

禁用整个组件：对返回的元素调用 `.Disabled(v)`。

## 状态

默认、对话框打开中（按钮显示加载并阻止重复打开）、已选择（列出文件名与所在目录）、对话框失败（危险色说明）、禁用。

## 事件

用户的编辑由返回元素的 `.OnChange` 报告，程序直接设置 signal 不触发。

交互动作由选项中的回调处理：`OnCancel`。

## 键盘操作

Enter/Space 打开系统对话框；对话框内的键盘操作由系统提供。

## 限制

- 对话框为系统样式，不换肤。
- 对话框在后台 goroutine 中等待，结果经 `Context.Invalidate` 回到界面线程；需要应用已通过 `mygo.App.Run` 启动，无窗口测试中无法打开真实对话框。
- 不读取文件内容。
