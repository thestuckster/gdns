package internal

import (
	"database/sql"
	"errors"
	"fmt"

	_ "github.com/mattn/go-sqlite3"
)

type DNSEntry struct {
	ID   int
	Name string
	IP   string
}

type DB struct {
	conn *sql.DB
}

func OpenDB(path string) (*DB, error) {
	conn, err := sql.Open("sqlite3", path)
	if err != nil {
		return nil, fmt.Errorf("opening database: %w", err)
	}

	_, err = conn.Exec(`
		CREATE TABLE IF NOT EXISTS dns_entries (
		    id INTEGER PRIMARY KEY AUTOINCREMENT,
			name TEXT NOT NULL,
			ip   TEXT NOT NULL
		)
	`)
	if err != nil {
		_ = conn.Close()
		return nil, fmt.Errorf("creating table: %w", err)
	}

	return &DB{conn: conn}, nil
}

func (db *DB) Close() error {
	return db.conn.Close()
}

func (db *DB) Add(entry DNSEntry) error {
	_, err := db.conn.Exec(
		`INSERT INTO dns_entries (name, ip) VALUES (?, ?)`,
		entry.Name, entry.IP,
	)
	if err != nil {
		return fmt.Errorf("adding entry %q: %w", entry.Name, err)
	}
	return nil
}

func (db *DB) Update(entry DNSEntry) error {
	res, err := db.conn.Exec(
		`UPDATE dns_entries SET ip = ? WHERE name = ?`,
		entry.IP, entry.Name,
	)
	if err != nil {
		return fmt.Errorf("updating entry %q: %w", entry.Name, err)
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return fmt.Errorf("entry %q not found", entry.Name)
	}
	return nil
}

func (db *DB) Remove(name string) error {
	res, err := db.conn.Exec(`DELETE FROM dns_entries WHERE name = ?`, name)
	if err != nil {
		return fmt.Errorf("removing entry %q: %w", name, err)
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return fmt.Errorf("entry %q not found", name)
	}
	return nil
}

func (db *DB) LookUpLocalIP(name string) (*DNSEntry, error) {
	row := db.conn.QueryRow(`SELECT name, ip FROM dns_entries WHERE name = ?`, name)
	var entry DNSEntry
	err := row.Scan(&entry.Name, &entry.IP)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("querying entry %q: %w", name, err)
	}
	return &entry, nil
}

func (db *DB) ListAll() ([]DNSEntry, error) {
	rows, err := db.conn.Query(`SELECT id, name, ip FROM dns_entries ORDER BY name`)
	if err != nil {
		return nil, fmt.Errorf("listing entries: %w", err)
	}
	defer rows.Close()

	var entries []DNSEntry
	for rows.Next() {
		var e DNSEntry
		if err := rows.Scan(&e.ID, &e.Name, &e.IP); err != nil {
			return nil, fmt.Errorf("scanning entry: %w", err)
		}
		entries = append(entries, e)
	}
	return entries, rows.Err()
}

func (db *DB) GetByID(id int) (*DNSEntry, error) {
	row := db.conn.QueryRow(`SELECT id, name, ip FROM dns_entries WHERE id = ?`, id)
	var entry DNSEntry
	err := row.Scan(&entry.ID, &entry.Name, &entry.IP)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("querying entry %d: %w", id, err)
	}
	return &entry, nil
}

func (db *DB) GetByName(name string) (*DNSEntry, error) {
	row := db.conn.QueryRow(`SELECT id, name, ip FROM dns_entries WHERE name = ?`, name)
	var entry DNSEntry
	err := row.Scan(&entry.ID, &entry.Name, &entry.IP)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("querying entry %q: %w", name, err)
	}
	return &entry, nil
}

func (db *DB) RemoveByID(id int) error {
	res, err := db.conn.Exec(`DELETE FROM dns_entries WHERE id = ?`, id)
	if err != nil {
		return fmt.Errorf("removing entry %d: %w", id, err)
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return fmt.Errorf("entry %d not found", id)
	}
	return nil
}

func (db *DB) UpdateByID(entry DNSEntry) error {
	res, err := db.conn.Exec(
		`UPDATE dns_entries SET name = ?, ip = ? WHERE id = ?`,
		entry.Name, entry.IP, entry.ID,
	)
	if err != nil {
		return fmt.Errorf("updating entry %d: %w", entry.ID, err)
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return fmt.Errorf("entry %d not found", entry.ID)
	}
	return nil
}
