package repository

import (
	"database/sql"
	"fmt"
	"time"

	"github.com/dataagent/desktop/internal/model"
)

// ConnectionSQLiteRepository handles connection profile persistence in SQLite
type ConnectionSQLiteRepository struct {
	db *sql.DB
}

// NewConnectionSQLiteRepository creates a new SQLite-based connection repository
func NewConnectionSQLiteRepository(db *sql.DB) *ConnectionSQLiteRepository {
	return &ConnectionSQLiteRepository{db: db}
}

// List returns all connection profiles
func (r *ConnectionSQLiteRepository) List() ([]model.ConnectionProfile, error) {
	rows, err := r.db.Query(
		"SELECT id, name, db_type, host, port, database_name, username, keyring_key, sampling_config, created_at, updated_at FROM connection_profiles ORDER BY name",
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var profiles []model.ConnectionProfile
	for rows.Next() {
		var p model.ConnectionProfile
		var port sql.NullInt64
		var dbName, username, sampling sql.NullString
		if err := rows.Scan(&p.ID, &p.Name, &p.DbType, &p.Host, &port, &dbName, &username, &p.KeyringKey, &sampling, &p.CreatedAt, &p.UpdatedAt); err != nil {
			return nil, err
		}
		if port.Valid {
			p.Port = int(port.Int64)
		}
		if dbName.Valid {
			p.DatabaseName = dbName.String
		}
		if username.Valid {
			p.Username = username.String
		}
		if sampling.Valid {
			p.SamplingConfig = sampling.String
		}
		profiles = append(profiles, p)
	}
	return profiles, rows.Err()
}

// Get returns a connection profile by ID
func (r *ConnectionSQLiteRepository) Get(id string) (*model.ConnectionProfile, error) {
	var p model.ConnectionProfile
	var port sql.NullInt64
	var dbName, username, sampling sql.NullString
	err := r.db.QueryRow(
		"SELECT id, name, db_type, host, port, database_name, username, keyring_key, sampling_config, created_at, updated_at FROM connection_profiles WHERE id = ?",
		id,
	).Scan(&p.ID, &p.Name, &p.DbType, &p.Host, &port, &dbName, &username, &p.KeyringKey, &sampling, &p.CreatedAt, &p.UpdatedAt)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("connection not found")
		}
		return nil, err
	}
	if port.Valid {
		p.Port = int(port.Int64)
	}
	if dbName.Valid {
		p.DatabaseName = dbName.String
	}
	if username.Valid {
		p.Username = username.String
	}
	if sampling.Valid {
		p.SamplingConfig = sampling.String
	}
	return &p, nil
}

// Create inserts a new connection profile
func (r *ConnectionSQLiteRepository) Create(profile *model.ConnectionProfile) error {
	if profile.CreatedAt.IsZero() {
		profile.CreatedAt = time.Now()
		profile.UpdatedAt = time.Now()
	}
	_, err := r.db.Exec(
		"INSERT INTO connection_profiles (id, name, db_type, host, port, database_name, username, keyring_key, sampling_config, created_at, updated_at) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)",
		profile.ID, profile.Name, profile.DbType, profile.Host, profile.Port, profile.DatabaseName, profile.Username, profile.KeyringKey, profile.SamplingConfig, profile.CreatedAt, profile.UpdatedAt,
	)
	return err
}

// Update updates a connection profile
func (r *ConnectionSQLiteRepository) Update(profile *model.ConnectionProfile) error {
	profile.UpdatedAt = time.Now()
	_, err := r.db.Exec(
		"UPDATE connection_profiles SET name = ?, db_type = ?, host = ?, port = ?, database_name = ?, username = ?, keyring_key = ?, sampling_config = ?, updated_at = ? WHERE id = ?",
		profile.Name, profile.DbType, profile.Host, profile.Port, profile.DatabaseName, profile.Username, profile.KeyringKey, profile.SamplingConfig, profile.UpdatedAt, profile.ID,
	)
	return err
}

// Delete removes a connection profile
func (r *ConnectionSQLiteRepository) Delete(id string) error {
	_, err := r.db.Exec("DELETE FROM connection_profiles WHERE id = ?", id)
	return err
}

// GetOrphanedSessions returns sessions that reference deleted connections
func (r *ConnectionSQLiteRepository) GetOrphanedSessions() ([]model.ChatSession, error) {
	rows, err := r.db.Query(`
		SELECT s.id, s.name, s.connection_id, s.created_at
		FROM chat_sessions s
		LEFT JOIN connection_profiles c ON s.connection_id = c.id
		WHERE c.id IS NULL AND s.deleted_at IS NULL
		ORDER BY s.created_at DESC
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var sessions []model.ChatSession
	for rows.Next() {
		var s model.ChatSession
		if err := rows.Scan(&s.ID, &s.Name, &s.ConnectionID, &s.CreatedAt); err != nil {
			return nil, err
		}
		sessions = append(sessions, s)
	}
	return sessions, rows.Err()
}
