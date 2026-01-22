package api

import (
	"fmt"

	"github.com/ha-tui/ha-tui/internal/models"
)

// CallService calls a Home Assistant service
func (c *Client) CallService(call *models.ServiceCall) error {
	endpoint := fmt.Sprintf("/api/services/%s/%s", call.Domain, call.Service)

	_, err := c.post(endpoint, call.Data)
	if err != nil {
		return fmt.Errorf("failed to call service %s.%s: %w", call.Domain, call.Service, err)
	}

	return nil
}

// Toggle toggles an entity (light, switch, etc.)
func (c *Client) Toggle(entityID string) error {
	entity, err := c.GetState(entityID)
	if err != nil {
		return err
	}

	domain := entity.Domain()
	call := models.NewServiceCall(domain, "toggle", entityID)

	return c.CallService(call)
}

// TurnOn turns on an entity
func (c *Client) TurnOn(entityID string) error {
	entity, err := c.GetState(entityID)
	if err != nil {
		return err
	}

	domain := entity.Domain()
	call := models.NewServiceCall(domain, "turn_on", entityID)

	return c.CallService(call)
}

// TurnOff turns off an entity
func (c *Client) TurnOff(entityID string) error {
	entity, err := c.GetState(entityID)
	if err != nil {
		return err
	}

	domain := entity.Domain()
	call := models.NewServiceCall(domain, "turn_off", entityID)

	return c.CallService(call)
}

// SetBrightness sets the brightness of a light (0-255)
func (c *Client) SetBrightness(entityID string, brightness int) error {
	if brightness < 0 {
		brightness = 0
	}
	if brightness > 255 {
		brightness = 255
	}

	call := models.NewServiceCall("light", "turn_on", entityID).
		WithData("brightness", brightness)

	return c.CallService(call)
}

// SetBrightnessPercent sets the brightness of a light as a percentage (0-100)
func (c *Client) SetBrightnessPercent(entityID string, percent int) error {
	if percent < 0 {
		percent = 0
	}
	if percent > 100 {
		percent = 100
	}

	call := models.NewServiceCall("light", "turn_on", entityID).
		WithData("brightness_pct", percent)

	return c.CallService(call)
}

// SetTemperature sets the target temperature for a climate entity
func (c *Client) SetTemperature(entityID string, temperature float64) error {
	call := models.NewServiceCall("climate", "set_temperature", entityID).
		WithData("temperature", temperature)

	return c.CallService(call)
}

// SetHVACMode sets the HVAC mode for a climate entity
func (c *Client) SetHVACMode(entityID string, mode string) error {
	call := models.NewServiceCall("climate", "set_hvac_mode", entityID).
		WithData("hvac_mode", mode)

	return c.CallService(call)
}

// Cover control methods
// TODO: Wire these up to UI controls in entity_detail.go for cover entities

// OpenCover opens a cover entity
func (c *Client) OpenCover(entityID string) error {
	call := models.NewServiceCall("cover", "open_cover", entityID)
	return c.CallService(call)
}

// CloseCover closes a cover entity
func (c *Client) CloseCover(entityID string) error {
	call := models.NewServiceCall("cover", "close_cover", entityID)
	return c.CallService(call)
}

// StopCover stops a cover entity
func (c *Client) StopCover(entityID string) error {
	call := models.NewServiceCall("cover", "stop_cover", entityID)
	return c.CallService(call)
}

// SetCoverPosition sets the position of a cover (0-100)
func (c *Client) SetCoverPosition(entityID string, position int) error {
	if position < 0 {
		position = 0
	}
	if position > 100 {
		position = 100
	}

	call := models.NewServiceCall("cover", "set_cover_position", entityID).
		WithData("position", position)

	return c.CallService(call)
}

// Automation, Scene, and Script methods
// TODO: These could be wired to UI controls for their respective entity types

// TriggerAutomation triggers an automation
func (c *Client) TriggerAutomation(entityID string) error {
	call := models.NewServiceCall("automation", "trigger", entityID)
	return c.CallService(call)
}

// TurnOnScene activates a scene
func (c *Client) TurnOnScene(entityID string) error {
	call := models.NewServiceCall("scene", "turn_on", entityID)
	return c.CallService(call)
}

// RunScript runs a script
func (c *Client) RunScript(entityID string) error {
	call := models.NewServiceCall("script", "turn_on", entityID)
	return c.CallService(call)
}
