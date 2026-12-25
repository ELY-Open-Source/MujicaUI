# 372 AssigneePicker · 负责人选择

## 用途

负责人选择用于项目管理界面。

## 最小示例

```go
members := []project.ProjectMember{{ID: "ann", Name: "Ann"}, {ID: "ben", Name: "Ben"}}
ids := ui.NewSignalFunc([]string{"ann"}, nil)
view := func() {
	core.Use(nil, func() {
		project.AssigneePicker(ids, members, project.AssigneePickerOptions{Max: 2}).OnChange(func() {
			log.Println("assignees", ids.Peek())
		})
	})
}
ui.Render(view, 1000, 700, 1)
```

## 参数

以下为源码中的签名与选项结构体；函数类型的选项为 nil 时取零值。

```go
func AssigneePicker(ids *ui.Signal[[]string], members []ProjectMember, opts AssigneePickerOptions) ui.Element

type AssigneePickerOptions struct {
	// Max limits selections; zero allows any number.
	Max   int
	Label string
}
```

禁用整个组件：对返回的元素调用 `.Disabled(v)`。

## 状态

业务状态由调用方持有；主题、密度与文本缩放遵循窗口设置。交互控件提供焦点、悬停和禁用状态；展示组件保留语义名称。

## 事件

用户的编辑由返回元素的 `.OnChange` 报告，程序直接设置 signal 不触发。

## 键盘操作

Enter/Space 打开；输入搜索；下键进入选项；Space/Enter 勾选；Backspace 移除最后一项；Escape 关闭。

## 限制

成员 ID 唯一且非空；所有已选 ID 必须存在。头像使用姓名回退；网络成员查询由调用方提供。搜索结果按可见行虚拟化。
