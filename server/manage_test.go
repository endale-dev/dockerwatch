package server

import (
	"context"
	"dockerwatch/docker"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/containerd/errdefs"
)

type fakeManager struct {
	fakeContainers
	action string
	err    error
}

func (f *fakeManager) ListImages(context.Context) ([]docker.Image, error) {
	return []docker.Image{{ID: "sha256:abc", Tags: []string{"alpine:test"}}}, nil
}
func (f *fakeManager) ContainerAction(_ context.Context, id, action string) error {
	f.action = id + ":" + action
	return f.err
}
func (f *fakeManager) RemoveImage(_ context.Context, id string) error {
	f.action = id + ":remove"
	return f.err
}

func TestManagementRequests(t *testing.T) {
	for _, tc := range []struct {
		method, path, origin, header string
		status                       int
		action                       string
	}{
		{"GET", "/api/images", "", "", 200, ""},
		{"POST", "/api/containers/abc/pause", "http://localhost:8080", "1", 204, "abc:pause"},
		{"POST", "/api/containers/abc/resume", "http://localhost:8080", "1", 204, "abc:resume"},
		{"POST", "/api/containers/abc/stop", "http://evil.example", "1", 403, ""},
		{"POST", "/api/containers/abc/start", "", "", 403, ""},
		{"POST", "/api/containers/abc/unknown", "", "1", 400, ""},
		{"DELETE", "/api/images/sha256:abc", "", "1", 204, "sha256:abc:remove"},
	} {
		manager := &fakeManager{}
		req := httptest.NewRequest(tc.method, "http://localhost:8080"+tc.path, nil)
		req.Header.Set("Origin", tc.origin)
		req.Header.Set("X-Dockerwatch-Request", tc.header)
		rec := httptest.NewRecorder()
		NewServer(manager, fakeMetrics{}).Handler().ServeHTTP(rec, req)
		if rec.Code != tc.status || manager.action != tc.action {
			t.Fatalf("%s: status %d, action %q", tc.path, rec.Code, manager.action)
		}
	}
}

func TestImageRemovalConflict(t *testing.T) {
	manager := &fakeManager{err: errdefs.ErrConflict}
	req := httptest.NewRequest(http.MethodDelete, "/api/images/sha256:abc", nil)
	req.Header.Set("X-Dockerwatch-Request", "1")
	rec := httptest.NewRecorder()
	NewServer(manager, fakeMetrics{}).Handler().ServeHTTP(rec, req)
	if rec.Code != http.StatusConflict {
		t.Fatalf("expected conflict, got %d", rec.Code)
	}
}
