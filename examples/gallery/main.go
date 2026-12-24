//go:build mujica_old

// Gallery tours MujicaUI natively, or mirrored to a browser with -web.
package main

import (
	"flag"
	"log"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

func main() {
	web := flag.String("web", "", "serve the gallery to a browser at this address instead of opening a window")
	flag.Parse()
	app := newGallery()
	if *web != "" {
		log.Fatal(serveWeb(*web, app.view))
	}
	mygo.App.WhenReady(func() {
		mygo.NewWindow(mygo.WindowOptions{
			Title:     "MujicaUI Gallery",
			Width:     1200,
			Height:    800,
			MinWidth:  800,
			MinHeight: 600,
			Content:   ui.View(app.view),
		})
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
