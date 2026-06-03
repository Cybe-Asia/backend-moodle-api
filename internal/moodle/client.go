package moodle

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// MoodleError represents a structured error returned by the Moodle API.
type MoodleError struct {
	Exception string `json:"exception"`
	ErrorCode string `json:"errorcode"`
	Message   string `json:"message"`
	DebugInfo string `json:"debuginfo,omitempty"`
}

func (e *MoodleError) Error() string {
	return fmt.Sprintf("moodle error [%s]: %s", e.ErrorCode, e.Message)
}

// Client is an HTTP client for the Moodle Web Services REST API.
type Client struct {
	baseURL    string
	token      string
	httpClient *http.Client
}

// NewClient creates a new Moodle API client.
func NewClient(baseURL, token string) *Client {
	return &Client{
		baseURL: strings.TrimRight(baseURL, "/"),
		token:   token,
		httpClient: &http.Client{
			Timeout: 30 * time.Second,
		},
	}
}

// Post calls a Moodle Web Service function with the given parameters.
// It returns the raw JSON response body or a MoodleError if the API reports an error.
func (c *Client) Post(wsfunction string, params map[string]string) ([]byte, error) {
	form := url.Values{}
	form.Set("wstoken", c.token)
	form.Set("wsfunction", wsfunction)
	form.Set("moodlewsrestformat", "json")
	for k, v := range params {
		form.Set(k, v)
	}

	endpoint := fmt.Sprintf("%s/webservice/rest/server.php", c.baseURL)
	resp, err := c.httpClient.Post(endpoint, "application/x-www-form-urlencoded", strings.NewReader(form.Encode()))
	if err != nil {
		return nil, fmt.Errorf("moodle HTTP request failed: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("reading moodle response: %w", err)
	}

	// Check for Moodle exception in response
	var mErr MoodleError
	if err := json.Unmarshal(body, &mErr); err == nil && mErr.Exception != "" {
		return nil, &mErr
	}

	return body, nil
}
