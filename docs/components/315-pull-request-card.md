# 315 PullRequestCard 拉取请求卡片

## 用途

概览一个拉取请求：标题、作者、状态、检查、评审人与差异统计。

## 最小示例

```go
pr := ui.NewSignalFunc(git.PullRequest{Number: 42, Title: "Add git components", Author: "Sakiko", Head: "feature", Base: "main",
	ChecksPassed: 3, Reviewers: []git.Reviewer{{Name: "Uika", State: git.ReviewApproved}}, Added: 120, Deleted: 8, Files: 6}, nil)
view := func() {
	core.Use(nil, func() {
		git.PullRequestCard(pr.Get, git.PullRequestCardOptions{OnOpen: func() {
			// open the pull request
		}})
	})
}
ui.Render(view, 400, 300, 1)
```

## 参数

以下为源码中的签名与选项结构体；函数类型的选项为 nil 时取零值。

```go
func PullRequestCard(pr func() PullRequest, opts PullRequestCardOptions) ui.Element

type PullRequestCardOptions struct {
	// OnOpen runs on a click on the title.
	OnOpen func()
}
```

`PullRequest`

| 字段 | 类型 | 默认值 | 含义 |
| --- | --- | --- | --- |
| Number | int | 必填 | 编号，须为正。 |
| Title | string | 必填 | 标题。 |
| Author | string | "" | 作者。 |
| State | PullRequestState | PullRequestOpen | Open、Draft、Merged、Closed；未知值 panic。 |
| Head, Base | string | "" | 源分支与目标分支，都有值时显示。 |
| ChecksPassed, ChecksFailed, ChecksPending | int | 0 | 检查计数；为负 panic。 |
| Reviewers | []Reviewer | nil | 评审人与状态（Pending、Approved、ChangesRequested）。 |
| Added, Deleted, Files | int | 0 | 差异统计。 |

`PullRequestCardOptions`

| 字段 | 类型 | 默认值 | 含义 |
| --- | --- | --- | --- |
| Disabled | bool | false | 禁用打开。 |

禁用整个组件：对返回的元素调用 `.Disabled(v)`。

## 状态

- 状态徽章同时使用图标、文字与描边颜色。
- 检查以图标加数字显示，朗读完整说明；为 0 的类别不显示。
- 评审人以头像加角标图标表示状态，名称与状态写入提示和朗读文本。

## 事件

交互动作由选项中的回调处理：`OnOpen`。

## 键盘操作

- Tab 到标题链接，Enter 或 Space 打开。

## 限制

- 数据由调用方获取；组件不刷新检查状态。
