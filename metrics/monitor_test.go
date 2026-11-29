package metrics

import (
	"context"
	"dockerwatch/docker"
	"errors"
	"path/filepath"
	"testing"
	"time"
)

type testSource struct{ offline bool }

func (s *testSource) ListAllContainers(context.Context) ([]docker.Container, error) {
	if s.offline {
		return nil, errors.New("offline")
	}
	return []docker.Container{{ID: "good", State: "running"}, {ID: "failed", State: "running"}, {ID: "stopped", State: "exited"}}, nil
}

func (s *testSource) ReadStats(_ context.Context, id string) (docker.Sample, error) {
	if id != "good" {
		return docker.Sample{}, errors.New("unavailable")
	}
	return docker.Sample{ContainerID: id, RecordedAt: time.Now(), CPUPercent: 25, MemoryBytes: 1024}, nil
}

func TestMonitorPartialFailureAndRecovery(t *testing.T) {
	store, err := Open(filepath.Join(t.TempDir(), "metrics.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	source := &testSource{}
	monitor := NewMonitor(source, store)
	monitor.Refresh(context.Background())
	snapshot := monitor.Current()
	if !snapshot.Connected || snapshot.Error == "" || snapshot.Totals.Running != 2 || snapshot.Totals.CPUPercent != 25 {
		t.Fatalf("invalid partial snapshot: %+v", snapshot)
	}
	history, err := store.History(context.Background(), "good", time.Now().Add(-time.Minute))
	if err != nil || len(history) != 1 {
		t.Fatalf("sample not persisted: %v", err)
	}
	source.offline = true
	monitor.Refresh(context.Background())
	if snapshot := monitor.Current(); snapshot.Connected || len(snapshot.Containers) != 0 {
		t.Fatal("offline snapshot retained live readings")
	}
	source.offline = false
	monitor.Refresh(context.Background())
	if !monitor.Current().Connected {
		t.Fatal("monitor did not recover")
	}
}
