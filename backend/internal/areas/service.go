package areas

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/albrecfa05/ehrenamt-app-0/backend/internal/access"
	"github.com/albrecfa05/ehrenamt-app-0/backend/internal/apperr"
	"github.com/albrecfa05/ehrenamt-app-0/backend/internal/audit"
	"github.com/albrecfa05/ehrenamt-app-0/backend/internal/platform/database"
	"github.com/albrecfa05/ehrenamt-app-0/backend/internal/store"
)

type Kind string

const (
	KindClub     Kind = "club"
	KindDistrict Kind = "district"
)

func (k Kind) Valid() bool { return k == KindClub || k == KindDistrict }

type Service struct {
	pool *pgxpool.Pool
}

func NewService(pool *pgxpool.Pool) *Service { return &Service{pool: pool} }

// List returns the areas shown in the area overview. Admins also see inactive areas so they can reactivate them.
func (s *Service) List(ctx context.Context, p access.Principal) ([]store.Area, error) {
	q := store.New(s.pool)
	if p.IsAdmin() {
		return q.ListAreas(ctx)
	}
	return q.ListActiveAreasForUser(ctx, p.ID)
}

type AreaInput struct {
	Name   string
	Kind   Kind
	Active bool
}

func (s *Service) Create(ctx context.Context, p access.Principal, in AreaInput) (store.Area, error) {
	if err := access.RequireAdmin(p); err != nil {
		return store.Area{}, err
	}
	name, err := validateArea(in)
	if err != nil {
		return store.Area{}, err
	}

	var area store.Area
	err = database.InTx(ctx, s.pool, func(q *store.Queries) error {
		area, err = q.CreateArea(ctx, store.CreateAreaParams{Name: name, Kind: string(in.Kind)})
		if database.IsUniqueViolation(err) {
			return apperr.Conflict("Ein Bereich mit diesem Namen existiert bereits.")
		}
		if err != nil {
			return fmt.Errorf("create area: %w", err)
		}
		return audit.Record(ctx, q, p, audit.Entry{
			Action:     "area.created",
			EntityType: "area",
			EntityID:   &area.ID,
			AreaID:     &area.ID,
			Summary:    fmt.Sprintf("Bereich %q angelegt", area.Name),
			Details:    map[string]any{"kind": area.Kind},
		})
	})
	return area, err
}

func (s *Service) Update(ctx context.Context, p access.Principal, id int64, in AreaInput) (store.Area, error) {
	if err := access.RequireAdmin(p); err != nil {
		return store.Area{}, err
	}
	name, err := validateArea(in)
	if err != nil {
		return store.Area{}, err
	}

	var area store.Area
	err = database.InTx(ctx, s.pool, func(q *store.Queries) error {
		before, err := q.GetArea(ctx, id)
		if errors.Is(err, pgx.ErrNoRows) {
			return apperr.NotFound("Bereich nicht gefunden.")
		}
		if err != nil {
			return fmt.Errorf("get area: %w", err)
		}

		area, err = q.UpdateArea(ctx, store.UpdateAreaParams{ID: id, Name: name, Kind: string(in.Kind), Active: in.Active})
		if database.IsUniqueViolation(err) {
			return apperr.Conflict("Ein Bereich mit diesem Namen existiert bereits.")
		}
		if err != nil {
			return fmt.Errorf("update area: %w", err)
		}
		return audit.Record(ctx, q, p, audit.Entry{
			Action:     "area.updated",
			EntityType: "area",
			EntityID:   &area.ID,
			AreaID:     &area.ID,
			Summary:    fmt.Sprintf("Bereich %q geändert", area.Name),
			Details: map[string]any{
				"before": map[string]any{"name": before.Name, "kind": before.Kind, "active": before.Active},
				"after":  map[string]any{"name": area.Name, "kind": area.Kind, "active": area.Active},
			},
		})
	})
	return area, err
}

func validateArea(in AreaInput) (string, error) {
	name := strings.TrimSpace(in.Name)
	if name == "" {
		return "", apperr.Invalid("Bitte einen Namen angeben.")
	}
	if !in.Kind.Valid() {
		return "", apperr.Invalid("Unbekannte Art des Bereichs.")
	}
	return name, nil
}

type Office struct {
	ID     int64
	AreaID int64
	Name   string
	Holder *Person
	Deputy *Person
}

type Person struct {
	ID          int64
	DisplayName string
}

func (s *Service) ListOffices(ctx context.Context, p access.Principal, areaID int64) ([]Office, error) {
	q := store.New(s.pool)
	if _, err := access.RequireArea(ctx, q, p, areaID); err != nil {
		return nil, err
	}
	rows, err := q.ListOffices(ctx, areaID)
	if err != nil {
		return nil, fmt.Errorf("list offices: %w", err)
	}
	out := make([]Office, 0, len(rows))
	for _, r := range rows {
		out = append(out, officeFromRow(store.GetOfficeRow(r)))
	}
	return out, nil
}

type OfficeInput struct {
	Name     string
	HolderID *int64
	DeputyID *int64
}

func (s *Service) CreateOffice(ctx context.Context, p access.Principal, areaID int64, in OfficeInput) (Office, error) {
	if err := access.RequireAdmin(p); err != nil {
		return Office{}, err
	}
	name := strings.TrimSpace(in.Name)

	var office Office
	err := database.InTx(ctx, s.pool, func(q *store.Queries) error {
		area, err := access.RequireArea(ctx, q, p, areaID)
		if err != nil {
			return err
		}
		if err := validateOffice(ctx, q, name, in); err != nil {
			return err
		}
		id, err := q.CreateOffice(ctx, store.CreateOfficeParams{AreaID: areaID, Name: name, HolderID: in.HolderID, DeputyID: in.DeputyID})
		if database.IsUniqueViolation(err) {
			return apperr.Conflict("Dieses Amt gibt es in dem Bereich bereits.")
		}
		if err != nil {
			return fmt.Errorf("create office: %w", err)
		}
		if office, err = getOffice(ctx, q, id); err != nil {
			return err
		}
		return audit.Record(ctx, q, p, audit.Entry{
			Action:     "office.created",
			EntityType: "office",
			EntityID:   &id,
			AreaID:     &areaID,
			Summary:    fmt.Sprintf("Amt %q in %q angelegt", name, area.Name),
			Details:    officeDetails(office),
		})
	})
	return office, err
}

func (s *Service) UpdateOffice(ctx context.Context, p access.Principal, id int64, in OfficeInput) (Office, error) {
	if err := access.RequireAdmin(p); err != nil {
		return Office{}, err
	}
	name := strings.TrimSpace(in.Name)

	var office Office
	err := database.InTx(ctx, s.pool, func(q *store.Queries) error {
		before, err := getOffice(ctx, q, id)
		if err != nil {
			return err
		}
		if err := validateOffice(ctx, q, name, in); err != nil {
			return err
		}
		err = q.UpdateOffice(ctx, store.UpdateOfficeParams{ID: id, Name: name, HolderID: in.HolderID, DeputyID: in.DeputyID})
		if database.IsUniqueViolation(err) {
			return apperr.Conflict("Dieses Amt gibt es in dem Bereich bereits.")
		}
		if err != nil {
			return fmt.Errorf("update office: %w", err)
		}
		if office, err = getOffice(ctx, q, id); err != nil {
			return err
		}
		return audit.Record(ctx, q, p, audit.Entry{
			Action:     "office.updated",
			EntityType: "office",
			EntityID:   &id,
			AreaID:     &office.AreaID,
			Summary:    fmt.Sprintf("Amt %q geändert", office.Name),
			Details:    map[string]any{"before": officeDetails(before), "after": officeDetails(office)},
		})
	})
	return office, err
}

func (s *Service) DeleteOffice(ctx context.Context, p access.Principal, id int64) error {
	if err := access.RequireAdmin(p); err != nil {
		return err
	}
	return database.InTx(ctx, s.pool, func(q *store.Queries) error {
		office, err := getOffice(ctx, q, id)
		if err != nil {
			return err
		}
		if err := q.DeleteOffice(ctx, id); err != nil {
			return fmt.Errorf("delete office: %w", err)
		}
		return audit.Record(ctx, q, p, audit.Entry{
			Action:     "office.deleted",
			EntityType: "office",
			EntityID:   &id,
			AreaID:     &office.AreaID,
			Summary:    fmt.Sprintf("Amt %q gelöscht", office.Name),
			Details:    officeDetails(office),
		})
	})
}

func validateOffice(ctx context.Context, q *store.Queries, name string, in OfficeInput) error {
	if name == "" {
		return apperr.Invalid("Bitte einen Namen für das Amt angeben.")
	}
	if in.HolderID != nil && in.DeputyID != nil && *in.HolderID == *in.DeputyID {
		return apperr.Invalid("Inhaber und Vertretung müssen verschiedene Personen sein.")
	}
	for _, id := range []*int64{in.HolderID, in.DeputyID} {
		if id == nil {
			continue
		}
		u, err := q.GetUserByID(ctx, *id)
		if errors.Is(err, pgx.ErrNoRows) || (err == nil && !u.Active) {
			return apperr.Invalid("Inhaber oder Vertretung ist kein aktives Konto.")
		}
		if err != nil {
			return fmt.Errorf("get user: %w", err)
		}
	}
	return nil
}

func getOffice(ctx context.Context, q *store.Queries, id int64) (Office, error) {
	row, err := q.GetOffice(ctx, id)
	if errors.Is(err, pgx.ErrNoRows) {
		return Office{}, apperr.NotFound("Amt nicht gefunden.")
	}
	if err != nil {
		return Office{}, fmt.Errorf("get office: %w", err)
	}
	return officeFromRow(row), nil
}

func officeFromRow(r store.GetOfficeRow) Office {
	o := Office{ID: r.ID, AreaID: r.AreaID, Name: r.Name}
	if r.HolderID != nil && r.HolderName != nil {
		o.Holder = &Person{ID: *r.HolderID, DisplayName: *r.HolderName}
	}
	if r.DeputyID != nil && r.DeputyName != nil {
		o.Deputy = &Person{ID: *r.DeputyID, DisplayName: *r.DeputyName}
	}
	return o
}

func officeDetails(o Office) map[string]any {
	d := map[string]any{"name": o.Name}
	if o.Holder != nil {
		d["holder"] = o.Holder.DisplayName
	}
	if o.Deputy != nil {
		d["deputy"] = o.Deputy.DisplayName
	}
	return d
}
