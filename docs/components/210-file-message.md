# 210 FileMessage 文件消息

## 用途

显示消息中的文件：按类型的图标、文件名、大小，以及打开与下载回调。

## 最小示例

```go
view := func() {
	chat.FileMessage(chat.FileMessageOptions{Name: "treaty.pdf", Size: 2621440,
		OnDownload: func() { fmt.Println("save treaty.pdf") }})
}
```

## 参数

以下为源码中的签名与选项结构体；函数类型的选项为 nil 时取零值。

```go
func FileMessage(opts FileMessageOptions) ui.Element

type FileMessageOptions struct {
	// Name is the file name; required.
	Name string
	// Size is the length in bytes.
	Size int64
	// Type is the MIME type; empty guesses from the name's extension.
	Type string
	// OnOpen runs on a click or Enter on the file.
	OnOpen func()
	// OnDownload runs on a click on the download button.
	OnDownload func()
}
```

| 字段 | 类型 | 默认值 | 含义 |
| --- | --- | --- | --- |
| `Name` | `string` | 必填 | 文件名；为空 panic。 |
| `Size` | `int64` | 0 | 字节数，按 B、KB、MB、GB 显示（1024 进制）；负数 panic。 |
| `Type` | `string` | "" | MIME 类型；为空时按扩展名选择图标。 |

禁用整个组件：对返回的元素调用 `.Disabled(v)`。

## 状态

悬停时文件区域加深；禁用时两个操作都不响应。

## 事件

交互动作由选项中的回调处理：`OnOpen`、`OnDownload`。

## 键盘操作

Tab 依次到文件区与下载按钮，Enter 或 Space 触发。

## 限制

- 组件不读取文件、不下载：打开与下载由调用方完成。
