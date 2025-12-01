package ui

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/driver/desktop"
)

type Tray struct {
	app    fyne.App
	window *SettingsWindow
}

func NewTray(app fyne.App, window *SettingsWindow) *Tray {
	return &Tray{
		app:    app,
		window: window,
	}
}

func (t *Tray) Setup() {
	if desk, ok := t.app.(desktop.App); ok {
		m := fyne.NewMenu("ScrollBoost",
			fyne.NewMenuItem("Settings", func() {
				t.window.Show()
			}),
			fyne.NewMenuItem("Quit", func() {
				t.app.Quit()
			}),
		)
		desk.SetSystemTrayMenu(m)
	}
}
