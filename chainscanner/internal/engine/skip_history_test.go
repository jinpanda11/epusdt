package engine

import (
	"testing"
)

func TestSkipHistoryDropsPersistedProgress(t *testing.T) {
	ctx := t.Context()
	s, err := Open(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	if err = s.SeedCursor(ctx, "base", 100); err != nil {
		t.Fatal(err)
	}
	if _, err = s.db.ExecContext(ctx, "INSERT INTO scan_gaps(network,first,last) VALUES('base',90,95)"); err != nil {
		t.Fatal(err)
	}
	if _, err = s.db.ExecContext(ctx, "INSERT INTO scan_edges(network,height,hash) VALUES('base',95,'hash')"); err != nil {
		t.Fatal(err)
	}
	if err = s.SkipHistory(ctx); err != nil {
		t.Fatal(err)
	}
	if h, err := s.Height(ctx, "base"); err != nil || h != -1 {
		t.Fatalf("height after skip = %d, %v; want -1", h, err)
	}
	var gaps, edges int
	if err = s.db.QueryRowContext(ctx, "SELECT count(*) FROM scan_gaps").Scan(&gaps); err != nil {
		t.Fatal(err)
	}
	if err = s.db.QueryRowContext(ctx, "SELECT count(*) FROM scan_edges").Scan(&edges); err != nil {
		t.Fatal(err)
	}
	if gaps != 0 || edges != 0 {
		t.Fatalf("leftovers: gaps=%d edges=%d", gaps, edges)
	}
}
