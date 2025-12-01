package config

// Config represents the application configuration.
type Config struct {
	Scroll struct {
		NormalMultiplier float64 `yaml:"normal_multiplier"` // Default 1.0
		FineMultiplier   float64 `yaml:"fine_multiplier"`   // e.g., 0.3
		FastMultiplier   float64 `yaml:"fast_multiplier"`   // e.g., 3.0
	} `yaml:"scroll"`

	Activator struct {
		Keys []string `yaml:"keys"` // e.g., ["alt", "shift"]
		Mode string   `yaml:"mode"` // "fine" or "fast"
	} `yaml:"activator"`

	System struct {
		AutoStart bool `yaml:"auto_start"`
	} `yaml:"system"`
}

// NewConfig creates a default configuration.
func NewConfig() *Config {
	cfg := &Config{}
	cfg.Scroll.NormalMultiplier = 1.0
	cfg.Scroll.FineMultiplier = 0.2
	cfg.Scroll.FastMultiplier = 3.0
	cfg.Activator.Keys = []string{"alt"}
	cfg.Activator.Mode = "fast"
	cfg.System.AutoStart = false
	return cfg
}
