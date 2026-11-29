package metrics

import (
	"context"
	"database/sql"
	"dockerwatch/docker"
	"fmt"
	"os"
	"path/filepath"
	"time"

	_ "modernc.org/sqlite"
)

type Store struct {
	db *sql.DB
}

func Open(path string) (*Store, error) {
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		return nil, fmt.Errorf("create data directory: %w", err)
	}
	db, err := sql.Open("sqlite", path)
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(1)
	for _, statement := range []string{
		"PRAGMA journal_mode=WAL",
		"PRAGMA busy_timeout=5000",
		`CREATE TABLE IF NOT EXISTS samples (
			container_id TEXT NOT NULL,
			recorded_at INTEGER NOT NULL,
			cpu_percent REAL NOT NULL,
			memory_bytes INTEGER NOT NULL,
			memory_limit INTEGER NOT NULL,
			network_rx INTEGER NOT NULL,
			network_tx INTEGER NOT NULL,
			block_read INTEGER NOT NULL,
			block_write INTEGER NOT NULL,
			pids INTEGER NOT NULL,
			PRIMARY KEY (container_id, recorded_at)
		)`,
		"CREATE INDEX IF NOT EXISTS samples_time ON samples (recorded_at)",
	} {
		if _, err := db.Exec(statement); err != nil {
			db.Close()
			return nil, fmt.Errorf("initialize database: %w", err)
		}
	}
	return &Store{db: db}, nil
}

func (s *Store) Close() error {
	return s.db.Close()
}

func (s *Store) Save(ctx context.Context, samples []docker.Sample) error {
	if len(samples) == 0 {
		return nil
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	for _, sample := range samples {
		_, err := tx.ExecContext(ctx, `INSERT OR REPLACE INTO samples VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
			sample.ContainerID, sample.RecordedAt.UnixMilli(), sample.CPUPercent,
			sample.MemoryBytes, sample.MemoryLimit, sample.NetworkRx, sample.NetworkTx,
			sample.BlockRead, sample.BlockWrite, sample.PIDs)
		if err != nil {
			return err
		}
	}
	return tx.Commit()
}

func (s *Store) History(ctx context.Context, id string, since time.Time) ([]docker.Sample, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT recorded_at, cpu_percent, memory_bytes, memory_limit,
		network_rx, network_tx, block_read, block_write, pids FROM samples
		WHERE container_id = ? AND recorded_at >= ? ORDER BY recorded_at ASC`, id, since.UnixMilli())
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	samples := make([]docker.Sample, 0)
	for rows.Next() {
		var sample docker.Sample
		var timestamp int64
		if err := rows.Scan(&timestamp, &sample.CPUPercent, &sample.MemoryBytes, &sample.MemoryLimit,
			&sample.NetworkRx, &sample.NetworkTx, &sample.BlockRead, &sample.BlockWrite, &sample.PIDs); err != nil {
			return nil, err
		}
		sample.ContainerID = id
		sample.RecordedAt = time.UnixMilli(timestamp).UTC()
		samples = append(samples, sample)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	if len(samples) > 720 {
		selected := make([]docker.Sample, 720)
		for index := range selected {
			position := index * (len(samples) - 1) / (len(selected) - 1)
			selected[index] = samples[position]
		}
		samples = selected
	}
	return samples, nil
}

func (s *Store) Prune(ctx context.Context, before time.Time) error {
	_, err := s.db.ExecContext(ctx, "DELETE FROM samples WHERE recorded_at < ?", before.UnixMilli())
	return err
}
