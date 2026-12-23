package legacy_test

import (
	"context"
	"database/sql"
	"path/filepath"
	"testing"

	"trixie/internal/core"
	"trixie/internal/legacy"
	"trixie/internal/store"
)

// Schema and data as TRixie 1 creates them. The signatures below were computed
// independently: Python, hmac.new(b'trixie-one-test-key', code, sha256).hexdigest()[:8]
const v1 = `
CREATE TABLE owners (id INTEGER PRIMARY KEY AUTOINCREMENT, name TEXT NOT NULL, initials TEXT, email TEXT NOT NULL,
	phone TEXT, phone_display_options TEXT DEFAULT 'call,sms,whatsapp', created_at DATETIME DEFAULT CURRENT_TIMESTAMP);
CREATE TABLE items (id INTEGER PRIMARY KEY AUTOINCREMENT, item_code TEXT UNIQUE NOT NULL, description TEXT,
	created_at DATETIME DEFAULT CURRENT_TIMESTAMP, exported INTEGER DEFAULT 0, exported_at DATETIME);
CREATE TABLE item_owners (item_id INTEGER NOT NULL, owner_id INTEGER NOT NULL, PRIMARY KEY (item_id, owner_id));
CREATE TABLE config (key TEXT PRIMARY KEY, value TEXT NOT NULL);
CREATE TABLE identifier_prefixes (id INTEGER PRIMARY KEY AUTOINCREMENT, prefix TEXT UNIQUE NOT NULL,
	current_counter INTEGER DEFAULT 1, created_at DATETIME DEFAULT CURRENT_TIMESTAMP);
INSERT INTO config VALUES ('signature_key', '7472697869652d6f6e652d746573742d6b6579'), ('base_url', 'https://found.example.com/');
INSERT INTO owners (name, email, phone, phone_display_options) VALUES
	('Ada', 'ada@example.com', '0049170123', 'call,whatsapp'), ('Bob', 'bob@example.com', '0170123', 'whatsapp'),
	('Cyd', 'cyd@example.com', NULL, 'call,sms,whatsapp');
INSERT INTO items (item_code, description, created_at, exported, exported_at) VALUES
	('KEY-1', 'Keys', '2025-03-04 05:06:07', 1, '2025-04-05 06:07:08'), ('BAG 2/b', NULL, '2025-03-04 05:06:07', 0, NULL);
INSERT INTO item_owners VALUES (1, 1), (1, 2), (2, 99);
INSERT INTO identifier_prefixes (prefix, current_counter) VALUES ('KEY', 2);`

func TestReadAndImport(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "qr-tracker.db")
	db, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(v1); err != nil {
		t.Fatal(err)
	}
	db.Close()

	result, err := legacy.Read(ctx, path, "Home")
	if err != nil {
		t.Fatal(err)
	}
	if result.BaseURL != "https://found.example.com" || len(result.Warnings) != 2 {
		t.Fatalf("%+v", result)
	}
	owners := result.Export.Owners
	if owners[0].Phone != "+49170123" || len(owners[0].Channels) != 3 || len(owners[1].Channels) != 1 || len(owners[2].Channels) != 1 {
		t.Fatalf("%+v", owners)
	}

	s, err := store.OpenSQLite(ctx, filepath.Join(t.TempDir(), "new.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	service := core.New(s)
	ws, _, err := service.Import(ctx, result.Export)
	if err != nil {
		t.Fatal(err)
	}
	find, err := service.Lookup(ctx, core.LegacyLink("KEY-1", "d6f223fe"))
	if err != nil {
		t.Fatal(err)
	}
	if len(find.Owners) != 2 || find.Item.Description != "Keys" ||
		find.Item.CreatedAt.Format("2006-01-02 15:04:05") != "2025-03-04 05:06:07" ||
		find.Item.PrintedAt == nil || find.Item.PrintedAt.Format("2006-01-02") != "2025-04-05" {
		t.Fatalf("%+v", find)
	}
	if _, err := service.Lookup(ctx, core.LegacyLink("BAG 2/b", "f01d5840")); err != nil {
		t.Fatal(err)
	}
	item, err := service.CreateItem(ctx, ws.ID, core.ItemInput{Prefix: "KEY", OwnerIDs: []string{"v1-1"}})
	if err != nil || item.Code != "KEY-2" {
		t.Fatal(item.Code, err)
	}
}
