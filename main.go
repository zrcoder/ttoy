package main

import (
	"log"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

var app = New()

func main() {
	log.SetFlags(log.Lshortfile)

	mygo.App.SetMenu(mygo.NewMenu([]*mygo.MenuItem{
		{Role: mygo.RoleAppMenu},
		{
			Label: "Window",
			Submenu: []*mygo.MenuItem{
				{ID: "mode-tools", Label: "Tools", Type: mygo.MenuItemRadio, Checked: true, Click: func(*mygo.MenuItem, *mygo.Window) { app.setMode(ModeTools) }},
				{ID: "mode-games", Label: "Games", Type: mygo.MenuItemRadio, Click: func(*mygo.MenuItem, *mygo.Window) { app.setMode(ModeGames) }},
			},
		},
	}))

	mygo.App.WhenReady(func() {
		app.themeDark.Set(mygo.Theme.IsDark())
		mygo.NewWindow(mygo.WindowOptions{
			Title:   "TToy",
			Width:   1400,
			Height:  900,
			Content: ui.View(app.View),
		})
	})

	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
