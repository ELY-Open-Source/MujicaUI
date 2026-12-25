# 327 CodeViewer · 代码查看器

## 用途

只读代码视图：行号、基础语法着色（`internal.Highlight`）、按缩进折叠、当前行、选择复制；大文件只构建可见行。

## 最小示例

```go
lines := []string{"func Seal(d string) int {", "\treturn len(d)", "}"}
state := ui.NewSignalFunc(code.CodeViewerState{Line: -1}, nil)
view := func() {
	code.CodeViewer(lines, state, code.CodeViewerOptions{Language: func() string { return "go" }}).Style(s.Height(240))
}
ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)
```

## 参数

以下为源码中的签名与选项结构体；函数类型的选项为 nil 时取零值。

```go
func CodeViewer[V ui.ListValue[string]](lines V, state *ui.Signal[CodeViewerState], opts CodeViewerOptions) ui.Element

type CodeViewerOptions struct {
	// Language follows and picks the highlighting; nil or empty is plain.
	Language func() string
	// Label names the view for assistive technology.
	Label string
}
```

块注释状态与折叠范围在代码变化时扫描一次。

| 字段 | 类型 | 默认值 | 含义 |
| --- | --- | --- | --- |
| `Label` | `string` | "" | 无障碍名称。 |

禁用整个组件：对返回的元素调用 `.Disabled(v)`。

## 状态

当前行（Selection 背景与菱形）、选中行（Selection 背景）、可折叠行（向下箭头）、已折叠（向右箭头）、空代码、禁用。关键字 AccentText、字符串 Success、数字 Warning、类型 Info、注释 TextMuted 斜体。

## 事件

用户的编辑由返回元素的 `.OnChange` 报告，程序直接设置 signal 不触发。

## 键盘操作

- ↑/↓、Home/End：移动当前行；Shift+方向键扩展选择；Cmd/Ctrl+A 全选。
- Cmd+C（macOS）/ Ctrl+C：复制选中行，未选则复制当前行。
- ←：折叠当前行开始的块；→：展开。折叠按钮可用 Tab 到达。

## 限制

- 折叠按缩进推断，不解析语法；空行不结束块。
- 只读，不提供编辑与行内（字符级）选择。
