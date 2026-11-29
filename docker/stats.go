package docker

import (
	"context"
	"encoding/json"
	"time"

	"github.com/moby/moby/api/types/container"
	"github.com/moby/moby/client"
)

func (d *DockerClient) ReadStats(ctx context.Context, id string) (Sample, error) {
	result, err := d.client.ContainerStats(ctx, id, client.ContainerStatsOptions{IncludePreviousSample: true})
	if err != nil {
		return Sample{}, err
	}
	defer result.Body.Close()

	var stats container.StatsResponse
	if err := json.NewDecoder(result.Body).Decode(&stats); err != nil {
		return Sample{}, err
	}
	return sampleFromStats(id, stats), nil
}

func sampleFromStats(id string, stats container.StatsResponse) Sample {
	sample := Sample{ContainerID: id, RecordedAt: stats.Read, MemoryLimit: stats.MemoryStats.Limit, PIDs: stats.PidsStats.Current}
	if sample.RecordedAt.IsZero() {
		sample.RecordedAt = time.Now().UTC()
	}

	cpu := stats.CPUStats.CPUUsage.TotalUsage
	previousCPU := stats.PreCPUStats.CPUUsage.TotalUsage
	system := stats.CPUStats.SystemUsage
	previousSystem := stats.PreCPUStats.SystemUsage
	if stats.OSType == "windows" && !stats.PreRead.IsZero() && stats.Read.After(stats.PreRead) && cpu >= previousCPU {
		elapsed := float64(stats.Read.Sub(stats.PreRead).Nanoseconds()) / 100
		sample.CPUPercent = float64(cpu-previousCPU) / elapsed * 100
	}
	if previousSystem > 0 && cpu >= previousCPU && system > previousSystem {
		cores := stats.CPUStats.OnlineCPUs
		if cores == 0 {
			cores = uint32(len(stats.CPUStats.CPUUsage.PercpuUsage))
		}
		if cores > 0 {
			sample.CPUPercent = float64(cpu-previousCPU) / float64(system-previousSystem) * float64(cores) * 100
		}
	}

	sample.MemoryBytes = stats.MemoryStats.Usage
	if stats.OSType != "windows" {
		inactive := stats.MemoryStats.Stats["inactive_file"]
		if inactive == 0 {
			inactive = stats.MemoryStats.Stats["total_inactive_file"]
		}
		if inactive <= sample.MemoryBytes {
			sample.MemoryBytes -= inactive
		}
	} else if stats.MemoryStats.PrivateWorkingSet > 0 {
		sample.MemoryBytes = stats.MemoryStats.PrivateWorkingSet
	}

	for _, network := range stats.Networks {
		sample.NetworkRx += network.RxBytes
		sample.NetworkTx += network.TxBytes
	}
	for _, entry := range stats.BlkioStats.IoServiceBytesRecursive {
		switch entry.Op {
		case "Read", "read":
			sample.BlockRead += entry.Value
		case "Write", "write":
			sample.BlockWrite += entry.Value
		}
	}
	if stats.OSType == "windows" {
		sample.BlockRead = stats.StorageStats.ReadSizeBytes
		sample.BlockWrite = stats.StorageStats.WriteSizeBytes
	}
	return sample
}
