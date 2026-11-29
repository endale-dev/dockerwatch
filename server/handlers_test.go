package server

import (
	"context"
	"dockerwatch/docker"
	"dockerwatch/metrics"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

type fakeContainers struct {
	items []docker.Container
	err   error
}

func (f fakeContainers) ListAllContainers(context.Context) ([]docker.Container, error) {
	return f.items, f.err
}

type fakeMetrics struct{}

func (fakeMetrics) Current() metrics.Snapshot {
	return metrics.Snapshot{Connected: true, Totals: metrics.Totals{Running: 2}}
}

func (fakeMetrics) History(context.Context, string, time.Time) ([]docker.Sample, error) {
	return []docker.Sample{{ContainerID: "abc", CPUPercent: 12}}, nil
}

func TestContainersResponse(t *testing.T) {
	srv := NewServer(fakeContainers{items: []docker.Container{{ID: "abc", Name: "web", State: "running"}}}, nil)
	rec := httptest.NewRecorder()
	srv.Handler().ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/containers", nil))
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"name":"web"`) {
		t.Fatalf("unexpected response: %d %s", rec.Code, rec.Body.String())
	}
}

func TestDockerError(t *testing.T) {
	srv := NewServer(fakeContainers{err: errors.New("daemon unavailable")}, nil)
	rec := httptest.NewRecorder()
	srv.Handler().ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/containers", nil))
	if rec.Code != http.StatusBadGateway {
		t.Fatalf("unexpected status: %d", rec.Code)
	}
}

func TestMetricEndpoints(t *testing.T) {
	srv := NewServer(fakeContainers{}, fakeMetrics{})
	for _, test := range []struct {
		path string
		code int
		body string
	}{
		{"/api/overview", http.StatusOK, `"running":2`},
		{"/api/history?id=abc&minutes=15", http.StatusOK, `"cpu_percent":12`},
		{"/api/history?id=abc&minutes=9999", http.StatusBadRequest, "Invalid time range"},
		{"/api/history", http.StatusBadRequest, "Invalid container ID"},
	} {
		rec := httptest.NewRecorder()
		srv.Handler().ServeHTTP(rec, httptest.NewRequest(http.MethodGet, test.path, nil))
		if rec.Code != test.code || !strings.Contains(rec.Body.String(), test.body) {
			t.Fatalf("%s: %d %s", test.path, rec.Code, rec.Body.String())
		}
	}
}

func TestBundledUI(t *testing.T) {
	t.Chdir(t.TempDir())
	handler := NewServer(fakeContainers{}, fakeMetrics{}).Handler()
	for _, path := range []string{"/", "/app.js", "/styles.css"} {
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, path, nil))
		if rec.Code != http.StatusOK || rec.Body.Len() == 0 {
			t.Fatalf("missing bundled asset %s: %d", path, rec.Code)
		}
	}
}
