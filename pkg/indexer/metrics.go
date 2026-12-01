package indexer

import (
	"sync/atomic"
	"time"

	"github.com/bluesky-social/indigo/atproto/syntax"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"
)

var (
	eventsProcessedCounter = promauto.NewCounterVec(prometheus.CounterOpts{
		Name: "indexer_events_processed_total",
		Help: "The total number of events processed by the indexer",
	}, []string{"event_type", "socket_url"})

	opsProcessedCounter = promauto.NewCounterVec(prometheus.CounterOpts{
		Name: "indexer_operations_processed_total",
		Help: "The total number of operations processed by the indexer",
	}, []string{"operation", "collection", "socket_url"})

	recordsProcessedCounter = promauto.NewCounterVec(prometheus.CounterOpts{
		Name: "indexer_records_processed_total",
		Help: "The total number of records processed by the indexer",
	}, []string{"operation", "collection", "socket_url"})

	newestPostCommitGauge = promauto.NewGauge(prometheus.GaugeOpts{
		Name: "indexer_newest_post_commit_timestamp_seconds",
		Help: "Commit time (the rev TID) of the newest post create the indexer has handled, 0 until the first",
	})
)

// The rev is the PDS's commit clock. Jetstream's time_us is its own ingest
// clock, so it reads live even when Jetstream is hours behind its relay
// (task 1335); only the rev shows that.
var newestPostCommitUS atomic.Int64

// A rev past now+maxRevSkew is a PDS clock running ahead; counting it would
// hold the gauge in the future and hide a lag.
const maxRevSkew = time.Minute

func observePostCommit(rev string, now time.Time) {
	tid, err := syntax.ParseTID(rev)
	if err != nil {
		return
	}
	t := tid.Time()
	if t.After(now.Add(maxRevSkew)) {
		return
	}
	us := t.UnixMicro()
	for {
		cur := newestPostCommitUS.Load()
		if us <= cur {
			return
		}
		if newestPostCommitUS.CompareAndSwap(cur, us) {
			newestPostCommitGauge.Set(float64(us) / 1e6)
			return
		}
	}
}
