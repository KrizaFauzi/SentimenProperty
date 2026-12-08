// Package mlclient adalah klien HTTP ke layanan ml-api (FastAPI).
package mlclient

import (
	"context"
	"fmt"
	"net/http"
	"strings"
)

// Client memanggil endpoint ml-api.
type Client struct {
	baseURL string
	hc      *http.Client
}

// New membuat Client untuk baseURL, mis. http://ml-api:8000.
func New(baseURL string, hc *http.Client) *Client {
	return &Client{baseURL: strings.TrimRight(baseURL, "/"), hc: hc}
}

// Health memanggil GET /health; status selain 200 adalah error.
func (c *Client) Health(ctx context.Context) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.baseURL+"/health", nil)
	if err != nil {
		return err
	}
	resp, err := c.hc.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("ml-api health: status %d", resp.StatusCode)
	}
	return nil
}
