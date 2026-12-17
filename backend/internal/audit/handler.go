package audit

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/albrecfa05/ehrenamt-app-0/backend/internal/access"
	"github.com/albrecfa05/ehrenamt-app-0/backend/internal/api"
)

const defaultPageSize = 50

type Handler struct {
	svc *Service
}

func NewHandler(svc *Service) *Handler { return &Handler{svc: svc} }

func (h *Handler) ListAuditEntries(ctx context.Context, req api.ListAuditEntriesRequestObject) (api.ListAuditEntriesResponseObject, error) {
	p, err := access.MustPrincipal(ctx)
	if err != nil {
		return nil, err
	}
	limit := defaultPageSize
	if req.Params.Limit != nil {
		limit = *req.Params.Limit
	}

	page, err := h.svc.List(ctx, p, limit, req.Params.Before)
	if err != nil {
		return nil, err
	}

	entries := make([]api.AuditEntry, 0, len(page.Entries))
	for _, e := range page.Entries {
		details := map[string]any{}
		if err := json.Unmarshal(e.Details, &details); err != nil {
			return nil, fmt.Errorf("decode audit details %d: %w", e.ID, err)
		}
		entries = append(entries, api.AuditEntry{
			Id:         e.ID,
			OccurredAt: e.OccurredAt,
			ActorId:    e.ActorID,
			ActorName:  e.ActorName,
			Action:     e.Action,
			EntityType: e.EntityType,
			EntityId:   e.EntityID,
			AreaId:     e.AreaID,
			Summary:    e.Summary,
			Details:    details,
		})
	}
	return api.ListAuditEntries200JSONResponse{Entries: entries, NextBefore: page.NextBefore}, nil
}
