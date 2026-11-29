package metrics

import (
	"context"
	"dockerwatch/docker"
	"log"
	"strings"
	"sync"
	"time"
)

type Source interface {
	ListAllContainers(context.Context) ([]docker.Container, error)
	ReadStats(context.Context, string) (docker.Sample, error)
}

type ContainerView struct {
	docker.Container
	Metrics *docker.Sample `json:"metrics"`
}

type Totals struct {
	Containers  int     `json:"containers"`
	Running     int     `json:"running"`
	CPUPercent  float64 `json:"cpu_percent"`
	MemoryBytes uint64  `json:"memory_bytes"`
}

type Snapshot struct {
	UpdatedAt  time.Time       `json:"updated_at"`
	Connected  bool            `json:"connected"`
	Error      string          `json:"error,omitempty"`
	Totals     Totals          `json:"totals"`
	Containers []ContainerView `json:"containers"`
}

type Monitor struct {
	source  Source
	store   *Store
	mu      sync.RWMutex
	latest  Snapshot
	refresh chan struct{}
}

func NewMonitor(source Source, store *Store) *Monitor {
	return &Monitor{source: source, store: store, latest: Snapshot{Containers: []ContainerView{}}, refresh: make(chan struct{}, 1)}
}

func (m *Monitor) RequestRefresh() {
	select {
	case m.refresh <- struct{}{}:
	default:
	}
}

func (m *Monitor) Current() Snapshot {
	m.mu.RLock()
	defer m.mu.RUnlock()
	result := m.latest
	result.Containers = make([]ContainerView, len(m.latest.Containers))
	copy(result.Containers, m.latest.Containers)
	return result
}

func (m *Monitor) History(ctx context.Context, id string, since time.Time) ([]docker.Sample, error) {
	return m.store.History(ctx, id, since)
}

func (m *Monitor) Run(ctx context.Context) {
	if err := m.store.Prune(ctx, time.Now().Add(-7*24*time.Hour)); err != nil {
		log.Printf("prune metrics: %v", err)
	}
	m.Refresh(ctx)
	ticker := time.NewTicker(5 * time.Second)
	defer ticker.Stop()
	prune := time.NewTicker(time.Hour)
	defer prune.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			m.Refresh(ctx)
		case <-m.refresh:
			m.Refresh(ctx)
		case <-prune.C:
			if err := m.store.Prune(ctx, time.Now().Add(-7*24*time.Hour)); err != nil {
				log.Printf("prune metrics: %v", err)
			}
		}
	}
}

func (m *Monitor) Refresh(ctx context.Context) {
	ctx, cancel := context.WithTimeout(ctx, 20*time.Second)
	defer cancel()
	containers, err := m.source.ListAllContainers(ctx)
	if err != nil {
		m.publish(Snapshot{UpdatedAt: time.Now().UTC(), Error: "Docker is unavailable", Containers: []ContainerView{}})
		return
	}

	views := make([]ContainerView, len(containers))
	jobs := make(chan int)
	var workers sync.WaitGroup
	for worker := 0; worker < 8; worker++ {
		workers.Add(1)
		go func() {
			defer workers.Done()
			for index := range jobs {
				statCtx, statCancel := context.WithTimeout(ctx, 4*time.Second)
				sample, err := m.source.ReadStats(statCtx, containers[index].ID)
				statCancel()
				if err == nil {
					views[index].Metrics = &sample
				}
			}
		}()
	}
	for index, item := range containers {
		views[index].Container = item
		if strings.EqualFold(item.State, "running") {
			jobs <- index
		}
	}
	close(jobs)
	workers.Wait()

	snapshot := Snapshot{UpdatedAt: time.Now().UTC(), Connected: true, Containers: views}
	snapshot.Totals.Containers = len(views)
	samples := make([]docker.Sample, 0, len(views))
	for _, view := range views {
		if strings.EqualFold(view.State, "running") {
			snapshot.Totals.Running++
			if view.Metrics == nil {
				snapshot.Error = "Some container metrics are unavailable; totals may be incomplete"
			}
		}
		if view.Metrics != nil {
			snapshot.Totals.CPUPercent += view.Metrics.CPUPercent
			snapshot.Totals.MemoryBytes += view.Metrics.MemoryBytes
			samples = append(samples, *view.Metrics)
		}
	}
	if err := m.store.Save(ctx, samples); err != nil {
		log.Printf("save metrics: %v", err)
		snapshot.Error = "Metric history is unavailable"
	}
	m.publish(snapshot)
}

func (m *Monitor) publish(snapshot Snapshot) {
	m.mu.Lock()
	m.latest = snapshot
	m.mu.Unlock()
}
