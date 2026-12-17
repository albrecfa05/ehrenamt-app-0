package audit

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/albrecfa05/ehrenamt-app-0/backend/internal/access"
	"github.com/albrecfa05/ehrenamt-app-0/backend/internal/store"
)

type Entry struct {
	Action     string
	EntityType string
	EntityID   *int64
	AreaID     *int64
	Summary    string
	Details    map[string]any
}

// Record must be called with the Queries of the transaction that performs the change,
// so the change and its audit entry are committed together or not at all.
func Record(ctx context.Context, q *store.Queries, actor access.Principal, e Entry) error {
	details := e.Details
	if details == nil {
		details = map[string]any{}
	}
	raw, err := json.Marshal(details)
	if err != nil {
		return fmt.Errorf("marshal audit details: %w", err)
	}

	var actorID *int64
	if actor.ID != 0 {
		actorID = &actor.ID
	}
	err = q.InsertAuditEntry(ctx, store.InsertAuditEntryParams{
		ActorID:    actorID,
		ActorName:  actor.DisplayName,
		Action:     e.Action,
		EntityType: e.EntityType,
		EntityID:   e.EntityID,
		AreaID:     e.AreaID,
		Summary:    e.Summary,
		Details:    raw,
	})
	if err != nil {
		return fmt.Errorf("insert audit entry: %w", err)
	}
	return nil
}

type Service struct {
	pool *pgxpool.Pool
}

func NewService(pool *pgxpool.Pool) *Service { return &Service{pool: pool} }

type Page struct {
	Entries    []store.AuditLog
	NextBefore *int64
}

func (s *Service) List(ctx context.Context, p access.Principal, limit int, before *int64) (Page, error) {
	if err := access.RequireAdmin(p); err != nil {
		return Page{}, err
	}
	rows, err := store.New(s.pool).ListAuditEntries(ctx, store.ListAuditEntriesParams{
		Before:  before,
		MaxRows: int32(limit + 1),
	})
	if err != nil {
		return Page{}, fmt.Errorf("list audit entries: %w", err)
	}

	page := Page{Entries: rows}
	if len(rows) > limit {
		page.Entries = rows[:limit]
		next := page.Entries[limit-1].ID
		page.NextBefore = &next
	}
	return page, nil
}
