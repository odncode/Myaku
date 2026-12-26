package main

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"os/signal"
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
	if err != nil {
		return ProbeResult{
			Target:   target,
			Location: h.Location,
			Time:     start,
			Error:    err.Error(),
		}
	}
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
	u, err := url.Parse(target)
	if err != nil {
		return err
	}
	if u.Hostname() == "" {
		return errors.New("target has no host")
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
	start := time.Now()
	fmt.Println("myaku starting at:", start)

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()

	slow := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(10 * time.Second)
	}))
	defer slow.Close()

	ticker := time.NewTicker(5 * time.Second)
	defer ticker.Stop()

	h := HTTPProber{
		Client:   &http.Client{Timeout: 5 * time.Second},
		Location: "Singapore",
	}

	httpTargets := []string{slow.URL, "https://example.com", "https://example.com/nothing-here", "https://does-not-exist.invalid"}
	for {
		fmt.Println("Time since start:", time.Since(start))
		httpResults := checkAll(ctx, h, httpTargets)
		if ctx.Err() != nil {
			fmt.Println("stopping")
			return
		}
		fmt.Println("Http probe failures:", countFailed(httpResults))

		for _, r := range httpResults {
			fmt.Println(r.Target, r.StatusCode, r.Success, r.Error, r.Latency)
		}

		select {
		case <-ctx.Done():
			fmt.Println("stopping")
			return
		case <-ticker.C:
		}
	}

}
