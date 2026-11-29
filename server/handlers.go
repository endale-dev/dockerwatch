package server

import (
	"encoding/json"
	"net/http"
)

func (srv *Server) AllContainersListHandler(w http.ResponseWriter, r *http.Request) {
	containers, err := srv.dockerClient.ListAllContainers(r.Context())
	if err != nil {
		http.Error(w, "Docker is unavailable", http.StatusBadGateway)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(containers)
}
