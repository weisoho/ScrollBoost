package main

import (
	"os"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"

	"github.com/user/scrollboost/internal/config"
	"github.com/user/scrollboost/internal/input"
	"github.com/user/scrollboost/internal/scroll"
	"github.com/user/scrollboost/internal/ui"
	"github.com/user/scrollboost/pkg/utils"
)

func main() {
	// 1. Init Logger
	utils.InitLogger()
	utils.LogInfo("Starting ScrollBoost...")

	// 2. Load Config
	configPath := config.GetConfigPath()
	if err := config.EnsureConfigDir(configPath); err != nil {
		utils.LogError("Failed to create config dir", err)
	}
	
	cfg, err := config.LoadConfig(configPath)
	if err != nil {
		utils.LogInfo("Config not found or invalid, using defaults")
		cfg = config.NewConfig()
		// Try to save defaults
		_ = config.SaveConfig(configPath, cfg)
	}

	// 3. Init Core Logic
	emitter := scroll.NewEmitter()
	controller := scroll.NewController(cfg, emitter)
	inputManager := input.NewInputManager(cfg, controller)

	// 4. Start Input Hook
	inputManager.Start()
	defer inputManager.Stop()

	// 5. Init UI
	a := app.New()
	// Use a default icon if available
	// r, _ := fyne.LoadResourceFromPath("assets/icon.png")
	// a.SetIcon(r)

	settingsWindow := ui.NewSettingsWindow(a, cfg, controller)
	tray := ui.NewTray(a, settingsWindow)
	tray.Setup()

	// Show settings on first run if desired, or just run in tray
	// settingsWindow.Show() 

	// Run App
	a.Run()
}
