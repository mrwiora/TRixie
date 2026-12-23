// Package store holds TRixie's data as small JSON records with a two-part key.
//
// The interface is deliberately narrow: it is what SQLite and DynamoDB can both
// do with identical guarantees. Everything above it exists only once.
package store

import (
	"context"
	"errors"
	"strings"
)

var (
	ErrNotFound = errors.New("record not found")
	// ErrConflict means a condition did not hold and nothing was written.
	ErrConflict = errors.New("record was changed or already exists")
)

type Key struct{ PK, SK string }

type Record struct {
	Key
	Data []byte
}

type Condition int

const (
	Always Condition = iota
	// IfAbsent requires that the record does not exist yet.
	IfAbsent
	// IfUnchanged requires that the record still equals Op.Old.
	IfUnchanged
)

// Op writes a record, or deletes it if Data is nil.
type Op struct {
	Key  Key
	Data []byte
	If   Condition
	Old  []byte
}

// MaxOps is the number of operations one Write accepts (a DynamoDB limit).
const MaxOps = 100

type Store interface {
	Get(ctx context.Context, key Key) (Record, error)
	// Query returns all records of a partition whose SK starts with prefix, ordered by SK.
	Query(ctx context.Context, pk, prefix string) ([]Record, error)
	// Write applies all operations or none. Each key may appear only once.
	Write(ctx context.Context, ops ...Op) error
	Close() error
}

// Open selects the backend: "dynamodb:<table>" or the path of a SQLite file.
func Open(ctx context.Context, location string) (Store, error) {
	if table, ok := strings.CutPrefix(location, "dynamodb:"); ok {
		return OpenDynamoDB(ctx, table)
	}
	return OpenSQLite(ctx, location)
}
