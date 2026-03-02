package store

import (
	"database/sql"
	"fmt"

	_ "modernc.org/sqlite"
)

type SQLiteStore struct {
    db *sql.DB
}

func NewSQLiteStore(dsn string) (*SQLiteStore, error) {
    db, err := sql.Open("sqlite", dsn)
    if err != nil {
        return nil, err
    }
    s := &SQLiteStore{db: db}
    if err := s.migrate(); err != nil {
        return nil, err
    }
    return s, nil
}

func (s *SQLiteStore) migrate() error {
    stmts := []string{
        `CREATE TABLE IF NOT EXISTS devices (id TEXT PRIMARY KEY, name TEXT, created_at DATETIME DEFAULT CURRENT_TIMESTAMP);`,
        `CREATE TABLE IF NOT EXISTS telemetry (id INTEGER PRIMARY KEY AUTOINCREMENT, topic TEXT, payload BLOB, ts DATETIME DEFAULT CURRENT_TIMESTAMP);`,
    }
    for _, sqlstmt := range stmts {
        if _, err := s.db.Exec(sqlstmt); err != nil {
            return fmt.Errorf("migrate: %w", err)
        }
    }
    return nil
}

func (s *SQLiteStore) SaveDevice(id, name string) error {
    _, err := s.db.Exec(`INSERT OR REPLACE INTO devices(id,name) VALUES(?,?)`, id, name)
    return err
}

func (s *SQLiteStore) ListDevices() ([]map[string]string, error) {
    rows, err := s.db.Query(`SELECT id,name FROM devices`)
    if err != nil {
        return nil, err
    }
    defer rows.Close()
    var out []map[string]string
    for rows.Next() {
        var id, name string
        if err := rows.Scan(&id, &name); err != nil {
            return nil, err
        }
        out = append(out, map[string]string{"id": id, "name": name})
    }
    return out, nil
}

func (s *SQLiteStore) SaveTelemetry(topic string, payload []byte) error {
    _, err := s.db.Exec(`INSERT INTO telemetry(topic,payload) VALUES(?,?)`, topic, payload)
    return err
}

func (s *SQLiteStore) Close() error {
    return s.db.Close()
}
