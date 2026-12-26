package retention

import (
	"context"
	"testing"
	"time"
)

func TestScheduleRunsFirstCycleImmediately(t *testing.T) {
	database := &purgeBlockingExecutor{started: make(chan struct{}), release: make(chan struct{})}
	close(database.release)
	stop, err := NewRunner(database, func() Policy { return Policy{Duration: Default} }).Schedule(context.Background(), time.Hour)
	if err != nil {
		t.Fatal(err)
	}
	defer stop()
	select {
	case <-database.started:
	case <-time.After(5 * time.Second):
		t.Fatal("no cycle ran at startup")
	}
}
