package handler

import (
	"encoding/json"
	"net/http"
	"strconv"
	"time"

	"github.com/vdals/subscription-service/internal/dto"
	"github.com/vdals/subscription-service/internal/model"

	"github.com/go-chi/chi/v5"
)

func writeJSON(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)

	if data == nil {
		return
	}

	_ = json.NewEncoder(w).Encode(data)
}

func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, dto.ErrorResponse{
		Error: message,
	})
}

func decodeJSON(r *http.Request, dst any) error {
	return json.NewDecoder(r.Body).Decode(dst)
}

func getIdParam(r *http.Request) string {
	return chi.URLParam(r, "id")
}

func getOptionalQueryInt(r *http.Request, key string) (*int, error) {
	value := r.URL.Query().Get(key)
	if value == "" {
		return nil, nil
	}

	number, err := strconv.Atoi(value)
	if err != nil {
		return nil, err
	}

	return &number, nil
}

func toSubscriptionResponse(subscription *model.Subscription) dto.SubscriptionResponse {
	return dto.SubscriptionResponse{
		ID:          subscription.ID,
		ServiceName: subscription.ServiceName,
		Price:       subscription.Price,
		UserID:      subscription.UserID,
		StartDate:   formatMonthYear(subscription.StartDate),
		EndDate:     formatOptionalMonthYear(subscription.EndDate),
		CreatedAt:   subscription.CreatedAt.Format(time.RFC3339),
		UpdatedAt:   subscription.UpdatedAt.Format(time.RFC3339),
	}
}

func formatMonthYear(date time.Time) string {
	return date.Format("01-2006")
}

func formatOptionalMonthYear(date *time.Time) *string {
	if date == nil {
		return nil
	}

	formatted := date.Format("01-2006")
	return &formatted
}

func getOptionalQueryString(r *http.Request, key string) *string {
	value := r.URL.Query().Get(key)
	if value == "" {
		return nil
	}

	return &value
}
