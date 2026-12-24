package main

import (
	"slices"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/diagram"
	"github.com/ELY-Open-Source/MujicaUI/navigation"
)

var diagramPages = []page{
	{
		ID: "501", Name: "Mermaid", ZhName: "Mermaid 图 流程图 时序图", Category: "Diagrams",
		Demo: mermaidDemo,
		Code: `source := "flowchart LR\n  Score[Write score] --> Rehearse[Rehearse]\n  Rehearse --> Stage([Take the stage])"
view := func() {
	core.Use(nil, func() {
		diagram.Mermaid(source, diagram.MermaidOptions{Label: "Concert plan"})
	})
}`,
		Keys: "Static picture; assistive technology reads its label. A source Pele rejects shows an alert with its message.",
	},
}

// mermaidSamples are a band's week in Mermaid; the last is broken.
var mermaidSamples = []struct{ name, source string }{
	{"Flowchart", "flowchart LR\n  Score[Write score] --> Rehearse[Rehearse]\n  Rehearse --> Ready{Ready?}\n" +
		"  Ready -- no --> Rehearse\n  Ready -- yes --> Stage([Take the stage])\n  style Stage fill:#7D2034,stroke:#511020,color:#FFF8EE"},
	{"Sequence", "sequenceDiagram\n  participant Sakiko\n  participant Uika\n  participant Hall as Concert hall\n" +
		"  Sakiko->>Uika: Send the new score\n  Uika-->>Sakiko: Vocals recorded\n  Sakiko->>Hall: Book 12 December\n  Hall-->>Sakiko: Confirmed"},
	{"Pie", "pie title Set list by tempo\n  \"Slow\" : 4\n  \"Mid\" : 6\n  \"Fast\" : 3"},
	{"Broken", "flowchart LR\n  Score -->"},
}

func mermaidDemo(log func(string)) {
	at := ui.NewSignal(mermaidSamples[0].name)
	source := func() string {
		name := at.Get()
		i := slices.IndexFunc(mermaidSamples, func(m struct{ name, source string }) bool { return m.name == name })
		return mermaidSamples[i].source
	}
	ui.Column().Style(s.Gap(16), s.Width(520)).Children(func() {
		segments := make([]navigation.Segment, len(mermaidSamples))
		for i, m := range mermaidSamples {
			segments[i] = navigation.Segment{ID: m.name, Label: m.name}
		}
		navigation.SegmentedControl(at, segments, navigation.SegmentedControlOptions{Label: "Sample"}).OnChange(func() {
			log("drew " + at.Peek())
		})
		ui.DynamicOn(at.Get, func(name string) {
			diagram.Mermaid(source, diagram.MermaidOptions{Label: name})
		})
	})
}
