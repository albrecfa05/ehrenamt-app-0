package users

import (
	"context"

	"github.com/albrecfa05/ehrenamt-app-0/backend/internal/access"
	"github.com/albrecfa05/ehrenamt-app-0/backend/internal/api"
)

type Handler struct {
	svc *Service
}

func NewHandler(svc *Service) *Handler { return &Handler{svc: svc} }

func (h *Handler) ListUsers(ctx context.Context, _ api.ListUsersRequestObject) (api.ListUsersResponseObject, error) {
	p, err := access.MustPrincipal(ctx)
	if err != nil {
		return nil, err
	}
	list, err := h.svc.List(ctx, p)
	if err != nil {
		return nil, err
	}
	out := make(api.ListUsers200JSONResponse, 0, len(list))
	for _, u := range list {
		out = append(out, toAPI(u))
	}
	return out, nil
}

func (h *Handler) CreateUser(ctx context.Context, req api.CreateUserRequestObject) (api.CreateUserResponseObject, error) {
	p, err := access.MustPrincipal(ctx)
	if err != nil {
		return nil, err
	}
	u, temp, err := h.svc.Create(ctx, p, CreateInput{
		Username:    req.Body.Username,
		DisplayName: req.Body.DisplayName,
		Role:        access.Role(req.Body.Role),
		AreaIDs:     req.Body.AreaIds,
	})
	if err != nil {
		return nil, err
	}
	return api.CreateUser201JSONResponse{User: toAPI(u), TemporaryPassword: temp}, nil
}

func (h *Handler) UpdateUser(ctx context.Context, req api.UpdateUserRequestObject) (api.UpdateUserResponseObject, error) {
	p, err := access.MustPrincipal(ctx)
	if err != nil {
		return nil, err
	}
	u, err := h.svc.Update(ctx, p, req.UserId, UpdateInput{
		DisplayName: req.Body.DisplayName,
		Role:        access.Role(req.Body.Role),
		Active:      req.Body.Active,
		AreaIDs:     req.Body.AreaIds,
	})
	if err != nil {
		return nil, err
	}
	return api.UpdateUser200JSONResponse(toAPI(u)), nil
}

func (h *Handler) ResetUserPassword(ctx context.Context, req api.ResetUserPasswordRequestObject) (api.ResetUserPasswordResponseObject, error) {
	p, err := access.MustPrincipal(ctx)
	if err != nil {
		return nil, err
	}
	u, temp, err := h.svc.ResetPassword(ctx, p, req.UserId)
	if err != nil {
		return nil, err
	}
	return api.ResetUserPassword200JSONResponse{User: toAPI(u), TemporaryPassword: temp}, nil
}

func toAPI(u User) api.User {
	return api.User{
		Id:                 u.ID,
		Username:           u.Username,
		DisplayName:        u.DisplayName,
		Role:               api.Role(u.Role),
		Active:             u.Active,
		MustChangePassword: u.MustChangePassword,
		AreaIds:            u.AreaIDs,
		CreatedAt:          u.CreatedAt,
		LastLoginAt:        u.LastLoginAt,
	}
}
