package timetable

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestProbeWorker(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/liveness":
			w.WriteHeader(http.StatusOK)
		case "/readiness":
			w.WriteHeader(http.StatusServiceUnavailable)
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer srv.Close()

	h := ProbeWorker(context.Background(), srv.URL)
	if !h.Configured || !h.Reachable || !h.Live {
		t.Fatalf("want configured+reachable+live, got %+v", h)
	}
	if h.Ready {
		t.Fatalf("want not ready, got %+v", h)
	}
}

func TestProbeWorkerEmpty(t *testing.T) {
	if h := ProbeWorker(context.Background(), ""); h.Configured {
		t.Fatalf("empty url should be unconfigured, got %+v", h)
	}
}

func TestProbeWorkerUnreachable(t *testing.T) {
	h := ProbeWorker(context.Background(), "http://127.0.0.1:1")
	if !h.Configured || h.Reachable {
		t.Fatalf("want configured+unreachable, got %+v", h)
	}
}
