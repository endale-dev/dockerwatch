package server

import (
	"context"
	"dockerwatch/docker"
	"encoding/json"
	"errors"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/containerd/errdefs"
)

type ManagementSource interface {
	ListImages(context.Context) ([]docker.Image, error)
	ContainerAction(context.Context, string, string) error
	RemoveImage(context.Context, string) error
}

func (srv *Server) ImagesHandler(w http.ResponseWriter, r *http.Request) {
	manager, ok := srv.dockerClient.(ManagementSource)
	if !ok {
		http.Error(w, "Docker controls unavailable", http.StatusServiceUnavailable)
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()
	images, err := manager.ListImages(ctx)
	if err != nil {
		dockerError(w, err)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(images)
}

func (srv *Server) ActionHandler(w http.ResponseWriter, r *http.Request) {
	if !trustedMutation(r) {
		http.Error(w, "Request origin rejected", http.StatusForbidden)
		return
	}
	manager, ok := srv.dockerClient.(ManagementSource)
	if !ok {
		http.Error(w, "Docker controls unavailable", http.StatusServiceUnavailable)
		return
	}
	id := r.PathValue("id")
	if id == "" || len(id) > 128 {
		http.Error(w, "Invalid ID", http.StatusBadRequest)
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 30*time.Second)
	defer cancel()
	var err error
	if r.Method == http.MethodDelete {
		err = manager.RemoveImage(ctx, id)
	} else {
		action := r.PathValue("action")
		switch action {
		case "start", "stop", "restart", "pause", "resume":
		default:
			http.Error(w, "Unsupported action", http.StatusBadRequest)
			return
		}
		err = manager.ContainerAction(ctx, id, action)
	}
	if err != nil {
		dockerError(w, err)
		return
	}
	if refresher, ok := srv.metricSource.(interface{ RequestRefresh() }); ok {
		refresher.RequestRefresh()
	}
	w.WriteHeader(http.StatusNoContent)
}

func trustedMutation(r *http.Request) bool {
	if r.Header.Get("X-Dockerwatch-Request") != "1" || r.Header.Get("Sec-Fetch-Site") == "cross-site" {
		return false
	}
	if origin := r.Header.Get("Origin"); origin != "" {
		parsed, err := url.Parse(origin)
		scheme := "http"
		if r.TLS != nil {
			scheme = "https"
		}
		return err == nil && parsed.Scheme == scheme && strings.EqualFold(parsed.Host, r.Host)
	}
	return true
}

func dockerError(w http.ResponseWriter, err error) {
	status := http.StatusBadGateway
	switch {
	case errors.Is(err, errdefs.ErrNotFound):
		status = http.StatusNotFound
	case errors.Is(err, errdefs.ErrConflict):
		status = http.StatusConflict
	case errors.Is(err, context.DeadlineExceeded):
		status = http.StatusGatewayTimeout
	}
	http.Error(w, err.Error(), status)
}
