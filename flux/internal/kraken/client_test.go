package kraken

import (
	"net/http"
	"testing"
	"time"

	"flux/internal/config"
)

type mockTransport struct{}

func (m *mockTransport) RoundTrip(
	req *http.Request,
) (*http.Response, error) {
	panic("unexpected HTTP request")
}

func TestNewKrakenClient_DefaultTransport(t *testing.T) {
	// Arrange
	cfg := config.KrakenConfig{
		BaseURL: "https://api.kraken.com",
		Timeout: 15 * time.Second,
	}

	// Act
	client := NewKrakenClient(cfg, nil)

	// Assert
	if client.baseURL != cfg.BaseURL {
		t.Errorf(
			"expected base URL %q, got %q",
			cfg.BaseURL,
			client.baseURL,
		)
	}

	if client.httpClient == nil {
		t.Fatal("expected an initialized HTTP client")
	}

	if client.httpClient.Timeout != cfg.Timeout {
		t.Errorf(
			"expected timeout %v, got %v",
			cfg.Timeout,
			client.httpClient.Timeout,
		)
	}

	if client.httpClient.Transport != nil {
		t.Error("expected nil transport to use the default HTTP transport")
	}
}

func TestNewKrakenClient_CustomTransport(t *testing.T) {
	// Arrange
	cfg := config.KrakenConfig{
		BaseURL: "https://api.kraken.com",
		Timeout: 15 * time.Second,
	}

	transport := &mockTransport{}

	// Act
	client := NewKrakenClient(cfg, transport)

	// Assert
	if client.httpClient == nil {
		t.Fatal("expected an initialized HTTP client")
	}

	if client.httpClient.Transport != transport {
		t.Error("expected the provided HTTP transport")
	}
}
