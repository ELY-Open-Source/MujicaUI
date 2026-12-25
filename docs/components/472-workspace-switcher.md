# 472 WorkspaceSwitcher

工作区切换。

## 用途

显示当前工作区，弹层中搜索并切换。

## 最小示例

```go
current := ui.NewSignal("ave")
spaces := []account.Workspace{{ID: "ave", Name: "Ave Mujica"}, {ID: "mygo", Name: "MyGO!!!!!"}}
render(func() { account.WorkspaceSwitcher(current, spaces) })
```

## 参数

以下为源码中的签名与选项结构体；函数类型的选项为 nil 时取零值。

```go
func WorkspaceSwitcher[V ui.ListValue[Workspace]](current *ui.Signal[string], spaces V) ui.Element
```

禁用整个组件：对返回的元素调用 `.Disabled(v)`。

## 状态

关闭、展开、搜索、无结果、当前项勾选、禁用。

## 事件

用户的编辑由返回元素的 `.OnChange` 报告，程序直接设置 signal 不触发。

## 键盘操作

打开后焦点在搜索框；↑/↓ 移动，Enter 切换，Escape 关闭。

## 限制

大集合使用虚拟列表，构建当前可见行；搜索与分组在数据或查询变化时更新。

- 无。
