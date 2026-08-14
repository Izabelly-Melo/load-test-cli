package loadtest

import (
	"context"
	"io"
	"net/http"
	"time"
)

type Requester interface {
	Get(ctx context.Context, url string) (int, error)
}
type HTTPClient struct{ Client *http.Client }

func DefaultClient() *http.Client { return &http.Client{Timeout: 30 * time.Second} }
func (c *HTTPClient) Get(ctx context.Context, url string) (int, error) {
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return 0, err
	}
	response, err := c.Client.Do(request)
	if err != nil {
		return 0, err
	}
	defer response.Body.Close()
	_, _ = io.Copy(io.Discard, response.Body)
	return response.StatusCode, nil
}
