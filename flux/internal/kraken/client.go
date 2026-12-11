package kraken

import (
	"net/http"

	"flux/internal/config"
)

// KrakenClient handles HTTP communication with the Kraken API.
type KrakenClient struct {
	baseURL    string
	httpClient *http.Client
}

// NewKrakenClient creates a Kraken client with a configurable HTTP transport.
func NewKrakenClient(
	cfg config.KrakenConfig,
	transport http.RoundTripper,
) *KrakenClient {
	return &KrakenClient{
		baseURL: cfg.BaseURL,
		httpClient: &http.Client{
			Timeout:   cfg.Timeout,
			Transport: transport,
		},
	}
}
