package store_test

import (
	"context"
	"testing"

	"github.com/Bz-Lxt/eventmesh/clock"
	"github.com/Bz-Lxt/eventmesh/store"
	"github.com/Bz-Lxt/eventmesh/types"
)

func openDB(t *testing.T) (*store.DB, string) {
	t.Helper()
	dir := t.TempDir()
	db, err := store.Open(dir+"/mesh.sqlite", clock.Beijing{})
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	return db, dir
}

func TestPutGetEvent(t *testing.T) {
	db, _ := openDB(t)
	defer db.Close()
	ctx := context.Background()
	e := types.Event{ID: "e1", Topic: "t", Body: "b", Stamp: "s", Created: "c"}
	if err := db.PutEvent(ctx, e); err != nil {
		t.Fatal(err)
	}
	got, err := db.GetEvent(ctx, "e1")
	if err != nil {
		t.Fatal(err)
	}
	if got.Body != "b" {
		t.Fatalf("body=%s", got.Body)
	}
	if _, err := db.GetEvent(ctx, "missing"); err != types.ErrNotFound {
		t.Fatalf("want not found got %v", err)
	}
}

func TestRouteCRUD(t *testing.T) {
	db, _ := openDB(t)
	defer db.Close()
	ctx := context.Background()
	r := types.Route{ID: "r1", Topic: "t", Sink: "http://x/s", Active: true, Created: "c"}
	if err := db.PutRoute(ctx, r); err != nil {
		t.Fatal(err)
	}
	got, err := db.GetRoute(ctx, "r1")
	if err != nil {
		t.Fatal(err)
	}
	if !got.Active {
		t.Fatal("inactive")
	}
	rs, err := db.RoutesForTopic(ctx, "t")
	if err != nil {
		t.Fatal(err)
	}
	if len(rs) != 1 {
		t.Fatalf("routes=%d", len(rs))
	}
	r.Active = false
	_ = db.PutRoute(ctx, r)
	rs, _ = db.RoutesForTopic(ctx, "t")
	if len(rs) != 0 {
		t.Fatalf("inactive routes=%d", len(rs))
	}
}

func TestDeliveryCRUD(t *testing.T) {
	db, _ := openDB(t)
	defer db.Close()
	ctx := context.Background()
	d := types.Delivery{ID: "d1", EventID: "e1", Topic: "t", Sink: "s", Status: types.StatusPending, Tries: 0, Created: "c", Updated: "u"}
	if err := db.PutDelivery(ctx, d); err != nil {
		t.Fatal(err)
	}
	got, err := db.GetDelivery(ctx, "d1")
	if err != nil {
		t.Fatal(err)
	}
	if got.Status != types.StatusPending {
		t.Fatal("status")
	}
	d.Status = types.StatusAcked
	d.Updated = "u2"
	_ = db.PutDelivery(ctx, d)
	got, _ = db.GetDelivery(ctx, "d1")
	if got.Status != types.StatusAcked {
		t.Fatal("update")
	}
}

func TestStatsAggregation(t *testing.T) {
	db, _ := openDB(t)
	defer db.Close()
	ctx := context.Background()
	_ = db.PutEvent(ctx, types.Event{ID: "e1", Topic: "t", Body: "b", Stamp: "s", Created: "c"})
	_ = db.PutDelivery(ctx, types.Delivery{ID: "d1", EventID: "e1", Topic: "t", Sink: "s", Status: types.StatusSent, Created: "c", Updated: "u"})
	_ = db.PutDelivery(ctx, types.Delivery{ID: "d2", EventID: "e1", Topic: "t", Sink: "s2", Status: types.StatusAcked, Created: "c", Updated: "u"})
	s, err := db.Stats(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if s.Events != 1 || s.Sent != 1 || s.Acked != 1 {
		t.Fatalf("stats=%+v", s)
	}
}

func TestPersistenceAcrossOpen(t *testing.T) {
	db, dir := openDB(t)
	ctx := context.Background()
	_ = db.PutEvent(ctx, types.Event{ID: "e1", Topic: "t", Body: "persist", Stamp: "s", Created: "c"})
	_ = db.Close()
	db2, err := store.Open(dir+"/mesh.sqlite", clock.Beijing{})
	if err != nil {
		t.Fatal(err)
	}
	defer db2.Close()
	got, err := db2.GetEvent(ctx, "e1")
	if err != nil || got.Body != "persist" {
		t.Fatalf("reopen %v %s", err, got.Body)
	}
}
