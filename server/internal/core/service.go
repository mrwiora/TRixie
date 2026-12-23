package core

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"

	"trixie/internal/store"
)

// Records and their keys:
//
//	WORKSPACES       <workspace>      Workspace
//	WS#<workspace>   OWNER#<id>       Owner
//	WS#<workspace>   ITEM#<id>        Item
//	WS#<workspace>   PREFIX#<name>    Prefix
//	WS#<workspace>   KEY#<id>         AccessKey
//	WS#<workspace>   CODE#<code>      item ID; keeps codes unique
//	LINK#<link>      LINK             linkTarget; finds the item of a sticker
//	AUTH#<hash>      AUTH             authTarget; finds the workspace of a secret
type Service struct{ store store.Store }

func New(s store.Store) *Service { return &Service{s} }

const workspaces = "WORKSPACES"

type linkTarget struct {
	Workspace string `json:"workspace"`
	Item      string `json:"item"`
}

type authTarget struct {
	Workspace string `json:"workspace"`
	Key       string `json:"key"`
}

func wsKey(workspace, sk string) store.Key { return store.Key{PK: "WS#" + workspace, SK: sk} }
func linkKey(link string) store.Key        { return store.Key{PK: "LINK#" + link, SK: "LINK"} }
func authKey(hash string) store.Key        { return store.Key{PK: "AUTH#" + hash, SK: "AUTH"} }

func encode(value any) []byte {
	data, err := json.Marshal(value)
	if err != nil {
		panic(err) // only our own plain structs get here
	}
	return data
}

func put(key store.Key, value any) store.Op {
	return store.Op{Key: key, Data: encode(value)}
}

func create(key store.Key, value any) store.Op {
	return store.Op{Key: key, Data: encode(value), If: store.IfAbsent}
}

func replace(old store.Record, value any) store.Op {
	return store.Op{Key: old.Key, Data: encode(value), If: store.IfUnchanged, Old: old.Data}
}

func remove(key store.Key) store.Op { return store.Op{Key: key} }

func newID() string { return strings.ToLower(rand.Text()[:16]) }

// tokenAlphabet fits the compact alphanumeric mode of QR codes and has no
// characters that look alike.
const tokenAlphabet = "23456789ABCDEFGHJKLMNPQRSTUVWXYZ"

// newToken returns 50 random bits. Short enough for small stickers, and far too
// many to find an item by trying.
func newToken() string {
	b := make([]byte, 10)
	rand.Read(b)
	for i := range b {
		b[i] = tokenAlphabet[b[i]%32]
	}
	return string(b)
}

func get[T any](ctx context.Context, s store.Store, key store.Key) (T, store.Record, error) {
	var value T
	record, err := s.Get(ctx, key)
	if errors.Is(err, store.ErrNotFound) {
		return value, record, ErrNotFound
	}
	if err == nil {
		err = json.Unmarshal(record.Data, &value)
	}
	return value, record, err
}

func list[T any](ctx context.Context, s store.Store, pk, prefix string) ([]T, error) {
	records, err := s.Query(ctx, pk, prefix)
	if err != nil {
		return nil, err
	}
	values := make([]T, len(records))
	for i, record := range records {
		if err := json.Unmarshal(record.Data, &values[i]); err != nil {
			return nil, fmt.Errorf("record %s %s: %w", record.PK, record.SK, err)
		}
	}
	return values, nil
}

// retry repeats an operation that lost a race against another writer.
func retry(ctx context.Context, operation func() error) error {
	for attempt := range 12 {
		err := operation()
		if !errors.Is(err, store.ErrConflict) {
			return err
		}
		var jitter [1]byte
		rand.Read(jitter[:])
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(time.Duration(attempt*int(jitter[0])/8) * time.Millisecond):
		}
	}
	return ErrBusy
}

// ---- Workspaces and access keys ----

func hashSecret(secret string) string {
	sum := sha256.Sum256([]byte(secret))
	return hex.EncodeToString(sum[:])
}

func newAccessKey(workspace, name string) (AccessKey, string, []store.Op) {
	random := make([]byte, 32)
	rand.Read(random)
	secret := base64.RawURLEncoding.EncodeToString(random)
	key := AccessKey{ID: newID(), Name: name, CreatedAt: now(), Hash: hashSecret(secret)}
	return key, secret, []store.Op{
		create(wsKey(workspace, "KEY#"+key.ID), key),
		create(authKey(key.Hash), authTarget{workspace, key.ID}),
	}
}

func now() time.Time { return time.Now().UTC().Truncate(time.Second) }

// CreateWorkspace returns the new workspace and the secret that opens it.
func (s *Service) CreateWorkspace(ctx context.Context, name string) (Workspace, string, error) {
	ws := Workspace{
		ID: newID(), Name: strings.TrimSpace(name), CreatedAt: now(),
		Label: LabelSettings{Tape: 24, HalfCut: true, Text: "code"},
	}
	if err := validateName(ws.Name); err != nil {
		return ws, "", err
	}
	_, secret, ops := newAccessKey(ws.ID, "First key")
	return ws, secret, s.store.Write(ctx, append(ops, create(store.Key{PK: workspaces, SK: ws.ID}, ws))...)
}

func (s *Service) Workspaces(ctx context.Context) ([]Workspace, error) {
	return list[Workspace](ctx, s.store, workspaces, "")
}

func (s *Service) Workspace(ctx context.Context, id string) (Workspace, error) {
	ws, _, err := get[Workspace](ctx, s.store, store.Key{PK: workspaces, SK: id})
	return ws, err
}

func (s *Service) UpdateWorkspace(ctx context.Context, id, name string, label LabelSettings) (Workspace, error) {
	name = strings.TrimSpace(name)
	if err := errors.Join(validateName(name), label.validate()); err != nil {
		return Workspace{}, err
	}
	var ws Workspace
	err := retry(ctx, func() error {
		current, record, err := get[Workspace](ctx, s.store, store.Key{PK: workspaces, SK: id})
		if err != nil {
			return err
		}
		ws = current
		ws.Name, ws.Label = name, label
		return s.store.Write(ctx, replace(record, ws))
	})
	return ws, err
}

// DeleteWorkspace removes a workspace with everything in it. Its stickers stop working.
func (s *Service) DeleteWorkspace(ctx context.Context, id string) error {
	if _, err := s.Workspace(ctx, id); err != nil {
		return err
	}
	keys, err := list[AccessKey](ctx, s.store, "WS#"+id, "KEY#")
	if err != nil {
		return err
	}
	items, err := s.Items(ctx, id)
	if err != nil {
		return err
	}
	records, err := s.store.Query(ctx, "WS#"+id, "")
	if err != nil {
		return err
	}
	// Access first, so nobody adds data meanwhile; the workspace itself last, so
	// an interrupted deletion can be repeated.
	var ops []store.Op
	for _, key := range keys {
		ops = append(ops, remove(authKey(key.Hash)))
	}
	for _, item := range items {
		for _, link := range item.links() {
			ops = append(ops, remove(linkKey(link)))
		}
	}
	for _, record := range records {
		ops = append(ops, remove(record.Key))
	}
	ops = append(ops, remove(store.Key{PK: workspaces, SK: id}))
	for batch := range slices.Chunk(ops, store.MaxOps) {
		if err := s.store.Write(ctx, batch...); err != nil {
			return err
		}
	}
	return nil
}

// Authenticate returns the workspace a secret opens, and the ID of its key.
func (s *Service) Authenticate(ctx context.Context, secret string) (workspace, key string, err error) {
	target, _, err := get[authTarget](ctx, s.store, authKey(hashSecret(secret)))
	if errors.Is(err, ErrNotFound) {
		err = ErrUnauthorized
	}
	return target.Workspace, target.Key, err
}

func (s *Service) AccessKeys(ctx context.Context, workspace string) ([]AccessKey, error) {
	keys, err := list[AccessKey](ctx, s.store, "WS#"+workspace, "KEY#")
	for i := range keys {
		keys[i].Hash = ""
	}
	return keys, err
}

// CreateAccessKey returns the key and its secret. The secret cannot be shown again.
func (s *Service) CreateAccessKey(ctx context.Context, workspace, name string) (AccessKey, string, error) {
	name = strings.TrimSpace(name)
	if err := validateName(name); err != nil {
		return AccessKey{}, "", err
	}
	if _, err := s.Workspace(ctx, workspace); err != nil {
		return AccessKey{}, "", err
	}
	key, secret, ops := newAccessKey(workspace, name)
	err := s.store.Write(ctx, ops...)
	key.Hash = ""
	return key, secret, err
}

func (s *Service) DeleteAccessKey(ctx context.Context, workspace, id string) error {
	keys, err := list[AccessKey](ctx, s.store, "WS#"+workspace, "KEY#")
	if err != nil {
		return err
	}
	i := slices.IndexFunc(keys, func(k AccessKey) bool { return k.ID == id })
	if i < 0 {
		return ErrNotFound
	}
	if len(keys) == 1 {
		return ErrLastKey
	}
	return s.store.Write(ctx, remove(wsKey(workspace, "KEY#"+id)), remove(authKey(keys[i].Hash)))
}

// ---- Owners ----

func (s *Service) Owners(ctx context.Context, workspace string) ([]Owner, error) {
	return list[Owner](ctx, s.store, "WS#"+workspace, "OWNER#")
}

// SaveOwner creates the owner if its ID is empty.
func (s *Service) SaveOwner(ctx context.Context, workspace string, owner Owner) (Owner, error) {
	if err := owner.normalize(); err != nil {
		return owner, err
	}
	if owner.ID == "" {
		owner.ID = newID()
		return owner, s.store.Write(ctx, create(wsKey(workspace, "OWNER#"+owner.ID), owner))
	}
	return owner, retry(ctx, func() error {
		_, record, err := get[Owner](ctx, s.store, wsKey(workspace, "OWNER#"+owner.ID))
		if err != nil {
			return err
		}
		return s.store.Write(ctx, replace(record, owner))
	})
}

func (s *Service) DeleteOwner(ctx context.Context, workspace, id string) error {
	items, err := s.Items(ctx, workspace)
	if err != nil {
		return err
	}
	for _, item := range items {
		if slices.Contains(item.OwnerIDs, id) {
			return ErrOwnerInUse
		}
	}
	return s.store.Write(ctx, remove(wsKey(workspace, "OWNER#"+id)))
}

// ---- Prefixes ----

func (s *Service) Prefixes(ctx context.Context, workspace string) ([]Prefix, error) {
	return list[Prefix](ctx, s.store, "WS#"+workspace, "PREFIX#")
}

func (s *Service) CreatePrefix(ctx context.Context, workspace, name string) (Prefix, error) {
	prefix := Prefix{Name: strings.TrimSpace(name), Next: 1}
	if err := validateCode(prefix.Name, 20); err != nil {
		return prefix, err
	}
	err := s.store.Write(ctx, create(wsKey(workspace, "PREFIX#"+prefix.Name), prefix))
	if errors.Is(err, store.ErrConflict) {
		err = ErrPrefixExists
	}
	return prefix, err
}

func (s *Service) DeletePrefix(ctx context.Context, workspace, name string) error {
	return s.store.Write(ctx, remove(wsKey(workspace, "PREFIX#"+name)))
}

// ---- Items ----

// ItemInput is what a user can edit. For new items, Prefix may replace Code.
type ItemInput struct {
	Code        string   `json:"code"`
	Prefix      string   `json:"prefix"`
	Description string   `json:"description"`
	OwnerIDs    []string `json:"ownerIds"`
}

func (i Item) links() []string { return append([]string{i.Token}, i.LegacyLinks...) }

func createItemOps(workspace string, item Item) []store.Op {
	ops := []store.Op{
		create(wsKey(workspace, "ITEM#"+item.ID), item),
		create(wsKey(workspace, "CODE#"+item.Code), item.ID),
	}
	for _, link := range item.links() {
		ops = append(ops, create(linkKey(link), linkTarget{workspace, item.ID}))
	}
	return ops
}

func (s *Service) Items(ctx context.Context, workspace string) ([]Item, error) {
	return list[Item](ctx, s.store, "WS#"+workspace, "ITEM#")
}

func (s *Service) validateItem(ctx context.Context, workspace string, input *ItemInput) error {
	input.Code, input.Description = strings.TrimSpace(input.Code), strings.TrimSpace(input.Description)
	if !validText(input.Description, 500) {
		return invalid("the description is too long")
	}
	slices.Sort(input.OwnerIDs)
	input.OwnerIDs = slices.Compact(input.OwnerIDs)
	if len(input.OwnerIDs) == 0 {
		return invalid("an item needs at least one owner")
	}
	if len(input.OwnerIDs) > 20 {
		return invalid("an item can have at most 20 owners")
	}
	for _, id := range input.OwnerIDs {
		if _, _, err := get[Owner](ctx, s.store, wsKey(workspace, "OWNER#"+id)); errors.Is(err, ErrNotFound) {
			return invalid("unknown owner")
		} else if err != nil {
			return err
		}
	}
	return nil
}

func (s *Service) codeTaken(ctx context.Context, workspace, code string) (bool, error) {
	_, _, err := get[string](ctx, s.store, wsKey(workspace, "CODE#"+code))
	if errors.Is(err, ErrNotFound) {
		return false, nil
	}
	return err == nil, err
}

func (s *Service) CreateItem(ctx context.Context, workspace string, input ItemInput) (Item, error) {
	if err := s.validateItem(ctx, workspace, &input); err != nil {
		return Item{}, err
	}
	item := Item{
		ID: newID(), Code: input.Code, Description: input.Description,
		OwnerIDs: input.OwnerIDs, CreatedAt: now(),
	}
	if input.Prefix == "" {
		if err := validateCode(input.Code, 64); err != nil {
			return item, err
		}
	}
	return item, retry(ctx, func() error {
		item.Token = newToken()
		if input.Prefix == "" {
			if taken, err := s.codeTaken(ctx, workspace, item.Code); err != nil {
				return err
			} else if taken {
				return ErrCodeTaken
			}
			return s.store.Write(ctx, createItemOps(workspace, item)...)
		}
		prefix, record, err := get[Prefix](ctx, s.store, wsKey(workspace, "PREFIX#"+input.Prefix))
		if errors.Is(err, ErrNotFound) {
			return invalid("unknown prefix")
		} else if err != nil {
			return err
		}
		for ; ; prefix.Next++ { // skip codes that were entered by hand
			item.Code = fmt.Sprintf("%s-%d", prefix.Name, prefix.Next)
			if taken, err := s.codeTaken(ctx, workspace, item.Code); err != nil {
				return err
			} else if !taken {
				break
			}
		}
		prefix.Next++
		return s.store.Write(ctx, append(createItemOps(workspace, item), replace(record, prefix))...)
	})
}

func (s *Service) UpdateItem(ctx context.Context, workspace, id string, input ItemInput) (Item, error) {
	if err := s.validateItem(ctx, workspace, &input); err != nil {
		return Item{}, err
	}
	var item Item
	err := retry(ctx, func() error {
		current, record, err := get[Item](ctx, s.store, wsKey(workspace, "ITEM#"+id))
		if err != nil {
			return err
		}
		item = current
		item.Description, item.OwnerIDs = input.Description, input.OwnerIDs
		var ops []store.Op
		if input.Code != current.Code {
			if err := validateCode(input.Code, 64); err != nil {
				return err
			}
			if taken, err := s.codeTaken(ctx, workspace, input.Code); err != nil {
				return err
			} else if taken {
				return ErrCodeTaken
			}
			item.Code = input.Code
			ops = append(ops,
				remove(wsKey(workspace, "CODE#"+current.Code)),
				create(wsKey(workspace, "CODE#"+item.Code), item.ID))
		}
		return s.store.Write(ctx, append(ops, replace(record, item))...)
	})
	return item, err
}

// DeleteItem removes the item; its stickers stop working.
func (s *Service) DeleteItem(ctx context.Context, workspace, id string) error {
	return retry(ctx, func() error {
		item, record, err := get[Item](ctx, s.store, wsKey(workspace, "ITEM#"+id))
		if err != nil {
			return err
		}
		ops := []store.Op{
			{Key: record.Key, If: store.IfUnchanged, Old: record.Data},
			remove(wsKey(workspace, "CODE#"+item.Code)),
		}
		for _, link := range item.links() {
			ops = append(ops, remove(linkKey(link)))
		}
		return s.store.Write(ctx, ops...)
	})
}

// MarkPrinted records whether items have a label. Items deleted meanwhile are skipped.
func (s *Service) MarkPrinted(ctx context.Context, workspace string, ids []string, printed bool) error {
	if len(ids) > 100 {
		return invalid("at most 100 items at once")
	}
	var at *time.Time
	if printed {
		t := now()
		at = &t
	}
	for _, id := range ids {
		err := retry(ctx, func() error {
			item, record, err := get[Item](ctx, s.store, wsKey(workspace, "ITEM#"+id))
			if err != nil {
				return err
			}
			item.PrintedAt = at
			return s.store.Write(ctx, replace(record, item))
		})
		if err != nil && !errors.Is(err, ErrNotFound) {
			return err
		}
	}
	return nil
}

// ---- Stickers ----

// A Find is what someone who scanned a sticker may see.
type Find struct {
	Item   Item
	Owners []Owner
}

// Lookup resolves the token of a sticker, or a TRixie 1 link.
func (s *Service) Lookup(ctx context.Context, link string) (Find, error) {
	target, _, err := get[linkTarget](ctx, s.store, linkKey(link))
	if err != nil {
		return Find{}, err
	}
	item, _, err := get[Item](ctx, s.store, wsKey(target.Workspace, "ITEM#"+target.Item))
	if err != nil {
		return Find{}, err
	}
	find := Find{Item: item}
	for _, id := range item.OwnerIDs {
		owner, _, err := get[Owner](ctx, s.store, wsKey(target.Workspace, "OWNER#"+id))
		if errors.Is(err, ErrNotFound) {
			continue
		} else if err != nil {
			return Find{}, err
		}
		find.Owners = append(find.Owners, owner)
	}
	slices.SortFunc(find.Owners, func(a, b Owner) int { return strings.Compare(a.Name, b.Name) })
	return find, nil
}

// LegacyLink is the link of a sticker printed by TRixie 1.
func LegacyLink(code, signature string) string { return code + "?sig=" + signature }
