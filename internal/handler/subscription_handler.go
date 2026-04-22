package handler

import (
	"errors"
	"net/http"

	"github.com/vdals/subscription-service/internal/dto"
	"github.com/vdals/subscription-service/internal/repository"
	"github.com/vdals/subscription-service/internal/service"
)

type SubscriptionHandler struct {
	service service.SubscriptionService
}

func NewSubscriptionHandler(service service.SubscriptionService) *SubscriptionHandler {
	return &SubscriptionHandler{
		service: service,
	}
}

func writeServiceError(w http.ResponseWriter, err error) {
	if errors.Is(err, service.ErrSubscriptionNotFound) {
		writeError(w, http.StatusNotFound, err.Error())
		return
	}

	var validationErr *service.ValidationError
	if errors.As(err, &validationErr) {
		writeError(w, http.StatusBadRequest, validationErr.Error())
		return
	}

	writeError(w, http.StatusInternalServerError, "внутренняя ошибка сервера")
}

func (h *SubscriptionHandler) CreateSubscription(w http.ResponseWriter, r *http.Request) {
	var req dto.CreateSubscriptionRequest

	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "некорректное тело запроса")
		return
	}

	subscription, err := h.service.Create(r.Context(), req)
	if err != nil {
		writeServiceError(w, err)
		return
	}

	response := toSubscriptionResponse(subscription)
	writeJSON(w, http.StatusCreated, response)
}

func (h *SubscriptionHandler) GetSubscriptionByID(w http.ResponseWriter, r *http.Request) {
	id := getIdParam(r)
	if id == "" {
		writeError(w, http.StatusBadRequest, "поле id обязательно")
		return
	}

	subscription, err := h.service.GetByID(r.Context(), id)
	if err != nil {
		writeServiceError(w, err)
		return
	}

	response := toSubscriptionResponse(subscription)
	writeJSON(w, http.StatusOK, response)
}

func (h *SubscriptionHandler) UpdateSubscription(w http.ResponseWriter, r *http.Request) {
	id := getIdParam(r)
	if id == "" {
		writeError(w, http.StatusBadRequest, "поле id обязательно")
		return
	}

	var req dto.UpdateSubscriptionRequest
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "некорректное тело запроса")
		return
	}

	subscription, err := h.service.Update(r.Context(), id, req)
	if err != nil {
		writeServiceError(w, err)
		return
	}

	response := toSubscriptionResponse(subscription)
	writeJSON(w, http.StatusOK, response)
}

func (h *SubscriptionHandler) DeleteSubscription(w http.ResponseWriter, r *http.Request) {
	id := getIdParam(r)
	if id == "" {
		writeError(w, http.StatusBadRequest, "поле id обязательно")
		return
	}

	err := h.service.Delete(r.Context(), id)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *SubscriptionHandler) ListSubscriptions(w http.ResponseWriter, r *http.Request) {
	limit, err := getOptionalQueryInt(r, "limit")
	if err != nil {
		writeError(w, http.StatusBadRequest, "некорректное значение limit")
		return
	}

	offset, err := getOptionalQueryInt(r, "offset")
	if err != nil {
		writeError(w, http.StatusBadRequest, "некорректное значение offset")
		return
	}

	filter := repository.SubscriptionFilter{
		UserID:      getOptionalQueryString(r, "user_id"),
		ServiceName: getOptionalQueryString(r, "service_name"),
		Limit:       limit,
		Offset:      offset,
	}

	subscriptions, err := h.service.List(r.Context(), filter)
	if err != nil {
		writeServiceError(w, err)
		return
	}

	response := dto.ListSubscriptionsResponse{
		Subscriptions: make([]dto.SubscriptionResponse, 0, len(subscriptions)),
	}

	for _, subscription := range subscriptions {
		sub := subscription
		response.Subscriptions = append(response.Subscriptions, toSubscriptionResponse(&sub))
	}
	writeJSON(w, http.StatusOK, response)
}

func (h *SubscriptionHandler) CalculateTotalSubscriptionsCost(w http.ResponseWriter, r *http.Request) {
	from := r.URL.Query().Get("from")
	to := r.URL.Query().Get("to")

	if from == "" {
		writeError(w, http.StatusBadRequest, "параметр from обязателен")
		return
	}
	if to == "" {
		writeError(w, http.StatusBadRequest, "параметр to обязателен")
		return
	}

	filter := dto.GetTotalSubscriptionsCostQuery{
		From:        from,
		To:          to,
		UserID:      getOptionalQueryString(r, "user_id"),
		ServiceName: getOptionalQueryString(r, "service_name"),
	}

	total, err := h.service.CalculateTotal(r.Context(), filter)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, dto.GetTotalSubscriptionsCostResponse{
		Total: total,
	})
}
