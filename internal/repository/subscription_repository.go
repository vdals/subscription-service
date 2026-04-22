package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"time"

	"github.com/vdals/subscription-service/internal/model"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

const pgInvalidTextRepresentation = "22P02"

func isInvalidUUID(err error) bool {
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) {
		return pgErr.Code == pgInvalidTextRepresentation
	}
	return false
}

type SubscriptionFilter struct {
	UserID      *string
	ServiceName *string
	Limit       *int
	Offset      *int
}

type TotalFilter struct {
	UserID      *string
	ServiceName *string
	From        time.Time
	To          time.Time
}

type SubscriptionRepository interface {
	Create(ctx context.Context, subscription *model.Subscription) error
	GetByID(ctx context.Context, id string) (*model.Subscription, error)
	Update(ctx context.Context, subscription *model.Subscription) error
	Delete(ctx context.Context, id string) error
	List(ctx context.Context, filter SubscriptionFilter) ([]model.Subscription, error)
	CalculateTotal(ctx context.Context, filter TotalFilter) (int, error)
}

type subscriptionRepository struct {
	pool   *pgxpool.Pool
	logger *slog.Logger
}

var ErrSubscriptionNotFound = errors.New("подписка не найдена")

func NewSubscriptionRepository(pool *pgxpool.Pool, logger *slog.Logger) SubscriptionRepository {
	return &subscriptionRepository{
		pool:   pool,
		logger: logger,
	}
}

func (r *subscriptionRepository) Create(ctx context.Context, subscription *model.Subscription) error {
	query := `
		INSERT INTO subscriptions (
			service_name,
			price,
			user_id,
			start_date,
			end_date
		)
		VALUES ($1, $2, $3, $4, $5)
		RETURNING id, created_at, updated_at
	`

	err := r.pool.QueryRow(
		ctx,
		query,
		subscription.ServiceName,
		subscription.Price,
		subscription.UserID,
		subscription.StartDate,
		subscription.EndDate,
	).Scan(
		&subscription.ID,
		&subscription.CreatedAt,
		&subscription.UpdatedAt,
	)
	if err != nil {
		r.logger.Error("insert subscription failed",
			slog.String("user_id", subscription.UserID),
			slog.String("service_name", subscription.ServiceName),
			slog.String("err", err.Error()),
		)
		return err
	}

	return nil
}

func (r *subscriptionRepository) GetByID(ctx context.Context, id string) (*model.Subscription, error) {
	query := `
		SELECT
			id,
			service_name,
			price,
			user_id,
			start_date,
			end_date,
			created_at,
			updated_at
		FROM subscriptions
		WHERE id = $1
	`

	var subscription model.Subscription
	var endDate sql.NullTime
	err := r.pool.QueryRow(ctx, query, id).Scan(
		&subscription.ID,
		&subscription.ServiceName,
		&subscription.Price,
		&subscription.UserID,
		&subscription.StartDate,
		&endDate,
		&subscription.CreatedAt,
		&subscription.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) || isInvalidUUID(err) {
			return nil, ErrSubscriptionNotFound
		}

		r.logger.Error("select subscription by id failed",
			slog.String("id", id),
			slog.String("err", err.Error()),
		)
		return nil, err
	}
	if endDate.Valid {
		subscription.EndDate = &endDate.Time
	}
	return &subscription, nil
}

func (r *subscriptionRepository) Update(ctx context.Context, subscription *model.Subscription) error {
	query := `
		UPDATE subscriptions
		SET
			service_name = $1,
			price = $2,
			start_date = $3,
			end_date = $4,
			updated_at = NOW()
		WHERE id = $5
		RETURNING updated_at
	`

	err := r.pool.QueryRow(
		ctx,
		query,
		subscription.ServiceName,
		subscription.Price,
		subscription.StartDate,
		subscription.EndDate,
		subscription.ID,
	).Scan(&subscription.UpdatedAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) || isInvalidUUID(err) {
			return ErrSubscriptionNotFound
		}

		r.logger.Error("update subscription failed",
			slog.String("id", subscription.ID),
			slog.String("err", err.Error()),
		)
		return err
	}

	return nil
}

func (r *subscriptionRepository) Delete(ctx context.Context, id string) error {
	query := `
		DELETE FROM subscriptions
		WHERE id = $1
	`

	result, err := r.pool.Exec(ctx, query, id)
	if err != nil {
		if isInvalidUUID(err) {
			return ErrSubscriptionNotFound
		}
		r.logger.Error("delete subscription failed",
			slog.String("id", id),
			slog.String("err", err.Error()),
		)
		return err
	}

	if result.RowsAffected() == 0 {
		return ErrSubscriptionNotFound
	}
	return nil
}

func (r *subscriptionRepository) List(ctx context.Context, filter SubscriptionFilter) ([]model.Subscription, error) {
	baseQuery := `
		SELECT
			id,
			service_name,
			price,
			user_id,
			start_date,
			end_date,
			created_at,
			updated_at
		FROM subscriptions
	`

	var conditions []string
	var args []any

	if filter.UserID != nil {
		args = append(args, *filter.UserID)
		conditions = append(conditions, fmt.Sprintf("user_id = $%d", len(args)))
	}

	if filter.ServiceName != nil {
		args = append(args, *filter.ServiceName)
		conditions = append(conditions, fmt.Sprintf("service_name = $%d", len(args)))
	}

	query := baseQuery

	if len(conditions) > 0 {
		query += " WHERE " + strings.Join(conditions, " AND ")
	}

	query += " ORDER BY created_at DESC"

	if filter.Limit != nil {
		args = append(args, *filter.Limit)
		query += fmt.Sprintf(" LIMIT $%d", len(args))
	}

	if filter.Offset != nil {
		args = append(args, *filter.Offset)
		query += fmt.Sprintf(" OFFSET $%d", len(args))
	}

	rows, err := r.pool.Query(ctx, query, args...)
	if err != nil {
		r.logger.Error("list subscriptions failed", slog.String("err", err.Error()))
		return nil, err
	}
	defer rows.Close()

	subscriptions := make([]model.Subscription, 0)

	for rows.Next() {
		var subscription model.Subscription
		var endDate sql.NullTime

		err := rows.Scan(
			&subscription.ID,
			&subscription.ServiceName,
			&subscription.Price,
			&subscription.UserID,
			&subscription.StartDate,
			&endDate,
			&subscription.CreatedAt,
			&subscription.UpdatedAt,
		)
		if err != nil {
			r.logger.Error("scan subscription row failed", slog.String("err", err.Error()))
			return nil, err
		}

		if endDate.Valid {
			subscription.EndDate = &endDate.Time
		}

		subscriptions = append(subscriptions, subscription)
	}

	if err := rows.Err(); err != nil {
		r.logger.Error("iterate subscription rows failed", slog.String("err", err.Error()))
		return nil, err
	}

	return subscriptions, nil
}

func (r *subscriptionRepository) CalculateTotal(ctx context.Context, filter TotalFilter) (int, error) {
	query := `
        SELECT COALESCE(SUM(s.price), 0)
        FROM subscriptions s
        CROSS JOIN LATERAL generate_series(
            GREATEST(s.start_date, $1::date),
            LEAST(COALESCE(s.end_date, $2::date), $2::date),
            INTERVAL '1 month'
        ) AS active_month
        WHERE s.start_date <= $2::date
          AND (s.end_date IS NULL OR s.end_date >= $1::date)
    `

	args := []any{filter.From, filter.To}

	if filter.UserID != nil {
		args = append(args, *filter.UserID)
		query += fmt.Sprintf(" AND s.user_id = $%d", len(args))
	}

	if filter.ServiceName != nil {
		args = append(args, *filter.ServiceName)
		query += fmt.Sprintf(" AND s.service_name = $%d", len(args))
	}

	var total int

	err := r.pool.QueryRow(ctx, query, args...).Scan(&total)
	if err != nil {
		r.logger.Error("calculate total failed", slog.String("err", err.Error()))
		return 0, err
	}

	return total, nil
}
