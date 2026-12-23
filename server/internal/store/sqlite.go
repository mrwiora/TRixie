package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"net/url"

	_ "modernc.org/sqlite"
)

type sqliteStore struct{ db *sql.DB }

func OpenSQLite(ctx context.Context, path string) (Store, error) {
	dsn := (&url.URL{Scheme: "file", Opaque: (&url.URL{Path: path}).EscapedPath()}).String() +
		"?_pragma=busy_timeout(10000)&_pragma=journal_mode(WAL)&_txlock=immediate"
	db, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, err
	}
	// One connection serialises writers inside this process; busy_timeout covers
	// the command line tool running next to the server.
	db.SetMaxOpenConns(1)
	_, err = db.ExecContext(ctx, `CREATE TABLE IF NOT EXISTS records (
		pk   TEXT NOT NULL,
		sk   TEXT NOT NULL,
		data TEXT NOT NULL,
		PRIMARY KEY (pk, sk)
	) WITHOUT ROWID`)
	if err != nil {
		db.Close()
		return nil, fmt.Errorf("open database %s: %w", path, err)
	}
	return &sqliteStore{db}, nil
}

func (s *sqliteStore) Close() error { return s.db.Close() }

func (s *sqliteStore) Get(ctx context.Context, key Key) (Record, error) {
	var data string
	err := s.db.QueryRowContext(ctx, `SELECT data FROM records WHERE pk = ? AND sk = ?`, key.PK, key.SK).Scan(&data)
	if errors.Is(err, sql.ErrNoRows) {
		return Record{}, ErrNotFound
	}
	return Record{key, []byte(data)}, err
}

func (s *sqliteStore) Query(ctx context.Context, pk, prefix string) ([]Record, error) {
	rows, err := s.db.QueryContext(ctx,
		`SELECT sk, data FROM records WHERE pk = ? AND sk >= ? AND substr(sk, 1, length(?)) = ? ORDER BY sk`,
		pk, prefix, prefix, prefix)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var records []Record
	for rows.Next() {
		var sk, data string
		if err := rows.Scan(&sk, &data); err != nil {
			return nil, err
		}
		records = append(records, Record{Key{pk, sk}, []byte(data)})
	}
	return records, rows.Err()
}

func (s *sqliteStore) Write(ctx context.Context, ops ...Op) error {
	if len(ops) > MaxOps {
		return fmt.Errorf("too many operations in one write: %d", len(ops))
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	for _, op := range ops {
		if op.If != Always {
			var current string
			err := tx.QueryRowContext(ctx, `SELECT data FROM records WHERE pk = ? AND sk = ?`, op.Key.PK, op.Key.SK).Scan(&current)
			exists := err == nil
			if err != nil && !errors.Is(err, sql.ErrNoRows) {
				return err
			}
			if op.If == IfAbsent && exists || op.If == IfUnchanged && (!exists || current != string(op.Old)) {
				return ErrConflict
			}
		}
		if op.Data == nil {
			_, err = tx.ExecContext(ctx, `DELETE FROM records WHERE pk = ? AND sk = ?`, op.Key.PK, op.Key.SK)
		} else {
			_, err = tx.ExecContext(ctx, `INSERT INTO records (pk, sk, data) VALUES (?, ?, ?)
				ON CONFLICT (pk, sk) DO UPDATE SET data = excluded.data`, op.Key.PK, op.Key.SK, string(op.Data))
		}
		if err != nil {
			return err
		}
	}
	return tx.Commit()
}
