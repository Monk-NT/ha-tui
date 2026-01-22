package ui

import (
	"fmt"
	"strings"
	"time"

	"github.com/charmbracelet/bubbles/key"
	"github.com/charmbracelet/bubbles/spinner"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/ha-tui/ha-tui/internal/api"
	"github.com/ha-tui/ha-tui/internal/config"
	"github.com/ha-tui/ha-tui/internal/models"
	"github.com/ha-tui/ha-tui/internal/ui/styles"
	"github.com/ha-tui/ha-tui/internal/ui/views"
)

// View represents the current view
type View int

const (
	ViewList View = iota
	ViewDetail
)

// AppKeyMap defines global key bindings
type AppKeyMap struct {
	Help key.Binding
	Quit key.Binding
}

// DefaultAppKeyMap returns the default global key bindings
func DefaultAppKeyMap() AppKeyMap {
	return AppKeyMap{
		Help: key.NewBinding(
			key.WithKeys("?"),
			key.WithHelp("?", "help"),
		),
		Quit: key.NewBinding(
			key.WithKeys("q", "ctrl+c"),
			key.WithHelp("q", "quit"),
		),
	}
}

// Constants
const (
	actionRefreshDelay    = 200 * time.Millisecond
	statusDisplayDuration = 5 * time.Second
)

// Messages
type (
	// EntitiesLoadedMsg is sent when entities are loaded
	EntitiesLoadedMsg struct {
		Entities []models.Entity
	}

	// EntityUpdatedMsg is sent when a single entity is updated
	EntityUpdatedMsg struct {
		Entity *models.Entity
	}

	// ErrorMsg is sent when an error occurs
	ErrorMsg struct {
		Error error
	}

	// StatusMsg is sent to display a status message
	StatusMsg struct {
		Message string
		IsError bool
	}

	// RefreshTickMsg is sent periodically to refresh data
	RefreshTickMsg struct{}

	// HAConfigLoadedMsg is sent when HA config is loaded
	HAConfigLoadedMsg struct {
		Config *api.HAConfig
	}

	// ActionSuccessMsg is sent when an entity action succeeds
	ActionSuccessMsg struct {
		EntityID string
		Message  string
	}

	// DelayedRefreshMsg triggers a delayed entity refresh
	DelayedRefreshMsg struct {
		EntityID string
	}

	// ActionStartedMsg indicates an action has started for an entity.
	// The handler will trigger the actual API call via ExecuteActionMsg.
	ActionStartedMsg struct {
		EntityID   string
		Action     ActionType
		Brightness int // Only used for SetBrightness action
	}
)

// ActionType represents the type of action to perform on an entity
type ActionType int

const (
	ActionToggle ActionType = iota
	ActionTurnOn
	ActionTurnOff
	ActionSetBrightness
)

// String returns a human-readable description of the action
func (a ActionType) String() string {
	switch a {
	case ActionToggle:
		return "Toggling"
	case ActionTurnOn:
		return "Turning on"
	case ActionTurnOff:
		return "Turning off"
	case ActionSetBrightness:
		return "Setting brightness"
	default:
		return "Unknown action"
	}
}

// App is the main application model
type App struct {
	client   *api.Client
	config   *config.Config
	haConfig *api.HAConfig
	styles   *styles.Styles
	keys     AppKeyMap

	// Views
	currentView View
	listView    *views.EntityListModel
	detailView  *views.EntityDetailModel

	// State
	entities       []models.Entity
	loading        bool
	pendingActions map[string]bool // entityID -> action in progress
	spinner        spinner.Model
	showHelp       bool
	statusMsg      string
	statusError    bool
	statusExpiry   time.Time

	// Dimensions
	width  int
	height int
}

// NewApp creates a new application
func NewApp(cfg *config.Config) *App {
	client := api.NewClient(cfg)
	s := styles.Default()

	// Create spinner
	sp := spinner.New()
	sp.Spinner = spinner.Dot
	sp.Style = lipgloss.NewStyle().Foreground(styles.ColorPrimary)

	// Create views
	listView := views.NewEntityListModel(s)
	detailView := views.NewEntityDetailModel(s)

	app := &App{
		client:         client,
		config:         cfg,
		styles:         s,
		keys:           DefaultAppKeyMap(),
		currentView:    ViewList,
		listView:       listView,
		detailView:     detailView,
		spinner:        sp,
		loading:        true,
		pendingActions: make(map[string]bool),
	}

	// Set up callbacks
	app.setupCallbacks()

	// Set up entity getter for detail view
	app.detailView.SetEntityGetter(app.getEntityByID)

	return app
}

// getEntityByID returns a copy of the entity with the given ID from the current entity list.
// Returns a copy (not a pointer to the slice) to avoid invalidation when the slice is replaced.
func (a *App) getEntityByID(entityID string) *models.Entity {
	for i := range a.entities {
		if a.entities[i].EntityID == entityID {
			entity := a.entities[i] // explicit copy
			return &entity
		}
	}
	return nil
}

// isActionPending returns true if an action is in progress for the entity
func (a *App) isActionPending(entityID string) bool {
	return a.pendingActions[entityID]
}

func (a *App) setupCallbacks() {
	// List view callbacks
	a.listView.OnSelect = func(entity *models.Entity) tea.Cmd {
		a.detailView.SetEntityID(entity.EntityID)
		a.currentView = ViewDetail
		return nil
	}

	a.listView.OnToggle = func(entityID string) tea.Cmd {
		return a.toggleEntity(entityID)
	}

	a.listView.OnRefresh = func() tea.Cmd {
		return a.loadEntities()
	}

	a.listView.OnBack = func() tea.Cmd {
		return tea.Quit
	}

	// Detail view callbacks
	a.detailView.OnToggle = func(entityID string) tea.Cmd {
		return a.toggleEntity(entityID)
	}

	a.detailView.OnTurnOn = func(entityID string) tea.Cmd {
		return a.turnOnEntity(entityID)
	}

	a.detailView.OnTurnOff = func(entityID string) tea.Cmd {
		return a.turnOffEntity(entityID)
	}

	a.detailView.OnSetBrightness = func(entityID string, brightness int) tea.Cmd {
		return a.setBrightness(entityID, brightness)
	}

	a.detailView.OnRefresh = func(entityID string) tea.Cmd {
		return a.refreshEntity(entityID)
	}

	a.detailView.OnBack = func() tea.Cmd {
		a.currentView = ViewList
		return nil
	}
}

// Init implements tea.Model
func (a *App) Init() tea.Cmd {
	return tea.Batch(
		a.spinner.Tick,
		a.loadEntities(),
		a.loadHAConfig(),
		a.startRefreshTicker(),
	)
}

// Update implements tea.Model
func (a *App) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmds []tea.Cmd

	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		a.width = msg.Width
		a.height = msg.Height

		// Pass to views
		a.listView.Update(msg)
		a.detailView.Update(msg)
		return a, nil

	case tea.KeyMsg:
		// Global keys
		switch {
		case key.Matches(msg, a.keys.Help):
			a.showHelp = !a.showHelp
			return a, nil
		case key.Matches(msg, a.keys.Quit):
			return a, tea.Quit
		}

	case spinner.TickMsg:
		if a.loading {
			var cmd tea.Cmd
			a.spinner, cmd = a.spinner.Update(msg)
			cmds = append(cmds, cmd)
		}

	case EntitiesLoadedMsg:
		a.loading = false
		// Make defensive copy of entities slice
		a.entities = make([]models.Entity, len(msg.Entities))
		copy(a.entities, msg.Entities)
		a.listView.SetEntities(a.entities)
		return a, nil

	case EntityUpdatedMsg:
		// Update entity in list
		for i, e := range a.entities {
			if e.EntityID == msg.Entity.EntityID {
				a.entities[i] = *msg.Entity
				break
			}
		}
		a.listView.SetEntities(a.entities)

		// Detail view will automatically show updated data via getEntityByID
		// No need to explicitly update it since it looks up fresh data on each render
		return a, nil

	case ErrorMsg:
		a.loading = false
		// Clear any pending actions (we don't know which one failed, so clear all)
		a.pendingActions = make(map[string]bool)
		a.listView.SetPendingActions(a.pendingActions)
		a.setStatus(fmt.Sprintf("Error: %v", msg.Error), true)
		return a, nil

	case StatusMsg:
		a.setStatus(msg.Message, msg.IsError)
		return a, nil

	case HAConfigLoadedMsg:
		a.haConfig = msg.Config
		return a, nil

	case ActionStartedMsg:
		a.pendingActions[msg.EntityID] = true
		a.listView.SetPendingActions(a.pendingActions)
		a.setStatus(msg.Action.String()+"...", false)
		// Chain the actual API call - this ensures the loading state is set first
		return a, a.executeAction(msg.EntityID, msg.Action, msg.Brightness)

	case ActionSuccessMsg:
		delete(a.pendingActions, msg.EntityID)
		a.listView.SetPendingActions(a.pendingActions)
		a.setStatus(msg.Message, false)
		return a, tea.Tick(actionRefreshDelay, func(t time.Time) tea.Msg {
			return DelayedRefreshMsg{EntityID: msg.EntityID}
		})

	case DelayedRefreshMsg:
		return a, a.refreshEntity(msg.EntityID)

	case RefreshTickMsg:
		if a.config.RefreshInterval > 0 {
			cmds = append(cmds, a.loadEntities(), a.startRefreshTicker())
		}
		return a, tea.Batch(cmds...)
	}

	// Update current view
	switch a.currentView {
	case ViewList:
		_, cmd := a.listView.Update(msg)
		cmds = append(cmds, cmd)
	case ViewDetail:
		_, cmd := a.detailView.Update(msg)
		cmds = append(cmds, cmd)
	}

	return a, tea.Batch(cmds...)
}

// View implements tea.Model
func (a *App) View() string {
	var b strings.Builder

	// Header
	b.WriteString(a.renderHeader())
	b.WriteString("\n")

	// Main content
	if a.loading && len(a.entities) == 0 {
		b.WriteString(a.renderLoading())
	} else {
		switch a.currentView {
		case ViewList:
			b.WriteString(a.listView.View())
		case ViewDetail:
			b.WriteString(a.detailView.View())
		}
	}

	// Status bar
	b.WriteString("\n")
	b.WriteString(a.renderStatusBar())

	// Help
	if a.showHelp {
		b.WriteString("\n")
		b.WriteString(a.renderHelp())
	}

	return a.styles.App.Render(b.String())
}

func (a *App) renderHeader() string {
	title := a.styles.HeaderTitle.Render("Home Assistant TUI")

	subtitle := ""
	if a.haConfig != nil {
		subtitle = a.styles.HeaderSubtitle.Render(
			fmt.Sprintf("%s | HA %s", a.haConfig.LocationName, a.haConfig.Version),
		)
	}

	entityCount := ""
	if len(a.entities) > 0 {
		entityCount = a.styles.HeaderSubtitle.Render(
			fmt.Sprintf(" | %d entities", len(a.entities)),
		)
	}

	loading := ""
	if a.loading {
		loading = " " + a.spinner.View()
	}

	return a.styles.Header.Width(a.width - 4).Render(
		title + " " + subtitle + entityCount + loading,
	)
}

func (a *App) renderLoading() string {
	return lipgloss.NewStyle().
		Padding(2).
		Render(a.spinner.View() + " Loading entities...")
}

func (a *App) renderStatusBar() string {
	var status string

	// Check for expiry
	if a.statusMsg != "" && time.Now().Before(a.statusExpiry) {
		if a.statusError {
			status = a.styles.StatusError.Render(a.statusMsg)
		} else {
			status = a.styles.StatusSuccess.Render(a.statusMsg)
		}
	} else {
		// Default status
		status = a.styles.StatusText.Render("Press ? for help")
	}

	return a.styles.StatusBar.Render(status)
}

func (a *App) renderHelp() string {
	bindings := [][]string{
		{"j/k", "navigate"},
		{"enter", "select"},
		{"space", "toggle"},
		{"/", "filter"},
		{"r", "refresh"},
		{"q", "quit"},
	}
	return a.styles.RenderHelp(bindings)
}

func (a *App) setStatus(msg string, isError bool) {
	a.statusMsg = msg
	a.statusError = isError
	a.statusExpiry = time.Now().Add(statusDisplayDuration)
}

// Commands

func (a *App) loadEntities() tea.Cmd {
	return func() tea.Msg {
		entities, err := a.client.GetStates()
		if err != nil {
			return ErrorMsg{Error: err}
		}
		return EntitiesLoadedMsg{Entities: entities}
	}
}

func (a *App) loadHAConfig() tea.Cmd {
	return func() tea.Msg {
		cfg, err := a.client.GetConfig()
		if err != nil {
			// Non-fatal, just log
			return StatusMsg{Message: "Could not load HA config", IsError: true}
		}
		return HAConfigLoadedMsg{Config: cfg}
	}
}

func (a *App) refreshEntity(entityID string) tea.Cmd {
	return func() tea.Msg {
		entity, err := a.client.GetState(entityID)
		if err != nil {
			return ErrorMsg{Error: err}
		}
		return EntityUpdatedMsg{Entity: entity}
	}
}

// toggleEntity initiates a toggle action for the entity.
// Returns a command that sends ActionStartedMsg, which then triggers the API call.
func (a *App) toggleEntity(entityID string) tea.Cmd {
	return func() tea.Msg {
		return ActionStartedMsg{EntityID: entityID, Action: ActionToggle}
	}
}

// turnOnEntity initiates a turn-on action for the entity.
func (a *App) turnOnEntity(entityID string) tea.Cmd {
	return func() tea.Msg {
		return ActionStartedMsg{EntityID: entityID, Action: ActionTurnOn}
	}
}

// turnOffEntity initiates a turn-off action for the entity.
func (a *App) turnOffEntity(entityID string) tea.Cmd {
	return func() tea.Msg {
		return ActionStartedMsg{EntityID: entityID, Action: ActionTurnOff}
	}
}

// setBrightness initiates a brightness change action for the entity.
func (a *App) setBrightness(entityID string, brightness int) tea.Cmd {
	return func() tea.Msg {
		return ActionStartedMsg{EntityID: entityID, Action: ActionSetBrightness, Brightness: brightness}
	}
}

// executeAction performs the actual API call for an action.
// This is called from the ActionStartedMsg handler to ensure proper sequencing.
func (a *App) executeAction(entityID string, action ActionType, brightness int) tea.Cmd {
	return func() tea.Msg {
		var err error
		var successMsg string

		switch action {
		case ActionToggle:
			err = a.client.Toggle(entityID)
			successMsg = "Toggled"
		case ActionTurnOn:
			err = a.client.TurnOn(entityID)
			successMsg = "Turned on"
		case ActionTurnOff:
			err = a.client.TurnOff(entityID)
			successMsg = "Turned off"
		case ActionSetBrightness:
			err = a.client.SetBrightness(entityID, brightness)
			successMsg = "Brightness set"
		}

		if err != nil {
			return ErrorMsg{Error: err}
		}
		return ActionSuccessMsg{EntityID: entityID, Message: successMsg}
	}
}

func (a *App) startRefreshTicker() tea.Cmd {
	if a.config.RefreshInterval <= 0 {
		return nil
	}

	return tea.Tick(time.Duration(a.config.RefreshInterval)*time.Second, func(t time.Time) tea.Msg {
		return RefreshTickMsg{}
	})
}
