package repository

import (
	"context"
	"database/sql"
	"fmt"
	"netops-api/internal/domain"
	"strings"
	"time"
)

type ReportRepository struct {
	db *sql.DB
}

func NewReportRepository(db *sql.DB) *ReportRepository {
	return &ReportRepository{db: db}
}

func (r *ReportRepository) SetOffline(ctx context.Context, deviceID string) error {
	query := `UPDATE device SET is_online = FALSE, last_seen = UTC_TIMESTAMP(6) WHERE id = ?`
	_, err := r.db.ExecContext(ctx, query, deviceID)
	if err != nil {
		return fmt.Errorf("erreur lors du passage à offline dans la base de données: %v", err)
	}

	return nil
}

func (r *ReportRepository) UpsertDeviceOnRegister(ctx context.Context, req domain.RegisterMessage) error {
	query := `
    		INSERT INTO device (id, hostname, os, platform, arch, cpu_cores, agent, ipaddress, is_online, last_seen)
    		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)  
    		ON DUPLICATE KEY UPDATE
    		hostname = VALUES(hostname),
    		os = VALUES(os),
    		cpu_cores = VALUES(cpu_cores),
    		platform = VALUES(platform),
    		arch = VALUES(arch),
    		agent = VALUES(agent),
    		ipaddress = VALUES(ipaddress),
    		is_online = TRUE,
    		last_seen = UTC_TIMESTAMP(6);
    		`
	_, err := r.db.ExecContext(ctx, query,
		req.DeviceID, req.Identity.Hostname, req.Identity.OS,
		req.Identity.Platform, req.Identity.Arch, req.Identity.CPUCores, req.Identity.AgentVersion,
		req.Identity.IPAddress, true, time.Now())
	if err != nil {
		return fmt.Errorf("échec de l'UPSERT (register) device: %v", err)
	}

	return nil
}

func (r *ReportRepository) SaveHeartbeat(ctx context.Context, req domain.HeartbeatMessage) (int64, error) {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return 0, fmt.Errorf("impossible de démarrer la transaction: %w", err)
	}
	defer func() {
		_ = tx.Rollback()
	}()

	deviceQuery := `UPDATE device SET is_online = TRUE, last_seen = UTC_TIMESTAMP(6) WHERE id = ?`
	if _, err := tx.ExecContext(ctx, deviceQuery, req.DeviceID); err != nil {
		return 0, fmt.Errorf("erreur lors de l'update last_seen & is_online: %v", err)
	}

	reportQuery := `
		INSERT INTO report (
			send_at, device_id, uptime_seconds,
			mem_usage_percent, mem_used_bytes, mem_total_bytes,
			cpu_usage_percent
		) VALUES (?, ?, ?, ?, ?, ?, ?);
	`
	res, err := tx.ExecContext(ctx, reportQuery,
		req.SendAt,
		req.DeviceID,
		req.Metrics.UptimeSeconds,
		req.Metrics.MemoryMetrics.UsagePercent,
		req.Metrics.MemoryMetrics.UsedBytes,
		req.Metrics.MemoryMetrics.TotalBytes,
		req.Metrics.CPUMetrics.UsagePercent,
	)
	if err != nil {
		return 0, fmt.Errorf("échec de l'INSERT report: %w", err)
	}

	reportID, err := res.LastInsertId()
	if err != nil {
		return 0, fmt.Errorf("impossible de récupérer report_id: %w", err)
	}

	if len(req.Metrics.DiskMetrics) > 0 {
		diskQuery := `
			INSERT INTO disk (report_id, mountpoint, usage_percent, used_bytes, total_bytes)
			VALUES (?, ?, ?, ?, ?);
		`
		stmt, err := tx.PrepareContext(ctx, diskQuery)
		if err != nil {
			return 0, fmt.Errorf("erreur de préparation statement disk: %w", err)
		}
		defer stmt.Close()

		for _, d := range req.Metrics.DiskMetrics {
			if _, err := stmt.ExecContext(ctx,
				reportID,
				d.MountPoint,
				d.UsagePercent,
				d.UsedBytes,
				d.TotalBytes,
			); err != nil {
				return 0, fmt.Errorf("échec d'insertion du disque %s: %w", d.MountPoint, err)
			}
		}
	}

	if err := tx.Commit(); err != nil {
		return 0, fmt.Errorf("échec du commit transaction: %w", err)
	}

	return reportID, nil
}

func (r *ReportRepository) GetReports(ctx context.Context) ([]domain.Report, error) {
	query := `
		SELECT id, send_at, device_id, uptime_seconds,
		       mem_usage_percent, mem_used_bytes, mem_total_bytes,
		       cpu_usage_percent
		FROM report
		ORDER BY send_at DESC`
	return r.fetchReports(ctx, query)
}

func (r *ReportRepository) GetReportByDeviceID(ctx context.Context, deviceID string) ([]domain.Report, error) {
	query := `
		SELECT id, send_at, device_id, uptime_seconds,
		       mem_usage_percent, mem_used_bytes, mem_total_bytes,
		       cpu_usage_percent
		FROM report
		WHERE device_id = ?
		ORDER BY send_at DESC`
	return r.fetchReports(ctx, query, deviceID)
}

func (r *ReportRepository) fetchReports(ctx context.Context, query string, args ...any) ([]domain.Report, error) {
	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("erreur lors du SELECT report: %w", err)
	}
	defer rows.Close()

	reports := make([]domain.Report, 0)
	var reportIDs []int
	indexByID := make(map[int]int)

	for rows.Next() {
		var rep domain.Report
		rep.Metrics.DiskMetrics = make([]domain.DiskMetrics, 0)

		err := rows.Scan(
			&rep.ID,
			&rep.SendAt,
			&rep.DeviceID,
			&rep.Metrics.UptimeSeconds,
			&rep.Metrics.MemoryMetrics.UsagePercent,
			&rep.Metrics.MemoryMetrics.UsedBytes,
			&rep.Metrics.MemoryMetrics.TotalBytes,
			&rep.Metrics.CPUMetrics.UsagePercent,
		)
		if err != nil {
			return nil, fmt.Errorf("erreur lors du scan d'une ligne report: %w", err)
		}

		indexByID[rep.ID] = len(reports)
		reports = append(reports, rep)
		reportIDs = append(reportIDs, rep.ID)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("erreur lors de l'itération sur les lignes: %w", err)
	}

	if len(reports) == 0 {
		return reports, nil
	}

	placeholders := make([]string, len(reportIDs))
	diskArgs := make([]any, len(reportIDs))
	for i, id := range reportIDs {
		placeholders[i] = "?"
		diskArgs[i] = id
	}

	diskQuery := fmt.Sprintf(
		`SELECT report_id, mountpoint, usage_percent, used_bytes, total_bytes
		 FROM disk
		 WHERE report_id IN (%s)`,
		strings.Join(placeholders, ","),
	)

	diskRows, err := r.db.QueryContext(ctx, diskQuery, diskArgs...)
	if err != nil {
		return nil, fmt.Errorf("erreur lors du SELECT disk: %w", err)
	}
	defer diskRows.Close()

	for diskRows.Next() {
		var reportID int
		var d domain.DiskMetrics
		if err := diskRows.Scan(&reportID, &d.MountPoint, &d.UsagePercent, &d.UsedBytes, &d.TotalBytes); err != nil {
			return nil, fmt.Errorf("erreur lors du scan d'une ligne disk: %w", err)
		}

		if idx, ok := indexByID[reportID]; ok {
			reports[idx].Metrics.DiskMetrics = append(reports[idx].Metrics.DiskMetrics, d)
		}
	}

	if err := diskRows.Err(); err != nil {
		return nil, fmt.Errorf("erreur lors de l'itération sur disk: %w", err)
	}

	return reports, nil
}
