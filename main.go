package main

import (
	"embed"
	"io/fs"
	"log"

	"github.com/wailsapp/wails/v3/pkg/application"
)

//go:embed all:frontend/dist
var frontend embed.FS

const appID = "dev.ryoku.rashin.v2"

func main() {
	assets, err := fs.Sub(frontend, "frontend/dist")
	if err != nil {
		log.Fatal(err)
	}
	app := application.New(application.Options{
		Name:   "Rashin v2",
		Assets: application.AssetOptions{Handler: application.AssetFileServerFS(assets)},
		Linux:  application.LinuxOptions{ApplicationID: appID},
		Mac:    application.MacOptions{ApplicationShouldTerminateAfterLastWindowClosed: true},
	})
	app.Window.NewWithOptions(application.WebviewWindowOptions{
		Name:             "rashin-v2",
		Title:            "Rashin v2",
		URL:              "/",
		Width:            1280,
		Height:           920,
		MinWidth:         480,
		MinHeight:        520,
		BackgroundColour: application.NewRGB(6, 21, 31),
	})
	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}
