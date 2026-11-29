package main

import (
	"context"
	"dockerwatch/docker"
	"dockerwatch/metrics"
	"dockerwatch/server"
	"errors"
	"flag"
	"fmt"
	"log"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"
)

func main() {
	if err := run(); err != nil && !errors.Is(err, flag.ErrHelp) {
		log.Fatal(err)
	}
}

func run() error {
	cfg, err := parseConfig(os.Args[1:], os.Stdout)
	if err != nil {
		return err
	}
	if cfg.showVersion {
		fmt.Println("dockerwatch", version)
		return nil
	}
	listener, err := net.Listen("tcp", cfg.address)
	if err != nil {
		return fmt.Errorf("listen on %s: %w", cfg.address, err)
	}
	defer listener.Close()
	dockerClient, err := docker.NewDockerClient()
	if err != nil {
		return err
	}
	defer dockerClient.Close()
	store, err := metrics.Open(cfg.database)
	if err != nil {
		return err
	}
	defer store.Close()
	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer cancel()
	monitor := metrics.NewMonitor(dockerClient, store)
	done := make(chan struct{})
	go func() { defer close(done); monitor.Run(ctx) }()
	defer func() { cancel(); <-done }()
	httpServer := &http.Server{Handler: server.NewServer(dockerClient, monitor).Handler(), ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 10 * time.Second, WriteTimeout: 45 * time.Second, IdleTimeout: 60 * time.Second}
	shutdownDone := make(chan struct{})
	go func() {
		defer close(shutdownDone)
		<-ctx.Done()
		shutdown, stop := context.WithTimeout(context.Background(), 5*time.Second)
		defer stop()
		if err := httpServer.Shutdown(shutdown); err != nil {
			httpServer.Close()
		}
	}()
	fmt.Printf("Dockerwatch http://%s\n", listener.Addr())
	err = httpServer.Serve(listener)
	cancel()
	<-shutdownDone
	if errors.Is(err, http.ErrServerClosed) {
		return nil
	}
	return err
}
