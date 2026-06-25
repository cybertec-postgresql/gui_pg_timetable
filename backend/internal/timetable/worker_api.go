package timetable

import (
	"context"
	"net/http"
	"strings"
	"time"
)

// WorkerHealth is the result of probing a pg_timetable worker's REST API.
type WorkerHealth struct {
	Configured bool   `json:"configured"`
	Reachable  bool   `json:"reachable"`
	Live       bool   `json:"live"`
	Ready      bool   `json:"ready"`
	Error      string `json:"error,omitempty"`
}

// ProbeWorker checks the worker's /liveness and /readiness endpoints. An empty
// baseURL yields Configured=false (no worker REST configured).
func ProbeWorker(ctx context.Context, baseURL string) WorkerHealth {
	if baseURL == "" {
		return WorkerHealth{}
	}
	h := WorkerHealth{Configured: true}
	base := strings.TrimRight(baseURL, "/")
	client := &http.Client{Timeout: 3 * time.Second}

	code, err := probe(ctx, client, base+"/liveness")
	if err != nil {
		h.Error = err.Error()
		return h
	}
	h.Reachable = true
	h.Live = code == http.StatusOK

	if code, err := probe(ctx, client, base+"/readiness"); err == nil {
		h.Ready = code == http.StatusOK
	}
	return h
}

func probe(ctx context.Context, client *http.Client, url string) (int, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return 0, err
	}
	resp, err := client.Do(req)
	if err != nil {
		return 0, err
	}
	defer resp.Body.Close()
	return resp.StatusCode, nil
}
