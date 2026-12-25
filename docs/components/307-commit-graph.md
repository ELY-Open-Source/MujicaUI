# 307 CommitGraph 提交图谱

## 用途

按从新到旧的顺序显示提交，左侧绘制泳道、分支与合并线；只构建可见行，可承载十万级提交。

## 最小示例

```go
selected := ui.NewSignal("")
commits := []git.Commit{
	{Hash: "c3", Parents: []string{"c2", "b1"}, Subject: "Merge branch", Refs: []string{"main"}},
	{Hash: "b1", Parents: []string{"c1"}, Subject: "Feature"},
	{Hash: "c2", Parents: []string{"c1"}, Subject: "Fix"},
	{Hash: "c1", Subject: "Initial commit"},
}
view := func() {
	core.Use(nil, func() {
		git.CommitGraph(selected, commits, git.CommitGraphOptions{}).Style(s.Height(240))
	})
}
ui.Render(view, 400, 300, 1)
```

## 参数

以下为源码中的签名与选项结构体；函数类型的选项为 nil 时取零值。

```go
func CommitGraph[V ui.ListValue[Commit]](selected *ui.Signal[string], commits V, opts CommitGraphOptions) ui.Element

type CommitGraphOptions struct {
	// TimeFormat lays out commit times; empty means "2006-01-02 15:04".
	TimeFormat string
	// MaxLanes caps the graph width in lanes; zero means 8.
	MaxLanes int
	// Status and Error follow and show the load state.
	Status func() data.DataStatus
	Error  func() string
	// OnSubmit runs on Enter or a double click on a commit.
	OnSubmit func(Commit)
}
```

`Commit`

| 字段 | 类型 | 默认值 | 含义 |
| --- | --- | --- | --- |
| Hash | string | 必填 | 提交哈希；为空时 panic。 |
| Parents | []string | nil | 父提交；两个以上为合并提交。 |
| Author | string | "" | 作者。 |
| When | time.Time | 零值 | 提交时间。 |
| Subject | string | "" | 提交标题。 |
| Refs | []string | nil | 指向该提交的分支与标签。 |

`CommitGraphOptions`

| 字段 | 类型 | 默认值 | 含义 |
| --- | --- | --- | --- |
| TimeFormat | string | "2006-01-02 15:04" | 时间格式。 |
| MaxLanes | int | 0（即 8） | 图谱最多显示的泳道数，超出部分裁剪；为负 panic。 |
| Status | DataStatus | DataReady | 加载、追加、失败状态。 |
| Error | string | "" | 失败说明。 |

提交须按子提交在前的拓扑顺序给出。

禁用整个组件：对返回的元素调用 `.Disabled(v)`。

## 状态

- 普通提交为实心圆点，合并提交为空心菱形，形状区分而不只靠颜色。
- 泳道颜色取自 AccentText、Info、Success、Warning、Danger、TextMuted，按位置区分。
- 选中行：Selection 背景与对勾。

## 事件

用户的编辑由返回元素的 `.OnChange` 报告，程序直接设置 signal 不触发。

交互动作由选项中的回调处理：`OnSubmit`。

## 键盘操作

- Tab 进入列表；↑/↓、Home/End 移动选择；输入标题开头字母跳转；Enter 打开。

## 限制

- 原地修改提交切片而不改变其地址与长度时，布局不会重算；请传入新切片。
- 泳道数超过 MaxLanes 时，右侧泳道被裁剪。
