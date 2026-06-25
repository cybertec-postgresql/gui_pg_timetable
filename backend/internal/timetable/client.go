// Package timetable is the per-installation client for a target pg_timetable
// database: lazy connection pooling, schema introspection, and worker health.
// It never modifies a target's timetable schema.
package timetable

import (
	"context"
	"sync"

	"github.com/cybertec-postgresql/pg_timetable-studio/internal/control"
	"github.com/cybertec-postgresql/pg_timetable-studio/internal/db"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Clients lazily opens and caches one pool per installation, resolving the
// (encrypted) DSN through the control store.
type Clients struct {
	store *control.Store
	mu    sync.Mutex
	pools map[int64]*pgxpool.Pool
}

// NewClients builds the per-installation pool cache.
func NewClients(store *control.Store) *Clients {
	return &Clients{store: store, pools: make(map[int64]*pgxpool.Pool)}
}

// Pool returns the pool for an installation, opening it on first use.
func (c *Clients) Pool(ctx context.Context, id int64) (*pgxpool.Pool, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if p, ok := c.pools[id]; ok {
		return p, nil
	}
	dsn, err := c.store.InstallationDSN(ctx, id)
	if err != nil {
		return nil, err
	}
	p, err := db.NewPool(ctx, dsn)
	if err != nil {
		return nil, err
	}
	c.pools[id] = p
	return p, nil
}

// Evict closes and drops a cached pool. Call after the DSN/schema changes or
// the installation is removed.
func (c *Clients) Evict(id int64) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if p, ok := c.pools[id]; ok {
		p.Close()
		delete(c.pools, id)
	}
}

// Close closes every cached pool.
func (c *Clients) Close() {
	c.mu.Lock()
	defer c.mu.Unlock()
	for id, p := range c.pools {
		p.Close()
		delete(c.pools, id)
	}
}
