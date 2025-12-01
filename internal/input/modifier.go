package input

import (
	"strings"

	"github.com/robotn/gohook"
)

// IsActivatorKey checks if the event corresponds to a configured activator key.
func IsActivatorKey(ev gohook.Event, keys []string) bool {
	for _, key := range keys {
		k := strings.ToLower(key)
		switch k {
		case "alt", "lalt", "ralt":
			if ev.Keycode == gohook.VcLeftAlt || ev.Keycode == gohook.VcRightAlt {
				return true
			}
		case "ctrl", "lctrl", "rctrl", "control":
			if ev.Keycode == gohook.VcLeftControl || ev.Keycode == gohook.VcRightControl {
				return true
			}
		case "shift", "lshift", "rshift":
			if ev.Keycode == gohook.VcLeftShift || ev.Keycode == gohook.VcRightShift {
				return true
			}
		case "cmd", "command", "meta":
			if ev.Keycode == gohook.VcLeftMeta || ev.Keycode == gohook.VcRightMeta {
				return true
			}
		}
		// Additional keys can be added here
	}
	return false
}
