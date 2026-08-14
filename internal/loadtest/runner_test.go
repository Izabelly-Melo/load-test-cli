package loadtest

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"
)

type fakeRequester struct {
	mu                        sync.Mutex
	responses                 []fakeResponse
	called, active, maxActive int
}
type fakeResponse struct {
	status int
	err    error
}

func (f *fakeRequester) Get(_ context.Context, _ string) (int, error) {
	f.mu.Lock()
	f.active++
	if f.active > f.maxActive {
		f.maxActive = f.active
	}
	index := f.called
	f.called++
	f.mu.Unlock()
	time.Sleep(time.Millisecond)
	f.mu.Lock()
	f.active--
	response := f.responses[index%len(f.responses)]
	f.mu.Unlock()
	return response.status, response.err
}
func TestRunnerExecutesExactNumberOfRequestsAndAggregatesStatuses(t *testing.T) {
	requester := &fakeRequester{responses: []fakeResponse{{status: 200}, {status: 404}, {status: 500}, {err: errors.New("conexão recusada")}}}
	report := NewRunner(requester).Run(Config{URL: "https://example.com", Requests: 10, Concurrency: 3, Timeout: time.Second})
	if requester.called != 10 {
		t.Fatalf("chamadas = %d, esperado 10", requester.called)
	}
	if requester.maxActive > 3 {
		t.Fatalf("concorrência máxima = %d, esperado <= 3", requester.maxActive)
	}
	if report.TotalRequests != 10 || report.SuccessfulRequests != 3 || report.StatusCodes[404] != 3 || report.StatusCodes[500] != 2 || report.FailedRequests != 2 {
		t.Fatalf("relatório inesperado: %+v", report)
	}
}
func TestRunnerReportsInvalidConfiguration(t *testing.T) {
	report := NewRunner(&fakeRequester{responses: []fakeResponse{{status: 200}}}).Run(Config{URL: "invalid", Requests: 0, Concurrency: 1})
	if report.ValidationError == nil {
		t.Fatal("esperava erro de validação")
	}
}
