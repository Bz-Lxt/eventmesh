package engine

import (
	"context"
	"encoding/json"
	"sync"

	"github.com/Bz-Lxt/eventmesh/catalog"
	"github.com/Bz-Lxt/eventmesh/clock"
	"github.com/Bz-Lxt/eventmesh/config"
	"github.com/Bz-Lxt/eventmesh/event"
	"github.com/Bz-Lxt/eventmesh/idgen"
	"github.com/Bz-Lxt/eventmesh/metric"
	"github.com/Bz-Lxt/eventmesh/quota"
	"github.com/Bz-Lxt/eventmesh/sink"
	"github.com/Bz-Lxt/eventmesh/store"
	"github.com/Bz-Lxt/eventmesh/types"
	"github.com/Bz-Lxt/eventmesh/wal"
)

type Mesh struct {
	mu      sync.Mutex
	cfg     config.Config
	db      *store.DB
	wal     *wal.Journal
	clock   clock.Clock
	sink    *sink.Client
	quota   *quota.Counter
	metric  *metric.Counters
	events  *event.Bus
	maxTry  int
}

func Open(cfg config.Config) (*Mesh, error) {
	cfg, err := config.Normalize(cfg)
	if err != nil {
		return nil, err
	}
	clk := clock.Beijing{}
	db, err := store.Open(config.SQLitePath(cfg.Dir), clk)
	if err != nil {
		return nil, err
	}
	j, err := wal.Open(config.WALPath(cfg.Dir))
	if err != nil {
		_ = db.Close()
		return nil, err
	}
	m := &Mesh{
		cfg: cfg, db: db, wal: j, clock: clk,
		sink:   sink.New(0),
		quota:  quota.New(cfg.Limit),
		metric: metric.New(),
		events: event.New(256),
		maxTry: cfg.MaxTry,
	}
	if err := m.replay(); err != nil {
		_ = m.Close()
		return nil, err
	}
	return m, nil
}

func OpenWith(cfg config.Config, clk clock.Clock, client *sink.Client) (*Mesh, error) {
	cfg, err := config.Normalize(cfg)
	if err != nil {
		return nil, err
	}
	if clk == nil {
		clk = clock.Beijing{}
	}
	if client == nil {
		client = sink.New(0)
	}
	db, err := store.Open(config.SQLitePath(cfg.Dir), clk)
	if err != nil {
		return nil, err
	}
	j, err := wal.Open(config.WALPath(cfg.Dir))
	if err != nil {
		_ = db.Close()
		return nil, err
	}
	m := &Mesh{
		cfg: cfg, db: db, wal: j, clock: clk,
		sink:   client,
		quota:  quota.New(cfg.Limit),
		metric: metric.New(),
		events: event.New(256),
		maxTry: cfg.MaxTry,
	}
	if err := m.replay(); err != nil {
		_ = m.Close()
		return nil, err
	}
	return m, nil
}

func (m *Mesh) Close() error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.wal != nil {
		_ = m.wal.Close()
	}
	return m.db.Close()
}

func (m *Mesh) Clock() clock.Clock    { return m.clock }
func (m *Mesh) Sink() *sink.Client    { return m.sink }
func (m *Mesh) Config() config.Config { return m.cfg }
func (m *Mesh) WALPath() string       { return config.WALPath(m.cfg.Dir) }

func (m *Mesh) replay() error {
	recs, err := wal.ReplayFile(m.wal.Path())
	if err != nil {
		return err
	}
	if err := wal.Verify(recs); err != nil {
		return err
	}
	ctx := context.Background()
	for _, rec := range recs {
		if err := m.applyReplay(ctx, rec); err != nil {
			return err
		}
	}
	if last := wal.LastSeq(recs); last > 0 {
		_ = last
	}
	return nil
}

func (m *Mesh) applyReplay(ctx context.Context, rec wal.Record) error {
	switch rec.Op {
	case "publish":
		var p publishBody
		if err := json.Unmarshal(rec.Body, &p); err != nil {
			return err
		}
		if err := m.db.PutEvent(ctx, p.Event); err != nil {
			return err
		}
		for _, d := range p.Deliveries {
			if err := m.db.PutDelivery(ctx, d); err != nil {
				return err
			}
		}
	case "bind":
		var r types.Route
		if err := json.Unmarshal(rec.Body, &r); err != nil {
			return err
		}
		if err := m.db.PutRoute(ctx, r); err != nil {
			return err
		}
	case "deliver", "ack", "dead":
		var d types.Delivery
		if err := json.Unmarshal(rec.Body, &d); err != nil {
			return err
		}
		if err := m.db.PutDelivery(ctx, d); err != nil {
			return err
		}
	}
	if catalog.KnownOp(rec.Op) {
		m.metric.Add("wal_"+rec.Op, 1)
	}
	return nil
}

type publishBody struct {
	Event      types.Event      `json:"event"`
	Deliveries []types.Delivery `json:"deliveries"`
}

func (m *Mesh) now() string { return clock.Format(m.clock.Now()) }

func (m *Mesh) newID(prefix string) string { return idgen.Next(prefix, m.clock) }
