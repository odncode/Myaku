package main

import (
	"fmt"
	"time"
)

type ProbeResult struct {
	Target     string
	Location   string
	Time       time.Time
	Success    bool
	StatusCode int
	Latency    time.Duration
}

func (r ProbeResult) Failed() bool {
	return !r.Success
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

}
