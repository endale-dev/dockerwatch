package main

import (
	"context"
	"dockerwatch/docker"
	"dockerwatch/metrics"
	"dockerwatch/server"
	"log"
	"net/http"
	"os"
)

func main() {
	dockerClient, err := docker.NewDockerClient()
	if err != nil {
		log.Fatal(err)
	}
	defer dockerClient.Close()
	path := os.Getenv("DOCKERWATCH_DB")
	if path == "" {
		path = "data/dockerwatch.db"
	}
	store, err := metrics.Open(path)
	if err != nil {
		log.Fatal(err)
	}
	defer store.Close()
	monitor := metrics.NewMonitor(dockerClient, store)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	go monitor.Run(ctx)

	address := os.Getenv("DOCKERWATCH_ADDR")
	if address == "" {
		address = "127.0.0.1:8080"
	}

	log.Printf("Dockerwatch listening on %s", address)
	if err := http.ListenAndServe(address, server.NewServer(dockerClient, monitor).Handler()); err != nil {
		log.Print(err)
	}
}
