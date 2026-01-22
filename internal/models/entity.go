package models

import (
	"fmt"
	"strings"
	"time"
)

// Entity represents a Home Assistant entity state
type Entity struct {
	EntityID    string                 `json:"entity_id"`
	State       string                 `json:"state"`
	Attributes  map[string]interface{} `json:"attributes"`
	LastChanged time.Time              `json:"last_changed"`
	LastUpdated time.Time              `json:"last_updated"`
}

// Domain returns the domain part of the entity ID (e.g., "light" from "light.living_room")
func (e *Entity) Domain() string {
	parts := strings.SplitN(e.EntityID, ".", 2)
	if len(parts) > 0 {
		return parts[0]
	}
	return ""
}

// ObjectID returns the object ID part of the entity ID (e.g., "living_room" from "light.living_room")
func (e *Entity) ObjectID() string {
	parts := strings.SplitN(e.EntityID, ".", 2)
	if len(parts) > 1 {
		return parts[1]
	}
	return ""
}

// FriendlyName returns the friendly name from attributes, or the object ID if not set
func (e *Entity) FriendlyName() string {
	if name, ok := e.Attributes["friendly_name"].(string); ok {
		return name
	}
	return e.ObjectID()
}

// IsOn returns true if the entity state is "on"
func (e *Entity) IsOn() bool {
	return strings.ToLower(e.State) == "on"
}

// IsOff returns true if the entity state is "off"
func (e *Entity) IsOff() bool {
	return strings.ToLower(e.State) == "off"
}

// IsUnavailable returns true if the entity state is "unavailable"
func (e *Entity) IsUnavailable() bool {
	return strings.ToLower(e.State) == "unavailable"
}

// IsUnknown returns true if the entity state is "unknown"
func (e *Entity) IsUnknown() bool {
	return strings.ToLower(e.State) == "unknown"
}

// UnitOfMeasurement returns the unit of measurement from attributes, if set
func (e *Entity) UnitOfMeasurement() string {
	if unit, ok := e.Attributes["unit_of_measurement"].(string); ok {
		return unit
	}
	return ""
}

// Brightness returns the brightness level (0-255) for lights, or -1 if not applicable
func (e *Entity) Brightness() int {
	if brightness, ok := e.Attributes["brightness"].(float64); ok {
		return int(brightness)
	}
	return -1
}

// BrightnessPercent returns the brightness as a percentage (0-100), or -1 if not applicable
func (e *Entity) BrightnessPercent() int {
	b := e.Brightness()
	if b < 0 {
		return -1
	}
	return int(float64(b) / 255.0 * 100.0)
}

// Temperature returns the temperature value for climate/sensor entities.
// Returns nil if no temperature attribute is present.
func (e *Entity) Temperature() *float64 {
	if temp, ok := e.Attributes["temperature"].(float64); ok {
		return &temp
	}
	if temp, ok := e.Attributes["current_temperature"].(float64); ok {
		return &temp
	}
	return nil
}

// SupportedFeatures returns the supported features bitmask, or 0 if not set
func (e *Entity) SupportedFeatures() int {
	if features, ok := e.Attributes["supported_features"].(float64); ok {
		return int(features)
	}
	return 0
}

// IsControllable returns true if the entity can be controlled (lights, switches, climate, etc.)
func (e *Entity) IsControllable() bool {
	switch e.Domain() {
	case "light", "switch", "fan", "cover", "climate", "input_boolean", "media_player", "scene", "script", "automation":
		return true
	default:
		return false
	}
}

// StateDisplay returns a formatted state string for display
func (e *Entity) StateDisplay() string {
	state := e.State

	// Add unit of measurement for sensors
	if unit := e.UnitOfMeasurement(); unit != "" {
		state = state + " " + unit
	}

	// Add brightness for lights that are on
	if e.Domain() == "light" && e.IsOn() {
		if bp := e.BrightnessPercent(); bp >= 0 {
			state = fmt.Sprintf("%s (%d%%)", state, bp)
		}
	}

	return state
}

// Service represents a Home Assistant service
type Service struct {
	Domain      string                 `json:"domain"`
	Service     string                 `json:"service"`
	Description string                 `json:"description,omitempty"`
	Fields      map[string]interface{} `json:"fields,omitempty"`
}

// ServiceCall represents data for calling a service
type ServiceCall struct {
	Domain  string                 `json:"-"`
	Service string                 `json:"-"`
	Data    map[string]interface{} `json:"data,omitempty"`
}

// NewServiceCall creates a new service call for the given entity
func NewServiceCall(domain, service, entityID string) *ServiceCall {
	return &ServiceCall{
		Domain:  domain,
		Service: service,
		Data: map[string]interface{}{
			"entity_id": entityID,
		},
	}
}

// WithData adds additional data to the service call
func (sc *ServiceCall) WithData(key string, value interface{}) *ServiceCall {
	if sc.Data == nil {
		sc.Data = make(map[string]interface{})
	}
	sc.Data[key] = value
	return sc
}

// DomainInfo contains info about available domains
var DomainInfo = map[string]struct {
	Icon        string
	Description string
}{
	"light":          {Icon: "💡", Description: "Lights"},
	"switch":         {Icon: "🔌", Description: "Switches"},
	"sensor":         {Icon: "📊", Description: "Sensors"},
	"binary_sensor":  {Icon: "🔘", Description: "Binary Sensors"},
	"climate":        {Icon: "🌡️", Description: "Climate"},
	"cover":          {Icon: "🪟", Description: "Covers"},
	"fan":            {Icon: "🌀", Description: "Fans"},
	"media_player":   {Icon: "🎵", Description: "Media Players"},
	"camera":         {Icon: "📷", Description: "Cameras"},
	"automation":     {Icon: "⚙️", Description: "Automations"},
	"scene":          {Icon: "🎬", Description: "Scenes"},
	"script":         {Icon: "📜", Description: "Scripts"},
	"input_boolean":  {Icon: "✓", Description: "Input Booleans"},
	"input_number":   {Icon: "#", Description: "Input Numbers"},
	"input_select":   {Icon: "☰", Description: "Input Selects"},
	"person":         {Icon: "👤", Description: "People"},
	"device_tracker": {Icon: "📍", Description: "Device Trackers"},
	"sun":            {Icon: "☀️", Description: "Sun"},
	"weather":        {Icon: "🌤️", Description: "Weather"},
	"zone":           {Icon: "📍", Description: "Zones"},
}

// GetDomainIcon returns the icon for a domain
func GetDomainIcon(domain string) string {
	if info, ok := DomainInfo[domain]; ok {
		return info.Icon
	}
	return "❓"
}

// GetDomainDescription returns the description for a domain
func GetDomainDescription(domain string) string {
	if info, ok := DomainInfo[domain]; ok {
		return info.Description
	}
	return domain
}
