package handler

import (
	"encoding/json"
	"errors"
	"net/http"

	adminapp "github.com/jiazaiwanbi/second-hand-platform/internal/application/admin"
	disputeapp "github.com/jiazaiwanbi/second-hand-platform/internal/application/dispute"
	disputedomain "github.com/jiazaiwanbi/second-hand-platform/internal/domain/dispute"
	listingdomain "github.com/jiazaiwanbi/second-hand-platform/internal/domain/listing"
	userdomain "github.com/jiazaiwanbi/second-hand-platform/internal/domain/user"
	platformmiddleware "github.com/jiazaiwanbi/second-hand-platform/internal/platform/http/middleware"
	sharedhttp "github.com/jiazaiwanbi/second-hand-platform/internal/shared/httpx"
	"github.com/jiazaiwanbi/second-hand-platform/internal/transport/http/dto"
)

type AdminHandler struct {
	service        *adminapp.Service
	disputeService *disputeapp.Service
}

func NewAdminHandler(service *adminapp.Service, disputeService *disputeapp.Service) *AdminHandler {
	return &AdminHandler{service: service, disputeService: disputeService}
}

func (h *AdminHandler) ListUsers(w http.ResponseWriter, r *http.Request) {
	page, pageSize := parsePagination(r)
	items, total, err := h.service.ListUsers(r.Context(), page, pageSize)
	if err != nil {
		h.handleAdminError(w, r, err)
		return
	}
	responses := make([]dto.UserResponse, 0, len(items))
	for _, item := range items {
		responses = append(responses, toUserResponse(item))
	}
	sharedhttp.WriteOK(w, dto.ListResponse[dto.UserResponse]{Page: page, PageSize: pageSize, Total: total, Items: responses})
}

func (h *AdminHandler) GetUser(w http.ResponseWriter, r *http.Request) {
	userID, err := parseIDParam(r.PathValue("id"))
	if err != nil {
		sharedhttp.WriteError(w, r, sharedhttp.AppError{StatusCode: http.StatusBadRequest, Code: "VALIDATION_ERROR", Message: "invalid user id"})
		return
	}
	item, err := h.service.GetUser(r.Context(), userID)
	if err != nil {
		h.handleAdminError(w, r, err)
		return
	}
	sharedhttp.WriteOK(w, toUserResponse(item))
}

func (h *AdminHandler) UpdateUser(w http.ResponseWriter, r *http.Request) {
	userID, err := parseIDParam(r.PathValue("id"))
	if err != nil {
		sharedhttp.WriteError(w, r, sharedhttp.AppError{StatusCode: http.StatusBadRequest, Code: "VALIDATION_ERROR", Message: "invalid user id"})
		return
	}
	var request dto.UpdateAdminUserRequest
	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		sharedhttp.WriteError(w, r, sharedhttp.AppError{StatusCode: http.StatusBadRequest, Code: "VALIDATION_ERROR", Message: "invalid request body"})
		return
	}
	item, err := h.service.UpdateUserStatus(r.Context(), userID, userdomain.Status(request.Status))
	if err != nil {
		h.handleAdminError(w, r, err)
		return
	}
	sharedhttp.WriteOK(w, toUserResponse(item))
}

func (h *AdminHandler) ListListings(w http.ResponseWriter, r *http.Request) {
	page, pageSize := parsePagination(r)
	items, total, err := h.service.ListListings(r.Context(), page, pageSize)
	if err != nil {
		h.handleAdminError(w, r, err)
		return
	}
	responses := make([]dto.ListingResponse, 0, len(items))
	for _, item := range items {
		responses = append(responses, toListingResponse(item))
	}
	sharedhttp.WriteOK(w, dto.ListResponse[dto.ListingResponse]{Page: page, PageSize: pageSize, Total: total, Items: responses})
}

func (h *AdminHandler) ApproveListing(w http.ResponseWriter, r *http.Request) {
	h.handleListingDecision(w, r, true)
}

func (h *AdminHandler) RejectListing(w http.ResponseWriter, r *http.Request) {
	h.handleListingDecision(w, r, false)
}

func (h *AdminHandler) ListDisputes(w http.ResponseWriter, r *http.Request) {
	page, pageSize := parsePagination(r)
	items, total, err := h.disputeService.ListAll(r.Context(), page, pageSize)
	if err != nil {
		h.handleAdminError(w, r, err)
		return
	}
	responses := make([]dto.DisputeResponse, 0, len(items))
	for _, item := range items {
		responses = append(responses, toDisputeResponse(item, nil))
	}
	sharedhttp.WriteOK(w, dto.ListResponse[dto.DisputeResponse]{Page: page, PageSize: pageSize, Total: total, Items: responses})
}

func (h *AdminHandler) ResolveDispute(w http.ResponseWriter, r *http.Request) {
	adminID, ok := platformmiddleware.UserIDFromContext(r.Context())
	if !ok {
		sharedhttp.WriteError(w, r, sharedhttp.AppError{StatusCode: http.StatusUnauthorized, Code: "UNAUTHORIZED", Message: "authentication required"})
		return
	}
	var request dto.ResolveDisputeRequest
	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		sharedhttp.WriteError(w, r, sharedhttp.AppError{StatusCode: http.StatusBadRequest, Code: "VALIDATION_ERROR", Message: "invalid request body"})
		return
	}
	disputeID, err := parseIDParam(r.PathValue("id"))
	if err != nil {
		sharedhttp.WriteError(w, r, sharedhttp.AppError{StatusCode: http.StatusBadRequest, Code: "VALIDATION_ERROR", Message: "invalid dispute id"})
		return
	}
	item, err := h.disputeService.Resolve(r.Context(), disputeapp.ResolveInput{DisputeID: disputeID, AdminID: adminID, Winner: disputedomain.Winner(request.Winner), Resolution: disputedomain.Resolution(request.Resolution)})
	if err != nil {
		h.handleAdminError(w, r, err)
		return
	}
	sharedhttp.WriteOK(w, toDisputeResponse(item, nil))
}

func (h *AdminHandler) handleListingDecision(w http.ResponseWriter, r *http.Request, approve bool) {
	listingID, err := parseIDParam(r.PathValue("id"))
	if err != nil {
		sharedhttp.WriteError(w, r, sharedhttp.AppError{StatusCode: http.StatusBadRequest, Code: "VALIDATION_ERROR", Message: "invalid listing id"})
		return
	}
	var item listingdomain.Listing
	if approve {
		item, err = h.service.ApproveListing(r.Context(), listingID)
	} else {
		item, err = h.service.RejectListing(r.Context(), listingID)
	}
	if err != nil {
		h.handleAdminError(w, r, err)
		return
	}
	sharedhttp.WriteOK(w, toListingResponse(item))
}

func (h *AdminHandler) handleAdminError(w http.ResponseWriter, r *http.Request, err error) {
	switch {
	case errors.Is(err, userdomain.ErrUserNotFound), errors.Is(err, listingdomain.ErrListingNotFound), errors.Is(err, disputedomain.ErrDisputeNotFound):
		sharedhttp.WriteError(w, r, sharedhttp.AppError{StatusCode: http.StatusNotFound, Code: "NOT_FOUND", Message: err.Error()})
	case errors.Is(err, userdomain.ErrInvalidStatus), errors.Is(err, userdomain.ErrUserDisabled), errors.Is(err, listingdomain.ErrInvalidStatusTransition), errors.Is(err, disputedomain.ErrInvalidDisputeResolution), errors.Is(err, disputedomain.ErrDisputeClosed), errors.Is(err, disputedomain.ErrDisputeAlreadyExists), errors.Is(err, disputedomain.ErrInvalidDisputeContent):
		sharedhttp.WriteError(w, r, sharedhttp.AppError{StatusCode: http.StatusBadRequest, Code: "VALIDATION_ERROR", Message: err.Error()})
	case errors.Is(err, disputedomain.ErrDisputeForbidden):
		sharedhttp.WriteError(w, r, sharedhttp.AppError{StatusCode: http.StatusForbidden, Code: "FORBIDDEN", Message: err.Error()})
	default:
		sharedhttp.WriteError(w, r, sharedhttp.NewInternalError())
	}
}
