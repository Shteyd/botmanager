package repositories

import (
	"context"
	"errors"
	"fmt"
	"log/slog"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Shteyd/botmanager/internal/app"
	"github.com/Shteyd/botmanager/internal/domain"
	"github.com/Shteyd/botmanager/internal/infra/repositories/querier"
)

var _ app.ReminderRepository = (*ReminderRepository)(nil)

type ReminderRepository struct {
	log     *slog.Logger
	db      *pgxpool.Pool
	querier *querier.Queries
}

func NewReminderRepository(log *slog.Logger, db *pgxpool.Pool) *ReminderRepository {
	return &ReminderRepository{
		log:     log,
		db:      db,
		querier: querier.New(db),
	}
}

type txContextKey struct{}

type txContent struct {
	tx      pgx.Tx
	isClose bool
}

func (r *ReminderRepository) TX(ctx context.Context) (context.Context, func(), error) {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return nil, nil, fmt.Errorf("r.db.Begin: %w", err)
	}

	content := &txContent{
		tx:      tx,
		isClose: false,
	}

	txCtx := context.WithValue(ctx, txContextKey{}, content)

	return txCtx, func() {
		if content.isClose {
			return
		}

		txErr := tx.Rollback(ctx)
		if txErr != nil {
			r.log.Error("failed to rollback tx", "err", txErr)
		}
	}, nil
}

func (r *ReminderRepository) Commit(ctx context.Context) error {
	tx, ok := ctx.Value(txContextKey{}).(*txContent)
	if !ok {
		return nil
	}

	if tx.isClose {
		return nil
	}

	err := tx.tx.Commit(ctx)
	if err != nil {
		return fmt.Errorf("tx.Commit: %w", err)
	}

	tx.isClose = true
	return nil
}

func (r *ReminderRepository) queries(ctx context.Context) querier.Querier {
	tx, ok := ctx.Value(txContextKey{}).(*txContent)
	if ok && !tx.isClose {
		return r.querier.WithTx(tx.tx)
	}

	return r.querier
}

func (r *ReminderRepository) SaveReminder(ctx context.Context, reminder *domain.Reminder) error {
	err := r.queries(ctx).SaveReminder(ctx, querier.SaveReminderParams{
		ReminderID:   reminder.ReminderID(),
		UserID:       reminder.UserID(),
		Name:         reminder.Name(),
		Description:  reminder.Description(),
		TimeInterval: reminder.TimeInterval(),
		Message:      reminder.Message(),
		CreatedAt:    reminder.CreatedAt(),
		UpdatedAt:    reminder.UpdatedAt(),
	})
	if err != nil {
		return fmt.Errorf("r.queries.SaveReminder: %w", err)
	}

	return nil
}

func (r *ReminderRepository) DeleteReminder(ctx context.Context, reminderID uuid.UUID) error {
	err := r.queries(ctx).DeleteReminder(ctx, reminderID)
	if err != nil {
		return fmt.Errorf("r.queries.DeleteReminder: %w", err)
	}

	return nil
}

func (r *ReminderRepository) RemindersByUserID(ctx context.Context, userID int64) ([]*domain.Reminder, error) {
	reminders, err := r.queries(ctx).RemindersByUserId(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("r.queries.RemindersByUserId: %w", err)
	}

	return remindersToDomain(reminders), nil
}

func (r *ReminderRepository) Reminder(ctx context.Context, reminderID uuid.UUID) (*domain.Reminder, error) {
	reminder, err := r.queries(ctx).ReminderById(ctx, reminderID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, domain.ErrReminderNotFound
		}

		return nil, fmt.Errorf("r.queries.ReminderById: %w", err)
	}

	return reminderToDomain(reminder), nil
}

func (r *ReminderRepository) RemindersCount(ctx context.Context) (int64, error) {
	count, err := r.queries(ctx).RemindersCount(ctx)
	if err != nil {
		return 0, fmt.Errorf("r.queries.RemindersCount: %w", err)
	}

	return count, nil
}

func (r *ReminderRepository) RemindersPagination(ctx context.Context, limit, offset int32) ([]*domain.Reminder, error) {
	reminders, err := r.queries(ctx).RemindersPagination(ctx, querier.RemindersPaginationParams{
		Limit:  limit,
		Offset: offset,
	})
	if err != nil {
		return nil, fmt.Errorf("r.queries.RemindersPagination: %w", err)
	}

	return remindersToDomain(reminders), nil
}
