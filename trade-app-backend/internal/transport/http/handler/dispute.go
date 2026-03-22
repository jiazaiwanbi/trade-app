package handler

import (
	"encoding/json"
	"errors"
	"net/http"

	disputeapp "github.com/jiazaiwanbi/second-hand-platform/internal/application/dispute"
	disputedomain "github.com/jiazaiwanbi/second-hand-platform/internal/domain/dispute"
	platformmiddleware "github.com/jiazaiwanbi/second-hand-platform/internal/platform/http/middleware"
	sharedhttp "github.com/jiazaiwanbi/second-hand-platform/internal/shared/httpx"
	"github.com/jiazaiwanbi/second-hand-platform/internal/transport/http/dto"
)

type DisputeHandler struct {
	service *disputeapp.Service
}

func NewDisputeHandler(service *disputeapp.Service) *DisputeHandler {
	return &DisputeHandler{service: service}
}

func (h *DisputeHandler) Open(w http.ResponseWriter, r *http.Request) {
	userID, ok := platformmiddleware.UserIDFromContext(r.Context())
	if !ok {
		sharedhttp.WriteError(w, r, sharedhttp.AppError{StatusCode: http.StatusUnauthorized, Code: "UNAUTHORIZED", Message: "authentication required"})
		return
	}
	orderID, err := parseIDParam(r.PathValue("id"))
	if err != nil {
		sharedhttp.WriteError(w, r, sharedhttp.AppError{StatusCode: http.StatusBadRequest, Code: "VALIDATION_ERROR", Message: "invalid order id"})
		return
	}
	var request dto.CreateDisputeRequest
	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		sharedhttp.WriteError(w, r, sharedhttp.AppError{StatusCode: http.StatusBadRequest, Code: "VALIDATION_ERROR", Message: "invalid request body"})
		return
	}
	item, err := h.service.Open(r.Context(), disputeapp.OpenInput{OrderID: orderID, BuyerID: userID, Content: request.Content})
	if err != nil {
		h.handleDisputeError(w, r, err)
		return
	}
	sharedhttp.WriteOK(w, toDisputeResponse(item, nil))
}

func (h *DisputeHandler) Get(w http.ResponseWriter, r *http.Request) {
	disputeID, err := parseIDParam(r.PathValue("id"))
	if err != nil {
		sharedhttp.WriteError(w, r, sharedhttp.AppError{StatusCode: http.StatusBadRequest, Code: "VALIDATION_ERROR", Message: "invalid dispute id"})
		return
	}
	item, messages, err := h.service.Get(r.Context(), disputeID)
	if err != nil {
		h.handleDisputeError(w, r, err)
		return
	}
	sharedhttp.WriteOK(w, toDisputeResponse(item, messages))
}

func (h *DisputeHandler) AddMessage(w http.ResponseWriter, r *http.Request) {
	userID, ok := platformmiddleware.UserIDFromContext(r.Context())
	if !ok {
		sharedhttp.WriteError(w, r, sharedhttp.AppError{StatusCode: http.StatusUnauthorized, Code: "UNAUTHORIZED", Message: "authentication required"})
		return
	}
	disputeID, err := parseIDParam(r.PathValue("id"))
	if err != nil {
		sharedhttp.WriteError(w, r, sharedhttp.AppError{StatusCode: http.StatusBadRequest, Code: "VALIDATION_ERROR", Message: "invalid dispute id"})
		return
	}
	var request dto.AddDisputeMessageRequest
	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		sharedhttp.WriteError(w, r, sharedhttp.AppError{StatusCode: http.StatusBadRequest, Code: "VALIDATION_ERROR", Message: "invalid request body"})
		return
	}
	message, err := h.service.AddMessage(r.Context(), disputeapp.AddMessageInput{DisputeID: disputeID, ActorID: userID, Content: request.Content})
	if err != nil {
		h.handleDisputeError(w, r, err)
		return
	}
	sharedhttp.WriteOK(w, toDisputeMessageResponse(message))
}

func (h *DisputeHandler) ListMine(w http.ResponseWriter, r *http.Request) {
	userID, ok := platformmiddleware.UserIDFromContext(r.Context())
	if !ok {
		sharedhttp.WriteError(w, r, sharedhttp.AppError{StatusCode: http.StatusUnauthorized, Code: "UNAUTHORIZED", Message: "authentication required"})
		return
	}
	page, pageSize := parsePagination(r)
	items, total, err := h.service.ListMine(r.Context(), userID, page, pageSize)
	if err != nil {
		h.handleDisputeError(w, r, err)
		return
	}
	responses := make([]dto.DisputeResponse, 0, len(items))
	for _, item := range items {
		responses = append(responses, toDisputeResponse(item, nil))
	}
	sharedhttp.WriteOK(w, dto.ListResponse[dto.DisputeResponse]{Page: page, PageSize: pageSize, Total: total, Items: responses})
}

func (h *DisputeHandler) handleDisputeError(w http.ResponseWriter, r *http.Request, err error) {
	switch {
	case errors.Is(err, disputedomain.ErrDisputeNotFound):
		sharedhttp.WriteError(w, r, sharedhttp.AppError{StatusCode: http.StatusNotFound, Code: "NOT_FOUND", Message: err.Error()})
	case errors.Is(err, disputedomain.ErrDisputeForbidden):
		sharedhttp.WriteError(w, r, sharedhttp.AppError{StatusCode: http.StatusForbidden, Code: "FORBIDDEN", Message: err.Error()})
	case errors.Is(err, disputedomain.ErrInvalidDisputeContent), errors.Is(err, disputedomain.ErrDisputeAlreadyExists), errors.Is(err, disputedomain.ErrDisputeClosed):
		sharedhttp.WriteError(w, r, sharedhttp.AppError{StatusCode: http.StatusBadRequest, Code: "VALIDATION_ERROR", Message: err.Error()})
	default:
		sharedhttp.WriteError(w, r, sharedhttp.NewInternalError())
	}
}

func toDisputeResponse(item disputedomain.Dispute, messages []disputedomain.Message) dto.DisputeResponse {
	var winner *string
	if item.Winner != nil {
		value := string(*item.Winner)
		winner = &value
	}
	var resolution *string
	if item.Resolution != nil {
		value := string(*item.Resolution)
		resolution = &value
	}
	var resolvedAt *string
	if item.ResolvedAt != nil {
		value := item.ResolvedAt.Format(listingTimeLayout)
		resolvedAt = &value
	}
	response := dto.DisputeResponse{
		ID:         item.ID,
		OrderID:    item.OrderID,
		BuyerID:    item.BuyerID,
		SellerID:   item.SellerID,
		Status:     string(item.Status),
		Winner:     winner,
		Resolution: resolution,
		CreatedAt:  item.CreatedAt.Format(listingTimeLayout),
		UpdatedAt:  item.UpdatedAt.Format(listingTimeLayout),
		ResolvedAt: resolvedAt,
		ResolvedBy: item.ResolvedBy,
	}
	if len(messages) > 0 {
		response.Messages = make([]dto.DisputeMessageResponse, 0, len(messages))
		for _, message := range messages {
			response.Messages = append(response.Messages, toDisputeMessageResponse(message))
		}
	}
	return response
}

func toDisputeMessageResponse(item disputedomain.Message) dto.DisputeMessageResponse {
	return dto.DisputeMessageResponse{
		ID:         item.ID,
		DisputeID:  item.DisputeID,
		SenderID:   item.SenderID,
		SenderRole: string(item.SenderRole),
		Content:    item.Content,
		CreatedAt:  item.CreatedAt.Format(listingTimeLayout),
	}
}
