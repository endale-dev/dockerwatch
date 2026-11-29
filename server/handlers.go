package server

import (
	"context"
	"encoding/json"
	"net/http"
	"strconv"
	"time"
)

func (srv *Server) AllContainersListHandler(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()
	containers, err := srv.dockerClient.ListAllContainers(ctx)
	if err != nil {
		http.Error(w, "Docker is unavailable", http.StatusBadGateway)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(containers)
}

func (srv *Server) OverviewHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(srv.metricSource.Current())
}

func (srv *Server) HistoryHandler(w http.ResponseWriter, r *http.Request) {
	id := r.URL.Query().Get("id")
	if len(id) == 0 || len(id) > 64 {
		http.Error(w, "Invalid container ID", http.StatusBadRequest)
		return
	}
	minutes := 60
	if value := r.URL.Query().Get("minutes"); value != "" {
		parsed, err := strconv.Atoi(value)
		if err != nil || parsed < 1 || parsed > 1440 {
			http.Error(w, "Invalid time range", http.StatusBadRequest)
			return
		}
		minutes = parsed
	}
	samples, err := srv.metricSource.History(r.Context(), id, time.Now().Add(-time.Duration(minutes)*time.Minute))
	if err != nil {
		http.Error(w, "Metric history is unavailable", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(samples)
}
