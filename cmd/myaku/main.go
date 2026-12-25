package main

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"time"
)

type ProbeResult struct {
	Target     string
	Location   string
	Time       time.Time
	Success    bool
	StatusCode int
	Latency    time.Duration
	Error      string
}

type HTTPProber struct {
	Client   *http.Client
	Location string
}

func (h HTTPProber) Probe(ctx context.Context, target string) ProbeResult {
	start := time.Now()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, target, nil)
	resp, err := h.Client.Do(req)
	latency := time.Since(start)

	result := ProbeResult{
		Target:   target,
		Location: h.Location,
		Time:     start,
		Latency:  latency,
	}

	if err != nil {
		result.Error = err.Error()
		return result
	}

	defer resp.Body.Close()

	result.StatusCode = resp.StatusCode
	if result.StatusCode >= 200 && result.StatusCode < 300 {
		result.Success = true
	}
	return result
}

type Prober interface {
	Probe(ctx context.Context, target string) ProbeResult
}

type FakeProber struct{}

type FailingProber struct{}

func (f FakeProber) Probe(ctx context.Context, target string) ProbeResult {
	return ProbeResult{
		Target:     target,
		Location:   "fake",
		Time:       time.Now(),
		Success:    true,
		StatusCode: 200,
		Latency:    200 * time.Millisecond,
	}
}

func (f FailingProber) Probe(ctx context.Context, target string) ProbeResult {
	return ProbeResult{
		Target:     target,
		Location:   "fake",
		Time:       time.Now(),
		Success:    false,
		StatusCode: 0,
		Latency:    5 * time.Second,
	}
}

func checkAll(ctx context.Context, p Prober, targets []string) []ProbeResult {
	var resultsArray []ProbeResult
	results := make(chan ProbeResult)
	jobs := make(chan string)
	workers := 3
	//workers
	for w := 1; w <= workers; w++ {
		go func() {
			for j := range jobs {
				probeOne(ctx, p, j, results)
			}
		}()

	}
	//sender
	go func() {
		for _, t := range targets {
			jobs <- t
		}
		close(jobs)
	}()
	for range targets {
		resultsArray = append(resultsArray, <-results)
	}

	return resultsArray
}

func probeOne(ctx context.Context, p Prober, target string, results chan ProbeResult) {
	probeCtx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()
	results <- p.Probe(probeCtx, target)
}

func validateTarget(target string) error {
	if target == "" {
		return errors.New("target is empty")
	}
	if !strings.HasPrefix(target, "http://") && !strings.HasPrefix(target, "https://") {
		return fmt.Errorf("invalid target %q: must start with http:// or https://", target)
	}
	return nil
}

func (r ProbeResult) Failed() bool {
	return !r.Success
}

func (r *ProbeResult) MarkFailed() {
	r.Success = false
}

func countFailed(rs []ProbeResult) int {
	failed := 0
	for _, r := range rs {
		if r.Failed() {
			failed++
		}
	}
	return failed
}

// -------------------------------------------------------------------------------------------------------------------------
func main() {
	fmt.Println("myaku")

	r1 := ProbeResult{
		Target:     "https://example.com",
		Location:   "France",
		Time:       time.Now(),
		Success:    true,
		StatusCode: 200,
		Latency:    200 * time.Millisecond,
	}

	r2 := ProbeResult{
		Target:     "https://example.com",
		Location:   "Singapore",
		Time:       time.Now(),
		Success:    false,
		StatusCode: 0,
		Latency:    5 * time.Second,
	}

	r3 := ProbeResult{
		Target:     "https://example.com",
		Location:   "US",
		Time:       time.Now(),
		Success:    true,
		StatusCode: 200,
		Latency:    200 * time.Millisecond,
	}

	r4 := ProbeResult{
		Target:     "https://google.com",
		Location:   "France",
		Time:       time.Now(),
		Success:    true,
		StatusCode: 200,
		Latency:    200 * time.Millisecond,
	}

	r5 := ProbeResult{
		Target:     "https://google.com",
		Location:   "Singapore",
		Time:       time.Now(),
		Success:    false,
		StatusCode: 0,
		Latency:    5 * time.Second,
	}

	r6 := ProbeResult{
		Target:     "https://google.com",
		Location:   "US",
		Time:       time.Now(),
		Success:    true,
		StatusCode: 200,
		Latency:    200 * time.Millisecond,
	}
	var results []ProbeResult
	results = append(results, r1)
	results = append(results, r2)
	results = append(results, r3)
	results = append(results, r4)
	results = append(results, r5)
	results = append(results, r6)

	fmt.Println(len(results))

	for i, r := range results {
		fmt.Println(i, r.Location, r.Success)
	}
	fmt.Println(results[0].Success)

	byTarget := make(map[string][]ProbeResult)

	for _, r := range results {
		byTarget[r.Target] = append(byTarget[r.Target], r)
	}

	for target, rs := range byTarget {
		failed := countFailed(rs)
		fmt.Println(target, len(rs), failed)

	}
	fmt.Println(len(byTarget["https://missing.com"]))

	fmt.Println(r1.Success)
	r1.MarkFailed()
	fmt.Println("After MarkFailed")
	fmt.Println(r1.Success)

	testStrings := []string{"", "example.com", "https://example.com"}
	for _, r := range testStrings {
		err := validateTarget(r)
		if err != nil {
			fmt.Println("Error:", err)
			continue
		}
		fmt.Println("Valid:", r)

	}

	targets := []string{"https://example.com", "https://google.com"}

	slow := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(10 * time.Second)
	}))
	defer slow.Close()

	fakeResults := checkAll(context.Background(), FakeProber{}, targets)
	fmt.Println("fake prober failures:", countFailed(fakeResults))

	failingProber := checkAll(context.Background(), FailingProber{}, targets)
	fmt.Println("failing prober failures:", countFailed(failingProber))

	h := HTTPProber{
		Client:   &http.Client{Timeout: 5 * time.Second},
		Location: "Singapore",
	}

	httpTargets := []string{slow.URL, "https://example.com", "https://example.com/nothing-here", "https://does-not-exist.invalid"}
	httpResults := checkAll(context.Background(), h, httpTargets)
	fmt.Println("Http probe failures:", countFailed(httpResults))
	for _, r := range httpResults {
		fmt.Println(r.Target, r.StatusCode, r.Success, r.Error, r.Latency)
	}

}
