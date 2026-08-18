package wal_test

import (
	"path/filepath"
	"testing"

	"github.com/Bz-Lxt/eventmesh/wal"
)

func TestAppendAndReplay(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "journal.wal")
	j, err := wal.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer j.Close()
	if err := j.Append(wal.Record{Op: "publish", Body: []byte(`{}`), Stamp: "s"}); err != nil {
		t.Fatal(err)
	}
	if err := j.Append(wal.Record{Op: "ack", Body: []byte(`{}`), Stamp: "s"}); err != nil {
		t.Fatal(err)
	}
	recs, err := wal.ReplayFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if len(recs) != 2 {
		t.Fatalf("recs=%d", len(recs))
	}
	if recs[1].Seq != 2 {
		t.Fatalf("seq=%d", recs[1].Seq)
	}
}

func TestTruncatePrefix(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "journal.wal")
	j, err := wal.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 5; i++ {
		if err := j.Append(wal.Record{Op: "publish", Body: []byte(`{}`), Stamp: "s"}); err != nil {
			t.Fatal(err)
		}
	}
	if err := j.TruncatePrefix(3); err != nil {
		t.Fatal(err)
	}
	recs, err := wal.ReplayFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if len(recs) != 3 {
		t.Fatalf("recs=%d", len(recs))
	}
	if recs[0].Seq != 3 {
		t.Fatalf("first seq=%d", recs[0].Seq)
	}
}

func TestVerifyDetectsDup(t *testing.T) {
	recs := []wal.Record{
		{Op: "publish", Seq: 1},
		{Op: "publish", Seq: 2},
		{Op: "publish", Seq: 2},
	}
	if err := wal.Verify(recs); err == nil {
		t.Fatal("want dup error")
	}
}
