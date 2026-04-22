package service

import (
	"context"
	"errors"
	"log/slog"
	"strings"
	"time"

	"github.com/vdals/subscription-service/internal/dto"
	"github.com/vdals/subscription-service/internal/model"
	"github.com/vdals/subscription-service/internal/repository"
)

type SubscriptionService interface {
	Create(ctx context.Context, req dto.CreateSubscriptionRequest) (*model.Subscription, error)
	GetByID(ctx context.Context, id string) (*model.Subscription, error)
	Update(ctx context.Context, id string, req dto.UpdateSubscriptionRequest) (*model.Subscription, error)
	Delete(ctx context.Context, id string) error
	List(ctx context.Context, filter repository.SubscriptionFilter) ([]model.Subscription, error)
	CalculateTotal(ctx context.Context, query dto.GetTotalSubscriptionsCostQuery) (int, error)
}

type subscriptionService struct {
	repo   repository.SubscriptionRepository
	logger *slog.Logger
}

type ValidationError struct {
	message string
}

func (e *ValidationError) Error() string {
	return e.message
}

func newValidationError(message string) error {
	return &ValidationError{message: message}
}

var ErrSubscriptionNotFound = errors.New("подписка не найдена")

func NewSubscriptionService(repo repository.SubscriptionRepository, logger *slog.Logger) SubscriptionService {
	return &subscriptionService{
		repo:   repo,
		logger: logger,
	}
}

func (s *subscriptionService) Create(ctx context.Context, req dto.CreateSubscriptionRequest) (*model.Subscription, error) {
	serviceName := strings.TrimSpace(req.ServiceName)
	userID := strings.TrimSpace(req.UserID)

	if serviceName == "" {
		return nil, newValidationError("поле service_name обязательно")
	}
	if req.Price <= 0 {
		return nil, newValidationError("поле price должно быть больше 0")
	}
	if userID == "" {
		return nil, newValidationError("поле user_id обязательно")
	}

	startDate, err := parseMonthYear(req.StartDate)
	if err != nil {
		return nil, newValidationError("некорректный формат start_date, ожидается MM-YYYY")
	}

	var endDate *time.Time
	if req.EndDate != nil {
		trimmed := strings.TrimSpace(*req.EndDate)
		if trimmed != "" {
			parsed, err := parseMonthYear(trimmed)
			if err != nil {
				return nil, newValidationError("некорректный формат end_date, ожидается MM-YYYY")
			}
			if parsed.Before(startDate) {
				return nil, newValidationError("поле end_date не может быть раньше start_date")
			}
			endDate = &parsed
		}
	}

	sub := &model.Subscription{
		ServiceName: serviceName,
		Price:       req.Price,
		UserID:      userID,
		StartDate:   startDate,
		EndDate:     endDate,
	}

	if err := s.repo.Create(ctx, sub); err != nil {
		s.logger.Error("create subscription failed",
			slog.String("user_id", userID),
			slog.String("service_name", serviceName),
			slog.String("err", err.Error()),
		)
		return nil, err
	}

	s.logger.Info("subscription created",
		slog.String("id", sub.ID),
		slog.String("user_id", sub.UserID),
	)
	return sub, nil
}

func (s *subscriptionService) GetByID(ctx context.Context, id string) (*model.Subscription, error) {
	id = strings.TrimSpace(id)
	if id == "" {
		return nil, newValidationError("поле id обязательно")
	}

	sub, err := s.repo.GetByID(ctx, id)
	if err != nil {
		if errors.Is(err, repository.ErrSubscriptionNotFound) {
			return nil, ErrSubscriptionNotFound
		}
		s.logger.Error("get subscription failed",
			slog.String("id", id),
			slog.String("err", err.Error()),
		)
		return nil, err
	}
	return sub, nil
}

func (s *subscriptionService) Update(ctx context.Context, id string, req dto.UpdateSubscriptionRequest) (*model.Subscription, error) {
	id = strings.TrimSpace(id)
	if id == "" {
		return nil, newValidationError("поле id обязательно")
	}

	if req.ServiceName == nil && req.Price == nil && req.StartDate == nil && req.EndDate == nil {
		return nil, newValidationError("нужно передать хотя бы одно поле для обновления")
	}

	sub, err := s.repo.GetByID(ctx, id)
	if err != nil {
		if errors.Is(err, repository.ErrSubscriptionNotFound) {
			return nil, ErrSubscriptionNotFound
		}
		s.logger.Error("load subscription for update failed",
			slog.String("id", id),
			slog.String("err", err.Error()),
		)
		return nil, err
	}

	if req.ServiceName != nil {
		name := strings.TrimSpace(*req.ServiceName)
		if name == "" {
			return nil, newValidationError("поле service_name не может быть пустым")
		}
		sub.ServiceName = name
	}

	if req.Price != nil {
		if *req.Price <= 0 {
			return nil, newValidationError("поле price должно быть больше 0")
		}
		sub.Price = *req.Price
	}

	if req.StartDate != nil {
		d, err := parseMonthYear(*req.StartDate)
		if err != nil {
			return nil, newValidationError("некорректный формат start_date, ожидается MM-YYYY")
		}
		sub.StartDate = d
	}

	if req.EndDate != nil {
		trimmed := strings.TrimSpace(*req.EndDate)
		if trimmed == "" {
			sub.EndDate = nil
		} else {
			d, err := parseMonthYear(trimmed)
			if err != nil {
				return nil, newValidationError("некорректный формат end_date, ожидается MM-YYYY")
			}
			sub.EndDate = &d
		}
	}

	if sub.EndDate != nil && sub.EndDate.Before(sub.StartDate) {
		return nil, newValidationError("поле end_date не может быть раньше start_date")
	}

	if err := s.repo.Update(ctx, sub); err != nil {
		if errors.Is(err, repository.ErrSubscriptionNotFound) {
			return nil, ErrSubscriptionNotFound
		}
		s.logger.Error("update subscription failed",
			slog.String("id", id),
			slog.String("err", err.Error()),
		)
		return nil, err
	}

	s.logger.Info("subscription updated", slog.String("id", sub.ID))
	return sub, nil
}

func (s *subscriptionService) Delete(ctx context.Context, id string) error {
	id = strings.TrimSpace(id)
	if id == "" {
		return newValidationError("поле id обязательно")
	}

	if err := s.repo.Delete(ctx, id); err != nil {
		if errors.Is(err, repository.ErrSubscriptionNotFound) {
			return ErrSubscriptionNotFound
		}
		s.logger.Error("delete subscription failed",
			slog.String("id", id),
			slog.String("err", err.Error()),
		)
		return err
	}

	s.logger.Info("subscription deleted", slog.String("id", id))
	return nil
}

func (s *subscriptionService) List(ctx context.Context, filter repository.SubscriptionFilter) ([]model.Subscription, error) {
	if filter.Limit != nil && *filter.Limit <= 0 {
		return nil, newValidationError("параметр limit должен быть больше 0")
	}
	if filter.Offset != nil && *filter.Offset < 0 {
		return nil, newValidationError("параметр offset должен быть больше или равен 0")
	}

	subs, err := s.repo.List(ctx, filter)
	if err != nil {
		s.logger.Error("list subscriptions failed", slog.String("err", err.Error()))
		return nil, err
	}
	return subs, nil
}

func (s *subscriptionService) CalculateTotal(ctx context.Context, query dto.GetTotalSubscriptionsCostQuery) (int, error) {
	from := strings.TrimSpace(query.From)
	to := strings.TrimSpace(query.To)

	if from == "" {
		return 0, newValidationError("параметр from обязателен")
	}
	if to == "" {
		return 0, newValidationError("параметр to обязателен")
	}

	fromDate, err := parseMonthYear(from)
	if err != nil {
		return 0, newValidationError("некорректный формат from, ожидается MM-YYYY")
	}
	toDate, err := parseMonthYear(to)
	if err != nil {
		return 0, newValidationError("некорректный формат to, ожидается MM-YYYY")
	}
	if toDate.Before(fromDate) {
		return 0, newValidationError("параметр to не может быть раньше from")
	}

	filter := repository.TotalFilter{
		UserID:      query.UserID,
		ServiceName: query.ServiceName,
		From:        fromDate,
		To:          toDate,
	}

	total, err := s.repo.CalculateTotal(ctx, filter)
	if err != nil {
		s.logger.Error("calculate total failed", slog.String("err", err.Error()))
		return 0, err
	}

	s.logger.Info("total calculated",
		slog.String("from", from),
		slog.String("to", to),
		slog.Int("total", total),
	)
	return total, nil
}

func parseMonthYear(value string) (time.Time, error) {
	return time.Parse("01-2006", strings.TrimSpace(value))
}
