# 308 CommitList 提交列表

## 用途

显示提交列表：标题、引用、作者、短哈希与时间，选择后查看。只构建可见行。

## 最小示例

```go
selected := ui.NewSignal("")
commits := []git.Commit{{Hash: "a1b2c3d4", Author: "Sakiko", When: time.Now(), Subject: "Add the commit list"}}
view := func() {
	core.Use(nil, func() {
		git.CommitList(selected, commits, git.CommitListOptions{OnSubmit: func(c git.Commit) {
			_ = c.Hash // show the commit
		}}).Style(s.Height(240))
	})
}
ui.Render(view, 400, 300, 1)
```

## 参数

以下为源码中的签名与选项结构体；函数类型的选项为 nil 时取零值。

```go
func CommitList[V ui.ListValue[Commit]](selected *ui.Signal[string], commits V, opts CommitListOptions) ui.Element

type CommitListOptions struct {
	// TimeFormat lays out commit times; empty means "2006-01-02 15:04".
	TimeFormat string
	// Status and Error follow and show the load state.
	Status func() data.DataStatus
	Error  func() string
	// OnSubmit runs on Enter or a double click on a commit.
	OnSubmit func(Commit)
}
```

`CommitListOptions`

| 字段 | 类型 | 默认值 | 含义 |
| --- | --- | --- | --- |
| TimeFormat | string | "2006-01-02 15:04" | 时间格式。 |
| Status | DataStatus | DataReady | 加载、追加、失败状态。 |
| Error | string | "" | 失败说明。 |

`Commit` 见 CommitGraph。

禁用整个组件：对返回的元素调用 `.Disabled(v)`。

## 状态

- 引用以 AccentText 描边小标签显示；短哈希为等宽 AccentText。
- 空列表显示“没有提交”；加载与失败使用列表的统一占位。
- 选中行：Selection 背景与对勾。

## 事件

用户的编辑由返回元素的 `.OnChange` 报告，程序直接设置 signal 不触发。

交互动作由选项中的回调处理：`OnSubmit`。

## 键盘操作

- Tab 进入列表；↑/↓、Home/End 移动选择；输入标题开头字母跳转；Enter 打开。

## 限制

- 时间按调用方给定格式显示，不做相对时间。
