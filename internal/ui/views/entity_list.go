package views

import (
	"fmt"
	"sort"
	"strings"

	"github.com/charmbracelet/bubbles/key"
	"github.com/charmbracelet/bubbles/list"
	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/ha-tui/ha-tui/internal/models"
	"github.com/ha-tui/ha-tui/internal/ui/styles"
)

// Layout constants
const (
	listHeaderHeight    = 3 // Title and spacing
	listStatusBarHeight = 2 // Status bar at bottom
	listPadding         = 2 // Vertical padding
	listHorizontalPad   = 4 // Horizontal padding
)

// EntityItem implements list.Item for entities
type EntityItem struct {
	Entity    models.Entity
	IsPending bool // True if an action is in progress for this entity
}

func (i EntityItem) Title() string {
	if i.IsPending {
		return i.Entity.FriendlyName() + " [...]"
	}
	return i.Entity.FriendlyName()
}

func (i EntityItem) Description() string {
	if i.IsPending {
		return fmt.Sprintf("%s | updating...", i.Entity.EntityID)
	}
	state := i.Entity.State
	if unit := i.Entity.UnitOfMeasurement(); unit != "" {
		state = state + " " + unit
	}
	return fmt.Sprintf("%s | %s", i.Entity.EntityID, state)
}

func (i EntityItem) FilterValue() string {
	return i.Entity.FriendlyName() + " " + i.Entity.EntityID
}

// EntityListKeyMap defines key bindings for the entity list
type EntityListKeyMap struct {
	Toggle      key.Binding
	Enter       key.Binding
	Filter      key.Binding
	ClearFilter key.Binding
	Refresh     key.Binding
	Back        key.Binding
	Quit        key.Binding
	Help        key.Binding
}

// DefaultEntityListKeyMap returns the default key bindings
func DefaultEntityListKeyMap() EntityListKeyMap {
	return EntityListKeyMap{
		Toggle: key.NewBinding(
			key.WithKeys(" ", "t"),
			key.WithHelp("space/t", "toggle"),
		),
		Enter: key.NewBinding(
			key.WithKeys("enter"),
			key.WithHelp("enter", "details"),
		),
		Filter: key.NewBinding(
			key.WithKeys("/"),
			key.WithHelp("/", "filter"),
		),
		ClearFilter: key.NewBinding(
			key.WithKeys("esc"),
			key.WithHelp("esc", "clear filter"),
		),
		Refresh: key.NewBinding(
			key.WithKeys("r"),
			key.WithHelp("r", "refresh"),
		),
		Back: key.NewBinding(
			key.WithKeys("backspace", "b"),
			key.WithHelp("b", "back"),
		),
		Quit: key.NewBinding(
			key.WithKeys("q", "ctrl+c"),
			key.WithHelp("q", "quit"),
		),
		Help: key.NewBinding(
			key.WithKeys("?"),
			key.WithHelp("?", "help"),
		),
	}
}

// EntityListModel is the model for the entity list view
type EntityListModel struct {
	list           list.Model
	entities       []models.Entity
	filtered       []models.Entity
	pendingActions map[string]bool // entityID -> action in progress
	filterInput    textinput.Model
	filtering      bool
	filterText     string
	domain         string // "" for all, or specific domain
	styles         *styles.Styles
	keys           EntityListKeyMap
	width          int
	height         int

	// Callbacks
	OnSelect  func(entity *models.Entity) tea.Cmd
	OnToggle  func(entityID string) tea.Cmd
	OnRefresh func() tea.Cmd
	OnBack    func() tea.Cmd
}

// NewEntityListModel creates a new entity list model
func NewEntityListModel(s *styles.Styles) *EntityListModel {
	// Create filter input
	ti := textinput.New()
	ti.Placeholder = "Filter entities..."
	ti.CharLimit = 50

	// Create list delegate
	delegate := list.NewDefaultDelegate()
	delegate.Styles.SelectedTitle = delegate.Styles.SelectedTitle.
		Foreground(styles.ColorPrimary).
		BorderForeground(styles.ColorPrimary)
	delegate.Styles.SelectedDesc = delegate.Styles.SelectedDesc.
		Foreground(styles.ColorSecondary).
		BorderForeground(styles.ColorPrimary)

	// Create list
	l := list.New([]list.Item{}, delegate, 0, 0)
	l.Title = "Entities"
	l.SetShowStatusBar(true)
	l.SetFilteringEnabled(true)
	l.Styles.Title = s.ListTitle

	return &EntityListModel{
		list:        l,
		filterInput: ti,
		styles:      s,
		keys:        DefaultEntityListKeyMap(),
	}
}

// SetEntities updates the entities in the list
func (m *EntityListModel) SetEntities(entities []models.Entity) {
	m.entities = entities
	m.applyFilter()
}

// SetPendingActions updates which entities have pending actions
func (m *EntityListModel) SetPendingActions(pending map[string]bool) {
	m.pendingActions = pending
	m.applyFilter() // Re-render items with updated pending state
}

// SetDomain sets the domain filter
func (m *EntityListModel) SetDomain(domain string) {
	m.domain = domain
	m.applyFilter()
}

func (m *EntityListModel) applyFilter() {
	m.filtered = m.entities

	// Filter by domain if set
	if m.domain != "" {
		var domainFiltered []models.Entity
		for _, e := range m.filtered {
			if e.Domain() == m.domain {
				domainFiltered = append(domainFiltered, e)
			}
		}
		m.filtered = domainFiltered
	}

	// Filter by search text
	if m.filterText != "" {
		search := strings.ToLower(m.filterText)
		var textFiltered []models.Entity
		for _, e := range m.filtered {
			name := strings.ToLower(e.FriendlyName())
			id := strings.ToLower(e.EntityID)
			if strings.Contains(name, search) || strings.Contains(id, search) {
				textFiltered = append(textFiltered, e)
			}
		}
		m.filtered = textFiltered
	}

	// Sort by domain then name
	sort.Slice(m.filtered, func(i, j int) bool {
		if m.filtered[i].Domain() != m.filtered[j].Domain() {
			return m.filtered[i].Domain() < m.filtered[j].Domain()
		}
		return m.filtered[i].FriendlyName() < m.filtered[j].FriendlyName()
	})

	// Update list items
	items := make([]list.Item, len(m.filtered))
	for i, e := range m.filtered {
		isPending := m.pendingActions != nil && m.pendingActions[e.EntityID]
		items[i] = EntityItem{Entity: e, IsPending: isPending}
	}
	m.list.SetItems(items)

	// Update title
	title := "Entities"
	if m.domain != "" {
		title = models.GetDomainDescription(m.domain)
	}
	if m.filterText != "" {
		title += fmt.Sprintf(" (filtered: %s)", m.filterText)
	}
	m.list.Title = title
}

// SelectedEntity returns the currently selected entity
func (m *EntityListModel) SelectedEntity() *models.Entity {
	if item, ok := m.list.SelectedItem().(EntityItem); ok {
		entity := item.Entity // explicit copy to ensure heap allocation
		return &entity
	}
	return nil
}

// Init implements tea.Model
func (m *EntityListModel) Init() tea.Cmd {
	return nil
}

// Update implements tea.Model
func (m *EntityListModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmds []tea.Cmd

	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		// Calculate available space for list
		availableHeight := msg.Height - listHeaderHeight - listStatusBarHeight - listPadding
		if m.filtering {
			availableHeight -= 2 // Account for filter input
		}
		m.list.SetSize(msg.Width-listHorizontalPad, availableHeight)
		return m, nil

	case tea.KeyMsg:
		// Handle filter input
		if m.filtering {
			switch {
			case key.Matches(msg, m.keys.ClearFilter):
				m.filtering = false
				m.filterInput.Blur()
				return m, nil
			case msg.Type == tea.KeyEnter:
				m.filtering = false
				m.filterText = m.filterInput.Value()
				m.filterInput.Blur()
				m.applyFilter()
				return m, nil
			default:
				var cmd tea.Cmd
				m.filterInput, cmd = m.filterInput.Update(msg)
				return m, cmd
			}
		}

		// Handle normal key bindings
		switch {
		case key.Matches(msg, m.keys.Toggle):
			if entity := m.SelectedEntity(); entity != nil && entity.IsControllable() {
				if m.OnToggle != nil {
					return m, m.OnToggle(entity.EntityID)
				}
			}
			return m, nil

		case key.Matches(msg, m.keys.Enter):
			if entity := m.SelectedEntity(); entity != nil {
				if m.OnSelect != nil {
					return m, m.OnSelect(entity)
				}
			}
			return m, nil

		case key.Matches(msg, m.keys.Filter):
			m.filtering = true
			m.filterInput.Focus()
			return m, textinput.Blink

		case key.Matches(msg, m.keys.ClearFilter):
			if m.filterText != "" {
				m.filterText = ""
				m.filterInput.SetValue("")
				m.applyFilter()
				return m, nil
			}
			if m.OnBack != nil {
				return m, m.OnBack()
			}
			return m, nil

		case key.Matches(msg, m.keys.Refresh):
			if m.OnRefresh != nil {
				return m, m.OnRefresh()
			}
			return m, nil

		case key.Matches(msg, m.keys.Back):
			if m.OnBack != nil {
				return m, m.OnBack()
			}
			return m, nil

		case key.Matches(msg, m.keys.Quit):
			return m, tea.Quit
		}
	}

	// Update list
	var cmd tea.Cmd
	m.list, cmd = m.list.Update(msg)
	cmds = append(cmds, cmd)

	return m, tea.Batch(cmds...)
}

// View implements tea.Model
func (m *EntityListModel) View() string {
	var b strings.Builder

	// Filter input
	if m.filtering {
		b.WriteString(m.styles.FilterPrompt.Render("Filter: "))
		b.WriteString(m.filterInput.View())
		b.WriteString("\n\n")
	}

	// List
	b.WriteString(m.list.View())

	return b.String()
}

// RenderEntityRow renders a single entity row with state indicator.
// This is available for custom list rendering if the default delegate is not suitable.
// Currently unused - the list uses bubbles/list's default delegate.
func RenderEntityRow(entity *models.Entity, s *styles.Styles, selected bool) string {
	// State indicator
	var stateIndicator string
	var stateStyle lipgloss.Style

	switch {
	case entity.IsUnavailable() || entity.IsUnknown():
		stateIndicator = "?"
		stateStyle = s.EntityUnavailable
	case entity.IsOn():
		stateIndicator = "*"
		stateStyle = s.EntityOn
	case entity.IsOff():
		stateIndicator = "o"
		stateStyle = s.EntityOff
	default:
		stateIndicator = "-"
		stateStyle = s.EntityState
	}

	// Build row
	prefix := "  "
	if selected {
		prefix = "> "
	}

	icon := models.GetDomainIcon(entity.Domain())
	name := entity.FriendlyName()
	state := entity.State

	if unit := entity.UnitOfMeasurement(); unit != "" {
		state = state + " " + unit
	}

	row := fmt.Sprintf("%s%s %s %s  %s",
		prefix,
		stateStyle.Render(stateIndicator),
		icon,
		s.EntityName.Render(name),
		s.EntityState.Render(state),
	)

	if selected {
		row = s.ListItemActive.Render(row)
	}

	return row
}
