package loadtest

import (
	"context"
	"sort"
	"sync"
	"time"
)

type Runner struct{ requester Requester }

func NewRunner(requester Requester) *Runner { return &Runner{requester: requester} }

func (r *Runner) Run(config Config) Report {
	report := Report{TotalRequests: config.Requests, StatusCodes: make(map[int]int)}
	if err := config.Validate(); err != nil {
		report.ValidationError = err
		return report
	}
	start := time.Now()
	jobs := make(chan struct{})
	var workers sync.WaitGroup
	var results sync.Mutex
	for worker := 0; worker < config.Concurrency; worker++ {
		workers.Add(1)
		go func() {
			defer workers.Done()
			for range jobs {
				ctx, cancel := context.WithTimeout(context.Background(), config.Timeout)
				status, err := r.requester.Get(ctx, config.URL)
				cancel()
				results.Lock()
				if err != nil {
					report.FailedRequests++
				} else {
					report.StatusCodes[status]++
					if status == 200 {
						report.SuccessfulRequests++
					}
				}
				results.Unlock()
			}
		}()
	}
	for request := 0; request < config.Requests; request++ {
		jobs <- struct{}{}
	}
	close(jobs)
	workers.Wait()
	report.TotalTime = time.Since(start)
	report.OtherStatusCodes = report.non200Statuses()
	return report
}

type Report struct {
	TotalTime                                         time.Duration
	TotalRequests, SuccessfulRequests, FailedRequests int
	StatusCodes                                       map[int]int
	OtherStatusCodes                                  []int
	ValidationError                                   error
}

func (r Report) non200Statuses() []int {
	status := make([]int, 0, len(r.StatusCodes))
	for s := range r.StatusCodes {
		if s != 200 {
			status = append(status, s)
		}
	}
	sort.Ints(status)
	return status
}
