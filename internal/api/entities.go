package api

import (
	"encoding/json"
	"fmt"

	"github.com/ha-tui/ha-tui/internal/models"
)

// GetStates retrieves all entity states from Home Assistant
func (c *Client) GetStates() ([]models.Entity, error) {
	data, err := c.get("/api/states")
	if err != nil {
		return nil, fmt.Errorf("failed to get states: %w", err)
	}

	var entities []models.Entity
	if err := json.Unmarshal(data, &entities); err != nil {
		return nil, fmt.Errorf("failed to parse states: %w", err)
	}

	return entities, nil
}

// GetState retrieves a single entity state by ID
func (c *Client) GetState(entityID string) (*models.Entity, error) {
	data, err := c.get("/api/states/" + entityID)
	if err != nil {
		return nil, fmt.Errorf("failed to get state for %s: %w", entityID, err)
	}

	var entity models.Entity
	if err := json.Unmarshal(data, &entity); err != nil {
		return nil, fmt.Errorf("failed to parse state: %w", err)
	}

	return &entity, nil
}

// GetStatesByDomain retrieves all entity states for a specific domain
func (c *Client) GetStatesByDomain(domain string) ([]models.Entity, error) {
	allStates, err := c.GetStates()
	if err != nil {
		return nil, err
	}

	var filtered []models.Entity
	for _, entity := range allStates {
		if entity.Domain() == domain {
			filtered = append(filtered, entity)
		}
	}

	return filtered, nil
}

// GroupEntitiesByDomain groups entities by their domain
func GroupEntitiesByDomain(entities []models.Entity) map[string][]models.Entity {
	grouped := make(map[string][]models.Entity)

	for _, entity := range entities {
		domain := entity.Domain()
		grouped[domain] = append(grouped[domain], entity)
	}

	return grouped
}

// FilterEntities filters entities by a predicate function
func FilterEntities(entities []models.Entity, predicate func(*models.Entity) bool) []models.Entity {
	var filtered []models.Entity
	for i := range entities {
		if predicate(&entities[i]) {
			filtered = append(filtered, entities[i])
		}
	}
	return filtered
}

// GetControllableEntities returns only entities that can be controlled
func GetControllableEntities(entities []models.Entity) []models.Entity {
	return FilterEntities(entities, func(e *models.Entity) bool {
		return e.IsControllable()
	})
}
