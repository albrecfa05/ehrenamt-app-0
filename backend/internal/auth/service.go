package auth

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/albrecfa05/ehrenamt-app-0/backend/internal/access"
	"github.com/albrecfa05/ehrenamt-app-0/backend/internal/apperr"
	"github.com/albrecfa05/ehrenamt-app-0/backend/internal/audit"
	"github.com/albrecfa05/ehrenamt-app-0/backend/internal/platform/database"
	"github.com/albrecfa05/ehrenamt-app-0/backend/internal/store"
)

const (
	maxFailuresPerUsername = 8
	maxFailuresPerIP       = 30
	failureWindow          = 15 * time.Minute
)

type Options struct {
	SessionTTL time.Duration
}

type Service struct {
	pool      *pgxpool.Pool
	opts      Options
	dummyHash string
}

func NewService(pool *pgxpool.Pool, opts Options) (*Service, error) {
	dummy, err := HashPassword("timing-equalizer")
	if err != nil {
		return nil, err
	}
	return &Service{pool: pool, opts: opts, dummyHash: dummy}, nil
}

type Client struct {
	IP        string
	UserAgent string
}

type Session struct {
	Token     string
	ExpiresAt time.Time
}

func NormalizeUsername(username string) string {
	return strings.ToLower(strings.TrimSpace(username))
}

func (s *Service) SetupRequired(ctx context.Context) (bool, error) {
	n, err := store.New(s.pool).CountUsers(ctx)
	if err != nil {
		return false, fmt.Errorf("count users: %w", err)
	}
	return n == 0, nil
}

type SetupInput struct {
	Username    string
	DisplayName string
	Password    string
}

func (s *Service) Setup(ctx context.Context, in SetupInput, client Client) (access.Principal, Session, error) {
	hash, err := HashPassword(in.Password)
	if err != nil {
		return access.Principal{}, Session{}, err
	}

	var principal access.Principal
	var session Session
	err = database.InTx(ctx, s.pool, func(q *store.Queries) error {
		if err := q.LockAccounts(ctx); err != nil {
			return fmt.Errorf("lock accounts: %w", err)
		}
		n, err := q.CountUsers(ctx)
		if err != nil {
			return fmt.Errorf("count users: %w", err)
		}
		if n > 0 {
			return apperr.Conflict("Die Ersteinrichtung ist bereits abgeschlossen.")
		}

		user, err := q.CreateUser(ctx, store.CreateUserParams{
			Username:     NormalizeUsername(in.Username),
			DisplayName:  strings.TrimSpace(in.DisplayName),
			PasswordHash: hash,
			Role:         string(access.RoleAdmin),
		})
		if err != nil {
			return fmt.Errorf("create admin: %w", err)
		}
		principal = access.PrincipalFromUser(user)

		if session, err = s.startSession(ctx, q, user.ID, client); err != nil {
			return err
		}
		return audit.Record(ctx, q, principal, audit.Entry{
			Action:     "setup.completed",
			EntityType: "user",
			EntityID:   &user.ID,
			Summary:    fmt.Sprintf("Ersteinrichtung: Admin-Konto %q angelegt", user.Username),
		})
	})
	return principal, session, err
}

func (s *Service) Login(ctx context.Context, username, password string, client Client) (access.Principal, Session, error) {
	username = NormalizeUsername(username)
	q := store.New(s.pool)

	failures, err := q.CountRecentLoginFailures(ctx, store.CountRecentLoginFailuresParams{
		Username: username,
		Ip:       client.IP,
		Since:    time.Now().Add(-failureWindow),
	})
	if err != nil {
		return access.Principal{}, Session{}, fmt.Errorf("count login failures: %w", err)
	}
	if failures.ByUsername >= maxFailuresPerUsername || failures.ByIp >= maxFailuresPerIP {
		return access.Principal{}, Session{}, apperr.New(apperr.CodeRateLimited,
			"Zu viele fehlgeschlagene Anmeldungen. Bitte warte 15 Minuten.")
	}

	user, err := q.GetUserByUsername(ctx, username)
	found := err == nil
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return access.Principal{}, Session{}, fmt.Errorf("get user: %w", err)
	}

	hash := s.dummyHash
	if found {
		hash = user.PasswordHash
	}
	ok, err := VerifyPassword(hash, password)
	if err != nil {
		return access.Principal{}, Session{}, fmt.Errorf("verify password: %w", err)
	}
	if !found || !ok || !user.Active {
		if err := q.RecordLoginFailure(ctx, store.RecordLoginFailureParams{Username: username, Ip: client.IP}); err != nil {
			return access.Principal{}, Session{}, fmt.Errorf("record login failure: %w", err)
		}
		return access.Principal{}, Session{}, apperr.New(apperr.CodeUnauthenticated,
			"Anmeldename oder Passwort ist falsch.")
	}

	var session Session
	err = database.InTx(ctx, s.pool, func(q *store.Queries) error {
		if err := q.ClearLoginFailures(ctx, username); err != nil {
			return fmt.Errorf("clear login failures: %w", err)
		}
		if err := q.DeleteLoginFailuresBefore(ctx, time.Now().Add(-failureWindow)); err != nil {
			return fmt.Errorf("prune login failures: %w", err)
		}
		if err := q.DeleteExpiredSessions(ctx); err != nil {
			return fmt.Errorf("prune sessions: %w", err)
		}
		if err := q.TouchUserLogin(ctx, user.ID); err != nil {
			return fmt.Errorf("touch login: %w", err)
		}
		session, err = s.startSession(ctx, q, user.ID, client)
		return err
	})
	if err != nil {
		return access.Principal{}, Session{}, err
	}
	return access.PrincipalFromUser(user), session, nil
}

func (s *Service) Logout(ctx context.Context, token string) error {
	if err := store.New(s.pool).DeleteSession(ctx, hashToken(token)); err != nil {
		return fmt.Errorf("delete session: %w", err)
	}
	return nil
}

func (s *Service) Authenticate(ctx context.Context, token string) (access.Principal, error) {
	row, err := store.New(s.pool).GetSessionUser(ctx, hashToken(token))
	if errors.Is(err, pgx.ErrNoRows) {
		return access.Principal{}, apperr.Unauthenticated()
	}
	if err != nil {
		return access.Principal{}, fmt.Errorf("get session: %w", err)
	}
	return access.PrincipalFromUser(row.User), nil
}

func (s *Service) ChangePassword(ctx context.Context, p access.Principal, currentToken, currentPassword, newPassword string) error {
	if currentPassword == newPassword {
		return apperr.Invalid("Das neue Passwort muss sich vom bisherigen unterscheiden.")
	}
	user, err := store.New(s.pool).GetUserByID(ctx, p.ID)
	if err != nil {
		return fmt.Errorf("get user: %w", err)
	}
	ok, err := VerifyPassword(user.PasswordHash, currentPassword)
	if err != nil {
		return fmt.Errorf("verify password: %w", err)
	}
	if !ok {
		return apperr.Invalid("Das bisherige Passwort stimmt nicht.")
	}
	hash, err := HashPassword(newPassword)
	if err != nil {
		return err
	}

	return database.InTx(ctx, s.pool, func(q *store.Queries) error {
		if err := q.SetUserPassword(ctx, store.SetUserPasswordParams{ID: p.ID, PasswordHash: hash, MustChangePassword: false}); err != nil {
			return fmt.Errorf("set password: %w", err)
		}
		if err := q.DeleteOtherUserSessions(ctx, store.DeleteOtherUserSessionsParams{UserID: p.ID, TokenHash: hashToken(currentToken)}); err != nil {
			return fmt.Errorf("end other sessions: %w", err)
		}
		return audit.Record(ctx, q, p, audit.Entry{
			Action:     "user.password_changed",
			EntityType: "user",
			EntityID:   &p.ID,
			Summary:    "Eigenes Passwort geändert",
		})
	})
}

func (s *Service) startSession(ctx context.Context, q *store.Queries, userID int64, client Client) (Session, error) {
	raw := make([]byte, 32)
	if _, err := rand.Read(raw); err != nil {
		return Session{}, fmt.Errorf("generate session token: %w", err)
	}
	token := base64.RawURLEncoding.EncodeToString(raw)
	expires := time.Now().Add(s.opts.SessionTTL)

	err := q.CreateSession(ctx, store.CreateSessionParams{
		TokenHash: hashToken(token),
		UserID:    userID,
		ExpiresAt: expires,
		UserAgent: truncate(client.UserAgent, 300),
		Ip:        client.IP,
	})
	if err != nil {
		return Session{}, fmt.Errorf("create session: %w", err)
	}
	return Session{Token: token, ExpiresAt: expires}, nil
}

func hashToken(token string) []byte {
	sum := sha256.Sum256([]byte(token))
	return sum[:]
}

func truncate(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return s[:n]
}
