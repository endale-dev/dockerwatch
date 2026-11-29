package server

import (
	"context"
	"dockerwatch/docker"
	"dockerwatch/metrics"
	"dockerwatch/web"
	"net/http"
	"time"
)

type ContainerSource interface {
	ListAllContainers(context.Context) ([]docker.Container, error)
}

type MetricSource interface {
	Current() metrics.Snapshot
	History(context.Context, string, time.Time) ([]docker.Sample, error)
}

type Server struct {
	dockerClient ContainerSource
	metricSource MetricSource
}

func NewServer(dockerClient ContainerSource, metricSource MetricSource) *Server {
	return &Server{dockerClient: dockerClient, metricSource: metricSource}
}

func (srv *Server) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/containers", srv.AllContainersListHandler)
	mux.HandleFunc("GET /api/overview", srv.OverviewHandler)
	mux.HandleFunc("GET /api/history", srv.HistoryHandler)
	mux.HandleFunc("GET /api/images", srv.ImagesHandler)
	mux.HandleFunc("POST /api/containers/{id}/{action}", srv.ActionHandler)
	mux.HandleFunc("DELETE /api/images/{id}", srv.ActionHandler)
	mux.Handle("/", http.FileServer(http.FS(web.Files)))
	return mux
}
