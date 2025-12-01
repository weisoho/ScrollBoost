package input

import (
	"strings"
	"sync"

	"github.com/robotn/gohook"
	"github.com/user/scrollboost/internal/config"
	"github.com/user/scrollboost/internal/scroll"
	"github.com/user/scrollboost/pkg/utils"
)

type InputManager struct {
	cfg        *config.Config
	controller *scroll.Controller
	stopChan   chan bool
	running    bool
	mu         sync.Mutex
}

func NewInputManager(cfg *config.Config, controller *scroll.Controller) *InputManager {
	return &InputManager{
		cfg:        cfg,
		controller: controller,
		stopChan:   make(chan bool),
	}
}

func (m *InputManager) Start() {
	m.mu.Lock()
	if m.running {
		m.mu.Unlock()
		return
	}
	m.running = true
	m.mu.Unlock()

	utils.LogInfo("Starting Input Hook...")

	// Register hook
	evChan := gohook.Start()

	go func() {
		for {
			select {
			case <-m.stopChan:
				utils.LogInfo("Stopping Input Hook...")
				gohook.Stop()
				return
			case ev := <-evChan:
				m.handleEvent(ev)
			}
		}
	}()
}

func (m *InputManager) Stop() {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.running {
		m.stopChan <- true
		m.running = false
	}
}

func (m *InputManager) handleEvent(ev gohook.Event) {
	// Check for Activator Key
	isActivator := IsActivatorKey(ev, m.cfg.Activator.Keys)

	if isActivator {
		if ev.Kind == gohook.KeyDown || ev.Kind == gohook.KeyHold {
			m.controller.SetActive(true)
		} else if ev.Kind == gohook.KeyUp {
			m.controller.SetActive(false)
		}
	}

	// Check for Mouse Wheel
	if ev.Kind == gohook.MouseWheel {
		if ev.Rotation != 0 {
			// In gohook, Rotation is the delta.
			// We assume standard vertical scrolling.
			// Rotation positive is usually "Down".
			// We invert it for the controller which might expect positive = Up, 
			// or we just pass it through and let the Emitter match.
			// Let's stick to passing raw Rotation as dy.
			// If rotation is positive (down), we pass positive.
			// The Controller/Emitter logic handles the sign consistency.
			m.controller.HandleScroll(0, int(ev.Rotation))
		}
	}
}

// Removed isActivatorKey method as it is now in modifier.go
