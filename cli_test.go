package main

import (
	"io"
	"testing"
)

func TestCLIConfig(t *testing.T) {
	t.Setenv("DOCKERWATCH_ADDR", "127.0.0.1:8080")
	t.Setenv("DOCKERWATCH_DB", "")
	cfg, err := parseConfig([]string{"--port", "9090", "--db", "test.db"}, io.Discard)
	if err != nil || cfg.address != "127.0.0.1:9090" || cfg.database != "test.db" {
		t.Fatalf("invalid config: %+v %v", cfg, err)
	}
	for _, args := range [][]string{{"--port", "0"}, {"--port", "65536"}, {"--port", "abc"}, {"unknown"}} {
		if _, err := parseConfig(args, io.Discard); err == nil {
			t.Fatalf("accepted invalid arguments %v", args)
		}
	}
}
