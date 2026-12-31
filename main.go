package main

import (
	"embed"

	"github.com/wailsapp/wails/v2"
	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/options/assetserver"

	"flowdeck/internal/version"
)

//go:embed all:frontend/dist
var assets embed.FS

func main() {
	app := NewApp()
	title := "云舵 FlowDeck"
	if !version.IsDev(version.Version) {
		title += " " + version.Version
	}

	err := wails.Run(&options.App{
		Title:     title,
		Width:     1240,
		Height:    820,
		MinWidth:  1000,
		MinHeight: 640,
		AssetServer: &assetserver.Options{
			Assets: assets,
		},
		BackgroundColour: &options.RGBA{R: 11, G: 18, B: 32, A: 1},
                OnStartup:        app.startup,
                OnShutdown:       app.shutdown,
                Bind: []interface{}{
			app,
		},
	})
	if err != nil {
		println("Error:", err.Error())
	}
}
