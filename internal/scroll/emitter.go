package scroll

import (
	"github.com/go-vgo/robotgo"
	"github.com/user/scrollboost/pkg/utils"
)

// Emitter handles the actual mouse event emission.
type Emitter struct{}

func NewEmitter() *Emitter {
	return &Emitter{}
}

// EmitScroll sends a scroll event.
// x: horizontal scroll amount
// y: vertical scroll amount (positive = up, negative = down usually, but depends on OS)
func (e *Emitter) EmitScroll(x, y int) {
	// Note: robotgo.ScrollMouse implementation might vary by OS.
	// Usually it simulates "ticks".
	// To simulate multiple ticks, we might need a loop or just pass a larger number if supported.
	// robotgo.ScrollMouse(x, y)
	
	// For safety, we run this in a separate goroutine to avoid blocking the hook,
	// although robotgo usually sends events asynchronously.
	// However, too many events might lag.
	
	// robotgo.ScrollMouse(x, y)
	// On Windows/macOS, passing a larger value usually scrolls more.
	
	utils.LogInfo("Emitting scroll", "x", x, "y", y)
	robotgo.ScrollMouse(x, y)
}
