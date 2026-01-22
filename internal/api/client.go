package api

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/ha-tui/ha-tui/internal/config"
)

// Client is a Home Assistant API client
type Client struct {
	baseURL    string
	token      string
	httpClient *http.Client
}

// NewClient creates a new Home Assistant API client
func NewClient(cfg *config.Config) *Client {
	baseURL := strings.TrimSuffix(cfg.URL, "/")

	return &Client{
		baseURL: baseURL,
		token:   cfg.Token,
		httpClient: &http.Client{
			Timeout: 30 * time.Second,
		},
	}
}

// doRequestWithContext performs an HTTP request with authentication and context
func (c *Client) doRequestWithContext(ctx context.Context, method, endpoint string, body io.Reader) (*http.Response, error) {
	url := c.baseURL + endpoint

	req, err := http.NewRequestWithContext(ctx, method, url, body)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Authorization", "Bearer "+c.token)
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("request failed: %w", err)
	}

	return resp, nil
}

// doRequest performs an HTTP request with authentication (uses background context)
func (c *Client) doRequest(method, endpoint string, body io.Reader) (*http.Response, error) {
	return c.doRequestWithContext(context.Background(), method, endpoint, body)
}

// get performs a GET request
func (c *Client) get(endpoint string) ([]byte, error) {
	resp, err := c.doRequest("GET", endpoint, nil)
	if err != nil {
		return nil, &ConnectionError{Err: err}
	}
	defer resp.Body.Close()

	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response: %w", err)
	}

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, newAPIError(resp.StatusCode, string(data))
	}

	return data, nil
}

// post performs a POST request with JSON body
func (c *Client) post(endpoint string, payload interface{}) ([]byte, error) {
	var body io.Reader

	if payload != nil {
		jsonData, err := json.Marshal(payload)
		if err != nil {
			return nil, fmt.Errorf("failed to marshal payload: %w", err)
		}
		body = bytes.NewReader(jsonData)
	}

	resp, err := c.doRequest("POST", endpoint, body)
	if err != nil {
		return nil, &ConnectionError{Err: err}
	}
	defer resp.Body.Close()

	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response: %w", err)
	}

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, newAPIError(resp.StatusCode, string(data))
	}

	return data, nil
}

// APIStatus represents the API status response
type APIStatus struct {
	Message string `json:"message"`
}

// CheckConnection tests if we can connect to Home Assistant
func (c *Client) CheckConnection() error {
	data, err := c.get("/api/")
	if err != nil {
		return fmt.Errorf("connection check failed: %w", err)
	}

	var status APIStatus
	if err := json.Unmarshal(data, &status); err != nil {
		return fmt.Errorf("failed to parse status response: %w", err)
	}

	if status.Message != "API running." {
		return fmt.Errorf("unexpected API status: %s", status.Message)
	}

	return nil
}

// HAConfig represents the Home Assistant configuration
type HAConfig struct {
	LocationName string   `json:"location_name"`
	Version      string   `json:"version"`
	Components   []string `json:"components"`
	Latitude     float64  `json:"latitude"`
	Longitude    float64  `json:"longitude"`
	Elevation    int      `json:"elevation"`
	TimeZone     string   `json:"time_zone"`
}

// GetConfig retrieves the Home Assistant configuration
func (c *Client) GetConfig() (*HAConfig, error) {
	data, err := c.get("/api/config")
	if err != nil {
		return nil, err
	}

	var cfg HAConfig
	if err := json.Unmarshal(data, &cfg); err != nil {
		return nil, fmt.Errorf("failed to parse config: %w", err)
	}

	return &cfg, nil
}
