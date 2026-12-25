# 339 HexViewer · 十六进制查看器

## 用途

以偏移、十六进制与 ASCII 三列对照显示字节；两列共享同一选择与光标，只构建可见行。

## 最小示例

```go
data := []byte("MUJICA court ledger\x00\x01")
state := ui.NewSignal(code.HexViewerState{})
view := func() {
	code.HexViewer(data, state).Style(s.Height(160))
}
ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)
```

## 参数

以下为源码中的签名与选项结构体；函数类型的选项为 nil 时取零值。

```go
func HexViewer[V ui.ListValue[byte]](data V, state *ui.Signal[HexViewerState]) ui.Element
```

| 字段 | 类型 | 默认值 | 含义 |
| --- | --- | --- | --- |
| `HexViewerState.Cursor`, `Anchor` | `int` | 0 | 光标字节与 Shift 选择的起点。 |

禁用整个组件：对返回的元素调用 `.Disabled(v)`。

## 状态

选中字节在两列都显示 Selection 背景，光标字节在两列都加 AccentText 框；不可打印字节显示为点；聚焦时外侧焦点环；空数据；禁用。

## 事件

用户的编辑由返回元素的 `.OnChange` 报告，程序直接设置 signal 不触发。

## 键盘操作

- Tab 聚焦；←/→ 移动一字节，↑/↓ 移动一行，Home/End 到行首行尾；加 Shift 扩展选择。
- Cmd+C（macOS）/ Ctrl+C：以空格分隔的十六进制复制选中字节。
- 点击任一列选择字节，Shift+点击扩展。

## 限制

- 只读，不支持编辑与搜索。
