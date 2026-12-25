# 314 FileHistory 文件历史

## 用途

单个文件的提交历史，每条提交提供“查看差异”入口。

## 最小示例

```go
selected := ui.NewSignal("")
commits := []git.Commit{{Hash: "a1b2c3d4", Author: "Sakiko", When: time.Now(), Subject: "Edit main.go"}}
view := func() {
	core.Use(nil, func() {
		git.FileHistory(selected, "main.go", commits, git.FileHistoryOptions{OnAction: func(_, hash string) {
			_ = hash // open the diff of main.go at hash
		}}).Style(s.Height(240))
	})
}
ui.Render(view, 400, 300, 1)
```

## 参数

以下为源码中的签名与选项结构体；函数类型的选项为 nil 时取零值。

```go
func FileHistory[P ui.StringValue, V ui.ListValue[Commit]](selected *ui.Signal[string], path P, commits V, opts FileHistoryOptions) ui.Element

type FileHistoryOptions struct {
	// TimeFormat lays out commit times; empty means "2006-01-02 15:04".
	TimeFormat string
	// Status and Error follow and show the load state.
	Status func() data.DataStatus
	Error  func() string
	// OnAction runs on a row action, "diff", with the commit hash.
	OnAction func(action, item string)
	// OnSubmit runs on Enter or a double click on a commit.
	OnSubmit func(Commit)
}
```

`FileHistoryOptions`

| 字段 | 类型 | 默认值 | 含义 |
| --- | --- | --- | --- |
| TimeFormat | string | "2006-01-02 15:04" | 时间格式。 |
| Status | DataStatus | DataReady | 加载、追加、失败状态。 |
| Error | string | "" | 失败说明。 |

path 为空时 panic。

禁用整个组件：对返回的元素调用 `.Disabled(v)`。

## 状态

- 标题行显示历史图标、等宽路径与“历史”。
- 空历史显示“此文件没有历史”。

## 事件

用户的编辑由返回元素的 `.OnChange` 报告，程序直接设置 signal 不触发。

交互动作由选项中的回调处理：`OnAction`、`OnSubmit`。

## 键盘操作

- ↑/↓、Home/End 移动选择；“查看差异”按钮用 Tab 到达。

## 限制

- 不跟踪重命名：提交列表由调用方提供。
