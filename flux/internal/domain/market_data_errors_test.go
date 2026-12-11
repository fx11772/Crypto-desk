package domain

import (
	"errors"
	"testing"
)

func TestMarketDataTemporaryError(t *testing.T) {
	// Arrange
	original := errors.New("connection timeout")

	// Act
	var err error = &MarketDataTemporaryError{
		Err: original,
	}

	// Assert
	expected := "temporary market data error: connection timeout"

	if err.Error() != expected {
		t.Errorf(
			"expected %q, got %q",
			expected,
			err.Error(),
		)
	}

	if !errors.Is(err, original) {
		t.Error("original error was not preserved")
	}

	var temporaryError *MarketDataTemporaryError

	if !errors.As(err, &temporaryError) {
		t.Fatalf(
			"expected MarketDataTemporaryError, got %T",
			err,
		)
	}
}

func TestMarketDataPermanentError(t *testing.T) {
	// Arrange
	original := errors.New("unsupported timeframe")

	// Act
	var err error = &MarketDataPermanentError{
		Err: original,
	}

	// Assert
	expected := "permanent market data error: unsupported timeframe"

	if err.Error() != expected {
		t.Errorf(
			"expected %q, got %q",
			expected,
			err.Error(),
		)
	}

	if !errors.Is(err, original) {
		t.Error("original error was not preserved")
	}

	var permanentError *MarketDataPermanentError

	if !errors.As(err, &permanentError) {
		t.Fatalf(
			"expected MarketDataPermanentError, got %T",
			err,
		)
	}
}

func TestMarketDataInvalidResponseError(t *testing.T) {
	// Arrange
	original := errors.New("malformed response")

	// Act
	var err error = &MarketDataInvalidResponseError{
		Err: original,
	}

	// Assert
	expected := "invalid market data response: malformed response"

	if err.Error() != expected {
		t.Errorf(
			"expected %q, got %q",
			expected,
			err.Error(),
		)
	}

	if !errors.Is(err, original) {
		t.Error("original error was not preserved")
	}

	var invalidResponseError *MarketDataInvalidResponseError

	if !errors.As(err, &invalidResponseError) {
		t.Fatalf(
			"expected MarketDataInvalidResponseError, got %T",
			err,
		)
	}
}
