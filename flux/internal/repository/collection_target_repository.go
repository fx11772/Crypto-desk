package repository

import (
	"context"
	"errors"
	"fmt"

	"flux/internal/domain"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

type collectionTargetScanner interface {
	Scan(dest ...any) error
}

type CollectionTargetRepository struct {
	pool *pgxpool.Pool
}

func NewCollectionTargetRepository(
	pool *pgxpool.Pool,
) *CollectionTargetRepository {
	return &CollectionTargetRepository{
		pool: pool,
	}
}

func (r *CollectionTargetRepository) GetEnabled(
	ctx context.Context,
) ([]domain.CollectionTarget, error) {
	const query = `
		SELECT
			collection_target_id,
			exchange,
			symbol,
			timeframe,
			enabled,
			created_at,
			updated_at
		FROM collection_targets
		WHERE enabled = TRUE
	`

	return r.queryTargets(ctx, query)
}

func (r *CollectionTargetRepository) GetAll(
	ctx context.Context,
) ([]domain.CollectionTarget, error) {
	const query = `
		SELECT
			collection_target_id,
			exchange,
			symbol,
			timeframe,
			enabled,
			created_at,
			updated_at
		FROM collection_targets
	`

	return r.queryTargets(ctx, query)
}

func (r *CollectionTargetRepository) GetByID(
	ctx context.Context,
	id int64,
) (*domain.CollectionTarget, error) {
	const query = `
		SELECT
			collection_target_id,
			exchange,
			symbol,
			timeframe,
			enabled,
			created_at,
			updated_at
		FROM collection_targets
		WHERE collection_target_id = $1
	`

	row := r.pool.QueryRow(ctx, query, id)

	target, err := scanCollectionTarget(row)

	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}

	if err != nil {
		return nil, translatePersistenceError(
			fmt.Errorf(
				"failed to retrieve collection target %d: %w",
				id,
				err,
			),
		)
	}

	return &target, nil
}

func (r *CollectionTargetRepository) Save(
	ctx context.Context,
	target domain.CollectionTarget,
) (domain.CollectionTarget, error) {
	if target.ID == 0 {
		return r.insertTarget(ctx, target)
	}

	return r.updateTarget(ctx, target)
}

func (r *CollectionTargetRepository) SetEnabled(
	ctx context.Context,
	id int64,
	enabled bool,
) error {
	const query = `
		UPDATE collection_targets
		SET
			enabled = $1,
			updated_at = NOW()
		WHERE collection_target_id = $2
	`

	tag, err := r.pool.Exec(
		ctx,
		query,
		enabled,
		id,
	)

	if err != nil {
		return translatePersistenceError(
			fmt.Errorf(
				"failed to set enabled status for collection target %d: %w",
				id,
				err,
			),
		)
	}

	if tag.RowsAffected() == 0 {
		return translatePersistenceError(
			fmt.Errorf(
				"collection target %d not found: %w",
				id,
				pgx.ErrNoRows,
			),
		)
	}

	return nil
}

func scanCollectionTarget(
	scanner collectionTargetScanner,
) (domain.CollectionTarget, error) {
	var target domain.CollectionTarget

	err := scanner.Scan(
		&target.ID,
		&target.Exchange,
		&target.Symbol,
		&target.Timeframe,
		&target.Enabled,
		&target.CreatedAt,
		&target.UpdatedAt,
	)

	if err != nil {
		return domain.CollectionTarget{}, err
	}

	target.CreatedAt = target.CreatedAt.UTC()
	target.UpdatedAt = target.UpdatedAt.UTC()

	return target, nil
}

func (r *CollectionTargetRepository) queryTargets(
	ctx context.Context,
	query string,
) ([]domain.CollectionTarget, error) {
	rows, err := r.pool.Query(ctx, query)

	if err != nil {
		return nil, translatePersistenceError(
			fmt.Errorf("failed to retrieve collection targets: %w", err),
		)
	}

	defer rows.Close()

	targets := make([]domain.CollectionTarget, 0)

	for rows.Next() {
		target, err := scanCollectionTarget(rows)

		if err != nil {
			return nil, translatePersistenceError(
				fmt.Errorf("failed to scan collection target: %w", err),
			)
		}

		targets = append(targets, target)
	}

	if err := rows.Err(); err != nil {
		return nil, translatePersistenceError(
			fmt.Errorf("failed to iterate collection targets: %w", err),
		)
	}

	return targets, nil
}

func (r *CollectionTargetRepository) insertTarget(
	ctx context.Context,
	target domain.CollectionTarget,
) (domain.CollectionTarget, error) {
	const query = `
		INSERT INTO collection_targets (
			exchange,
			symbol,
			timeframe,
			enabled
		)
		VALUES ($1, $2, $3, $4)
		RETURNING
			collection_target_id,
			exchange,
			symbol,
			timeframe,
			enabled,
			created_at,
			updated_at
	`

	row := r.pool.QueryRow(
		ctx,
		query,
		target.Exchange,
		target.Symbol,
		target.Timeframe,
		target.Enabled,
	)

	persistedTarget, err := scanCollectionTarget(row)

	if err != nil {
		return domain.CollectionTarget{},
			translateCollectionTargetError(
				fmt.Errorf(
					"failed to insert collection target: %w",
					err,
				),
				target,
			)
	}

	return persistedTarget, nil
}

func (r *CollectionTargetRepository) updateTarget(
	ctx context.Context,
	target domain.CollectionTarget,
) (domain.CollectionTarget, error) {
	const query = `
		UPDATE collection_targets
		SET
			exchange = $1,
			symbol = $2,
			timeframe = $3,
			enabled = $4,
			updated_at = NOW()
		WHERE collection_target_id = $5
		RETURNING
			collection_target_id,
			exchange,
			symbol,
			timeframe,
			enabled,
			created_at,
			updated_at
	`

	row := r.pool.QueryRow(
		ctx,
		query,
		target.Exchange,
		target.Symbol,
		target.Timeframe,
		target.Enabled,
		target.ID,
	)

	persistedTarget, err := scanCollectionTarget(row)

	if err != nil {
		return domain.CollectionTarget{},
			translateCollectionTargetError(
				fmt.Errorf(
					"failed to update collection target %d: %w",
					target.ID,
					err,
				),
				target,
			)
	}

	return persistedTarget, nil
}

func translateCollectionTargetError(
	err error,
	target domain.CollectionTarget,
) error {
	if err == nil {
		return nil
	}

	translatedErr := translatePersistenceError(err)

	var pgErr *pgconn.PgError

	if errors.As(err, &pgErr) &&
		pgErr.Code == "23505" &&
		pgErr.ConstraintName == "collection_targets_unique" {
		return &domain.DuplicateCollectionTargetError{
			Exchange:  target.Exchange,
			Symbol:    target.Symbol,
			Timeframe: target.Timeframe,
			Err:       translatedErr,
		}
	}

	return translatedErr
}
