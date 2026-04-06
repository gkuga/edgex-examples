package edgex

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"time"
)

// Client communicates with EdgeX Foundry REST APIs.
type Client struct {
	coreDataURL    string
	coreCommandURL string
	httpClient     *http.Client
}

// NewClient creates a new EdgeX API client.
func NewClient(coreDataURL, coreCommandURL string) *Client {
	return &Client{
		coreDataURL:    coreDataURL,
		coreCommandURL: coreCommandURL,
		httpClient: &http.Client{
			Timeout: 10 * time.Second,
		},
	}
}

// Reading represents a single sensor reading from EdgeX.
type Reading struct {
	ID           string  `json:"id"`
	Origin       int64   `json:"origin"`
	DeviceName   string  `json:"deviceName"`
	ResourceName string  `json:"resourceName"`
	ProfileName  string  `json:"profileName"`
	ValueType    string  `json:"valueType"`
	Value        string  `json:"value"`
	Units        string  `json:"units"`
	BinaryValue  []byte  `json:"binaryValue,omitempty"`
	ObjectValue  any     `json:"objectValue,omitempty"`
	FloatValue   float64 `json:"-"`
}

// ReadingsResponse is the response from the EdgeX readings API.
type ReadingsResponse struct {
	APIVersion  string    `json:"apiVersion"`
	StatusCode  int       `json:"statusCode"`
	TotalCount  int       `json:"totalCount"`
	Readings    []Reading `json:"readings"`
}

// GetReadingsByDevice fetches the latest readings for a device.
func (c *Client) GetReadingsByDevice(ctx context.Context, deviceName string, limit int) ([]Reading, error) {
	endpoint := fmt.Sprintf("%s/api/v3/reading/device/name/%s?limit=%d",
		c.coreDataURL, url.PathEscape(deviceName), limit)

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return nil, fmt.Errorf("create request: %w", err)
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("request readings: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("unexpected status %d: %s", resp.StatusCode, string(body))
	}

	var result ReadingsResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, fmt.Errorf("decode response: %w", err)
	}

	return result.Readings, nil
}

// GetReadingsByResource fetches the latest readings for a specific resource on a device.
func (c *Client) GetReadingsByResource(ctx context.Context, deviceName, resourceName string, limit int) ([]Reading, error) {
	endpoint := fmt.Sprintf("%s/api/v3/reading/device/name/%s/resource/%s?limit=%d",
		c.coreDataURL, url.PathEscape(deviceName), url.PathEscape(resourceName), limit)

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return nil, fmt.Errorf("create request: %w", err)
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("request readings: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("unexpected status %d: %s", resp.StatusCode, string(body))
	}

	var result ReadingsResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, fmt.Errorf("decode response: %w", err)
	}

	return result.Readings, nil
}

// IssueGetCommand sends a GET command to a device via core-command.
func (c *Client) IssueGetCommand(ctx context.Context, deviceName, commandName string) ([]Reading, error) {
	endpoint := fmt.Sprintf("%s/api/v3/device/name/%s/%s",
		c.coreCommandURL, url.PathEscape(deviceName), url.PathEscape(commandName))

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return nil, fmt.Errorf("create request: %w", err)
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("issue command: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("command failed with status %d: %s", resp.StatusCode, string(body))
	}

	var result struct {
		APIVersion string `json:"apiVersion"`
		StatusCode int    `json:"statusCode"`
		Event      struct {
			Readings []Reading `json:"readings"`
		} `json:"event"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, fmt.Errorf("decode response: %w", err)
	}

	return result.Event.Readings, nil
}

// IssueSetCommand sends a SET (PUT) command to a device via core-command.
func (c *Client) IssueSetCommand(ctx context.Context, deviceName, commandName string, settings map[string]any) error {
	endpoint := fmt.Sprintf("%s/api/v3/device/name/%s/%s",
		c.coreCommandURL, url.PathEscape(deviceName), url.PathEscape(commandName))

	body, err := json.Marshal(settings)
	if err != nil {
		return fmt.Errorf("marshal settings: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPut, endpoint, bytes.NewReader(body))
	if err != nil {
		return fmt.Errorf("create request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("issue set command: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		respBody, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("set command failed with status %d: %s", resp.StatusCode, string(respBody))
	}

	return nil
}
