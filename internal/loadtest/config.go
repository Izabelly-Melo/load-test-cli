package loadtest

import (
	"fmt"
	"net/url"
	"time"
)

type Config struct {
	URL         string
	Requests    int
	Concurrency int
	Timeout     time.Duration
}

func (c Config) Validate() error {
	if c.Requests <= 0 {
		return fmt.Errorf("--requests deve ser maior que zero")
	}
	if c.Concurrency <= 0 {
		return fmt.Errorf("--concurrency deve ser maior que zero")
	}
	parsed, err := url.ParseRequestURI(c.URL)
	if err != nil || parsed.Host == "" || (parsed.Scheme != "http" && parsed.Scheme != "https") {
		return fmt.Errorf("--url deve ser uma URL HTTP ou HTTPS válida")
	}
	return nil
}
