# 455 SchemaTree · 数据库结构树

## 用途

显示数据库、表、视图、列和索引树。

## 最小示例

```go
roots := []devtools.SchemaNode{{Name: "app", Children: []devtools.SchemaNode{{Name: "users", Kind: devtools.SchemaTable, Children: []devtools.SchemaNode{{Name: "id", Kind: devtools.SchemaColumn, Detail: "bigint"}, {Name: "users_pk", Kind: devtools.SchemaIndex, Detail: "(id)"}}}}}}
state := ui.NewSignal(devtools.SchemaTreeState{})
view := func() {
	core.Use(nil, func() {
		devtools.SchemaTree(state, roots, devtools.SchemaTreeOptions{}).OnChange(func() {
			path, _ := state.Peek().Selected()
			fmt.Println("selected", path)
		})
	})
}
ui.Render(view, 720, 480, 1)
```

## 参数

以下为源码中的签名与选项结构体；函数类型的选项为 nil 时取零值。

```go
func SchemaTree[V ui.ListValue[SchemaNode]](state *ui.Signal[SchemaTreeState], roots V, opts SchemaTreeOptions) ui.Element

type SchemaTreeOptions struct {
	// Height of the tree; zero means 360.
	Height float32
}
```

state 必填；Height 默认 360 DIP；Name 必填，兄弟名称唯一；Kind 使用枚举，Detail 为类型说明。

禁用整个组件：对返回的元素调用 `.Disabled(v)`。

## 状态

展开、折叠、选择、空结构、父级禁用。

## 事件

用户的编辑由返回元素的 `.OnChange` 报告，程序直接设置 signal 不触发。

## 键盘操作

Tab 进入树；上下选择；左右展开折叠。

## 限制

路径以斜线分隔；节点名称须保持路径唯一；更新结构提交新切片。
