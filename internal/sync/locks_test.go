package sync_test

import (
	stdsync "sync"
	"testing"

	"github.com/prankyman/wyo/internal/marketplace"
	"github.com/prankyman/wyo/internal/sync"
	"github.com/prankyman/wyo/internal/testkit/synckit"
)

// countedLock is a lock that counts how often it is taken.
type countedLock struct {
	stdsync.Mutex

	taken *int
}

func (l *countedLock) Lock() {
	l.Mutex.Lock()
	*l.taken++
}

// TestAnAccountsLockIsMadeByTheNewLockGiven: an engine given EngineOptions.NewLock makes an account's lock with it — one for the
// account's readings of orders and of sales, which share it — and takes it once for each reading. A made-up day of tests
// (internal/testkit/daykit) gives its own lock this way, so that a reading waiting for its account's lock counts as waiting.
func TestAnAccountsLockIsMadeByTheNewLockGiven(t *testing.T) {
	t.Parallel()

	rig := newMemoryRig(t, 2)
	rig.adapter.AddOrder(synckit.Noon())

	registry := marketplace.NewRegistry()
	if err := registry.Register(rig.adapter); err != nil {
		t.Fatalf("Register: %v", err)
	}

	made, taken := 0, 0
	engine := sync.NewEngine(sync.EngineOptions{
		Store: rig.kit.Store, Caller: rig.kit.Caller, Registry: registry, Journal: rig.kit.Journal, Clock: rig.kit.Clock,
		Log: rig.kit.Logger(), NewLock: func() stdsync.Locker { made++; return &countedLock{taken: &taken} },
	})

	if err := engine.RunOrders(t.Context()); err != nil {
		t.Fatalf("RunOrders: %v", err)
	}

	if err := engine.RunSales(t.Context()); err != nil {
		t.Fatalf("RunSales: %v", err)
	}

	if made != 1 || taken != 2 {
		t.Fatalf("NewLock made %d locks, taken %d times; want 1 lock of the account, taken once for each of its 2 readings", made, taken)
	}
}
