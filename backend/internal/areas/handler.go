package areas

import (
	"context"

	"github.com/albrecfa05/ehrenamt-app-0/backend/internal/access"
	"github.com/albrecfa05/ehrenamt-app-0/backend/internal/api"
	"github.com/albrecfa05/ehrenamt-app-0/backend/internal/store"
)

type Handler struct {
	svc *Service
}

func NewHandler(svc *Service) *Handler { return &Handler{svc: svc} }

func (h *Handler) ListAreas(ctx context.Context, _ api.ListAreasRequestObject) (api.ListAreasResponseObject, error) {
	p, err := access.MustPrincipal(ctx)
	if err != nil {
		return nil, err
	}
	areas, err := h.svc.List(ctx, p)
	if err != nil {
		return nil, err
	}
	return api.ListAreas200JSONResponse(AreasToAPI(areas)), nil
}

func (h *Handler) CreateArea(ctx context.Context, req api.CreateAreaRequestObject) (api.CreateAreaResponseObject, error) {
	p, err := access.MustPrincipal(ctx)
	if err != nil {
		return nil, err
	}
	area, err := h.svc.Create(ctx, p, AreaInput{Name: req.Body.Name, Kind: Kind(req.Body.Kind), Active: true})
	if err != nil {
		return nil, err
	}
	return api.CreateArea201JSONResponse(AreaToAPI(area)), nil
}

func (h *Handler) UpdateArea(ctx context.Context, req api.UpdateAreaRequestObject) (api.UpdateAreaResponseObject, error) {
	p, err := access.MustPrincipal(ctx)
	if err != nil {
		return nil, err
	}
	area, err := h.svc.Update(ctx, p, req.AreaId, AreaInput{Name: req.Body.Name, Kind: Kind(req.Body.Kind), Active: req.Body.Active})
	if err != nil {
		return nil, err
	}
	return api.UpdateArea200JSONResponse(AreaToAPI(area)), nil
}

func (h *Handler) ListOffices(ctx context.Context, req api.ListOfficesRequestObject) (api.ListOfficesResponseObject, error) {
	p, err := access.MustPrincipal(ctx)
	if err != nil {
		return nil, err
	}
	offices, err := h.svc.ListOffices(ctx, p, req.AreaId)
	if err != nil {
		return nil, err
	}
	out := make(api.ListOffices200JSONResponse, 0, len(offices))
	for _, o := range offices {
		out = append(out, officeToAPI(o))
	}
	return out, nil
}

func (h *Handler) CreateOffice(ctx context.Context, req api.CreateOfficeRequestObject) (api.CreateOfficeResponseObject, error) {
	p, err := access.MustPrincipal(ctx)
	if err != nil {
		return nil, err
	}
	office, err := h.svc.CreateOffice(ctx, p, req.AreaId, officeInput(*req.Body))
	if err != nil {
		return nil, err
	}
	return api.CreateOffice201JSONResponse(officeToAPI(office)), nil
}

func (h *Handler) UpdateOffice(ctx context.Context, req api.UpdateOfficeRequestObject) (api.UpdateOfficeResponseObject, error) {
	p, err := access.MustPrincipal(ctx)
	if err != nil {
		return nil, err
	}
	office, err := h.svc.UpdateOffice(ctx, p, req.OfficeId, officeInput(*req.Body))
	if err != nil {
		return nil, err
	}
	return api.UpdateOffice200JSONResponse(officeToAPI(office)), nil
}

func (h *Handler) DeleteOffice(ctx context.Context, req api.DeleteOfficeRequestObject) (api.DeleteOfficeResponseObject, error) {
	p, err := access.MustPrincipal(ctx)
	if err != nil {
		return nil, err
	}
	if err := h.svc.DeleteOffice(ctx, p, req.OfficeId); err != nil {
		return nil, err
	}
	return api.DeleteOffice204Response{}, nil
}

func AreaToAPI(a store.Area) api.Area {
	return api.Area{Id: a.ID, Name: a.Name, Kind: api.AreaKind(a.Kind), Active: a.Active}
}

func AreasToAPI(areas []store.Area) []api.Area {
	out := make([]api.Area, 0, len(areas))
	for _, a := range areas {
		out = append(out, AreaToAPI(a))
	}
	return out
}

func officeInput(b api.OfficeInput) OfficeInput {
	return OfficeInput{Name: b.Name, HolderID: b.HolderId, DeputyID: b.DeputyId}
}

func officeToAPI(o Office) api.Office {
	out := api.Office{Id: o.ID, AreaId: o.AreaID, Name: o.Name}
	if o.Holder != nil {
		out.Holder = &api.UserRef{Id: o.Holder.ID, DisplayName: o.Holder.DisplayName}
	}
	if o.Deputy != nil {
		out.Deputy = &api.UserRef{Id: o.Deputy.ID, DisplayName: o.Deputy.DisplayName}
	}
	return out
}
