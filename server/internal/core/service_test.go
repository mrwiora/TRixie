package core_test

import (
	"context"
	"errors"
	"fmt"
	"reflect"
	"slices"
	"sync"
	"testing"

	"trixie/internal/core"
	"trixie/internal/store"
	"trixie/internal/storetest"
)

type fixture struct {
	*core.Service
	t      *testing.T
	ctx    context.Context
	ws     string
	secret string
	owner  core.Owner
}

func setup(t *testing.T, s store.Store) *fixture {
	f := &fixture{Service: core.New(s), t: t, ctx: context.Background()}
	ws, secret, err := f.CreateWorkspace(f.ctx, "Home")
	f.must(err)
	f.ws, f.secret = ws.ID, secret
	f.owner, err = f.SaveOwner(f.ctx, f.ws, core.Owner{Name: "Ada", Email: "ada@example.com", Channels: []string{"email"}})
	f.must(err)
	return f
}

func (f *fixture) must(err error) {
	f.t.Helper()
	if err != nil {
		f.t.Fatal(err)
	}
}

func (f *fixture) want(err, target error) {
	f.t.Helper()
	if !errors.Is(err, target) {
		f.t.Fatalf("got error %v, want %v", err, target)
	}
}

func (f *fixture) wantInvalid(err error) {
	f.t.Helper()
	var e *core.Error
	if !errors.As(err, &e) || e.Code != "invalid" {
		f.t.Fatalf("got error %v, want invalid", err)
	}
}

func (f *fixture) item(input core.ItemInput) core.Item {
	f.t.Helper()
	input.OwnerIDs = []string{f.owner.ID}
	item, err := f.CreateItem(f.ctx, f.ws, input)
	f.must(err)
	return item
}

func TestItemLifecycle(t *testing.T) {
	storetest.ForEachBackend(t, func(t *testing.T, s store.Store) {
		f := setup(t, s)
		_, err := f.CreatePrefix(f.ctx, f.ws, "KEY")
		f.must(err)
		_, err = f.CreatePrefix(f.ctx, f.ws, "KEY")
		f.want(err, core.ErrPrefixExists)

		f.item(core.ItemInput{Code: "KEY-2"})
		first := f.item(core.ItemInput{Prefix: "KEY"})
		third := f.item(core.ItemInput{Prefix: "KEY"})
		if first.Code != "KEY-1" || third.Code != "KEY-3" {
			t.Fatal(first.Code, third.Code)
		}
		owners := []string{f.owner.ID}
		_, err = f.CreateItem(f.ctx, f.ws, core.ItemInput{Code: "KEY-1", OwnerIDs: owners})
		f.want(err, core.ErrCodeTaken)
		_, err = f.UpdateItem(f.ctx, f.ws, first.ID, core.ItemInput{Code: "KEY-3", OwnerIDs: owners})
		f.want(err, core.ErrCodeTaken)
		_, err = f.CreateItem(f.ctx, f.ws, core.ItemInput{Code: "a/b", OwnerIDs: owners})
		f.wantInvalid(err)
		_, err = f.CreateItem(f.ctx, f.ws, core.ItemInput{Code: "X"})
		f.wantInvalid(err)

		// Renaming keeps the sticker and frees the old code.
		_, err = f.UpdateItem(f.ctx, f.ws, first.ID, core.ItemInput{Code: "BIKE", Description: "red", OwnerIDs: owners})
		f.must(err)
		find, err := f.Lookup(f.ctx, first.Token)
		f.must(err)
		if find.Item.Code != "BIKE" || len(find.Owners) != 1 || find.Owners[0].Name != "Ada" {
			t.Fatalf("%+v", find)
		}
		f.item(core.ItemInput{Code: "KEY-1"})

		f.must(f.MarkPrinted(f.ctx, f.ws, []string{first.ID, "deleted-meanwhile"}, true))
		find, _ = f.Lookup(f.ctx, first.Token)
		if find.Item.PrintedAt == nil || find.Item.Description != "red" {
			t.Fatalf("%+v", find.Item)
		}

		f.want(f.DeleteOwner(f.ctx, f.ws, f.owner.ID), core.ErrOwnerInUse)
		f.must(f.DeleteItem(f.ctx, f.ws, first.ID))
		_, err = f.Lookup(f.ctx, first.Token)
		f.want(err, core.ErrNotFound)
		f.item(core.ItemInput{Code: "BIKE"})
	})
}

func TestParallelItemsGetDistinctCodes(t *testing.T) {
	storetest.ForEachBackend(t, func(t *testing.T, s store.Store) {
		f := setup(t, s)
		_, err := f.CreatePrefix(f.ctx, f.ws, "KEY")
		f.must(err)
		var wg sync.WaitGroup
		for range 6 {
			wg.Go(func() {
				if _, err := f.CreateItem(f.ctx, f.ws, core.ItemInput{Prefix: "KEY", OwnerIDs: []string{f.owner.ID}}); err != nil {
					t.Error(err)
				}
			})
		}
		wg.Wait()
		items, err := f.Items(f.ctx, f.ws)
		f.must(err)
		codes := map[string]bool{}
		for _, item := range items {
			codes[item.Code] = true
		}
		for i := range 6 {
			if !codes[fmt.Sprintf("KEY-%d", i+1)] {
				t.Fatal(codes)
			}
		}
	})
}

func TestAccessKeysAndIsolation(t *testing.T) {
	storetest.ForEachBackend(t, func(t *testing.T, s store.Store) {
		f := setup(t, s)
		item := f.item(core.ItemInput{Code: "KEY-1"})

		ws, firstKey, err := f.Authenticate(f.ctx, f.secret)
		f.must(err)
		if ws != f.ws {
			t.Fatal(ws)
		}
		_, _, err = f.Authenticate(f.ctx, "wrong")
		f.want(err, core.ErrUnauthorized)

		f.want(f.DeleteAccessKey(f.ctx, f.ws, firstKey), core.ErrLastKey)
		phone, secret, err := f.CreateAccessKey(f.ctx, f.ws, "Phone")
		f.must(err)
		f.must(f.DeleteAccessKey(f.ctx, f.ws, firstKey))
		_, _, err = f.Authenticate(f.ctx, f.secret)
		f.want(err, core.ErrUnauthorized)
		_, key, err := f.Authenticate(f.ctx, secret)
		f.must(err)
		if key != phone.ID {
			t.Fatal(key)
		}
		keys, err := f.AccessKeys(f.ctx, f.ws)
		f.must(err)
		if len(keys) != 1 || keys[0].Hash != "" {
			t.Fatalf("%+v", keys)
		}

		// Another workspace may use the same code, but cannot reach the item.
		other, _, err := f.CreateWorkspace(f.ctx, "Neighbours")
		f.must(err)
		f.want(f.DeleteItem(f.ctx, other.ID, item.ID), core.ErrNotFound)
		_, err = f.CreateItem(f.ctx, other.ID, core.ItemInput{Code: "KEY-1", OwnerIDs: []string{f.owner.ID}})
		f.wantInvalid(err)
		f.want(f.DeleteAccessKey(f.ctx, other.ID, phone.ID), core.ErrNotFound)
	})
}

func TestExportImport(t *testing.T) {
	storetest.ForEachBackend(t, func(t *testing.T, s store.Store) {
		f := setup(t, s)
		_, err := f.CreatePrefix(f.ctx, f.ws, "KEY")
		f.must(err)
		item := f.item(core.ItemInput{Prefix: "KEY"})
		for i := range 40 {
			f.item(core.ItemInput{Code: fmt.Sprint("N", i)})
		}
		f.must(f.MarkPrinted(f.ctx, f.ws, []string{item.ID}, true))
		before, err := f.Export(f.ctx, f.ws)
		f.must(err)

		_, _, err = f.Import(f.ctx, before)
		if err == nil {
			t.Fatal("importing the same stickers twice must fail")
		}
		if all, _ := f.Workspaces(f.ctx); len(all) != 1 {
			t.Fatal("a refused import must not leave anything behind")
		}

		f.must(f.DeleteWorkspace(f.ctx, f.ws))
		_, _, err = f.Authenticate(f.ctx, f.secret)
		f.want(err, core.ErrUnauthorized)
		_, err = f.Lookup(f.ctx, item.Token)
		f.want(err, core.ErrNotFound)

		ws, _, err := f.Import(f.ctx, before)
		f.must(err)
		after, err := f.Export(f.ctx, ws.ID)
		f.must(err)
		after.ExportedAt = before.ExportedAt
		if !reflect.DeepEqual(before, after) {
			t.Fatalf("got  %+v\nwant %+v", after, before)
		}
		_, err = f.Lookup(f.ctx, item.Token)
		f.must(err)
	})
}

func TestOwnerValidation(t *testing.T) {
	ctx := context.Background()
	s, err := store.OpenSQLite(ctx, t.TempDir()+"/t.db")
	if err != nil {
		t.Fatal(err)
	}
	f := setup(t, s)
	valid := []core.Owner{
		{Name: "A", Phone: "+49 (0)170 / 123-45", Channels: []string{"call", "sms", "whatsapp"}},
		{Name: "A", Phone: "0170 12345", Channels: []string{"call"}},
	}
	for _, owner := range valid {
		_, err := f.SaveOwner(ctx, f.ws, owner)
		f.must(err)
	}
	for _, owner := range []core.Owner{
		{Name: " ", Email: "a@b.c", Channels: []string{"email"}},
		{Name: "A", Email: "a@b.c"},
		{Name: "A", Channels: []string{"email"}},
		{Name: "A", Email: "Ada <a@b.c>", Channels: []string{"email"}},
		{Name: "A", Phone: "call me", Channels: []string{"call"}},
		{Name: "A", Phone: "0170 12345", Channels: []string{"whatsapp"}},
		{Name: "A", Phone: "0170 12345", Channels: []string{"fax"}},
	} {
		_, err := f.SaveOwner(ctx, f.ws, owner)
		f.wantInvalid(err)
	}
	if got := core.CleanPhone("+49 (0)170 / 123-45"); got != "+4917012345" {
		t.Fatal(got)
	}
	if !slices.Contains([]string{"017012345"}, core.CleanPhone("0170 12345")) {
		t.Fatal("national number changed")
	}
}
