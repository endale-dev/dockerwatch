package metrics

import (
	"context"
	"dockerwatch/docker"
	"path/filepath"
	"testing"
	"time"
)

func TestStoreHistoryAndPrune(t *testing.T) {
	store, err := Open(filepath.Join(t.TempDir(), "metrics.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	ctx := context.Background()
	now := time.Now().UTC().Truncate(time.Millisecond)
	samples := []docker.Sample{
		{ContainerID: "abc", RecordedAt: now.Add(-time.Minute), CPUPercent: 12.5, MemoryBytes: 2048},
		{ContainerID: "abc", RecordedAt: now, CPUPercent: 20, MemoryBytes: 4096},
		{ContainerID: "other", RecordedAt: now, CPUPercent: 50},
	}
	if err := store.Save(ctx, samples); err != nil {
		t.Fatal(err)
	}
	history, err := store.History(ctx, "abc", now.Add(-time.Hour))
	if err != nil || len(history) != 2 || history[0].CPUPercent != 12.5 || history[1].MemoryBytes != 4096 {
		t.Fatalf("unexpected history: %+v, %v", history, err)
	}
	if err := store.Prune(ctx, now.Add(-30*time.Second)); err != nil {
		t.Fatal(err)
	}
	history, err = store.History(ctx, "abc", now.Add(-time.Hour))
	if err != nil || len(history) != 1 {
		t.Fatalf("unexpected pruned history: %+v, %v", history, err)
	}
}
