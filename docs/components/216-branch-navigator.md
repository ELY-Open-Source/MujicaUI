# 216 BranchNavigator 分支切换

## 用途

在一条消息的多个分支间切换，显示“< 2 / 3 >”。

## 最小示例

```go
branch := ui.NewSignal(1)
view := func() {
	chat.BranchNavigator(branch, func() int { return 3 }).OnChange(func() {
		fmt.Println("show branch", branch.Peek())
	})
}
```

## 参数

以下为源码中的签名与选项结构体；函数类型的选项为 nil 时取零值。

```go
func BranchNavigator(index *ui.Signal[int], count func() int) ui.Element
```

禁用整个组件：对返回的元素调用 `.Disabled(v)`。

## 状态

首末分支时对应箭头禁用；切换时向辅助技术播报“第 n 个分支，共 m 个”。

## 事件

用户的编辑由返回元素的 `.OnChange` 报告，程序直接设置 signal 不触发。

## 键盘操作

整个控件是一个 Tab 停靠点：Left/Right 切换，Home、End 到第一个与最后一个；箭头按钮只响应指针。

## 限制

- 箭头按钮不进入 Tab 序列，避免到达首末分支时焦点停在禁用按钮上。
