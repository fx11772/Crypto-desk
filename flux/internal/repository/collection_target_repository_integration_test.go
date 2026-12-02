//go:build integration

package repository

import (
	"context"
	"errors"
	"testing"
	"time"

	"flux/internal/domain"

	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/shopspring/decimal"
)

func clearCollectionTargets(t *testing.T, pool *pgxpool.Pool) {
	t.Helper()

	_, err := pool.Exec(
		context.Background(),
		"TRUNCATE TABLE collection_targets RESTART IDENTITY",
	)

	if err != nil {
		t.Fatalf("failed to clear collection targets: %v", err)
	}
}

func insertCollectionTarget(
	t *testing.T,
	pool *pgxpool.Pool,
	exchange string,
	symbol string,
	timeframe string,
	enabled bool,
) int64 {
	t.Helper()

	const query = `
		INSERT INTO collection_targets (
			exchange,
			symbol,
			timeframe,
			enabled
		)
		VALUES ($1, $2, $3, $4)
		RETURNING collection_target_id
	`

	var id int64

	err := pool.QueryRow(
		context.Background(),
		query,
		exchange,
		symbol,
		timeframe,
		enabled,
	).Scan(&id)

	if err != nil {
		t.Fatalf("failed to insert collection target: %v", err)
	}

	return id
}

func TestCollectionTargetRepository_GetEnabled_EmptyTable(
	t *testing.T,
) {
	// Arrange
	ctx := context.Background()
	pool := setupTestPool(t)
	repo := NewCollectionTargetRepository(pool)

	clearCollectionTargets(t, pool)

	t.Cleanup(func() {
		clearCollectionTargets(t, pool)
	})

	// Act
	targets, err := repo.GetEnabled(ctx)

	// Assert
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if targets == nil {
		t.Fatal("expected an empty slice, got nil")
	}

	if len(targets) != 0 {
		t.Errorf("expected 0 targets, got %d", len(targets))
	}
}

func TestCollectionTargetRepository_GetEnabled_AllDisabled(
	t *testing.T,
) {
	// Arrange
	ctx := context.Background()
	pool := setupTestPool(t)
	repo := NewCollectionTargetRepository(pool)

	clearCollectionTargets(t, pool)

	t.Cleanup(func() {
		clearCollectionTargets(t, pool)
	})

	insertCollectionTarget(
		t, pool, "kraken", "BTC/USD", "15m", false,
	)

	insertCollectionTarget(
		t, pool, "kraken", "ETH/USD", "1h", false,
	)

	// Act
	targets, err := repo.GetEnabled(ctx)

	// Assert
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if targets == nil {
		t.Fatal("expected an empty slice, got nil")
	}

	if len(targets) != 0 {
		t.Errorf("expected 0 targets, got %d", len(targets))
	}
}

func TestCollectionTargetRepository_GetEnabled_MixedTargets(
	t *testing.T,
) {
	// Arrange
	ctx := context.Background()
	pool := setupTestPool(t)
	repo := NewCollectionTargetRepository(pool)

	clearCollectionTargets(t, pool)

	t.Cleanup(func() {
		clearCollectionTargets(t, pool)
	})

	firstID := insertCollectionTarget(
		t, pool, "kraken", "BTC/USD", "15m", true,
	)

	disabledID := insertCollectionTarget(
		t, pool, "kraken", "ETH/USD", "15m", false,
	)

	secondID := insertCollectionTarget(
		t, pool, "kraken", "SOL/USD", "1h", true,
	)

	// Act
	targets, err := repo.GetEnabled(ctx)

	// Assert
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(targets) != 2 {
		t.Fatalf("expected 2 targets, got %d", len(targets))
	}

	targetsByID := make(map[int64]domain.CollectionTarget)

	for _, target := range targets {
		targetsByID[target.ID] = target

		if !target.Enabled {
			t.Errorf("target %d should be enabled", target.ID)
		}
	}

	if _, exists := targetsByID[disabledID]; exists {
		t.Error("disabled target should not be returned")
	}

	first, exists := targetsByID[firstID]

	if !exists {
		t.Fatal("first enabled target was not returned")
	}

	if first.Exchange != "kraken" ||
		first.Symbol != "BTC/USD" ||
		first.Timeframe != "15m" {
		t.Errorf("unexpected first target: %+v", first)
	}

	second, exists := targetsByID[secondID]

	if !exists {
		t.Fatal("second enabled target was not returned")
	}

	if second.Exchange != "kraken" ||
		second.Symbol != "SOL/USD" ||
		second.Timeframe != "1h" {
		t.Errorf("unexpected second target: %+v", second)
	}

	for _, target := range targets {
		if target.CreatedAt.IsZero() {
			t.Errorf("target %d has an empty created_at", target.ID)
		}

		if target.UpdatedAt.IsZero() {
			t.Errorf("target %d has an empty updated_at", target.ID)
		}

		if target.CreatedAt.Location() != time.UTC {
			t.Errorf("target %d created_at is not UTC", target.ID)
		}

		if target.UpdatedAt.Location() != time.UTC {
			t.Errorf("target %d updated_at is not UTC", target.ID)
		}
	}
}

func TestCollectionTargetRepository_GetEnabled_DatabaseError(
	t *testing.T,
) {
	// Arrange
	ctx := context.Background()
	pool := setupTestPool(t)
	repo := NewCollectionTargetRepository(pool)

	pool.Close()

	// Act
	targets, err := repo.GetEnabled(ctx)

	// Assert
	if err == nil {
		t.Fatal("expected a persistence error")
	}

	var permanentError *domain.PersistencePermanentError

	if !errors.As(err, &permanentError) {
		t.Fatalf(
			"expected PersistencePermanentError, got %T",
			err,
		)
	}

	if targets != nil {
		t.Error("expected nil targets on error")
	}
}

func TestCollectionTargetRepository_GetEnabled_DeadlineExceeded(
	t *testing.T,
) {
	// Arrange
	pool := setupTestPool(t)
	repo := NewCollectionTargetRepository(pool)

	ctx, cancel := context.WithDeadline(
		context.Background(),
		time.Now().Add(-time.Second),
	)
	defer cancel()

	// Act
	targets, err := repo.GetEnabled(ctx)

	// Assert
	if err == nil {
		t.Fatal("expected a persistence error")
	}

	var temporaryError *domain.PersistenceTemporaryError

	if !errors.As(err, &temporaryError) {
		t.Fatalf(
			"expected PersistenceTemporaryError, got %T",
			err,
		)
	}

	if !errors.Is(err, context.DeadlineExceeded) {
		t.Error("original deadline error was not preserved")
	}

	if targets != nil {
		t.Error("expected nil targets on error")
	}
}

func TestCollectionTargetRepository_GetAll_EmptyTable(
	t *testing.T,
) {
	// Arrange
	ctx := context.Background()
	pool := setupTestPool(t)
	repo := NewCollectionTargetRepository(pool)

	clearCollectionTargets(t, pool)

	t.Cleanup(func() {
		clearCollectionTargets(t, pool)
	})

	// Act
	targets, err := repo.GetAll(ctx)

	// Assert
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if targets == nil {
		t.Fatal("expected an empty slice, got nil")
	}

	if len(targets) != 0 {
		t.Errorf("expected 0 targets, got %d", len(targets))
	}
}

func TestCollectionTargetRepository_GetAll_AllDisabled(
	t *testing.T,
) {
	// Arrange
	ctx := context.Background()
	pool := setupTestPool(t)
	repo := NewCollectionTargetRepository(pool)

	clearCollectionTargets(t, pool)

	t.Cleanup(func() {
		clearCollectionTargets(t, pool)
	})

	insertCollectionTarget(
		t, pool, "kraken", "BTC/USD", "15m", false,
	)

	insertCollectionTarget(
		t, pool, "kraken", "ETH/USD", "1h", false,
	)

	// Act
	targets, err := repo.GetAll(ctx)

	// Assert
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(targets) != 2 {
		t.Fatalf("expected 2 targets, got %d", len(targets))
	}

	for _, target := range targets {
		if target.Enabled {
			t.Errorf("target %d should be disabled", target.ID)
		}
	}
}

func TestCollectionTargetRepository_GetAll_MixedTargets(
	t *testing.T,
) {
	// Arrange
	ctx := context.Background()
	pool := setupTestPool(t)
	repo := NewCollectionTargetRepository(pool)

	clearCollectionTargets(t, pool)

	t.Cleanup(func() {
		clearCollectionTargets(t, pool)
	})

	firstID := insertCollectionTarget(
		t, pool, "kraken", "BTC/USD", "15m", true,
	)

	secondID := insertCollectionTarget(
		t, pool, "kraken", "ETH/USD", "1h", false,
	)

	thirdID := insertCollectionTarget(
		t, pool, "kraken", "SOL/USD", "15m", true,
	)

	// Act
	targets, err := repo.GetAll(ctx)

	// Assert
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(targets) != 3 {
		t.Fatalf("expected 3 targets, got %d", len(targets))
	}

	expected := map[int64]domain.CollectionTarget{
		firstID: {
			ID:        firstID,
			Exchange:  "kraken",
			Symbol:    "BTC/USD",
			Timeframe: "15m",
			Enabled:   true,
		},
		secondID: {
			ID:        secondID,
			Exchange:  "kraken",
			Symbol:    "ETH/USD",
			Timeframe: "1h",
			Enabled:   false,
		},
		thirdID: {
			ID:        thirdID,
			Exchange:  "kraken",
			Symbol:    "SOL/USD",
			Timeframe: "15m",
			Enabled:   true,
		},
	}

	for _, target := range targets {
		expectedTarget, exists := expected[target.ID]

		if !exists {
			t.Errorf("unexpected or duplicate target %d", target.ID)
			continue
		}

		if target.Exchange != expectedTarget.Exchange ||
			target.Symbol != expectedTarget.Symbol ||
			target.Timeframe != expectedTarget.Timeframe ||
			target.Enabled != expectedTarget.Enabled {
			t.Errorf("unexpected target values: %+v", target)
		}

		if target.CreatedAt.IsZero() ||
			target.UpdatedAt.IsZero() {
			t.Errorf("target %d has empty timestamps", target.ID)
		}

		if target.CreatedAt.Location() != time.UTC ||
			target.UpdatedAt.Location() != time.UTC {
			t.Errorf("target %d timestamps are not UTC", target.ID)
		}

		delete(expected, target.ID)
	}

	if len(expected) != 0 {
		t.Errorf("%d expected targets were not returned", len(expected))
	}
}

func TestCollectionTargetRepository_GetByID_EnabledTarget(
	t *testing.T,
) {
	// Arrange
	ctx := context.Background()
	pool := setupTestPool(t)
	repo := NewCollectionTargetRepository(pool)

	clearCollectionTargets(t, pool)

	t.Cleanup(func() {
		clearCollectionTargets(t, pool)
	})

	id := insertCollectionTarget(
		t, pool, "kraken", "BTC/USD", "15m", true,
	)

	insertCollectionTarget(
		t, pool, "kraken", "ETH/USD", "1h", true,
	)

	// Act
	target, err := repo.GetByID(ctx, id)

	// Assert
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if target == nil {
		t.Fatal("expected a collection target, got nil")
	}

	if target.ID != id {
		t.Errorf("expected ID %d, got %d", id, target.ID)
	}

	if target.Exchange != "kraken" ||
		target.Symbol != "BTC/USD" ||
		target.Timeframe != "15m" ||
		!target.Enabled {
		t.Errorf("unexpected target values: %+v", target)
	}

	if target.CreatedAt.IsZero() ||
		target.UpdatedAt.IsZero() {
		t.Error("expected non-zero timestamps")
	}

	if target.CreatedAt.Location() != time.UTC ||
		target.UpdatedAt.Location() != time.UTC {
		t.Error("expected UTC timestamps")
	}
}

func TestCollectionTargetRepository_GetByID_DisabledTarget(
	t *testing.T,
) {
	// Arrange
	ctx := context.Background()
	pool := setupTestPool(t)
	repo := NewCollectionTargetRepository(pool)

	clearCollectionTargets(t, pool)

	t.Cleanup(func() {
		clearCollectionTargets(t, pool)
	})

	id := insertCollectionTarget(
		t, pool, "kraken", "ETH/USD", "1h", false,
	)

	// Act
	target, err := repo.GetByID(ctx, id)

	// Assert
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if target == nil {
		t.Fatal("expected a disabled collection target, got nil")
	}

	if target.ID != id {
		t.Errorf("expected ID %d, got %d", id, target.ID)
	}

	if target.Exchange != "kraken" ||
		target.Symbol != "ETH/USD" ||
		target.Timeframe != "1h" ||
		target.Enabled {
		t.Errorf("unexpected target values: %+v", target)
	}
}

func TestCollectionTargetRepository_GetByID_NotFound(
	t *testing.T,
) {
	// Arrange
	ctx := context.Background()
	pool := setupTestPool(t)
	repo := NewCollectionTargetRepository(pool)

	clearCollectionTargets(t, pool)

	t.Cleanup(func() {
		clearCollectionTargets(t, pool)
	})

	existingID := insertCollectionTarget(
		t, pool, "kraken", "BTC/USD", "15m", true,
	)

	missingID := existingID + 1

	// Act
	target, err := repo.GetByID(ctx, missingID)

	// Assert
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if target != nil {
		t.Errorf("expected nil target, got %+v", target)
	}
}

func TestCollectionTargetRepository_GetAll_DatabaseError(
	t *testing.T,
) {
	// Arrange
	ctx := context.Background()
	pool := setupTestPool(t)
	repo := NewCollectionTargetRepository(pool)

	pool.Close()

	// Act
	targets, err := repo.GetAll(ctx)

	// Assert
	if err == nil {
		t.Fatal("expected a persistence error")
	}

	var permanentError *domain.PersistencePermanentError

	if !errors.As(err, &permanentError) {
		t.Fatalf(
			"expected PersistencePermanentError, got %T",
			err,
		)
	}

	if targets != nil {
		t.Error("expected nil targets on error")
	}
}

func TestCollectionTargetRepository_GetAll_DeadlineExceeded(
	t *testing.T,
) {
	// Arrange
	pool := setupTestPool(t)
	repo := NewCollectionTargetRepository(pool)

	ctx, cancel := context.WithDeadline(
		context.Background(),
		time.Now().Add(-time.Second),
	)
	defer cancel()

	// Act
	targets, err := repo.GetAll(ctx)

	// Assert
	if err == nil {
		t.Fatal("expected a persistence error")
	}

	var temporaryError *domain.PersistenceTemporaryError

	if !errors.As(err, &temporaryError) {
		t.Fatalf(
			"expected PersistenceTemporaryError, got %T",
			err,
		)
	}

	if !errors.Is(err, context.DeadlineExceeded) {
		t.Error("original deadline error was not preserved")
	}

	if targets != nil {
		t.Error("expected nil targets on error")
	}
}

func TestCollectionTargetRepository_GetByID_DatabaseError(
	t *testing.T,
) {
	// Arrange
	ctx := context.Background()
	pool := setupTestPool(t)
	repo := NewCollectionTargetRepository(pool)

	pool.Close()

	// Act
	target, err := repo.GetByID(ctx, 1)

	// Assert
	if err == nil {
		t.Fatal("expected a persistence error")
	}

	var permanentError *domain.PersistencePermanentError

	if !errors.As(err, &permanentError) {
		t.Fatalf(
			"expected PersistencePermanentError, got %T",
			err,
		)
	}

	if target != nil {
		t.Error("expected nil target on error")
	}
}

func TestCollectionTargetRepository_GetByID_DeadlineExceeded(
	t *testing.T,
) {
	// Arrange
	pool := setupTestPool(t)
	repo := NewCollectionTargetRepository(pool)

	ctx, cancel := context.WithDeadline(
		context.Background(),
		time.Now().Add(-time.Second),
	)
	defer cancel()

	// Act
	target, err := repo.GetByID(ctx, 1)

	// Assert
	if err == nil {
		t.Fatal("expected a persistence error")
	}

	var temporaryError *domain.PersistenceTemporaryError

	if !errors.As(err, &temporaryError) {
		t.Fatalf(
			"expected PersistenceTemporaryError, got %T",
			err,
		)
	}

	if !errors.Is(err, context.DeadlineExceeded) {
		t.Error("original deadline error was not preserved")
	}

	if target != nil {
		t.Error("expected nil target on error")
	}
}

func TestCollectionTargetRepository_Save_Create(
	t *testing.T,
) {
	// Arrange
	ctx := context.Background()
	pool := setupTestPool(t)
	repo := NewCollectionTargetRepository(pool)

	clearCollectionTargets(t, pool)

	t.Cleanup(func() {
		clearCollectionTargets(t, pool)
	})

	target := domain.CollectionTarget{
		Exchange:  "kraken",
		Symbol:    "BTC/USD",
		Timeframe: "15m",
		Enabled:   true,
	}

	// Act
	saved, err := repo.Save(ctx, target)

	// Assert
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if saved.ID <= 0 {
		t.Errorf("expected a generated ID, got %d", saved.ID)
	}

	if saved.Exchange != target.Exchange ||
		saved.Symbol != target.Symbol ||
		saved.Timeframe != target.Timeframe ||
		saved.Enabled != target.Enabled {
		t.Errorf("unexpected saved target: %+v", saved)
	}

	if saved.CreatedAt.IsZero() ||
		saved.UpdatedAt.IsZero() {
		t.Error("expected non-zero timestamps")
	}

	if saved.CreatedAt.Location() != time.UTC ||
		saved.UpdatedAt.Location() != time.UTC {
		t.Error("expected UTC timestamps")
	}

	if !saved.CreatedAt.Equal(saved.UpdatedAt) {
		t.Error("expected identical timestamps on creation")
	}

	// Verify persistence
	persisted, err := repo.GetByID(ctx, saved.ID)

	if err != nil {
		t.Fatalf("failed to retrieve saved target: %v", err)
	}

	if persisted == nil {
		t.Fatal("saved target was not persisted")
	}

	if *persisted != saved {
		t.Errorf(
			"persisted target differs from saved target: %+v",
			persisted,
		)
	}

	var count int

	err = pool.QueryRow(
		ctx,
		"SELECT COUNT(*) FROM collection_targets",
	).Scan(&count)

	if err != nil {
		t.Fatalf("failed to count collection targets: %v", err)
	}

	if count != 1 {
		t.Errorf("expected 1 persisted target, got %d", count)
	}
}

func TestCollectionTargetRepository_Save_CreateDisabled(
	t *testing.T,
) {
	// Arrange
	ctx := context.Background()
	pool := setupTestPool(t)
	repo := NewCollectionTargetRepository(pool)

	clearCollectionTargets(t, pool)

	t.Cleanup(func() {
		clearCollectionTargets(t, pool)
	})

	target := domain.CollectionTarget{
		Exchange:  "kraken",
		Symbol:    "ETH/USD",
		Timeframe: "1h",
		Enabled:   false,
	}

	// Act
	saved, err := repo.Save(ctx, target)

	// Assert
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if saved.ID <= 0 {
		t.Errorf("expected a generated ID, got %d", saved.ID)
	}

	if saved.Enabled {
		t.Error("expected saved target to be disabled")
	}

	persisted, err := repo.GetByID(ctx, saved.ID)

	if err != nil {
		t.Fatalf("failed to retrieve saved target: %v", err)
	}

	if persisted == nil {
		t.Fatal("saved target was not persisted")
	}

	if persisted.Enabled {
		t.Error("expected persisted target to be disabled")
	}

	enabledTargets, err := repo.GetEnabled(ctx)

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(enabledTargets) != 0 {
		t.Errorf(
			"expected 0 enabled targets, got %d",
			len(enabledTargets),
		)
	}
}

func TestCollectionTargetRepository_Save_Update(
	t *testing.T,
) {
	// Arrange
	ctx := context.Background()
	pool := setupTestPool(t)
	repo := NewCollectionTargetRepository(pool)

	clearCollectionTargets(t, pool)

	t.Cleanup(func() {
		clearCollectionTargets(t, pool)
	})

	target := domain.CollectionTarget{
		Exchange:  "kraken",
		Symbol:    "BTC/USD",
		Timeframe: "15m",
		Enabled:   true,
	}

	created, err := repo.Save(ctx, target)

	if err != nil {
		t.Fatalf("failed to create target: %v", err)
	}

	// Set updated_at to an earlier timestamp.
	previousUpdatedAt := created.UpdatedAt.Add(-time.Hour)

	_, err = pool.Exec(
		ctx,
		`UPDATE collection_targets
		 SET updated_at = $1
		 WHERE collection_target_id = $2`,
		previousUpdatedAt,
		created.ID,
	)

	if err != nil {
		t.Fatalf("failed to prepare target timestamp: %v", err)
	}

	// Prepare updated values.
	modified := created
	modified.Exchange = "binance"
	modified.Symbol = "ETH/USD"
	modified.Timeframe = "1h"
	modified.Enabled = false

	// Act
	updated, err := repo.Save(ctx, modified)

	// Assert
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if updated.ID != created.ID {
		t.Errorf(
			"expected ID %d, got %d",
			created.ID,
			updated.ID,
		)
	}

	if updated.Exchange != modified.Exchange ||
		updated.Symbol != modified.Symbol ||
		updated.Timeframe != modified.Timeframe ||
		updated.Enabled != modified.Enabled {
		t.Errorf("unexpected updated target: %+v", updated)
	}

	if !updated.CreatedAt.Equal(created.CreatedAt) {
		t.Error("created_at should remain unchanged")
	}

	if !updated.UpdatedAt.After(previousUpdatedAt) {
		t.Error("updated_at should be updated")
	}

	if updated.UpdatedAt.Location() != time.UTC {
		t.Error("expected UTC updated_at")
	}

	// Verify persistence
	persisted, err := repo.GetByID(ctx, created.ID)

	if err != nil {
		t.Fatalf("failed to retrieve updated target: %v", err)
	}

	if persisted == nil {
		t.Fatal("updated target was not found")
	}

	if *persisted != updated {
		t.Errorf(
			"persisted target differs from updated target: %+v",
			persisted,
		)
	}

	var count int

	err = pool.QueryRow(
		ctx,
		"SELECT COUNT(*) FROM collection_targets",
	).Scan(&count)

	if err != nil {
		t.Fatalf("failed to count collection targets: %v", err)
	}

	if count != 1 {
		t.Errorf("expected 1 persisted target, got %d", count)
	}
}

func TestCollectionTargetRepository_Save_UpdateNotFound(
	t *testing.T,
) {
	// Arrange
	ctx := context.Background()
	pool := setupTestPool(t)
	repo := NewCollectionTargetRepository(pool)

	clearCollectionTargets(t, pool)

	t.Cleanup(func() {
		clearCollectionTargets(t, pool)
	})

	target := domain.CollectionTarget{
		ID:        999,
		Exchange:  "kraken",
		Symbol:    "BTC/USD",
		Timeframe: "15m",
		Enabled:   true,
	}

	// Act
	saved, err := repo.Save(ctx, target)

	// Assert
	if err == nil {
		t.Fatal("expected a persistence error")
	}

	var permanentError *domain.PersistencePermanentError

	if !errors.As(err, &permanentError) {
		t.Fatalf(
			"expected PersistencePermanentError, got %T",
			err,
		)
	}

	if saved != (domain.CollectionTarget{}) {
		t.Errorf("expected an empty target, got %+v", saved)
	}

	targets, err := repo.GetAll(ctx)

	if err != nil {
		t.Fatalf("failed to retrieve targets: %v", err)
	}

	if len(targets) != 0 {
		t.Errorf("expected 0 targets, got %d", len(targets))
	}
}

func TestCollectionTargetRepository_Save_CreateDuplicate(
	t *testing.T,
) {
	// Arrange
	ctx := context.Background()
	pool := setupTestPool(t)
	repo := NewCollectionTargetRepository(pool)

	clearCollectionTargets(t, pool)

	t.Cleanup(func() {
		clearCollectionTargets(t, pool)
	})

	target := domain.CollectionTarget{
		Exchange:  "kraken",
		Symbol:    "BTC/USD",
		Timeframe: "15m",
		Enabled:   true,
	}

	created, err := repo.Save(ctx, target)

	if err != nil {
		t.Fatalf("failed to create target: %v", err)
	}

	duplicate := target
	duplicate.Enabled = false

	// Act
	saved, err := repo.Save(ctx, duplicate)

	// Assert
	if err == nil {
		t.Fatal("expected a duplicate error")
	}

	var duplicateError *domain.DuplicateCollectionTargetError

	if !errors.As(err, &duplicateError) {
		t.Fatalf(
			"expected DuplicateCollectionTargetError, got %T",
			err,
		)
	}

	if duplicateError.Exchange != duplicate.Exchange ||
		duplicateError.Symbol != duplicate.Symbol ||
		duplicateError.Timeframe != duplicate.Timeframe {
		t.Errorf(
			"unexpected duplicate error: %+v",
			duplicateError,
		)
	}

	var permanentError *domain.PersistencePermanentError

	if !errors.As(err, &permanentError) {
		t.Fatalf(
			"expected PersistencePermanentError, got %T",
			err,
		)
	}

	var pgErr *pgconn.PgError

	if !errors.As(err, &pgErr) || pgErr.Code != "23505" {
		t.Fatalf("expected unique violation, got %v", err)
	}

	if pgErr.ConstraintName != "collection_targets_unique" {
		t.Errorf(
			"unexpected constraint: %s",
			pgErr.ConstraintName,
		)
	}

	if saved != (domain.CollectionTarget{}) {
		t.Errorf("expected an empty target, got %+v", saved)
	}

	targets, err := repo.GetAll(ctx)

	if err != nil {
		t.Fatalf("failed to retrieve targets: %v", err)
	}

	if len(targets) != 1 {
		t.Fatalf("expected 1 target, got %d", len(targets))
	}

	if targets[0] != created {
		t.Error("original target should remain unchanged")
	}
}

func TestCollectionTargetRepository_Save_UpdateDuplicate(
	t *testing.T,
) {
	// Arrange
	ctx := context.Background()
	pool := setupTestPool(t)
	repo := NewCollectionTargetRepository(pool)

	clearCollectionTargets(t, pool)

	t.Cleanup(func() {
		clearCollectionTargets(t, pool)
	})

	first, err := repo.Save(ctx, domain.CollectionTarget{
		Exchange:  "kraken",
		Symbol:    "BTC/USD",
		Timeframe: "15m",
		Enabled:   true,
	})

	if err != nil {
		t.Fatalf("failed to create first target: %v", err)
	}

	second, err := repo.Save(ctx, domain.CollectionTarget{
		Exchange:  "kraken",
		Symbol:    "ETH/USD",
		Timeframe: "15m",
		Enabled:   true,
	})

	if err != nil {
		t.Fatalf("failed to create second target: %v", err)
	}

	modified := second
	modified.Symbol = first.Symbol
	modified.Enabled = false

	// Act
	saved, err := repo.Save(ctx, modified)

	// Assert
	if err == nil {
		t.Fatal("expected a duplicate error")
	}

	var duplicateError *domain.DuplicateCollectionTargetError

	if !errors.As(err, &duplicateError) {
		t.Fatalf(
			"expected DuplicateCollectionTargetError, got %T",
			err,
		)
	}

	if duplicateError.Exchange != modified.Exchange ||
		duplicateError.Symbol != modified.Symbol ||
		duplicateError.Timeframe != modified.Timeframe {
		t.Errorf(
			"unexpected duplicate error: %+v",
			duplicateError,
		)
	}

	var permanentError *domain.PersistencePermanentError

	if !errors.As(err, &permanentError) {
		t.Fatalf(
			"expected PersistencePermanentError, got %T",
			err,
		)
	}

	var pgErr *pgconn.PgError

	if !errors.As(err, &pgErr) || pgErr.Code != "23505" {
		t.Fatalf("expected unique violation, got %v", err)
	}

	if pgErr.ConstraintName != "collection_targets_unique" {
		t.Errorf(
			"unexpected constraint: %s",
			pgErr.ConstraintName,
		)
	}

	if saved != (domain.CollectionTarget{}) {
		t.Errorf("expected an empty target, got %+v", saved)
	}

	persistedFirst, err := repo.GetByID(ctx, first.ID)

	if err != nil {
		t.Fatalf("failed to retrieve first target: %v", err)
	}

	if persistedFirst == nil || *persistedFirst != first {
		t.Error("first target should remain unchanged")
	}

	persistedSecond, err := repo.GetByID(ctx, second.ID)

	if err != nil {
		t.Fatalf("failed to retrieve second target: %v", err)
	}

	if persistedSecond == nil || *persistedSecond != second {
		t.Error("second target should remain unchanged")
	}

	targets, err := repo.GetAll(ctx)

	if err != nil {
		t.Fatalf("failed to retrieve targets: %v", err)
	}

	if len(targets) != 2 {
		t.Errorf("expected 2 targets, got %d", len(targets))
	}
}

func TestCollectionTargetRepository_Save_DatabaseError(
	t *testing.T,
) {
	tests := []struct {
		name string
		id   int64
	}{
		{
			name: "Create",
			id:   0,
		},
		{
			name: "Update",
			id:   1,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Arrange
			ctx := context.Background()
			pool := setupTestPool(t)
			repo := NewCollectionTargetRepository(pool)

			target := domain.CollectionTarget{
				ID:        tt.id,
				Exchange:  "kraken",
				Symbol:    "BTC/USD",
				Timeframe: "15m",
				Enabled:   true,
			}

			pool.Close()

			// Act
			saved, err := repo.Save(ctx, target)

			// Assert
			if err == nil {
				t.Fatal("expected a persistence error")
			}

			var permanentError *domain.PersistencePermanentError

			if !errors.As(err, &permanentError) {
				t.Fatalf(
					"expected PersistencePermanentError, got %T",
					err,
				)
			}

			if saved != (domain.CollectionTarget{}) {
				t.Errorf("expected an empty target, got %+v", saved)
			}
		})
	}
}

func TestCollectionTargetRepository_Save_DeadlineExceeded(
	t *testing.T,
) {
	tests := []struct {
		name string
		id   int64
	}{
		{
			name: "Create",
			id:   0,
		},
		{
			name: "Update",
			id:   1,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Arrange
			pool := setupTestPool(t)
			repo := NewCollectionTargetRepository(pool)

			ctx, cancel := context.WithDeadline(
				context.Background(),
				time.Now().Add(-time.Second),
			)
			defer cancel()

			target := domain.CollectionTarget{
				ID:        tt.id,
				Exchange:  "kraken",
				Symbol:    "BTC/USD",
				Timeframe: "15m",
				Enabled:   true,
			}

			// Act
			saved, err := repo.Save(ctx, target)

			// Assert
			if err == nil {
				t.Fatal("expected a persistence error")
			}

			var temporaryError *domain.PersistenceTemporaryError

			if !errors.As(err, &temporaryError) {
				t.Fatalf(
					"expected PersistenceTemporaryError, got %T",
					err,
				)
			}

			if !errors.Is(err, context.DeadlineExceeded) {
				t.Error("original deadline error was not preserved")
			}

			if saved != (domain.CollectionTarget{}) {
				t.Errorf("expected an empty target, got %+v", saved)
			}
		})
	}
}

func TestCollectionTargetRepository_SetEnabled_Disable(
	t *testing.T,
) {
	// Arrange
	ctx := context.Background()
	pool := setupTestPool(t)
	repo := NewCollectionTargetRepository(pool)

	clearCollectionTargets(t, pool)

	t.Cleanup(func() {
		clearCollectionTargets(t, pool)
	})

	created, err := repo.Save(ctx, domain.CollectionTarget{
		Exchange:  "kraken",
		Symbol:    "BTC/USD",
		Timeframe: "15m",
		Enabled:   true,
	})

	if err != nil {
		t.Fatalf("failed to create target: %v", err)
	}

	// Set updated_at to an earlier timestamp.
	previousUpdatedAt := created.UpdatedAt.Add(-time.Hour)

	_, err = pool.Exec(
		ctx,
		`UPDATE collection_targets
		 SET updated_at = $1
		 WHERE collection_target_id = $2`,
		previousUpdatedAt,
		created.ID,
	)

	if err != nil {
		t.Fatalf("failed to prepare target timestamp: %v", err)
	}

	// Act
	err = repo.SetEnabled(ctx, created.ID, false)

	// Assert
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	persisted, err := repo.GetByID(ctx, created.ID)

	if err != nil {
		t.Fatalf("failed to retrieve target: %v", err)
	}

	if persisted == nil {
		t.Fatal("target should still exist")
	}

	if persisted.Enabled {
		t.Error("expected target to be disabled")
	}

	if persisted.ID != created.ID ||
		persisted.Exchange != created.Exchange ||
		persisted.Symbol != created.Symbol ||
		persisted.Timeframe != created.Timeframe {
		t.Error("target properties should remain unchanged")
	}

	if !persisted.CreatedAt.Equal(created.CreatedAt) {
		t.Error("created_at should remain unchanged")
	}

	if !persisted.UpdatedAt.After(previousUpdatedAt) {
		t.Error("updated_at should be updated")
	}

	if persisted.UpdatedAt.Location() != time.UTC {
		t.Error("expected UTC updated_at")
	}

	enabledTargets, err := repo.GetEnabled(ctx)

	if err != nil {
		t.Fatalf("failed to retrieve enabled targets: %v", err)
	}

	if len(enabledTargets) != 0 {
		t.Errorf(
			"expected 0 enabled targets, got %d",
			len(enabledTargets),
		)
	}

	allTargets, err := repo.GetAll(ctx)

	if err != nil {
		t.Fatalf("failed to retrieve all targets: %v", err)
	}

	if len(allTargets) != 1 {
		t.Errorf("expected 1 target, got %d", len(allTargets))
	}
}

func TestCollectionTargetRepository_SetEnabled_Enable(
	t *testing.T,
) {
	// Arrange
	ctx := context.Background()
	pool := setupTestPool(t)
	repo := NewCollectionTargetRepository(pool)

	clearCollectionTargets(t, pool)

	t.Cleanup(func() {
		clearCollectionTargets(t, pool)
	})

	created, err := repo.Save(ctx, domain.CollectionTarget{
		Exchange:  "kraken",
		Symbol:    "ETH/USD",
		Timeframe: "1h",
		Enabled:   false,
	})

	if err != nil {
		t.Fatalf("failed to create target: %v", err)
	}

	// Set updated_at to an earlier timestamp.
	previousUpdatedAt := created.UpdatedAt.Add(-time.Hour)

	_, err = pool.Exec(
		ctx,
		`UPDATE collection_targets
		 SET updated_at = $1
		 WHERE collection_target_id = $2`,
		previousUpdatedAt,
		created.ID,
	)

	if err != nil {
		t.Fatalf("failed to prepare target timestamp: %v", err)
	}

	// Act
	err = repo.SetEnabled(ctx, created.ID, true)

	// Assert
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	persisted, err := repo.GetByID(ctx, created.ID)

	if err != nil {
		t.Fatalf("failed to retrieve target: %v", err)
	}

	if persisted == nil {
		t.Fatal("target should still exist")
	}

	if !persisted.Enabled {
		t.Error("expected target to be enabled")
	}

	if persisted.ID != created.ID ||
		persisted.Exchange != created.Exchange ||
		persisted.Symbol != created.Symbol ||
		persisted.Timeframe != created.Timeframe {
		t.Error("target properties should remain unchanged")
	}

	if !persisted.CreatedAt.Equal(created.CreatedAt) {
		t.Error("created_at should remain unchanged")
	}

	if !persisted.UpdatedAt.After(previousUpdatedAt) {
		t.Error("updated_at should be updated")
	}

	if persisted.UpdatedAt.Location() != time.UTC {
		t.Error("expected UTC updated_at")
	}

	enabledTargets, err := repo.GetEnabled(ctx)

	if err != nil {
		t.Fatalf("failed to retrieve enabled targets: %v", err)
	}

	if len(enabledTargets) != 1 {
		t.Fatalf(
			"expected 1 enabled target, got %d",
			len(enabledTargets),
		)
	}

	if enabledTargets[0] != *persisted {
		t.Error("unexpected enabled target")
	}

	allTargets, err := repo.GetAll(ctx)

	if err != nil {
		t.Fatalf("failed to retrieve all targets: %v", err)
	}

	if len(allTargets) != 1 {
		t.Errorf("expected 1 target, got %d", len(allTargets))
	}
}

func TestCollectionTargetRepository_SetEnabled_PreservesCandles(
	t *testing.T,
) {
	// Arrange
	ctx := context.Background()
	pool := setupTestPool(t)

	targetRepo := NewCollectionTargetRepository(pool)
	candleRepo := NewCandleRepository(pool)

	clearCollectionTargets(t, pool)
	clearCandles(t, pool)

	t.Cleanup(func() {
		clearCandles(t, pool)
		clearCollectionTargets(t, pool)
	})

	target, err := targetRepo.Save(ctx, domain.CollectionTarget{
		Exchange:  "kraken",
		Symbol:    "BTC/USD",
		Timeframe: "15m",
		Enabled:   true,
	})

	if err != nil {
		t.Fatalf("failed to create target: %v", err)
	}

	first := domain.Candle{
		Exchange:  target.Exchange,
		Symbol:    target.Symbol,
		Timeframe: target.Timeframe,
		Timestamp: time.Date(
			2026, time.January, 1, 12, 0, 0, 0, time.UTC,
		),
		Open:   decimal.NewFromInt(100),
		High:   decimal.NewFromInt(110),
		Low:    decimal.NewFromInt(90),
		Close:  decimal.NewFromInt(105),
		Volume: decimal.NewFromInt(10),
	}

	second := first
	second.Timestamp = first.Timestamp.Add(15 * time.Minute)

	candles := []domain.Candle{first, second}

	result, err := candleRepo.InsertBatch(ctx, candles)

	if err != nil {
		t.Fatalf("failed to insert candles: %v", err)
	}

	if result.InsertedCount != len(candles) {
		t.Fatal("failed to prepare historical candles")
	}

	// Act and Assert
	for _, enabled := range []bool{false, true} {
		err := targetRepo.SetEnabled(ctx, target.ID, enabled)

		if err != nil {
			t.Fatalf("failed to set enabled status: %v", err)
		}

		persisted, err := targetRepo.GetByID(ctx, target.ID)

		if err != nil {
			t.Fatalf("failed to retrieve target: %v", err)
		}

		if persisted == nil {
			t.Fatal("target should still exist")
		}

		if persisted.Enabled != enabled {
			t.Errorf("expected enabled = %t", enabled)
		}

		var count int

		err = pool.QueryRow(
			ctx,
			`SELECT COUNT(*)
			 FROM candles
			 WHERE exchange = $1
			   AND symbol = $2
			   AND timeframe = $3`,
			target.Exchange,
			target.Symbol,
			target.Timeframe,
		).Scan(&count)

		if err != nil {
			t.Fatalf("failed to count candles: %v", err)
		}

		if count != len(candles) {
			t.Errorf(
				"expected %d historical candles, got %d",
				len(candles),
				count,
			)
		}

		last, err := candleRepo.GetLast(
			ctx,
			target.Exchange,
			target.Symbol,
			target.Timeframe,
		)

		if err != nil {
			t.Fatalf("failed to retrieve last candle: %v", err)
		}

		if last == nil {
			t.Fatal("last historical candle should still exist")
		}

		if !last.Timestamp.Equal(second.Timestamp) ||
			!last.Open.Equal(second.Open) ||
			!last.High.Equal(second.High) ||
			!last.Low.Equal(second.Low) ||
			!last.Close.Equal(second.Close) ||
			!last.Volume.Equal(second.Volume) {
			t.Error("last historical candle should remain unchanged")
		}
	}
}

func TestCollectionTargetRepository_SetEnabled_NotFound(
	t *testing.T,
) {
	// Arrange
	ctx := context.Background()
	pool := setupTestPool(t)
	repo := NewCollectionTargetRepository(pool)

	clearCollectionTargets(t, pool)

	t.Cleanup(func() {
		clearCollectionTargets(t, pool)
	})

	// Act
	err := repo.SetEnabled(ctx, 999, false)

	// Assert
	if err == nil {
		t.Fatal("expected a persistence error")
	}

	var permanentError *domain.PersistencePermanentError

	if !errors.As(err, &permanentError) {
		t.Fatalf(
			"expected PersistencePermanentError, got %T",
			err,
		)
	}

	targets, err := repo.GetAll(ctx)

	if err != nil {
		t.Fatalf("failed to retrieve targets: %v", err)
	}

	if len(targets) != 0 {
		t.Errorf("expected 0 targets, got %d", len(targets))
	}
}

func TestCollectionTargetRepository_SetEnabled_DatabaseError(
	t *testing.T,
) {
	// Arrange
	ctx := context.Background()
	pool := setupTestPool(t)
	repo := NewCollectionTargetRepository(pool)

	pool.Close()

	// Act
	err := repo.SetEnabled(ctx, 1, false)

	// Assert
	if err == nil {
		t.Fatal("expected a persistence error")
	}

	var permanentError *domain.PersistencePermanentError

	if !errors.As(err, &permanentError) {
		t.Fatalf(
			"expected PersistencePermanentError, got %T",
			err,
		)
	}
}

func TestCollectionTargetRepository_SetEnabled_DeadlineExceeded(
	t *testing.T,
) {
	// Arrange
	pool := setupTestPool(t)
	repo := NewCollectionTargetRepository(pool)

	ctx, cancel := context.WithDeadline(
		context.Background(),
		time.Now().Add(-time.Second),
	)
	defer cancel()

	// Act
	err := repo.SetEnabled(ctx, 1, false)

	// Assert
	if err == nil {
		t.Fatal("expected a persistence error")
	}

	var temporaryError *domain.PersistenceTemporaryError

	if !errors.As(err, &temporaryError) {
		t.Fatalf(
			"expected PersistenceTemporaryError, got %T",
			err,
		)
	}

	if !errors.Is(err, context.DeadlineExceeded) {
		t.Error("original deadline error was not preserved")
	}
}

func TestCollectionTargetRepository_SetEnabled_UnchangedStatus(
	t *testing.T,
) {
	// Arrange
	ctx := context.Background()
	pool := setupTestPool(t)
	repo := NewCollectionTargetRepository(pool)

	clearCollectionTargets(t, pool)

	t.Cleanup(func() {
		clearCollectionTargets(t, pool)
	})

	created, err := repo.Save(ctx, domain.CollectionTarget{
		Exchange:  "kraken",
		Symbol:    "BTC/USD",
		Timeframe: "15m",
		Enabled:   true,
	})

	if err != nil {
		t.Fatalf("failed to create target: %v", err)
	}

	previousUpdatedAt := created.UpdatedAt.Add(-time.Hour)

	_, err = pool.Exec(
		ctx,
		`UPDATE collection_targets
		 SET updated_at = $1
		 WHERE collection_target_id = $2`,
		previousUpdatedAt,
		created.ID,
	)

	if err != nil {
		t.Fatalf("failed to prepare target timestamp: %v", err)
	}

	// Act
	err = repo.SetEnabled(ctx, created.ID, true)

	// Assert
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	persisted, err := repo.GetByID(ctx, created.ID)

	if err != nil {
		t.Fatalf("failed to retrieve target: %v", err)
	}

	if persisted == nil {
		t.Fatal("target should still exist")
	}

	if !persisted.Enabled {
		t.Error("expected target to remain enabled")
	}

	if !persisted.UpdatedAt.After(previousUpdatedAt) {
		t.Error("updated_at should be updated")
	}

	expected := created
	expected.UpdatedAt = persisted.UpdatedAt

	if *persisted != expected {
		t.Error("other target properties should remain unchanged")
	}
}
