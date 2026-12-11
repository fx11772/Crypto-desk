package domain

// MarketDataTemporaryError represents a market data failure
// that may succeed on a subsequent attempt.
type MarketDataTemporaryError struct {
	Err error
}

func (e *MarketDataTemporaryError) Error() string {
	return "temporary market data error: " + e.Err.Error()
}

func (e *MarketDataTemporaryError) Unwrap() error {
	return e.Err
}

// MarketDataPermanentError represents a market data failure
// that requires correction before retrying.
type MarketDataPermanentError struct {
	Err error
}

func (e *MarketDataPermanentError) Error() string {
	return "permanent market data error: " + e.Err.Error()
}

func (e *MarketDataPermanentError) Unwrap() error {
	return e.Err
}

// MarketDataInvalidResponseError represents a market data response
// that is malformed, inconsistent or cannot be normalized.
type MarketDataInvalidResponseError struct {
	Err error
}

func (e *MarketDataInvalidResponseError) Error() string {
	return "invalid market data response: " + e.Err.Error()
}

func (e *MarketDataInvalidResponseError) Unwrap() error {
	return e.Err
}
