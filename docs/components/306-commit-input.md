# 306 CommitInput 提交输入

## 用途

编辑提交标题与正文，标题长度提示，提交与修订（amend），并防止重复提交。

## 最小示例

```go
msg := ui.NewSignal(git.CommitMessage{})
busy := ui.NewSignal(false)
run := func() { busy.Set(true) } // run git commit, then clear busy
view := func() {
	core.Use(nil, func() {
		git.CommitInput(msg, run, git.CommitInputOptions{Busy: busy.Get, OnAmend: run})
	})
}
ui.Render(view, 400, 300, 1)
```

## 参数

以下为源码中的签名与选项结构体；函数类型的选项为 nil 时取零值。

```go
func CommitInput(m *ui.Signal[CommitMessage], onCommit func(), opts CommitInputOptions) ui.Element

type CommitInputOptions struct {
	// TitleLimit warns past this many title characters; zero means 50.
	TitleLimit int
	// Busy follows, shows a commit in progress and blocks another.
	Busy func() bool
	// OnAmend runs on Amend.
	OnAmend func()
}
```

`CommitMessage`

| 字段 | 类型 | 默认值 | 含义 |
| --- | --- | --- | --- |
| Title | string | "" | 提交标题；为空时提交与修订禁用。 |
| Body | string | "" | 提交正文。 |

`CommitInputOptions`

| 字段 | 类型 | 默认值 | 含义 |
| --- | --- | --- | --- |
| TitleLimit | int | 0（即 50） | 建议的标题长度；为负 panic。 |
| Busy | bool | false | 提交进行中：提交按钮显示加载，输入只读。 |
| Disabled | bool | false | 整体禁用。 |

禁用整个组件：对返回的元素调用 `.Disabled(v)`。

## 状态

- 标题右侧显示“已用/上限”，超出时变为 Warning 色并朗读超出字数。
- 提交后进入待定状态：按钮与输入锁定，直到调用方把 Busy 设为 true 再恢复 false。
- Busy 时提交按钮保留尺寸并显示加载。

## 事件

用户的编辑由返回元素的 `.OnChange` 报告，程序直接设置 signal 不触发。

交互动作由选项中的回调处理：`OnAmend`。

## 键盘操作

- Tab 依次经过标题、正文、修订、提交。
- 标题中 Enter、正文中 Cmd+Enter（非 macOS 为 Ctrl+Enter）提交。

## 限制

- 防重入依赖调用方在提交期间设置 Busy；从未设置 Busy 时组件保持锁定。
- 不做提交信息格式校验。
