# 305 ChangesList 更改列表

## 用途

把工作区更改分为“已暂存”与“更改”两组，逐文件或整组暂存、取消暂存，并选择文件查看差异。只构建可见行。

## 最小示例

```go
var state git.ChangesListState
files := []git.ChangedFile{
	{Path: "main.go", Status: git.GitModified, Staged: true},
	{Path: "notes.txt", Status: git.GitUntracked},
}
view := func() {
	core.Use(nil, func() {
		git.ChangesList(&state, files, git.ChangesListOptions{OnAction: func(action, path string) {
			_, _ = action, path // run git add or git restore --staged
		}}).Style(s.Height(240))
	})
}
ui.Render(view, 400, 300, 1)
```

## 参数

以下为源码中的签名与选项结构体；函数类型的选项为 nil 时取零值。

```go
func ChangesList[V ui.ListValue[ChangedFile]](state *ChangesListState, files V, opts ChangesListOptions) ui.Element

type ChangesListOptions struct {
	// OnAction runs on "stage" or "unstage" with a path, or "stage_all" or "unstage_all".
	OnAction func(action, path string)
	// OnSubmit runs on Enter or a double click on a file.
	OnSubmit func(ChangedFile)
}
```

`ChangedFile`

| 字段 | 类型 | 默认值 | 含义 |
| --- | --- | --- | --- |
| Path | string | 必填 | 文件路径；为空时 panic。 |
| Status | GitStatus | GitModified | 状态，见 GitStatusBadge；未知值 panic。 |
| Staged | bool | false | 放入已暂存组。 |

`ChangesListOptions`

| 字段 | 类型 | 默认值 | 含义 |
| --- | --- | --- | --- |
| Disabled | bool | false | 禁用：不暂存、不改变选择。 |

禁用整个组件：对返回的元素调用 `.Disabled(v)`。

## 状态

- 组标题为衬线小字与计数，空组的整组按钮禁用。
- 每行显示 GitStatusBadge（字母、边框与颜色）、文件名与目录。
- 选中行：Selection 背景加左侧 AccentText 竖线。
- 悬停与按下：图标按钮 SurfaceHover / Selection 背景。

## 事件

交互动作由选项中的回调处理：`OnAction`、`OnSubmit`。

## 键盘操作

- Tab 进入列表；↑/↓、Home/End 移动选择，跳过组标题；输入文件名开头字母跳转；Enter 提交。
- 行内暂存按钮可用 Tab 到达，Enter 或 Space 执行。

## 限制

- 不读取仓库：文件列表与暂存操作都由调用方完成。
- 重命名的旧路径不单独显示。
