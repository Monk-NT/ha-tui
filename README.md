# ha-tui

This was vibe-coded during one slow morning.

A terminal user interface for Home Assistant.

## Installation

```bash
go install github.com/ha-tui/ha-tui@latest
```

Or build from source:

```bash
git clone https://github.com/ha-tui/ha-tui.git
cd ha-tui
go build -o ha-tui
```

## Configuration

Run the interactive setup:

```bash
ha-tui --setup
```

This creates a config file at `~/.config/ha-tui/config.yaml`.

You'll need a Long-Lived Access Token from Home Assistant:
1. Go to your HA profile page
2. Security -> Long-Lived Access Tokens
3. Create Token

For better security, use the `HA_TOKEN` environment variable instead of storing the token in the config file.

## Usage

```bash
ha-tui              # Start the TUI
ha-tui --setup      # Run interactive setup
ha-tui --version    # Show version
ha-tui --config /path/to/config.yaml  # Use custom config
ha-tui --skip-check # Skip connection check at startup
```
