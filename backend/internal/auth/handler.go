package auth

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/albrecfa05/ehrenamt-app-0/backend/internal/access"
	"github.com/albrecfa05/ehrenamt-app-0/backend/internal/api"
	"github.com/albrecfa05/ehrenamt-app-0/backend/internal/areas"
	"github.com/albrecfa05/ehrenamt-app-0/backend/internal/store"
)

type Handler struct {
	svc          *Service
	pool         *pgxpool.Pool
	secureCookie bool
}

func NewHandler(svc *Service, pool *pgxpool.Pool, secureCookie bool) *Handler {
	return &Handler{svc: svc, pool: pool, secureCookie: secureCookie}
}

func (h *Handler) GetSetupStatus(ctx context.Context, _ api.GetSetupStatusRequestObject) (api.GetSetupStatusResponseObject, error) {
	required, err := h.svc.SetupRequired(ctx)
	if err != nil {
		return nil, err
	}
	return api.GetSetupStatus200JSONResponse{Required: required}, nil
}

func (h *Handler) CompleteSetup(ctx context.Context, req api.CompleteSetupRequestObject) (api.CompleteSetupResponseObject, error) {
	p, session, err := h.svc.Setup(ctx, SetupInput{
		Username:    req.Body.Username,
		DisplayName: req.Body.DisplayName,
		Password:    req.Body.Password,
	}, clientFrom(ctx))
	if err != nil {
		return nil, err
	}
	me, err := h.me(ctx, p)
	if err != nil {
		return nil, err
	}
	cookie := sessionCookie(session, h.secureCookie)
	return api.CompleteSetup201JSONResponse{Body: me, Headers: api.CompleteSetup201ResponseHeaders{SetCookie: &cookie}}, nil
}

func (h *Handler) Login(ctx context.Context, req api.LoginRequestObject) (api.LoginResponseObject, error) {
	p, session, err := h.svc.Login(ctx, req.Body.Username, req.Body.Password, clientFrom(ctx))
	if err != nil {
		return nil, err
	}
	me, err := h.me(ctx, p)
	if err != nil {
		return nil, err
	}
	cookie := sessionCookie(session, h.secureCookie)
	return api.Login200JSONResponse{Body: me, Headers: api.Login200ResponseHeaders{SetCookie: &cookie}}, nil
}

func (h *Handler) Logout(ctx context.Context, _ api.LogoutRequestObject) (api.LogoutResponseObject, error) {
	if err := h.svc.Logout(ctx, tokenFrom(ctx)); err != nil {
		return nil, err
	}
	cookie := clearedCookie(h.secureCookie)
	return api.Logout204Response{Headers: api.Logout204ResponseHeaders{SetCookie: &cookie}}, nil
}

func (h *Handler) GetMe(ctx context.Context, _ api.GetMeRequestObject) (api.GetMeResponseObject, error) {
	p, err := access.MustPrincipal(ctx)
	if err != nil {
		return nil, err
	}
	me, err := h.me(ctx, p)
	if err != nil {
		return nil, err
	}
	return api.GetMe200JSONResponse(me), nil
}

func (h *Handler) ChangePassword(ctx context.Context, req api.ChangePasswordRequestObject) (api.ChangePasswordResponseObject, error) {
	p, err := access.MustPrincipal(ctx)
	if err != nil {
		return nil, err
	}
	if err := h.svc.ChangePassword(ctx, p, tokenFrom(ctx), req.Body.CurrentPassword, req.Body.NewPassword); err != nil {
		return nil, err
	}
	return api.ChangePassword204Response{}, nil
}

func (h *Handler) me(ctx context.Context, p access.Principal) (api.Me, error) {
	visible, err := access.VisibleAreas(ctx, store.New(h.pool), p)
	if err != nil {
		return api.Me{}, err
	}
	return api.Me{
		User: api.CurrentUser{
			Id:                 p.ID,
			Username:           p.Username,
			DisplayName:        p.DisplayName,
			Role:               api.Role(p.Role),
			MustChangePassword: p.MustChangePassword,
		},
		Areas: areas.AreasToAPI(visible),
	}, nil
}
