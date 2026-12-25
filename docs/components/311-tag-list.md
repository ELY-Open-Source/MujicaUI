# 311 TagList 标签列表

## 用途

标签列表：名称、注释与目标提交，每行可跳转到提交。

## 最小示例

```go
selected := ui.NewSignal("")
tags := []git.GitTag{{Name: "v1.1.0", Target: "a1b2c3d4", Annotation: "Release"}}
view := func() {
	core.Use(nil, func() {
		git.TagList(selected, tags, git.TagListOptions{OnAction: func(_, hash string) {
			_ = hash // show the tagged commit
		}}).Style(s.Height(200))
	})
}
ui.Render(view, 400, 300, 1)
```

## 参数

以下为源码中的签名与选项结构体；函数类型的选项为 nil 时取零值。

```go
func TagList[V ui.ListValue[GitTag]](selected *ui.Signal[string], tags V, opts TagListOptions) ui.Element

type TagListOptions struct {
	// Status and Error follow and show the load state.
	Status func() data.DataStatus
	Error  func() string
	// OnAction runs on "jump" with the target hash.
	OnAction func(action, item string)
	// OnSubmit runs on Enter or a double click on a tag.
	OnSubmit func(GitTag)
}
```

`GitTag`

| 字段 | 类型 | 默认值 | 含义 |
| --- | --- | --- | --- |
| Name | string | 必填 | 标签名，唯一。 |
| Target | string | 必填 | 目标提交哈希。 |
| Annotation | string | "" | 注释；轻量标签留空。 |

`TagListOptions`

| 字段 | 类型 | 默认值 | 含义 |
| --- | --- | --- | --- |
| Status | DataStatus | DataReady | 加载、追加、失败状态。 |
| Error | string | "" | 失败说明。 |

Name 或 Target 为空时 panic。

禁用整个组件：对返回的元素调用 `.Disabled(v)`。

## 状态

- 注释为 TextMuted 单行，超长省略。

## 事件

用户的编辑由返回元素的 `.OnChange` 报告，程序直接设置 signal 不触发。

交互动作由选项中的回调处理：`OnAction`、`OnSubmit`。

## 键盘操作

- ↑/↓、Home/End 移动选择；“跳转到提交”按钮用 Tab 到达。

## 限制

- 不读取标签：数据由调用方提供。
