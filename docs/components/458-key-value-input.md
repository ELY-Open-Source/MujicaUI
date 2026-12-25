# 458 KeyValueInput · 键值对输入

## 用途

编辑键值对、切换启用状态并增删行。

## 最小示例

```go
view := func() {
	rows := ui.NewSignalFunc([]devtools.KeyValue{{ID: "accept", Key: "Accept", Value: "application/json", Enabled: true}}, nil)
	devtools.KeyValueInput(rows, devtools.KeyValueInputOptions{}).OnChange(func() { fmt.Println("rows", len(rows.Peek())) })
}
ui.Render(func() { core.Use(nil, view) }, 720, 480, 1)
```

## 参数

以下为源码中的签名与选项结构体；函数类型的选项为 nil 时取零值。

```go
func KeyValueInput(rows *ui.Signal[[]KeyValue], opts KeyValueInputOptions) ui.Element

type KeyValueInputOptions struct {
	// KeyPlaceholder and ValuePlaceholder default to "Key" and "Value".
	KeyPlaceholder, ValuePlaceholder string
	// Label names the editor for assistive technology.
	Label string
	// MaxHeight caps the rows; zero means 320.
	MaxHeight float32
}
```

KeyPlaceholder、ValuePlaceholder 默认内置文案；Label 为控件名称；MaxHeight 默认 320 DIP；Disabled 禁用；rows 必填。

禁用整个组件：对返回的元素调用 `.Disabled(v)`。

## 状态

空集合、启用行、停用行、禁用。

## 事件

用户的编辑由返回元素的 `.OnChange` 报告，程序直接设置 signal 不触发。

## 键盘操作

Tab 到各字段及按钮；Space 切换启用；Enter 激活增删。

## 限制

行顺序保持输入顺序；大量行采用虚拟化。
