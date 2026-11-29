package docker

import (
	"math"
	"testing"
	"time"

	"github.com/moby/moby/api/types/container"
)

func TestSampleFromStats(t *testing.T) {
	stats := container.StatsResponse{
		Read:        time.Unix(100, 0),
		CPUStats:    container.CPUStats{CPUUsage: container.CPUUsage{TotalUsage: 150}, SystemUsage: 1200, OnlineCPUs: 4},
		PreCPUStats: container.CPUStats{CPUUsage: container.CPUUsage{TotalUsage: 100}, SystemUsage: 1000},
		MemoryStats: container.MemoryStats{Usage: 1000, Limit: 2000, Stats: map[string]uint64{"inactive_file": 200}},
		Networks:    map[string]container.NetworkStats{"eth0": {RxBytes: 12, TxBytes: 34}},
		BlkioStats:  container.BlkioStats{IoServiceBytesRecursive: []container.BlkioStatEntry{{Op: "Read", Value: 5}, {Op: "Write", Value: 7}}},
	}
	sample := sampleFromStats("abc", stats)
	if math.Abs(sample.CPUPercent-100) > 0.001 || sample.MemoryBytes != 800 || sample.NetworkRx != 12 || sample.NetworkTx != 34 || sample.BlockRead != 5 || sample.BlockWrite != 7 {
		t.Fatalf("unexpected sample: %+v", sample)
	}
}

func TestSampleWithMissingPreviousCPU(t *testing.T) {
	stats := container.StatsResponse{CPUStats: container.CPUStats{CPUUsage: container.CPUUsage{TotalUsage: 100}, SystemUsage: 1000, OnlineCPUs: 4}}
	if sample := sampleFromStats("abc", stats); sample.CPUPercent != 0 {
		t.Fatalf("expected zero CPU without a previous sample, got %f", sample.CPUPercent)
	}
}

func TestWindowsCPUAndReclaimableMemory(t *testing.T) {
	stats := container.StatsResponse{
		OSType: "windows", Read: time.Unix(101, 0), PreRead: time.Unix(100, 0),
		CPUStats:    container.CPUStats{CPUUsage: container.CPUUsage{TotalUsage: 6000000}},
		PreCPUStats: container.CPUStats{CPUUsage: container.CPUUsage{TotalUsage: 1000000}},
	}
	if sample := sampleFromStats("windows", stats); sample.CPUPercent != 50 {
		t.Fatalf("expected half a core, got %v", sample.CPUPercent)
	}
	stats = container.StatsResponse{MemoryStats: container.MemoryStats{Usage: 1024, Stats: map[string]uint64{"inactive_file": 1024}}}
	if sample := sampleFromStats("linux", stats); sample.MemoryBytes != 0 {
		t.Fatalf("reclaimable memory included: %d", sample.MemoryBytes)
	}
}
