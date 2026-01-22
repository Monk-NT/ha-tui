package views

import (
	"fmt"
	"sort"
	"strings"

	"github.com/charmbracelet/bubbles/key"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/ha-tui/ha-tui/internal/models"
	"github.com/ha-tui/ha-tui/internal/ui/styles"
)

// Constants for brightness control
const (
	brightnessStep    = 25
	maxBrightness     = 255
	defaultBrightness = 128
)

// EntityDetailKeyMap defines key bindings for the entity detail view
type EntityDetailKeyMap struct {
	Toggle       key.Binding
	TurnOn       key.Binding
	TurnOff      key.Binding
	BrightnessUp key.Binding
	BrightnessDn key.Binding
	Back         key.Binding
	Refresh      key.Binding
	Quit         key.Binding
}

// DefaultEntityDetailKeyMap returns the default key bindings
func DefaultEntityDetailKeyMap() EntityDetailKeyMap {
	return EntityDetailKeyMap{
		Toggle: key.NewBinding(
			key.WithKeys(" ", "t"),
			key.WithHelp("space/t", "toggle"),
		),
		TurnOn: key.NewBinding(
			key.WithKeys("o"),
			key.WithHelp("o", "turn on"),
		),
		TurnOff: key.NewBinding(
			key.WithKeys("f"),
			key.WithHelp("f", "turn off"),
		),
		BrightnessUp: key.NewBinding(
			key.WithKeys("+", "="),
			key.WithHelp("+", "brightness up"),
		),
		BrightnessDn: key.NewBinding(
			key.WithKeys("-", "_"),
			key.WithHelp("-", "brightness down"),
		),
		Back: key.NewBinding(
			key.WithKeys("esc", "backspace", "b"),
			key.WithHelp("esc/b", "back"),
		),
		Refresh: key.NewBinding(
			key.WithKeys("r"),
			key.WithHelp("r", "refresh"),
		),
		Quit: key.NewBinding(
			key.WithKeys("q", "ctrl+c"),
			key.WithHelp("q", "quit"),
		),
	}
}

// EntityGetter is a function type for looking up entities by ID
type EntityGetter func(entityID string) *models.Entity

// EntityDetailModel is the model for the entity detail view
type EntityDetailModel struct {
	entityID  string       // ID of entity being viewed
	getEntity EntityGetter // callback to get current entity data
	styles    *styles.Styles
	keys      EntityDetailKeyMap
	width     int
	height    int

	// Callbacks
	OnToggle        func(entityID string) tea.Cmd
	OnTurnOn        func(entityID string) tea.Cmd
	OnTurnOff       func(entityID string) tea.Cmd
	OnSetBrightness func(entityID string, brightness int) tea.Cmd
	OnRefresh       func(entityID string) tea.Cmd
	OnBack          func() tea.Cmd
}

// NewEntityDetailModel creates a new entity detail model
func NewEntityDetailModel(s *styles.Styles) *EntityDetailModel {
	return &EntityDetailModel{
		styles: s,
		keys:   DefaultEntityDetailKeyMap(),
	}
}

// SetEntityID sets the entity ID to display
func (m *EntityDetailModel) SetEntityID(entityID string) {
	m.entityID = entityID
}

// SetEntityGetter sets the function used to look up entities
func (m *EntityDetailModel) SetEntityGetter(getter EntityGetter) {
	m.getEntity = getter
}

// currentEntity returns the current entity data (fresh lookup)
func (m *EntityDetailModel) currentEntity() *models.Entity {
	if m.entityID == "" || m.getEntity == nil {
		return nil
	}
	return m.getEntity(m.entityID)
}

// HasEntity returns true if an entity is currently being viewed
func (m *EntityDetailModel) HasEntity() bool {
	return m.entityID != ""
}

// Init implements tea.Model
func (m *EntityDetailModel) Init() tea.Cmd {
	return nil
}

// Update implements tea.Model
func (m *EntityDetailModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		return m, nil

	case tea.KeyMsg:
		entity := m.currentEntity()
		if entity == nil {
			if key.Matches(msg, m.keys.Back) && m.OnBack != nil {
				return m, m.OnBack()
			}
			if key.Matches(msg, m.keys.Quit) {
				return m, tea.Quit
			}
			return m, nil
		}

		switch {
		case key.Matches(msg, m.keys.Toggle):
			if entity.IsControllable() && m.OnToggle != nil {
				return m, m.OnToggle(m.entityID)
			}

		case key.Matches(msg, m.keys.TurnOn):
			if entity.IsControllable() && m.OnTurnOn != nil {
				return m, m.OnTurnOn(m.entityID)
			}

		case key.Matches(msg, m.keys.TurnOff):
			if entity.IsControllable() && m.OnTurnOff != nil {
				return m, m.OnTurnOff(m.entityID)
			}

		case key.Matches(msg, m.keys.BrightnessUp):
			if entity.Domain() == "light" && m.OnSetBrightness != nil {
				current := entity.Brightness()
				if current < 0 {
					current = defaultBrightness
				}
				newBrightness := current + brightnessStep
				if newBrightness > maxBrightness {
					newBrightness = maxBrightness
				}
				return m, m.OnSetBrightness(m.entityID, newBrightness)
			}

		case key.Matches(msg, m.keys.BrightnessDn):
			if entity.Domain() == "light" && m.OnSetBrightness != nil {
				current := entity.Brightness()
				if current < 0 {
					current = defaultBrightness
				}
				newBrightness := current - brightnessStep
				if newBrightness < 0 {
					newBrightness = 0
				}
				return m, m.OnSetBrightness(m.entityID, newBrightness)
			}

		case key.Matches(msg, m.keys.Refresh):
			if m.OnRefresh != nil {
				return m, m.OnRefresh(m.entityID)
			}

		case key.Matches(msg, m.keys.Back):
			if m.OnBack != nil {
				return m, m.OnBack()
			}

		case key.Matches(msg, m.keys.Quit):
			return m, tea.Quit
		}
	}

	return m, nil
}

// View implements tea.Model
func (m *EntityDetailModel) View() string {
	entity := m.currentEntity()
	if entity == nil {
		return m.styles.DetailBox.Render("No entity selected")
	}

	var sections []string

	// Header
	icon := models.GetDomainIcon(entity.Domain())
	header := fmt.Sprintf("%s %s", icon, m.styles.DetailTitle.Render(entity.FriendlyName()))
	sections = append(sections, header)

	// Entity ID
	sections = append(sections, m.renderRow("Entity ID", entity.EntityID))

	// State with color
	stateStyle := m.styles.StateStyle(entity.State)
	state := entity.State
	if unit := entity.UnitOfMeasurement(); unit != "" {
		state = state + " " + unit
	}
	sections = append(sections, m.renderRow("State", stateStyle.Render(state)))

	// Domain
	sections = append(sections, m.renderRow("Domain", models.GetDomainDescription(entity.Domain())))

	// Last changed
	sections = append(sections, m.renderRow("Last Changed", entity.LastChanged.Local().Format("2006-01-02 15:04:05")))

	// Domain-specific info
	switch entity.Domain() {
	case "light":
		if bp := entity.BrightnessPercent(); bp >= 0 {
			sections = append(sections, m.renderRow("Brightness", fmt.Sprintf("%d%%", bp)))
		}
		if colorMode, ok := entity.Attributes["color_mode"].(string); ok {
			sections = append(sections, m.renderRow("Color Mode", colorMode))
		}

	case "climate":
		if temp := entity.Temperature(); temp != nil {
			unit := "°C"
			if u, ok := entity.Attributes["temperature_unit"].(string); ok {
				unit = u
			}
			sections = append(sections, m.renderRow("Temperature", fmt.Sprintf("%.1f%s", *temp, unit)))
		}
		if hvacMode, ok := entity.Attributes["hvac_mode"].(string); ok {
			sections = append(sections, m.renderRow("HVAC Mode", hvacMode))
		}

	case "cover":
		if pos, ok := entity.Attributes["current_position"].(float64); ok {
			sections = append(sections, m.renderRow("Position", fmt.Sprintf("%.0f%%", pos)))
		}

	case "media_player":
		if source, ok := entity.Attributes["source"].(string); ok {
			sections = append(sections, m.renderRow("Source", source))
		}
		if mediaTitle, ok := entity.Attributes["media_title"].(string); ok {
			sections = append(sections, m.renderRow("Now Playing", mediaTitle))
		}
	}

	// Attributes section
	sections = append(sections, "")
	sections = append(sections, m.styles.DetailTitle.Render("Attributes"))
	sections = append(sections, m.renderAttributes(entity))

	// Controls help
	sections = append(sections, "")
	sections = append(sections, m.renderControls(entity))

	content := strings.Join(sections, "\n")
	return m.styles.DetailBox.Width(m.width - 6).Render(content)
}

func (m *EntityDetailModel) renderRow(label, value string) string {
	return fmt.Sprintf("%s %s",
		m.styles.DetailLabel.Render(label+":"),
		m.styles.DetailValue.Render(value),
	)
}

func (m *EntityDetailModel) renderAttributes(entity *models.Entity) string {
	if entity == nil || len(entity.Attributes) == 0 {
		return m.styles.DetailValue.Render("(none)")
	}

	// Get sorted keys
	keys := make([]string, 0, len(entity.Attributes))
	for k := range entity.Attributes {
		// Skip common attributes already shown
		if k == "friendly_name" || k == "unit_of_measurement" {
			continue
		}
		keys = append(keys, k)
	}
	sort.Strings(keys)

	// Limit to first 10 attributes
	maxAttrs := 10
	if len(keys) > maxAttrs {
		keys = keys[:maxAttrs]
	}

	var lines []string
	for _, k := range keys {
		v := entity.Attributes[k]
		valueStr := formatAttributeValue(v)
		// Truncate long values
		if len(valueStr) > 40 {
			valueStr = valueStr[:37] + "..."
		}
		line := fmt.Sprintf("  %s: %s",
			m.styles.DetailAttribute.Render(k),
			m.styles.DetailValue.Render(valueStr),
		)
		lines = append(lines, line)
	}

	if len(entity.Attributes) > maxAttrs {
		lines = append(lines, fmt.Sprintf("  ... and %d more", len(entity.Attributes)-maxAttrs))
	}

	return strings.Join(lines, "\n")
}

func (m *EntityDetailModel) renderControls(entity *models.Entity) string {
	if entity == nil || !entity.IsControllable() {
		return ""
	}

	var controls []string

	switch entity.Domain() {
	case "light":
		controls = []string{
			m.styles.HelpKey.Render("space") + " toggle",
			m.styles.HelpKey.Render("+/-") + " brightness",
			m.styles.HelpKey.Render("o") + " on",
			m.styles.HelpKey.Render("f") + " off",
		}
	case "switch", "input_boolean", "fan":
		controls = []string{
			m.styles.HelpKey.Render("space") + " toggle",
			m.styles.HelpKey.Render("o") + " on",
			m.styles.HelpKey.Render("f") + " off",
		}
	case "cover":
		controls = []string{
			m.styles.HelpKey.Render("o") + " open",
			m.styles.HelpKey.Render("f") + " close",
		}
	case "scene", "script":
		controls = []string{
			m.styles.HelpKey.Render("space") + " activate",
		}
	default:
		controls = []string{
			m.styles.HelpKey.Render("space") + " toggle",
		}
	}

	controls = append(controls, m.styles.HelpKey.Render("r")+" refresh")
	controls = append(controls, m.styles.HelpKey.Render("esc")+" back")

	return lipgloss.NewStyle().
		Foreground(styles.ColorTextMuted).
		Render("Controls: " + strings.Join(controls, " | "))
}

func formatAttributeValue(v interface{}) string {
	switch val := v.(type) {
	case string:
		return val
	case float64:
		if val == float64(int(val)) {
			return fmt.Sprintf("%d", int(val))
		}
		return fmt.Sprintf("%.2f", val)
	case bool:
		if val {
			return "true"
		}
		return "false"
	case []interface{}:
		if len(val) == 0 {
			return "[]"
		}
		items := make([]string, 0, len(val))
		for _, item := range val {
			items = append(items, formatAttributeValue(item))
		}
		return "[" + strings.Join(items, ", ") + "]"
	case map[string]interface{}:
		return "{...}"
	case nil:
		return "null"
	default:
		return fmt.Sprintf("%v", v)
	}
}
