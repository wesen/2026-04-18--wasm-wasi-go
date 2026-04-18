// Package instances holds live reactor wazero module instances between
// HTTP requests. Each entry has an LRU + idle-TTL eviction. The registry
// is what lets the reader press "inc" three times and see state persist:
// without it, each /api/run call would create and destroy the module.
package instances

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"sync"
	"time"

	"github.com/wesen/wasm-wasi-go-textbook/internal/runwasm"
)

type Registry struct {
	mu        sync.Mutex
	byID      map[string]*entry
	maxIdle   time.Duration
	maxN      int
	stopReaper context.CancelFunc
}

type entry struct {
	id       string
	inst     *runwasm.Instance
	lastUsed time.Time
	wasmID   string
}

type Options struct {
	MaxIdle time.Duration
	MaxN    int
}

// New creates an empty registry. The caller must eventually call Close to
// tear down the background reaper and all held instances.
func New(opts Options) *Registry {
	if opts.MaxIdle == 0 {
		opts.MaxIdle = 10 * time.Minute
	}
	if opts.MaxN == 0 {
		opts.MaxN = 32
	}
	ctx, cancel := context.WithCancel(context.Background())
	r := &Registry{
		byID:       make(map[string]*entry),
		maxIdle:    opts.MaxIdle,
		maxN:       opts.MaxN,
		stopReaper: cancel,
	}
	go r.reap(ctx)
	return r
}

// Put registers a new instance and returns its generated ID. If the registry
// is at capacity, the oldest idle instance is evicted first.
func (r *Registry) Put(wasmID string, inst *runwasm.Instance) string {
	id := newID()
	r.mu.Lock()
	defer r.mu.Unlock()
	r.evictOldestLocked()
	r.byID[id] = &entry{id: id, inst: inst, lastUsed: time.Now(), wasmID: wasmID}
	return id
}

// Get returns the instance for id and updates its last-used time. Returns
// (nil, false) if the id is unknown or the entry has been closed.
func (r *Registry) Get(id string) (*runwasm.Instance, bool) {
	r.mu.Lock()
	defer r.mu.Unlock()
	e, ok := r.byID[id]
	if !ok {
		return nil, false
	}
	e.lastUsed = time.Now()
	return e.inst, true
}

// Delete tears down the instance for id. Safe to call on unknown ids.
func (r *Registry) Delete(id string) error {
	r.mu.Lock()
	e, ok := r.byID[id]
	if ok {
		delete(r.byID, id)
	}
	r.mu.Unlock()
	if !ok {
		return errors.New("no such instance")
	}
	return e.inst.Close()
}

// Close stops the reaper and closes every held instance.
func (r *Registry) Close() {
	r.stopReaper()
	r.mu.Lock()
	defer r.mu.Unlock()
	for id, e := range r.byID {
		_ = e.inst.Close()
		delete(r.byID, id)
	}
}

func (r *Registry) evictOldestLocked() {
	if len(r.byID) < r.maxN {
		return
	}
	var oldest *entry
	for _, e := range r.byID {
		if oldest == nil || e.lastUsed.Before(oldest.lastUsed) {
			oldest = e
		}
	}
	if oldest != nil {
		_ = oldest.inst.Close()
		delete(r.byID, oldest.id)
	}
}

func (r *Registry) reap(ctx context.Context) {
	ticker := time.NewTicker(time.Minute)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			r.mu.Lock()
			cutoff := time.Now().Add(-r.maxIdle)
			for id, e := range r.byID {
				if e.lastUsed.Before(cutoff) {
					_ = e.inst.Close()
					delete(r.byID, id)
				}
			}
			r.mu.Unlock()
		}
	}
}

func newID() string {
	var buf [12]byte
	_, _ = rand.Read(buf[:])
	return hex.EncodeToString(buf[:])
}
