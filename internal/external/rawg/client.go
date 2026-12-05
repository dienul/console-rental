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

const requestTimeout = 10 * time.Second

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
			Timeout: requestTimeout,
			CheckRedirect: func(*http.Request, []*http.Request) error {
				return http.ErrUseLastResponse
			},
		},
	}
}

func (c *Client) GetParentPlatforms(ctx context.Context) (*ParentPlatformsResponse, error) {
	ctx, cancel := context.WithTimeout(ctx, requestTimeout)
	defer cancel()

	base, err := url.Parse(c.baseURL + "/platforms/lists/parents")
	if err != nil || base.Host == "" || (base.Scheme != "https" && base.Scheme != "http") {
		return nil, fmt.Errorf("invalid RAWG endpoint")
	}

	result := &ParentPlatformsResponse{}
	visited := map[string]bool{}
	endpoint := base
	for {
		query := endpoint.Query()
		query.Set("key", c.apiKey)
		endpoint.RawQuery = query.Encode()

		if visited[endpoint.String()] {
			return nil, fmt.Errorf("repeated RAWG pagination URL")
		}

		visited[endpoint.String()] = true
		page, err := c.getParentPlatformPage(ctx, endpoint)

		if err != nil {
			return nil, err
		}

		result.Count = page.Count
		result.Results = append(result.Results, page.Results...)
		if page.Next == "" {
			return result, nil
		}

		endpoint, err = endpoint.Parse(page.Next)
		if err != nil ||
			endpoint.Host != base.Host ||
			endpoint.Scheme != base.Scheme ||
			endpoint.Path != base.Path ||
			endpoint.User != nil {
			return nil, fmt.Errorf("invalid RAWG pagination URL")
		}

		endpoint.Fragment = ""
	}
}

func (c *Client) getParentPlatformPage(ctx context.Context, endpoint *url.URL) (*ParentPlatformsResponse, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint.String(), nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create RAWG request")
	}

	req.Header.Set("Accept", "application/json")
	resp, err := c.httpClient.Do(req)

	if err != nil {
		return nil, fmt.Errorf("failed to connect to RAWG")
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("RAWG returned HTTP status %d", resp.StatusCode)
	}

	var result ParentPlatformsResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, fmt.Errorf("failed to decode RAWG response")
	}

	return &result, nil
}
