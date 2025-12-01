# ScrollBoost

ScrollBoost is a cross-platform desktop tool written in Go that enhances mouse scrolling capabilities. It allows you to adjust scroll speed (Fast/Fine) dynamically using modifier keys.

## Features

- **Global Scroll Control**: Intercepts mouse wheel events globally.
- **Dynamic Speed Adjustment**:
  - **Fast Mode**: Multiply scroll speed (e.g., 3x) for long pages.
  - **Fine Mode**: Precision scrolling (e.g., 0.2x) for detailed work.
- **Cross-Platform**: Supports Windows, macOS, and Linux (X11).
- **System Tray**: Runs in the background with a tray icon.
- **Configurable**: Customize activation keys and multipliers via a GUI.

## Installation

### Prerequisites

- Go 1.21+
- C Compiler (gcc) required for Fyne and Robotgo.
  - **Windows**: Install TDM-GCC or MinGW-w64.
  - **macOS**: `xcode-select --install`
  - **Linux**: `sudo apt-get install libx11-dev xorg-dev libxtst-dev libpng++-dev` (depends on distro)

### Build and Run

```bash
# Clone the repository
git clone https://github.com/user/scrollboost.git
cd scrollboost

# Install dependencies
go mod tidy

# Run directly
go run cmd/scrollboost/main.go

# Build binary
go build -o scrollboost cmd/scrollboost/main.go
```

## Usage

1. Run the application. A tray icon will appear.
2. Right-click the tray icon and select "Settings".
3. Configure your "Activator Key" (e.g., `alt`) and "Mode" (`fast` or `fine`).
4. Hold the activator key and scroll to see the effect.
   - **Fast Mode**: Scroll jumps are larger.
   - **Fine Mode**: Scroll is slower (simulated by counter-scrolling or fractional accumulation).

## Configuration

Configuration is stored in `configs/default.yaml`.

```yaml
scroll:
  normal_multiplier: 1.0
  fine_multiplier: 0.2
  fast_multiplier: 3.0
activator:
  keys:
    - alt
  mode: fast
system:
  auto_start: false
```

## Architecture

- **Input Hook**: Uses `robotgo/gohook` to listen for global events.
- **Scroll Logic**: `internal/scroll/controller.go` calculates deltas.
- **UI**: Built with `fyne`.

## Known Issues / Limitations

- **Blocking Events**: Due to OS limitations in the Go wrapper, blocking original scroll events completely is difficult. "Fine Mode" is implemented via counter-scrolling or accumulation which might have slight visual jitter depending on the OS.
- **Permissions**: macOS requires Accessibility permissions. Linux requires X11 (Wayland support is experimental/limited).

## License

MIT
