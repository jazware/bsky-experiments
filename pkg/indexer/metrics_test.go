package indexer

import (
	"testing"
	"time"

	"github.com/bluesky-social/indigo/atproto/syntax"
	"github.com/prometheus/client_golang/prometheus/testutil"
)

func TestObservePostCommit(t *testing.T) {
	newestPostCommitUS.Store(0)
	newestPostCommitGauge.Set(0)

	now := time.Date(2026, 11, 30, 18, 0, 0, 0, time.UTC)
	rev := func(t time.Time) string { return syntax.NewTIDFromTime(t, 0).String() }
	gauge := func() float64 { return testutil.ToFloat64(newestPostCommitGauge) }

	observePostCommit(rev(now.Add(-9*time.Hour)), now)
	if got, want := gauge(), float64(now.Add(-9*time.Hour).Unix()); got != want {
		t.Fatalf("first rev: gauge %v, want %v", got, want)
	}

	observePostCommit(rev(now.Add(-10*time.Hour)), now)
	if got, want := gauge(), float64(now.Add(-9*time.Hour).Unix()); got != want {
		t.Fatalf("older rev moved the gauge: %v, want %v", got, want)
	}

	observePostCommit(rev(now.Add(time.Hour)), now)
	observePostCommit("not-a-tid", now)
	if got, want := gauge(), float64(now.Add(-9*time.Hour).Unix()); got != want {
		t.Fatalf("future or bad rev moved the gauge: %v, want %v", got, want)
	}

	observePostCommit(rev(now.Add(-2*time.Second)), now)
	if got, want := gauge(), float64(now.Add(-2*time.Second).Unix()); got != want {
		t.Fatalf("newer rev: gauge %v, want %v", got, want)
	}
}
