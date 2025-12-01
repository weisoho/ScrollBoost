package scroll

import (
	"math"
	"sync"

	"github.com/user/scrollboost/internal/config"
	"github.com/user/scrollboost/pkg/utils"
)

// Controller manages scroll logic and state.
type Controller struct {
	cfg     *config.Config
	emitter *Emitter
	mu      sync.Mutex

	// Accumulators for fine scrolling (sub-pixel/sub-tick simulation)
	accX float64
	accY float64

	isActive bool // Is activator key pressed?
}

func NewController(cfg *config.Config, emitter *Emitter) *Controller {
	return &Controller{
		cfg:     cfg,
		emitter: emitter,
	}
}

// SetActive updates the activation state (e.g., key pressed).
func (c *Controller) SetActive(active bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.isActive = active
	if !active {
		// Reset accumulators when releasing key to avoid "drift" later
		c.accX = 0
		c.accY = 0
	}
	utils.LogInfo("Scroll Controller State", "active", active)
}

// HandleScroll processes a raw scroll event and emits modified events if needed.
// dx, dy: direction/amount of the original event (usually 1 or -1 for ticks).
func (c *Controller) HandleScroll(dx, dy int) {
	c.mu.Lock()
	defer c.mu.Unlock()

	if !c.isActive {
		// Normal mode: do nothing (original event passes through).
		// Unless we want to support "NormalMultiplier" different from 1.0 globally.
		// If Config.Scroll.NormalMultiplier != 1.0, we might need to intervene too.
		// For now, assume Normal = 1.0 (pass-through).
		return
	}

	// Determine multiplier
	multiplier := 1.0
	if c.cfg.Activator.Mode == "fast" {
		multiplier = c.cfg.Scroll.FastMultiplier
	} else if c.cfg.Activator.Mode == "fine" {
		multiplier = c.cfg.Scroll.FineMultiplier
	}

	if multiplier == 1.0 {
		return
	}

	// Calculate desired total movement
	targetX := float64(dx) * multiplier
	targetY := float64(dy) * multiplier

	// Calculate "Extra" needed on top of the original event (which already happened/will happen)
	// Since we cannot block the original event, it contributes (dx, dy) to the system.
	// We need to emit (Target - Original).
	
	neededX := targetX - float64(dx)
	neededY := targetY - float64(dy)

	// Add to accumulator
	c.accX += neededX
	c.accY += neededY

	// Determine integer scrolls to emit
	emitX := int(math.Round(c.accX)) // or Trunc
	emitY := int(math.Round(c.accY))

	// Only emit if non-zero
	if emitX != 0 || emitY != 0 {
		// Update accumulator
		c.accX -= float64(emitX)
		c.accY -= float64(emitY)

		// Emit
		// Note: If emitX/Y is negative, it effectively counteracts the original scroll (Fine Mode).
		// If positive, it boosts (Fast Mode).
		go c.emitter.EmitScroll(emitX, emitY)
	}
}

func (c *Controller) UpdateConfig(cfg *config.Config) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.cfg = cfg
}
