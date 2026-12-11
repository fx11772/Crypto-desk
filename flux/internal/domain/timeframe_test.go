package domain

import (
	"testing"
	"time"
)

func TestTimeframeDuration_Valid(t *testing.T) {
	// Arrange
	tests := []struct {
		name      string
		timeframe Timeframe
		expected  time.Duration
	}{
		{
			name:      "15 minutes",
			timeframe: Timeframe15m,
			expected:  15 * time.Minute,
		},
		{
			name:      "1 hour",
			timeframe: Timeframe1h,
			expected:  time.Hour,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Act
			duration, err := tt.timeframe.Duration()

			// Assert
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			if duration != tt.expected {
				t.Errorf(
					"expected duration %v, got %v",
					tt.expected,
					duration,
				)
			}
		})
	}
}

func TestTimeframeDuration_Invalid(t *testing.T) {
	// Arrange
	timeframe := Timeframe("invalid")

	// Act
	duration, err := timeframe.Duration()

	// Assert
	if err == nil {
		t.Fatal("expected an error for unsupported timeframe")
	}

	if duration != 0 {
		t.Errorf(
			"expected duration 0, got %v",
			duration,
		)
	}
}
