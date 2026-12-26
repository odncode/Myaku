package main

import (
	"context"
	"net/http"
	"testing"
	"time"
)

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

func TestCountFailed(t *testing.T) {
	results := []ProbeResult{
		{Success: true},
		{Success: false},
		{Success: false},
	}

	got := countFailed(results)
	want := 2

	if got != want {
		t.Errorf("countFailed = %d, want %d", got, want)
	}
}

func TestValidateTarget(t *testing.T) {
	cases := []struct {
		target  string
		wantErr bool
	}{
		{"https://example.com", false},
		{"", true},
		{"example.com", true},
		{"google.com", true},
		{"https://", true},
	}

	for _, c := range cases {
		err := validateTarget(c.target)
		gotErr := err != nil

		if gotErr != c.wantErr {
			t.Errorf("validateTarget(%q): got error %v, wantErr %v", c.target, err, c.wantErr)
		}
	}
}

func TestCheckAll(t *testing.T) {
	targets := []string{"a", "b", "c", "d", "e"}

	fakeResults := checkAll(context.Background(), FailingProber{}, targets)
	if len(targets) != len(fakeResults) {
		t.Errorf("number of results(%d) not number of targets(%d)", len(targets), len(fakeResults))
	}

	got                                         :=                countFailed(fakeResults)
	want := len(targets)
	if got != want {
		t.Errorf("countFailed = %d, want %d", got, want)
	}
}

func TestHTTPProberBadURL(t *testing.T) {
	h := HTTPProber{
		Client:   &http.Client{},
		Location: "Singapore",
	}

	httpResult := h.Probe(context.Background(), "://bad")
	if httpResult.Success {
		t.Errorf("Bad url. Should not succeed")
	}
	if httpResult.Error == "" {
		t.Errorf("Bad url. Should have error")
	}
}
