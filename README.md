# MujicaUI

[![Listed on Awesome MyGo](https://awesomemygo.dev/badge.svg)](https://awesomemygo.dev/ui)

宫廷哥特风格的 Go 桌面组件库，建立在 [MyGo](https://mygo.egoist.dev/docs/ui) 原生 UI 之上。象牙白与炭黑底色，酒红主色，旧金装饰线，衬线标题。488 个组件，浅深两套主题，三种密度。

界面由 MyGo 在 GPU 上自绘，不使用 HTML、JavaScript 或 WebView。

## 安装

```sh
go get github.com/ELY-Open-Source/MujicaUI
```

要求 Go 1.27.3 与 MyGo v1.0.0-beta.15（见 [兼容表](docs/compat.md)）；Linux 需要 GTK 4（4.14 及以上）。

## 最小示例

即 `examples/minimal/main.go`，CI 校验两者一致。

```go
package main

import (
	"log"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/input"
)

type app struct{ name *ui.Signal[string] }

func (a *app) view() {
	core.Use(func() core.Settings { return core.Settings{Locale: core.ZhCN} }, func() {
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Center), s.Justify(s.Center), s.Gap(12)).Children(func() {
			input.TextInput(a.name, input.TextInputOptions{Placeholder: "姓名"})
			input.Button("觐见", func() { log.Println("hello", a.name.Peek()) }, input.ButtonOptions{})
		})
	})
}

func main() {
	a := &app{name: ui.NewSignal("")}
	mygo.App.WhenReady(func() {
		mygo.NewWindow(mygo.WindowOptions{Title: "Mujica", Width: 480, Height: 320, Content: ui.View(a.view)})
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
```

## 主题

视图开头调用一次 `core.Use(settings, content)`：`settings` 是返回 `core.Settings` 的函数，内容放在 `content` 里。`Settings` 决定模式（`System`、`Light`、`Dark`）、密度（`theme.Compact`、`theme.Default`、`theme.Comfortable`）、语言与文案覆盖。`settings` 读到的 signal 变化时主题随之更新；每个窗口各自设置，切换不重置业务状态。

```go
settings := func() core.Settings {
	return core.Settings{Mode: core.Dark, Density: theme.Compact, Locale: core.ZhCN}
}
core.Use(settings, func() {
	k := core.Tokens() // 当前窗口的颜色
	ui.Text("Scriptorium").Style(s.TextColor(k.AccentText))
})
```

覆盖顺序：组件参数，窗口 `Settings`，库默认值。系统高对比度、文本缩放、减少动画始终生效。

## Mermaid 图

`diagram.Mermaid` 把 Mermaid 源码画成窗口主题色的图：流程图、时序图、饼图等 33 种。图按自身尺寸显示，容器窄时等比缩小；源码有错时显示 Pele 的报错和行列号。

```go
diagram.Mermaid("flowchart LR\n  Score[Write score] --> Stage([Take the stage])", diagram.MermaidOptions{})
```

引擎是 [pele-go](https://github.com/Broderick-Westrope/pele-go)（[Pele](https://github.com/obsidianmd/pele) 的 Go 移植，MIT）。只有导入 `diagram` 的程序才链接它，体积增加约 6 MB。链接、远程图片和数学公式不绘制。

## Gallery

```sh
go run ./examples/gallery            # 原生窗口
go run ./examples/gallery -web 127.0.0.1:8080 # 浏览器镜像，仅本机
```

`-web` 按传入的地址监听；写 `:8080` 会对所有网络接口开放。浏览器镜像不在浏览器里运行组件。Go 进程用 `ui.NewTester` 驱动同一个 Gallery 视图，把帧推给页面，再把指针、键盘、输入法和剪贴板事件送回 Go。

## 文档

- [文档站](https://mujicaui.zhangyanghaha0407.workers.dev)：每个组件的浅深主题快照与用法，由 `go run ./tools/site` 生成。
- [组件文档](docs/components/)：每个组件一页。
- [兼容与平台依赖](docs/compat.md)
- [上游归并](docs/upstream.md)

## 许可

MIT。第三方声明见 [THIRD_PARTY_NOTICES.md](THIRD_PARTY_NOTICES.md)。
