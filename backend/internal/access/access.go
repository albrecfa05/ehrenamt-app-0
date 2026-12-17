package access

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"

	"github.com/albrecfa05/ehrenamt-app-0/backend/internal/apperr"
	"github.com/albrecfa05/ehrenamt-app-0/backend/internal/store"
)

type Role string

const (
	RoleAdmin       Role = "admin"
	RoleContributor Role = "contributor"
)

func (r Role) Valid() bool { return r == RoleAdmin || r == RoleContributor }

// Principal is the signed-in account a request acts for.
type Principal struct {
	ID                 int64
	Username           string
	DisplayName        string
	Role               Role
	MustChangePassword bool
}

func PrincipalFromUser(u store.User) Principal {
	return Principal{
		ID:                 u.ID,
		Username:           u.Username,
		DisplayName:        u.DisplayName,
		Role:               Role(u.Role),
		MustChangePassword: u.MustChangePassword,
	}
}

func (p Principal) IsAdmin() bool { return p.Role == RoleAdmin }

type principalKey struct{}

func WithPrincipal(ctx context.Context, p Principal) context.Context {
	return context.WithValue(ctx, principalKey{}, p)
}

func PrincipalFrom(ctx context.Context) (Principal, bool) {
	p, ok := ctx.Value(principalKey{}).(Principal)
	return p, ok
}

// MustPrincipal is for handlers behind the authentication check; a missing principal is a wiring bug.
func MustPrincipal(ctx context.Context) (Principal, error) {
	p, ok := PrincipalFrom(ctx)
	if !ok {
		return Principal{}, apperr.Unauthenticated()
	}
	return p, nil
}

func RequireAdmin(p Principal) error {
	if !p.IsAdmin() {
		return apperr.Forbidden("Nur Admins dürfen das.")
	}
	return nil
}

// VisibleAreas returns the areas p works in: all active areas for admins, assigned active areas otherwise.
func VisibleAreas(ctx context.Context, q *store.Queries, p Principal) ([]store.Area, error) {
	if p.IsAdmin() {
		return q.ListActiveAreas(ctx)
	}
	return q.ListActiveAreasForUser(ctx, p.ID)
}

// RequireArea loads an area and checks that p may access it. Admins may also access inactive areas.
func RequireArea(ctx context.Context, q *store.Queries, p Principal, areaID int64) (store.Area, error) {
	area, err := q.GetArea(ctx, areaID)
	if errors.Is(err, pgx.ErrNoRows) {
		return store.Area{}, apperr.NotFound("Bereich nicht gefunden.")
	}
	if err != nil {
		return store.Area{}, fmt.Errorf("get area: %w", err)
	}
	if p.IsAdmin() {
		return area, nil
	}

	visible, err := q.ListActiveAreasForUser(ctx, p.ID)
	if err != nil {
		return store.Area{}, fmt.Errorf("list user areas: %w", err)
	}
	for _, a := range visible {
		if a.ID == areaID {
			return area, nil
		}
	}
	return store.Area{}, apperr.Forbidden("Kein Zugriff auf diesen Bereich.")
}
