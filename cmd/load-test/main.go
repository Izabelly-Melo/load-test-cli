package main

import (
	"flag"
	"fmt"
	"io"
	"os"
	"time"

	"github.com/Izabelly-Melo/load-test-cli/internal/loadtest"
)

func main() {
	config, err := parseFlags(os.Args[1:], os.Stderr)
	if err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(2)
	}

	runner := loadtest.NewRunner(&loadtest.HTTPClient{Client: loadtest.DefaultClient()})
	report := runner.Run(config)
	fmt.Print(report.String())
	if report.FailedRequests > 0 {
		os.Exit(1)
	}
}

func parseFlags(args []string, stderr io.Writer) (loadtest.Config, error) {
	flags := flag.NewFlagSet("load-test", flag.ContinueOnError)
	flags.SetOutput(stderr)
	url := flags.String("url", "", "URL HTTP ou HTTPS a ser testada")
	requests := flags.Int("requests", 0, "número total de requisições")
	concurrency := flags.Int("concurrency", 0, "número de chamadas simultâneas")
	if err := flags.Parse(args); err != nil {
		return loadtest.Config{}, err
	}
	config := loadtest.Config{URL: *url, Requests: *requests, Concurrency: *concurrency, Timeout: 30 * time.Second}
	if err := config.Validate(); err != nil {
		return loadtest.Config{}, err
	}
	return config, nil
}
