// Package legacy reads the SQLite database of TRixie 1.
package legacy

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"fmt"
	"net/url"
	"os"
	"slices"
	"strconv"
	"strings"
	"time"

	"trixie/internal/core"

	_ "modernc.org/sqlite"
)

type Result struct {
	Export core.Export
	// BaseURL is the address printed on the existing stickers.
	BaseURL string
	// Warnings describe data that had to be changed.
	Warnings []string
}

// Read converts a TRixie 1 database without changing it.
func Read(ctx context.Context, path, workspaceName string) (Result, error) {
	result := Result{Export: core.NewExport(workspaceName)}
	if _, err := os.Stat(path); err != nil {
		return result, err
	}
	dsn := (&url.URL{Scheme: "file", Opaque: (&url.URL{Path: path}).EscapedPath()}).String() + "?mode=ro"
	db, err := sql.Open("sqlite", dsn)
	if err != nil {
		return result, err
	}
	defer db.Close()

	config, err := readConfig(ctx, db)
	if err != nil {
		return result, fmt.Errorf("%s is not a TRixie 1 database: %w", path, err)
	}
	result.BaseURL = strings.TrimRight(config["base_url"], "/")
	signatureKey, err := hex.DecodeString(config["signature_key"])
	if err != nil || len(signatureKey) == 0 {
		return result, fmt.Errorf("%s has no valid signature key, so existing stickers could not be kept", path)
	}

	if err := readOwners(ctx, db, &result); err != nil {
		return result, fmt.Errorf("read owners: %w", err)
	}
	if err := readPrefixes(ctx, db, &result); err != nil {
		return result, fmt.Errorf("read prefixes: %w", err)
	}
	if err := readItems(ctx, db, signatureKey, &result); err != nil {
		return result, fmt.Errorf("read items: %w", err)
	}
	return result, nil
}

// signature is how TRixie 1 signed the item code in a sticker URL.
func signature(key []byte, code string) string {
	mac := hmac.New(sha256.New, key)
	mac.Write([]byte(code))
	return hex.EncodeToString(mac.Sum(nil))[:8]
}

func ownerID(id int64) string { return "v1-" + strconv.FormatInt(id, 10) }

func readConfig(ctx context.Context, db *sql.DB) (map[string]string, error) {
	config := map[string]string{}
	err := each(ctx, db, `SELECT key, value FROM config`, func(scan func(...any) error) error {
		var key, value string
		err := scan(&key, &value)
		config[key] = value
		return err
	})
	return config, err
}

func readOwners(ctx context.Context, db *sql.DB, result *Result) error {
	return each(ctx, db, `SELECT id, name, email, COALESCE(phone, ''), COALESCE(phone_display_options, '') FROM owners ORDER BY id`,
		func(scan func(...any) error) error {
			var id int64
			var name, email, phone, options string
			if err := scan(&id, &name, &email, &phone, &options); err != nil {
				return err
			}
			owner := core.Owner{ID: ownerID(id), Name: name, Email: strings.TrimSpace(email), Phone: strings.TrimSpace(phone)}
			if rest, ok := strings.CutPrefix(owner.Phone, "00"); ok {
				owner.Phone = "+" + rest
			}
			if owner.Email != "" {
				owner.Channels = append(owner.Channels, core.ChannelEmail)
			}
			chosen := strings.Split(options, ",")
			for _, channel := range []string{core.ChannelCall, core.ChannelSMS, core.ChannelWhatsApp} {
				if owner.Phone == "" || !slices.Contains(chosen, channel) {
					continue
				}
				if channel == core.ChannelWhatsApp && !strings.HasPrefix(owner.Phone, "+") {
					result.Warnings = append(result.Warnings, fmt.Sprintf(
						"owner %q: WhatsApp was switched off because the phone number has no country code", name))
					continue
				}
				owner.Channels = append(owner.Channels, channel)
			}
			result.Export.Owners = append(result.Export.Owners, owner)
			return nil
		})
}

func readPrefixes(ctx context.Context, db *sql.DB, result *Result) error {
	return each(ctx, db, `SELECT prefix, COALESCE(current_counter, 1) FROM identifier_prefixes ORDER BY prefix`,
		func(scan func(...any) error) error {
			var prefix core.Prefix
			if err := scan(&prefix.Name, &prefix.Next); err != nil {
				return err
			}
			prefix.Next = max(prefix.Next, 1)
			result.Export.Prefixes = append(result.Export.Prefixes, prefix)
			return nil
		})
}

func readItems(ctx context.Context, db *sql.DB, signatureKey []byte, result *Result) error {
	owners := map[int64][]string{}
	// The join drops links to owners that no longer exist.
	err := each(ctx, db, `SELECT io.item_id, o.id FROM item_owners io JOIN owners o ON o.id = io.owner_id ORDER BY 1, 2`,
		func(scan func(...any) error) error {
			var item, owner int64
			err := scan(&item, &owner)
			owners[item] = append(owners[item], ownerID(owner))
			return err
		})
	if err != nil {
		return err
	}
	return each(ctx, db, `SELECT id, item_code, COALESCE(description, ''), COALESCE(CAST(created_at AS TEXT), ''),
			COALESCE(exported, 0), COALESCE(CAST(exported_at AS TEXT), '') FROM items ORDER BY id`,
		func(scan func(...any) error) error {
			var id int64
			var exported bool
			var createdAt, exportedAt string
			item := core.Item{OwnerIDs: []string{}}
			if err := scan(&id, &item.Code, &item.Description, &createdAt, &exported, &exportedAt); err != nil {
				return err
			}
			item.ID, item.Token = core.NewItemIdentity()
			item.LegacyLinks = []string{core.LegacyLink(item.Code, signature(signatureKey, item.Code))}
			item.CreatedAt = parseTime(createdAt)
			if exported {
				at := parseTime(exportedAt)
				item.PrintedAt = &at
			}
			if ids := owners[id]; ids != nil {
				item.OwnerIDs = ids
			} else {
				result.Warnings = append(result.Warnings, fmt.Sprintf(
					"item %q has no owner, so a finder sees no contact", item.Code))
			}
			result.Export.Items = append(result.Export.Items, item)
			return nil
		})
}

func parseTime(value string) time.Time {
	for _, layout := range []string{time.DateTime, time.RFC3339Nano, "2006-01-02 15:04:05.999999999-07:00", "2006-01-02 15:04:05.999999999Z07:00"} {
		if t, err := time.Parse(layout, value); err == nil {
			return t.UTC().Truncate(time.Second)
		}
	}
	return time.Now().UTC().Truncate(time.Second)
}

func each(ctx context.Context, db *sql.DB, query string, row func(scan func(...any) error) error) error {
	rows, err := db.QueryContext(ctx, query)
	if err != nil {
		return err
	}
	defer rows.Close()
	for rows.Next() {
		if err := row(rows.Scan); err != nil {
			return err
		}
	}
	return rows.Err()
}
