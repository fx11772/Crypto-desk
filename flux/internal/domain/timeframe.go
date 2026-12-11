package domain

import (
	"fmt"
	"time"
)

// Timeframe represents a supported market data interval.
type Timeframe string

const (
	Timeframe15m Timeframe = "15m"
	Timeframe1h  Timeframe = "1h"
)

// Duration returns the duration of the timeframe.
func (t Timeframe) Duration() (time.Duration, error) {
	switch t {
	case Timeframe15m:
		return 15 * time.Minute, nil
	case Timeframe1h:
		return time.Hour, nil
	default:
		return 0, fmt.Errorf("unsupported timeframe: %q", t)
	}
}
