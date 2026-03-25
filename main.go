package main

import (
	_ "embed"

	"kangpaket/internal/config"
	"kangpaket/internal/core"
	"kangpaket/internal/ui"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
)

//go:embed assets/KangPaket-ico.png
var iconBytes []byte

func main() {
	a := app.NewWithID(config.AppID)
	a.SetIcon(&fyne.StaticResource{
		StaticName:    "KangPaket-ico.png",
		StaticContent: iconBytes,
	})

	settings, _ := core.LoadSettings(config.SettingsFile)
	client := core.NewHttpClient(settings)
	pm := core.NewProfileManager(config.ProfilesDir)

	w := ui.NewAppWindow(a, settings, client, pm)
	w.ShowAndRun()
}
