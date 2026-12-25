# 277 MCPServerList MCP 服务器列表

## 用途

列出 MCP 服务器：连接状态、传输方式、工具数，提供启动、停止与重新连接回调。

## 最小示例

```go
servers := []agent.MCPServer{{ID: "fs", Name: "filesystem", Transport: "stdio", State: agent.MCPConnected, Tools: 12}}
view := func() {
	agent.MCPServerList(servers, func(server string, action agent.MCPAction) {
		if action == agent.MCPStop {
			fmt.Println("stop", server)
		}
	}, agent.MCPServerListOptions{})
}
ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)
```

## 参数

以下为源码中的签名与选项结构体；函数类型的选项为 nil 时取零值。

```go
func MCPServerList[V ui.ListValue[MCPServer]](servers V, onAction func(server string, action MCPAction), opts MCPServerListOptions) ui.Element

type MCPServerListOptions struct {
	// MaxHeight caps the scrolling list; zero means 360.
	MaxHeight float32
	Still     bool
}
```

| 字段 | 类型 | 默认值 | 含义 |
| --- | --- | --- | --- |
| `MaxHeight` | `float32` | 360 | 列表最大高度，超出后滚动。 |
| `Still` | `bool` | `false` | 停止执行中动画；系统减少动画时也自动静止。 |

禁用整个组件：对返回的元素调用 `.Disabled(v)`。

## 状态

- `MCPServer` 字段：`ID`、`Name`、`Transport`、`State`（`MCPStopped`、`MCPConnecting`、`MCPConnected`、`MCPError`）、`Tools`、`Error`。
- 已连接时显示“N 个工具”；连接失败时显示错误文字与“重新连接”。
- 超过 200 台服务器时虚拟化。

## 事件

无。

## 键盘操作

- Tab 依次到各行按钮，Enter / Space 触发。

## 限制

- 组件只发出请求，连接管理由调用方完成。
