package rawg

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"
)

type Client struct {
	baseURL    string
	apiKey     string
	httpClient *http.Client
}

func NewClient(baseURL, apiKey string) *Client {
	return &Client{
		baseURL: strings.TrimRight(baseURL, "/"),
		apiKey:  apiKey,
		httpClient: &http.Client{
			Timeout: 10 * time.Second,
		},
	}
}

func (c *Client) GetParentPlatforms(
	ctx context.Context,
) (*ParentPlatformsResponse, error) {

	endpoint, err := url.Parse(
		c.baseURL + "/platforms/lists/parents",
	)

	if err != nil {
		return nil, fmt.Errorf("invalid RAWG endpoint")
	}

	// Add API key to query parameters
	query := endpoint.Query()
	query.Set("key", c.apiKey)
	endpoint.RawQuery = query.Encode()

	// Create HTTP request
	req, err := http.NewRequestWithContext(
		ctx,
		http.MethodGet,
		endpoint.String(),
		nil,
	)

	if err != nil {
		return nil, fmt.Errorf("failed to create RAWG request")
	}

	req.Header.Set("Accept", "application/json")

	// Execute HTTP request
	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to connect to RAWG")
	}

	defer resp.Body.Close()

	// Validate HTTP status
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf(
			"RAWG returned HTTP status %d",
			resp.StatusCode,
		)
	}

	// Decode JSON response
	var result ParentPlatformsResponse

	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, fmt.Errorf("failed to decode RAWG response")
	}

	return &result, nil
}
