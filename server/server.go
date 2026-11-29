package server

import (
	"context"
	"dockerwatch/docker"
	"net/http"
)

type ContainerSource interface {
	ListAllContainers(context.Context) ([]docker.Container, error)
}

type Server struct {
	dockerClient ContainerSource
}

func NewServer(dockerClient ContainerSource) *Server {
	return &Server{dockerClient: dockerClient}
}

func (srv *Server) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/containers", srv.AllContainersListHandler)
	return mux
}
