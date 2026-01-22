package styles

import (
	"github.com/charmbracelet/lipgloss"
)

// Color palette
var (
	ColorPrimary    = lipgloss.Color("#03a9f4") // Home Assistant blue
	ColorSecondary  = lipgloss.Color("#87ceeb")
	ColorSuccess    = lipgloss.Color("#4caf50")
	ColorWarning    = lipgloss.Color("#ff9800")
	ColorDanger     = lipgloss.Color("#f44336")
	ColorMuted      = lipgloss.Color("#666666")
	ColorBackground = lipgloss.Color("#1a1a2e")
	ColorSurface    = lipgloss.Color("#16213e")
	ColorText       = lipgloss.Color("#ffffff")
	ColorTextMuted  = lipgloss.Color("#888888")
)

// Styles holds all the UI styles
type Styles struct {
	App            lipgloss.Style
	Header         lipgloss.Style
	HeaderTitle    lipgloss.Style
	HeaderSubtitle lipgloss.Style
	StatusBar      lipgloss.Style
	StatusText     lipgloss.Style
	StatusError    lipgloss.Style
	StatusSuccess  lipgloss.Style

	// List styles
	List           lipgloss.Style
	ListItem       lipgloss.Style
	ListItemActive lipgloss.Style
	ListTitle      lipgloss.Style

	// Entity styles
	EntityOn          lipgloss.Style
	EntityOff         lipgloss.Style
	EntityUnavailable lipgloss.Style
	EntityName        lipgloss.Style
	EntityState       lipgloss.Style
	EntityDomain      lipgloss.Style

	// Detail view styles
	DetailBox       lipgloss.Style
	DetailTitle     lipgloss.Style
	DetailLabel     lipgloss.Style
	DetailValue     lipgloss.Style
	DetailAttribute lipgloss.Style

	// Help styles
	Help        lipgloss.Style
	HelpKey     lipgloss.Style
	HelpDesc    lipgloss.Style
	HelpDivider lipgloss.Style

	// Dialog/popup styles
	Dialog       lipgloss.Style
	DialogTitle  lipgloss.Style
	DialogButton lipgloss.Style

	// Filter/search styles
	FilterInput  lipgloss.Style
	FilterPrompt lipgloss.Style

	// Tab styles
	Tab       lipgloss.Style
	TabActive lipgloss.Style
}

// Default returns the default UI styles
func Default() *Styles {
	return &Styles{
		App: lipgloss.NewStyle().
			Padding(1, 2),

		Header: lipgloss.NewStyle().
			BorderStyle(lipgloss.RoundedBorder()).
			BorderForeground(ColorPrimary).
			Padding(0, 1).
			MarginBottom(1),

		HeaderTitle: lipgloss.NewStyle().
			Bold(true).
			Foreground(ColorPrimary),

		HeaderSubtitle: lipgloss.NewStyle().
			Foreground(ColorTextMuted),

		StatusBar: lipgloss.NewStyle().
			Padding(0, 1).
			MarginTop(1),

		StatusText: lipgloss.NewStyle().
			Foreground(ColorTextMuted),

		StatusError: lipgloss.NewStyle().
			Foreground(ColorDanger),

		StatusSuccess: lipgloss.NewStyle().
			Foreground(ColorSuccess),

		List: lipgloss.NewStyle().
			Padding(0, 1),

		ListItem: lipgloss.NewStyle().
			PaddingLeft(2),

		ListItemActive: lipgloss.NewStyle().
			PaddingLeft(1).
			Foreground(ColorPrimary).
			Bold(true).
			SetString("> "),

		ListTitle: lipgloss.NewStyle().
			Bold(true).
			Foreground(ColorPrimary).
			MarginBottom(1),

		EntityOn: lipgloss.NewStyle().
			Foreground(ColorSuccess),

		EntityOff: lipgloss.NewStyle().
			Foreground(ColorMuted),

		EntityUnavailable: lipgloss.NewStyle().
			Foreground(ColorDanger),

		EntityName: lipgloss.NewStyle().
			Bold(true),

		EntityState: lipgloss.NewStyle().
			Foreground(ColorTextMuted),

		EntityDomain: lipgloss.NewStyle().
			Foreground(ColorSecondary).
			Italic(true),

		DetailBox: lipgloss.NewStyle().
			BorderStyle(lipgloss.RoundedBorder()).
			BorderForeground(ColorPrimary).
			Padding(1, 2).
			MarginTop(1),

		DetailTitle: lipgloss.NewStyle().
			Bold(true).
			Foreground(ColorPrimary).
			MarginBottom(1),

		DetailLabel: lipgloss.NewStyle().
			Foreground(ColorTextMuted).
			Width(20),

		DetailValue: lipgloss.NewStyle().
			Foreground(ColorText),

		DetailAttribute: lipgloss.NewStyle().
			Foreground(ColorSecondary),

		Help: lipgloss.NewStyle().
			Padding(0, 1).
			Foreground(ColorTextMuted),

		HelpKey: lipgloss.NewStyle().
			Foreground(ColorPrimary).
			Bold(true),

		HelpDesc: lipgloss.NewStyle().
			Foreground(ColorTextMuted),

		HelpDivider: lipgloss.NewStyle().
			Foreground(ColorMuted).
			SetString(" | "),

		Dialog: lipgloss.NewStyle().
			BorderStyle(lipgloss.RoundedBorder()).
			BorderForeground(ColorPrimary).
			Padding(1, 2).
			Align(lipgloss.Center),

		DialogTitle: lipgloss.NewStyle().
			Bold(true).
			Foreground(ColorPrimary).
			MarginBottom(1),

		DialogButton: lipgloss.NewStyle().
			Padding(0, 2).
			Background(ColorPrimary).
			Foreground(ColorText),

		FilterInput: lipgloss.NewStyle().
			BorderStyle(lipgloss.NormalBorder()).
			BorderForeground(ColorPrimary).
			Padding(0, 1),

		FilterPrompt: lipgloss.NewStyle().
			Foreground(ColorPrimary),

		Tab: lipgloss.NewStyle().
			Padding(0, 2).
			Foreground(ColorTextMuted),

		TabActive: lipgloss.NewStyle().
			Padding(0, 2).
			Foreground(ColorPrimary).
			Bold(true).
			Underline(true),
	}
}

// StateStyle returns the appropriate style for an entity state
func (s *Styles) StateStyle(state string) lipgloss.Style {
	switch state {
	case "on":
		return s.EntityOn
	case "off":
		return s.EntityOff
	case "unavailable", "unknown":
		return s.EntityUnavailable
	default:
		return s.EntityState
	}
}

// RenderHelp renders help text with key bindings
func (s *Styles) RenderHelp(bindings [][]string) string {
	var parts []string
	for _, binding := range bindings {
		if len(binding) >= 2 {
			part := s.HelpKey.Render(binding[0]) + " " + s.HelpDesc.Render(binding[1])
			parts = append(parts, part)
		}
	}

	result := ""
	for i, part := range parts {
		if i > 0 {
			result += s.HelpDivider.String()
		}
		result += part
	}

	return s.Help.Render(result)
}
