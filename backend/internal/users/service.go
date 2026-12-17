package users

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/albrecfa05/ehrenamt-app-0/backend/internal/access"
	"github.com/albrecfa05/ehrenamt-app-0/backend/internal/apperr"
	"github.com/albrecfa05/ehrenamt-app-0/backend/internal/audit"
	"github.com/albrecfa05/ehrenamt-app-0/backend/internal/auth"
	"github.com/albrecfa05/ehrenamt-app-0/backend/internal/platform/database"
	"github.com/albrecfa05/ehrenamt-app-0/backend/internal/store"
)

type User struct {
	ID                 int64
	Username           string
	DisplayName        string
	Role               access.Role
	Active             bool
	MustChangePassword bool
	AreaIDs            []int64
	CreatedAt          time.Time
	LastLoginAt        *time.Time
}

type Service struct {
	pool *pgxpool.Pool
}

func NewService(pool *pgxpool.Pool) *Service { return &Service{pool: pool} }

func (s *Service) List(ctx context.Context, p access.Principal) ([]User, error) {
	if err := access.RequireAdmin(p); err != nil {
		return nil, err
	}
	q := store.New(s.pool)
	rows, err := q.ListUsers(ctx)
	if err != nil {
		return nil, fmt.Errorf("list users: %w", err)
	}
	links, err := q.ListAllUserAreas(ctx)
	if err != nil {
		return nil, fmt.Errorf("list user areas: %w", err)
	}
	areasByUser := map[int64][]int64{}
	for _, l := range links {
		areasByUser[l.UserID] = append(areasByUser[l.UserID], l.AreaID)
	}

	out := make([]User, 0, len(rows))
	for _, r := range rows {
		out = append(out, fromRow(r, areasByUser[r.ID]))
	}
	return out, nil
}

type CreateInput struct {
	Username    string
	DisplayName string
	Role        access.Role
	AreaIDs     []int64
}

func (s *Service) Create(ctx context.Context, p access.Principal, in CreateInput) (User, string, error) {
	if err := access.RequireAdmin(p); err != nil {
		return User{}, "", err
	}
	displayName := strings.TrimSpace(in.DisplayName)
	if displayName == "" {
		return User{}, "", apperr.Invalid("Bitte einen Namen angeben.")
	}
	if !in.Role.Valid() {
		return User{}, "", apperr.Invalid("Unbekannte Rolle.")
	}
	tempPassword, hash, err := newTemporaryPassword()
	if err != nil {
		return User{}, "", err
	}

	var user User
	err = database.InTx(ctx, s.pool, func(q *store.Queries) error {
		areaIDs, err := validAreaIDs(ctx, q, in.AreaIDs)
		if err != nil {
			return err
		}
		row, err := q.CreateUser(ctx, store.CreateUserParams{
			Username:           auth.NormalizeUsername(in.Username),
			DisplayName:        displayName,
			PasswordHash:       hash,
			Role:               string(in.Role),
			MustChangePassword: true,
		})
		if database.IsUniqueViolation(err) {
			return apperr.Conflict("Dieser Anmeldename ist bereits vergeben.")
		}
		if err != nil {
			return fmt.Errorf("create user: %w", err)
		}
		if err := setAreas(ctx, q, row.ID, areaIDs); err != nil {
			return err
		}
		user = fromRow(row, areaIDs)
		return audit.Record(ctx, q, p, audit.Entry{
			Action:     "user.created",
			EntityType: "user",
			EntityID:   &row.ID,
			Summary:    fmt.Sprintf("Konto %q (%s) angelegt", row.Username, row.DisplayName),
			Details:    map[string]any{"role": row.Role, "areaIds": areaIDs},
		})
	})
	if err != nil {
		return User{}, "", err
	}
	return user, tempPassword, nil
}

type UpdateInput struct {
	DisplayName string
	Role        access.Role
	Active      bool
	AreaIDs     []int64
}

func (s *Service) Update(ctx context.Context, p access.Principal, id int64, in UpdateInput) (User, error) {
	if err := access.RequireAdmin(p); err != nil {
		return User{}, err
	}
	displayName := strings.TrimSpace(in.DisplayName)
	if displayName == "" {
		return User{}, apperr.Invalid("Bitte einen Namen angeben.")
	}
	if !in.Role.Valid() {
		return User{}, apperr.Invalid("Unbekannte Rolle.")
	}
	if id == p.ID && !in.Active {
		return User{}, apperr.Invalid("Du kannst dein eigenes Konto nicht deaktivieren.")
	}

	var user User
	err := database.InTx(ctx, s.pool, func(q *store.Queries) error {
		if err := q.LockAccounts(ctx); err != nil {
			return fmt.Errorf("lock accounts: %w", err)
		}
		before, err := getUser(ctx, q, id)
		if err != nil {
			return err
		}
		beforeAreas, err := q.ListUserAreaIDs(ctx, id)
		if err != nil {
			return fmt.Errorf("list user areas: %w", err)
		}
		areaIDs, err := validAreaIDs(ctx, q, in.AreaIDs)
		if err != nil {
			return err
		}

		losesAdmin := before.Role == string(access.RoleAdmin) && before.Active &&
			(in.Role != access.RoleAdmin || !in.Active)
		if losesAdmin {
			admins, err := q.CountActiveAdmins(ctx)
			if err != nil {
				return fmt.Errorf("count admins: %w", err)
			}
			if admins <= 1 {
				return apperr.Conflict("Es muss mindestens ein aktives Admin-Konto geben.")
			}
		}

		row, err := q.UpdateUser(ctx, store.UpdateUserParams{ID: id, DisplayName: displayName, Role: string(in.Role), Active: in.Active})
		if err != nil {
			return fmt.Errorf("update user: %w", err)
		}
		if err := setAreas(ctx, q, id, areaIDs); err != nil {
			return err
		}
		if !in.Active {
			if err := q.DeleteUserSessions(ctx, id); err != nil {
				return fmt.Errorf("end sessions: %w", err)
			}
		}
		user = fromRow(row, areaIDs)
		return audit.Record(ctx, q, p, audit.Entry{
			Action:     "user.updated",
			EntityType: "user",
			EntityID:   &id,
			Summary:    fmt.Sprintf("Konto %q geändert", row.Username),
			Details: map[string]any{
				"before": map[string]any{"displayName": before.DisplayName, "role": before.Role, "active": before.Active, "areaIds": nonNil(beforeAreas)},
				"after":  map[string]any{"displayName": row.DisplayName, "role": row.Role, "active": row.Active, "areaIds": areaIDs},
			},
		})
	})
	return user, err
}

func (s *Service) ResetPassword(ctx context.Context, p access.Principal, id int64) (User, string, error) {
	if err := access.RequireAdmin(p); err != nil {
		return User{}, "", err
	}
	tempPassword, hash, err := newTemporaryPassword()
	if err != nil {
		return User{}, "", err
	}

	var user User
	err = database.InTx(ctx, s.pool, func(q *store.Queries) error {
		row, err := getUser(ctx, q, id)
		if err != nil {
			return err
		}
		if err := q.SetUserPassword(ctx, store.SetUserPasswordParams{ID: id, PasswordHash: hash, MustChangePassword: true}); err != nil {
			return fmt.Errorf("set password: %w", err)
		}
		if err := q.DeleteUserSessions(ctx, id); err != nil {
			return fmt.Errorf("end sessions: %w", err)
		}
		areaIDs, err := q.ListUserAreaIDs(ctx, id)
		if err != nil {
			return fmt.Errorf("list user areas: %w", err)
		}
		row.MustChangePassword = true
		user = fromRow(row, areaIDs)
		return audit.Record(ctx, q, p, audit.Entry{
			Action:     "user.password_reset",
			EntityType: "user",
			EntityID:   &id,
			Summary:    fmt.Sprintf("Passwort von %q zurückgesetzt", row.Username),
		})
	})
	if err != nil {
		return User{}, "", err
	}
	return user, tempPassword, nil
}

func newTemporaryPassword() (plain, hash string, err error) {
	plain, err = auth.GenerateTemporaryPassword()
	if err != nil {
		return "", "", err
	}
	hash, err = auth.HashPassword(plain)
	return plain, hash, err
}

func getUser(ctx context.Context, q *store.Queries, id int64) (store.User, error) {
	u, err := q.GetUserByID(ctx, id)
	if errors.Is(err, pgx.ErrNoRows) {
		return store.User{}, apperr.NotFound("Konto nicht gefunden.")
	}
	if err != nil {
		return store.User{}, fmt.Errorf("get user: %w", err)
	}
	return u, nil
}

func validAreaIDs(ctx context.Context, q *store.Queries, ids []int64) ([]int64, error) {
	ids = slices.Clone(ids)
	slices.Sort(ids)
	ids = slices.Compact(ids)
	if len(ids) == 0 {
		return []int64{}, nil
	}
	n, err := q.CountAreasByIDs(ctx, ids)
	if err != nil {
		return nil, fmt.Errorf("count areas: %w", err)
	}
	if n != int64(len(ids)) {
		return nil, apperr.Invalid("Mindestens ein Bereich existiert nicht.")
	}
	return ids, nil
}

func setAreas(ctx context.Context, q *store.Queries, userID int64, areaIDs []int64) error {
	if err := q.DeleteUserAreas(ctx, userID); err != nil {
		return fmt.Errorf("clear user areas: %w", err)
	}
	if len(areaIDs) == 0 {
		return nil
	}
	if err := q.AddUserAreas(ctx, store.AddUserAreasParams{UserID: userID, AreaIds: areaIDs}); err != nil {
		return fmt.Errorf("add user areas: %w", err)
	}
	return nil
}

func fromRow(r store.User, areaIDs []int64) User {
	return User{
		ID:                 r.ID,
		Username:           r.Username,
		DisplayName:        r.DisplayName,
		Role:               access.Role(r.Role),
		Active:             r.Active,
		MustChangePassword: r.MustChangePassword,
		AreaIDs:            nonNil(areaIDs),
		CreatedAt:          r.CreatedAt,
		LastLoginAt:        r.LastLoginAt,
	}
}

func nonNil(ids []int64) []int64 {
	if ids == nil {
		return []int64{}
	}
	return ids
}
