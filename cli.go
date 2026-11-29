package main

import (
	"flag"
	"fmt"
	"io"
	"net"
	"os"
	"path/filepath"
	"strconv"
)

var version = "dev"

type config struct {
	address     string
	database    string
	showVersion bool
}

func parseConfig(args []string, output io.Writer) (config, error) {
	host, port := "127.0.0.1", 8080
	if address := os.Getenv("DOCKERWATCH_ADDR"); address != "" {
		var value string
		var err error
		host, value, err = net.SplitHostPort(address)
		if err != nil {
			return config{}, fmt.Errorf("invalid DOCKERWATCH_ADDR: %w", err)
		}
		port, err = strconv.Atoi(value)
		if err != nil {
			return config{}, fmt.Errorf("invalid port: %s", value)
		}
	}
	path := os.Getenv("DOCKERWATCH_DB")
	flags := flag.NewFlagSet("dockerwatch", flag.ContinueOnError)
	flags.SetOutput(output)
	flags.StringVar(&host, "host", host, "Listen host")
	flags.IntVar(&port, "port", port, "Listen port")
	flags.StringVar(&path, "db", path, "SQLite database path")
	showVersion := flags.Bool("version", false, "Print version")
	if err := flags.Parse(args); err != nil {
		return config{}, err
	}
	if flags.NArg() != 0 {
		return config{}, fmt.Errorf("unexpected argument: %s", flags.Arg(0))
	}
	if port < 1 || port > 65535 {
		return config{}, fmt.Errorf("port must be between 1 and 65535")
	}
	if path == "" {
		dir, err := os.UserConfigDir()
		if err != nil {
			return config{}, fmt.Errorf("find data directory: %w", err)
		}
		path = filepath.Join(dir, "dockerwatch", "metrics.db")
	}
	return config{address: net.JoinHostPort(host, strconv.Itoa(port)), database: path, showVersion: *showVersion}, nil
}
