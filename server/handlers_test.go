package server

import (
	"context"
	"dockerwatch/docker"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

type fakeContainers struct {
	items []docker.Container
	err   error
}

func (f fakeContainers) ListAllContainers(context.Context) ([]docker.Container, error) {
	return f.items, f.err
}

func TestContainersResponse(t *testing.T) {
	srv := NewServer(fakeContainers{items: []docker.Container{{ID: "abc", Name: "web", State: "running"}}})
	rec := httptest.NewRecorder()
	srv.Handler().ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/containers", nil))
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"name":"web"`) {
		t.Fatalf("unexpected response: %d %s", rec.Code, rec.Body.String())
	}
}

func TestDockerError(t *testing.T) {
	srv := NewServer(fakeContainers{err: errors.New("daemon unavailable")})
	rec := httptest.NewRecorder()
	srv.Handler().ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/containers", nil))
	if rec.Code != http.StatusBadGateway {
		t.Fatalf("unexpected status: %d", rec.Code)
	}
}
