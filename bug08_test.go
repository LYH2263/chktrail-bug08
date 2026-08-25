package chktrail_test

import (
	"context"
	"testing"
)

func TestBug08_StatsAfterTruncate(t *testing.T) {
	tr := newTrail(t)
	mustAppend(t, tr, "s1", "a", []byte("1"))
	mustAppend(t, tr, "s1", "b", []byte("2"))
	mustAppend(t, tr, "s1", "c", []byte("3"))
	if err := tr.Truncate(context.Background(), 1); err != nil {
		t.Fatal(err)
	}
	if tr.Stats().EntriesTotal != 1 {
		t.Fatalf("total=%d", tr.Stats().EntriesTotal)
	}
}
