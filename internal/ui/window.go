package ui

import (
	"strconv"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/widget"

	"github.com/user/scrollboost/internal/config"
	"github.com/user/scrollboost/internal/scroll"
	"github.com/user/scrollboost/pkg/utils"
)

type SettingsWindow struct {
	app        fyne.App
	window     fyne.Window
	cfg        *config.Config
	controller *scroll.Controller
}

func NewSettingsWindow(app fyne.App, cfg *config.Config, controller *scroll.Controller) *SettingsWindow {
	return &SettingsWindow{
		app:        app,
		cfg:        cfg,
		controller: controller,
	}
}

func (sw *SettingsWindow) Show() {
	if sw.window != nil {
		sw.window.Show()
		sw.window.RequestFocus()
		return
	}

	w := sw.app.NewWindow("ScrollBoost Settings")
	sw.window = w
	w.SetCloseIntercept(func() {
		w.Hide()
	})

	// UI Components
	
	// Normal Multiplier
	lblNormal := widget.NewLabel("Normal Multiplier (Always active usually 1.0):")
	entryNormal := widget.NewEntry()
	entryNormal.SetText(strconv.FormatFloat(sw.cfg.Scroll.NormalMultiplier, 'f', 1, 64))

	// Fast Multiplier
	lblFast := widget.NewLabel("Fast Multiplier (e.g., 3.0):")
	entryFast := widget.NewEntry()
	entryFast.SetText(strconv.FormatFloat(sw.cfg.Scroll.FastMultiplier, 'f', 1, 64))

	// Fine Multiplier
	lblFine := widget.NewLabel("Fine Multiplier (e.g., 0.2):")
	entryFine := widget.NewEntry()
	entryFine.SetText(strconv.FormatFloat(sw.cfg.Scroll.FineMultiplier, 'f', 1, 64))

	// Activator Keys
	lblKeys := widget.NewLabel("Activator Key (alt, ctrl, shift):")
	entryKeys := widget.NewEntry()
	if len(sw.cfg.Activator.Keys) > 0 {
		entryKeys.SetText(sw.cfg.Activator.Keys[0])
	}

	// Mode
	lblMode := widget.NewLabel("Activation Mode:")
	selectMode := widget.NewSelect([]string{"fast", "fine"}, func(s string) {
		sw.cfg.Activator.Mode = s
	})
	selectMode.SetSelected(sw.cfg.Activator.Mode)

	// Save Button
	btnSave := widget.NewButton("Save & Apply", func() {
		// Parse inputs
		if v, err := strconv.ParseFloat(entryNormal.Text, 64); err == nil {
			sw.cfg.Scroll.NormalMultiplier = v
		}
		if v, err := strconv.ParseFloat(entryFast.Text, 64); err == nil {
			sw.cfg.Scroll.FastMultiplier = v
		}
		if v, err := strconv.ParseFloat(entryFine.Text, 64); err == nil {
			sw.cfg.Scroll.FineMultiplier = v
		}
		
		sw.cfg.Activator.Keys = []string{entryKeys.Text}
		
		// Save to file
		if err := config.SaveConfig(config.GetConfigPath(), sw.cfg); err != nil {
			utils.LogError("Failed to save config", err)
		} else {
			utils.LogInfo("Config saved")
		}

		// Update Controller
		sw.controller.UpdateConfig(sw.cfg)
	})

	content := container.NewVBox(
		lblNormal, entryNormal,
		lblFast, entryFast,
		lblFine, entryFine,
		lblKeys, entryKeys,
		lblMode, selectMode,
		layout.NewSpacer(),
		btnSave,
	)

	w.SetContent(container.NewPadded(content))
	w.Resize(fyne.NewSize(400, 400))
	w.Show()
}
