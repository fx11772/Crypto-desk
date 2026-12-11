package domain

import "fmt"

// DuplicateCollectionTargetError represents a collection target
// configuration that conflicts with an existing target.
type DuplicateCollectionTargetError struct {
	Exchange  string
	Symbol    string
	Timeframe Timeframe
	Err       error
}

func (e *DuplicateCollectionTargetError) Error() string {
	return fmt.Sprintf(
		"collection target already exists: exchange=%s, symbol=%s, timeframe=%s",
		e.Exchange,
		e.Symbol,
		e.Timeframe,
	)
}

func (e *DuplicateCollectionTargetError) Unwrap() error {
	return e.Err
}
