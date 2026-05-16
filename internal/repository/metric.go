package repository

import (
	"fmt"
	"sort"
	"time"

	"github.com/dataagent/desktop/internal/model"
)

// MetricRepository handles business metric persistence
type MetricRepository struct {
	db *FileDB
}

// NewMetricRepository creates a new MetricRepository
func NewMetricRepository(db *FileDB) *MetricRepository {
	return &MetricRepository{db: db}
}

// List returns metrics for a connection
func (r *MetricRepository) List(connectionID string) ([]model.BusinessMetric, error) {
	ids, err := r.db.List("metrics")
	if err != nil {
		return nil, err
	}

	var metrics []model.BusinessMetric
	for _, id := range ids {
		var m model.BusinessMetric
		if err := r.db.Load("metrics", id, &m); err == nil {
			if m.ConnectionID == connectionID || m.ConnectionID == "" {
				metrics = append(metrics, m)
			}
		}
	}

	sort.Slice(metrics, func(i, j int) bool {
		return metrics[i].Name < metrics[j].Name
	})

	return metrics, nil
}

// Get returns a metric by ID
func (r *MetricRepository) Get(id string) (*model.BusinessMetric, error) {
	var m model.BusinessMetric
	if err := r.db.Load("metrics", id, &m); err != nil {
		return nil, fmt.Errorf("metric not found: %s", id)
	}
	return &m, nil
}

// Create inserts a new metric
func (r *MetricRepository) Create(metric *model.BusinessMetric) error {
	if metric.CreatedAt.IsZero() {
		metric.CreatedAt = time.Now()
	}
	return r.db.Save("metrics", metric.ID, metric)
}

// Delete removes a metric
func (r *MetricRepository) Delete(id string) error {
	return r.db.Delete("metrics", id)
}
