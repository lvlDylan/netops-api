package repository

import (
	"context"
	"database/sql"
	"fmt"
	"netops-api/internal/domain"
	"strings"
)

type AverageRepository struct {
	db *sql.DB
}

func NewAverageRepository(db *sql.DB) *AverageRepository {
	return &AverageRepository{db: db}
}

func (r *AverageRepository) GetAverageReports(ctx context.Context) ([]domain.Average, error) {
	query := `
		SELECT id, device_id, period_start, mem_usage_percent, cpu_usage_percent
		FROM device_average
		ORDER BY period_start DESC`
	return r.fetchAverages(ctx, query)
}

func (r *AverageRepository) GetAverageByDeviceID(ctx context.Context, deviceID string) ([]domain.Average, error) {
	query := `
		SELECT id, device_id, period_start, mem_usage_percent, cpu_usage_percent
		FROM device_average
		WHERE device_id = ?
		ORDER BY period_start DESC`
	return r.fetchAverages(ctx, query, deviceID)
}

func (r *AverageRepository) fetchAverages(ctx context.Context, query string, args ...any) ([]domain.Average, error) {
	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("erreur lors du SELECT device_average: %w", err)
	}
	defer rows.Close()

	averages := make([]domain.Average, 0)
	var averageIDs []int
	indexByID := make(map[int]int)

	for rows.Next() {
		var avg domain.Average
		avg.Disks = make([]domain.DiskAverage, 0)

		err := rows.Scan(
			&avg.ID,
			&avg.DeviceID,
			&avg.PeriodStart,
			&avg.MemUsagePercent,
			&avg.CpuUsagePercent,
		)
		if err != nil {
			return nil, fmt.Errorf("erreur lors du scan d'une ligne device_average: %w", err)
		}

		indexByID[avg.ID] = len(averages)
		averages = append(averages, avg)
		averageIDs = append(averageIDs, avg.ID)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("erreur lors de l'itération sur device_average: %w", err)
	}

	if len(averages) == 0 {
		return averages, nil
	}

	placeholders := make([]string, len(averageIDs))
	diskArgs := make([]any, len(averageIDs))
	for i, id := range averageIDs {
		placeholders[i] = "?"
		diskArgs[i] = id
	}

	diskQuery := fmt.Sprintf(
		`SELECT device_average_id, mountpoint, usage_percent
		 FROM device_disk_average
		 WHERE device_average_id IN (%s)`,
		strings.Join(placeholders, ","),
	)

	diskRows, err := r.db.QueryContext(ctx, diskQuery, diskArgs...)
	if err != nil {
		return nil, fmt.Errorf("erreur lors du SELECT device_disk_average: %w", err)
	}
	defer diskRows.Close()

	for diskRows.Next() {
		var averageID int
		var d domain.DiskAverage
		if err := diskRows.Scan(&averageID, &d.Mountpoint, &d.UsagePercent); err != nil {
			return nil, fmt.Errorf("erreur lors du scan d'une ligne device_disk_average: %w", err)
		}

		if idx, ok := indexByID[averageID]; ok {
			averages[idx].Disks = append(averages[idx].Disks, d)
		}
	}

	if err := diskRows.Err(); err != nil {
		return nil, fmt.Errorf("erreur lors de l'itération sur device_disk_average: %w", err)
	}

	return averages, nil
}
