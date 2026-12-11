package repository

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"testing"

	"flux/internal/domain"

	"github.com/jackc/pgx/v5/pgconn"
)

func TestTranslateCollectionTargetError_Nil(t *testing.T) {
	target := domain.CollectionTarget{}

	err := translateCollectionTargetError(nil, target)

	if err != nil {
		t.Errorf("expected nil, got %v", err)
	}
}

func TestTranslateCollectionTargetError_Duplicate(t *testing.T) {
	// Arrange
	target := domain.CollectionTarget{
		Exchange:  "kraken",
		Symbol:    "BTC/USD",
		Timeframe: "15m",
		Enabled:   true,
	}

	original := &pgconn.PgError{
		Code:           "23505",
		ConstraintName: "collection_targets_unique",
	}

	wrapped := fmt.Errorf(
		"failed to insert collection target: %w",
		original,
	)

	// Act
	err := translateCollectionTargetError(wrapped, target)

	// Assert
	var duplicateError *domain.DuplicateCollectionTargetError

	if !errors.As(err, &duplicateError) {
		t.Fatalf(
			"expected DuplicateCollectionTargetError, got %T",
			err,
		)
	}

	if duplicateError.Exchange != target.Exchange ||
		duplicateError.Symbol != target.Symbol ||
		duplicateError.Timeframe != target.Timeframe {
		t.Errorf("unexpected duplicate error: %+v", duplicateError)
	}

	var permanentError *domain.PersistencePermanentError

	if !errors.As(err, &permanentError) {
		t.Error("expected a permanent persistence error")
	}

	if !errors.Is(err, original) {
		t.Error("original PostgreSQL error was not preserved")
	}

	var pgErr *pgconn.PgError

	if !errors.As(err, &pgErr) {
		t.Fatal("expected original PostgreSQL error")
	}

	if pgErr.Code != "23505" {
		t.Errorf("unexpected SQLSTATE: %s", pgErr.Code)
	}

	if pgErr.ConstraintName != "collection_targets_unique" {
		t.Errorf(
			"unexpected constraint: %s",
			pgErr.ConstraintName,
		)
	}

	for _, value := range []string{
		target.Exchange,
		target.Symbol,
		string(target.Timeframe),
	} {
		if !strings.Contains(err.Error(), value) {
			t.Errorf("error message should contain %q", value)
		}
	}
}

func TestTranslateCollectionTargetError_Permanent(t *testing.T) {
	tests := []struct {
		name string
		err  error
	}{
		{
			name: "Primary key violation",
			err: &pgconn.PgError{
				Code:           "23505",
				ConstraintName: "collection_targets_pkey",
			},
		},
		{
			name: "String too long",
			err: &pgconn.PgError{
				Code: "22001",
			},
		},
		{
			name: "Unknown error",
			err:  errors.New("unknown persistence failure"),
		},
	}

	target := domain.CollectionTarget{
		Exchange:  "kraken",
		Symbol:    "BTC/USD",
		Timeframe: "15m",
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := translateCollectionTargetError(tt.err, target)

			var duplicateError *domain.DuplicateCollectionTargetError

			if errors.As(err, &duplicateError) {
				t.Fatal("error should not be classified as a duplicate")
			}

			var permanentError *domain.PersistencePermanentError

			if !errors.As(err, &permanentError) {
				t.Fatalf(
					"expected PersistencePermanentError, got %T",
					err,
				)
			}

			if !errors.Is(err, tt.err) {
				t.Error("original error was not preserved")
			}
		})
	}
}

func TestTranslateCollectionTargetError_Temporary(t *testing.T) {
	tests := []struct {
		name string
		err  error
	}{
		{
			name: "Deadlock",
			err: &pgconn.PgError{
				Code: "40P01",
			},
		},
		{
			name: "Deadline exceeded",
			err:  context.DeadlineExceeded,
		},
	}

	target := domain.CollectionTarget{
		Exchange:  "kraken",
		Symbol:    "BTC/USD",
		Timeframe: "15m",
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := translateCollectionTargetError(tt.err, target)

			var duplicateError *domain.DuplicateCollectionTargetError

			if errors.As(err, &duplicateError) {
				t.Fatal("error should not be classified as a duplicate")
			}

			var temporaryError *domain.PersistenceTemporaryError

			if !errors.As(err, &temporaryError) {
				t.Fatalf(
					"expected PersistenceTemporaryError, got %T",
					err,
				)
			}

			if !errors.Is(err, tt.err) {
				t.Error("original error was not preserved")
			}
		})
	}
}
