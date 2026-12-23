package core

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"trixie/internal/store"
)

const exportFormat = "trixie-export-1"

// An Export holds a whole workspace except its access keys. It moves data
// between installations, for example from AWS to a standard server.
type Export struct {
	Format     string        `json:"format"`
	ExportedAt time.Time     `json:"exportedAt"`
	Name       string        `json:"name"`
	Label      LabelSettings `json:"label"`
	Owners     []Owner       `json:"owners"`
	Prefixes   []Prefix      `json:"prefixes"`
	Items      []Item        `json:"items"`
}

func NewExport(name string) Export {
	return Export{
		Format: exportFormat, ExportedAt: now(), Name: name,
		Label: LabelSettings{Tape: 24, HalfCut: true, Text: "code"},
	}
}

func (s *Service) Export(ctx context.Context, workspace string) (Export, error) {
	ws, err := s.Workspace(ctx, workspace)
	if err != nil {
		return Export{}, err
	}
	e := NewExport(ws.Name)
	e.Label = ws.Label
	owners, err1 := s.Owners(ctx, workspace)
	prefixes, err2 := s.Prefixes(ctx, workspace)
	items, err3 := s.Items(ctx, workspace)
	e.Owners, e.Prefixes, e.Items = owners, prefixes, items
	return e, errors.Join(err1, err2, err3)
}

// check finds every problem before anything is written.
func (e *Export) check(ctx context.Context, s store.Store) error {
	if e.Format != exportFormat {
		return fmt.Errorf("not a TRixie export (format %q)", e.Format)
	}
	var problems []error
	problem := func(format string, args ...any) { problems = append(problems, fmt.Errorf(format, args...)) }
	if err := errors.Join(validateName(e.Name), e.Label.validate()); err != nil {
		problem("workspace: %w", err)
	}
	owners, codes, ids, links, prefixes := map[string]bool{}, map[string]bool{}, map[string]bool{}, map[string]bool{}, map[string]bool{}
	for i := range e.Owners {
		owner := &e.Owners[i]
		if err := owner.normalize(); err != nil {
			problem("owner %q: %w", owner.Name, err)
		}
		if owner.ID == "" || owners[owner.ID] {
			problem("owner %q: missing or duplicate ID", owner.Name)
		}
		owners[owner.ID] = true
	}
	for _, prefix := range e.Prefixes {
		if prefix.Name == "" || prefixes[prefix.Name] || prefix.Next < 1 {
			problem("prefix %q is not valid", prefix.Name)
		}
		prefixes[prefix.Name] = true
	}
	for _, item := range e.Items {
		if item.ID == "" || ids[item.ID] || item.Code == "" || codes[item.Code] || item.Token == "" {
			problem("item %q: missing or duplicate ID, code or token", item.Code)
		}
		ids[item.ID], codes[item.Code] = true, true
		for _, id := range item.OwnerIDs {
			if !owners[id] {
				problem("item %q: unknown owner %q", item.Code, id)
			}
		}
		for _, link := range item.links() {
			_, err := s.Get(ctx, linkKey(link))
			if err == nil || links[link] {
				problem("item %q: its sticker already belongs to an item in this installation", item.Code)
			} else if !errors.Is(err, store.ErrNotFound) {
				return err
			}
			links[link] = true
		}
	}
	return errors.Join(problems...)
}

// Import creates a new workspace from an export and returns the secret that opens it.
func (s *Service) Import(ctx context.Context, e Export) (Workspace, string, error) {
	if err := e.check(ctx, s.store); err != nil {
		return Workspace{}, "", err
	}
	ws, secret, err := s.CreateWorkspace(ctx, e.Name)
	if err != nil {
		return ws, "", err
	}
	ws, err = s.fill(ctx, ws, e)
	if err != nil {
		return ws, "", fmt.Errorf("import stopped, remove the incomplete workspace with \"workspace delete %s\": %w", ws.ID, err)
	}
	return ws, secret, nil
}

func (s *Service) fill(ctx context.Context, ws Workspace, e Export) (Workspace, error) {
	ws, err := s.UpdateWorkspace(ctx, ws.ID, e.Name, e.Label)
	if err != nil {
		return ws, err
	}
	for _, owner := range e.Owners {
		if err := s.store.Write(ctx, put(wsKey(ws.ID, "OWNER#"+owner.ID), owner)); err != nil {
			return ws, err
		}
	}
	for _, prefix := range e.Prefixes {
		if err := s.store.Write(ctx, put(wsKey(ws.ID, "PREFIX#"+prefix.Name), prefix)); err != nil {
			return ws, err
		}
	}
	for _, item := range e.Items {
		if err := s.store.Write(ctx, createItemOps(ws.ID, item)...); err != nil {
			return ws, fmt.Errorf("item %q: %w", item.Code, err)
		}
	}
	return ws, nil
}

// NewItemIdentity gives an imported item its ID and sticker token.
func NewItemIdentity() (id, token string) { return newID(), newToken() }

// CleanPhone writes a phone number the way links need it: digits, with a
// leading + if it has a country code.
func CleanPhone(phone string) string {
	digits := strings.Map(func(r rune) rune {
		if r >= '0' && r <= '9' {
			return r
		}
		return -1
	}, strings.ReplaceAll(phone, "(0)", ""))
	if strings.HasPrefix(strings.TrimSpace(phone), "+") {
		return "+" + digits
	}
	return digits
}
