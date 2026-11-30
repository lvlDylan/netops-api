package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"netops-api/internal/domain"
)

type DeviceRepository struct {
	db *sql.DB
}

func NewDeviceRepository(db *sql.DB) *DeviceRepository {
	return &DeviceRepository{db: db}
}

func (r *DeviceRepository) GetDevices(ctx context.Context) ([]domain.Device, error) {
	query := `SELECT id, hostname, os, platform, arch, cpu_cores, agent, ipaddress, is_online, last_seen FROM device`
	rows, err := r.db.QueryContext(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("erreur lors du SELECT device: %v", err)
	}
	defer rows.Close()

	var devices []domain.Device
	for rows.Next() {
		var device domain.Device
		err := rows.Scan(&device.ID, &device.Hostname, &device.OS, &device.Platform, &device.Arch, &device.CPUCores, &device.AgentVersion, &device.IPAddress, &device.IsOnline, &device.LastSeenAt)
		if err != nil {
			return nil, fmt.Errorf("erreur lors du scan d'une ligne device: %v", err)
		}

		devices = append(devices, device)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("erreur lors de l'itération sur les lignes: %v", err)
	}

	return devices, nil
}

func (r *DeviceRepository) GetDevicesByOnlineStatus(ctx context.Context, online bool) ([]domain.Device, error) {
	query := `
		SELECT id, hostname, os, platform, arch, cpu_cores, agent, ipaddress, is_online, last_seen
		FROM device
		WHERE is_online = ?`
	rows, err := r.db.QueryContext(ctx, query, online)
	if err != nil {
		return nil, fmt.Errorf("erreur lors du SELECT device (is_online): %v", err)
	}
	defer rows.Close()

	devices := make([]domain.Device, 0)
	for rows.Next() {
		var device domain.Device
		err := rows.Scan(
			&device.ID, &device.Hostname, &device.OS, &device.Platform,
			&device.Arch, &device.CPUCores, &device.AgentVersion,
			&device.IPAddress, &device.IsOnline, &device.LastSeenAt,
		)
		if err != nil {
			return nil, fmt.Errorf("erreur lors du scan d'une ligne device: %w", err)
		}
		devices = append(devices, device)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("erreur lors de l'itération sur les lignes: %w", err)
	}

	return devices, nil
}

func (r *DeviceRepository) GetDeviceByID(ctx context.Context, id string) (*domain.Device, error) {
	query := `SELECT id, hostname, os, platform, arch, cpu_cores, agent, ipaddress, is_online, last_seen FROM device WHERE id=?`
	var device domain.Device

	err := r.db.QueryRowContext(ctx, query, id).Scan(&device.ID, &device.Hostname, &device.OS, &device.Platform, &device.Arch, &device.CPUCores, &device.AgentVersion, &device.IPAddress, &device.IsOnline, &device.LastSeenAt)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}
		return nil, fmt.Errorf("erreur lors de la récupération d'un device: %v", err)
	}

	return &device, nil
}
