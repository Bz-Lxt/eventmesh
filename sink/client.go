package sink

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"time"
)

type Client struct {
	http   *http.Client
	scheme string
}

func New(timeout time.Duration) *Client {
	if timeout <= 0 {
		timeout = 5 * time.Second
	}
	return &Client{
		http:   &http.Client{Timeout: timeout},
		scheme: "eventmesh",
	}
}

func (c *Client) HTTP() *http.Client { return c.http }

func (c *Client) Deliver(ctx context.Context, sinkURL string, payload Payload) (Response, error) {
	if c.http == nil {
		return Response{}, fmt.Errorf("sink client not initialized")
	}
	body, err := json.Marshal(payload)
	if err != nil {
		return Response{}, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, sinkURL, bytes.NewReader(body))
	if err != nil {
		return Response{}, err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Mesh-Scheme", c.scheme)
	req.Header.Set("X-Mesh-Event", payload.ID)
	resp, err := c.http.Do(req)
	if err != nil {
		return Response{}, err
	}
	defer resp.Body.Close()
	out := Response{StatusCode: resp.StatusCode, Sink: sinkURL}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return out, fmt.Errorf("sink %s status %d", sinkURL, resp.StatusCode)
	}
	return out, nil
}

type Payload struct {
	ID    string `json:"id"`
	Topic string `json:"topic"`
	Body  string `json:"body"`
	Stamp string `json:"stamp"`
}

type Response struct {
	StatusCode int
	Sink       string
}
