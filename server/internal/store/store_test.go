package store_test

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"sync"
	"testing"

	"trixie/internal/store"
	"trixie/internal/storetest"
)

func TestStore(t *testing.T) {
	storetest.ForEachBackend(t, func(t *testing.T, s store.Store) {
		ctx := context.Background()
		key := func(sk string) store.Key { return store.Key{PK: "P", SK: sk} }
		must := func(err error) {
			t.Helper()
			if err != nil {
				t.Fatal(err)
			}
		}
		conflict := func(err error) {
			t.Helper()
			if !errors.Is(err, store.ErrConflict) {
				t.Fatalf("got %v, want ErrConflict", err)
			}
		}

		_, err := s.Get(ctx, key("a#1"))
		if !errors.Is(err, store.ErrNotFound) {
			t.Fatalf("got %v, want ErrNotFound", err)
		}
		must(s.Write(ctx,
			store.Op{Key: key("a#2"), Data: []byte(`"ü"`), If: store.IfAbsent},
			store.Op{Key: key("a#1"), Data: []byte(`1`)},
			store.Op{Key: key("b#1"), Data: []byte(`3`)},
			store.Op{Key: store.Key{PK: "Q", SK: "a#1"}, Data: []byte(`4`)},
		))

		sks := func(prefix string) (got []string) {
			records, err := s.Query(ctx, "P", prefix)
			must(err)
			for _, r := range records {
				got = append(got, r.SK+"="+string(r.Data))
			}
			return
		}
		if got := sks("a#"); !slices.Equal(got, []string{"a#1=1", `a#2="ü"`}) {
			t.Fatal(got)
		}
		if got := sks(""); len(got) != 3 {
			t.Fatal(got)
		}

		// A failed condition must undo the whole write.
		conflict(s.Write(ctx,
			store.Op{Key: key("new"), Data: []byte(`1`)},
			store.Op{Key: key("a#1"), Data: []byte(`9`), If: store.IfAbsent}))
		conflict(s.Write(ctx, store.Op{Key: key("a#1"), Data: []byte(`9`), If: store.IfUnchanged, Old: []byte(`7`)}))
		conflict(s.Write(ctx, store.Op{Key: key("gone"), Data: []byte(`9`), If: store.IfUnchanged, Old: []byte(`7`)}))
		conflict(s.Write(ctx, store.Op{Key: key("a#1"), If: store.IfUnchanged, Old: []byte(`7`)}))
		if got := sks("new"); got != nil {
			t.Fatal(got)
		}
		must(s.Write(ctx, store.Op{Key: key("a#1"), Data: []byte(`2`), If: store.IfUnchanged, Old: []byte(`1`)}))
		must(s.Write(ctx, store.Op{Key: key("a#1"), If: store.IfUnchanged, Old: []byte(`2`)}))
		if got := sks("a#"); len(got) != 1 {
			t.Fatal(got)
		}
	})
}

func TestQueryReturnsEverything(t *testing.T) {
	storetest.ForEachBackend(t, func(t *testing.T, s store.Store) {
		// More than one 1 MB DynamoDB page.
		padding := fmt.Sprintf("%0100000d", 0)
		var wg sync.WaitGroup
		for i := range 15 {
			wg.Go(func() {
				if err := s.Write(context.Background(), store.Op{Key: store.Key{PK: "P", SK: fmt.Sprint(i)}, Data: []byte(padding)}); err != nil {
					t.Error(err)
				}
			})
		}
		wg.Wait()
		records, err := s.Query(context.Background(), "P", "")
		if err != nil || len(records) != 15 {
			t.Fatal(len(records), err)
		}
	})
}
