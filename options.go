package relaydex

import (
	"context"
	"net/http"
)

const (
	ProductionURL = "https://api.relay.link"
	TestnetURL    = "https://api.testnets.relay.link"
)

// APIKeyEditor adds the Relay API key header to generated client requests.
func APIKeyEditor(apiKey string) RequestEditorFn {
	return func(ctx context.Context, req *http.Request) error {
		req.Header.Set("x-api-key", apiKey)
		return nil
	}
}

// UserAgentEditor sets the User-Agent header on generated client requests.
func UserAgentEditor(userAgent string) RequestEditorFn {
	return func(ctx context.Context, req *http.Request) error {
		req.Header.Set("User-Agent", userAgent)
		return nil
	}
}
