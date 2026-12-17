package app

import (
	"log/slog"
	"net/http"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/albrecfa05/ehrenamt-app-0/backend/internal/areas"
	"github.com/albrecfa05/ehrenamt-app-0/backend/internal/audit"
	"github.com/albrecfa05/ehrenamt-app-0/backend/internal/auth"
	"github.com/albrecfa05/ehrenamt-app-0/backend/internal/platform/httpapi"
	"github.com/albrecfa05/ehrenamt-app-0/backend/internal/system"
	"github.com/albrecfa05/ehrenamt-app-0/backend/internal/users"
)

type Options struct {
	SessionTTL   time.Duration
	SecureCookie bool
}

// Aliases give each embedded handler a distinct field name.
type (
	systemHandler = system.Handler
	authHandler   = auth.Handler
	usersHandler  = users.Handler
	areasHandler  = areas.Handler
	auditHandler  = audit.Handler
)

// server combines the feature handlers into the generated api.StrictServerInterface.
type server struct {
	*systemHandler
	*authHandler
	*usersHandler
	*areasHandler
	*auditHandler
}

func NewHTTPHandler(pool *pgxpool.Pool, logger *slog.Logger, opts Options) (http.Handler, error) {
	authSvc, err := auth.NewService(pool, auth.Options{SessionTTL: opts.SessionTTL})
	if err != nil {
		return nil, err
	}

	return httpapi.New(httpapi.Options{
		Logger: logger,
		Server: server{
			system.NewHandler(pool),
			auth.NewHandler(authSvc, pool, opts.SecureCookie),
			users.NewHandler(users.NewService(pool)),
			areas.NewHandler(areas.NewService(pool)),
			audit.NewHandler(audit.NewService(pool)),
		},
		Session:      auth.Middleware(authSvc),
		Authenticate: auth.RequireSession,
	})
}
