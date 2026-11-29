package main

import (
	"dockerwatch/docker"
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

	address := os.Getenv("DOCKERWATCH_ADDR")
	if address == "" {
		address = ":8080"
	}

	log.Printf("Dockerwatch listening on %s", address)
	log.Fatal(http.ListenAndServe(address, server.NewServer(dockerClient).Handler()))
}
