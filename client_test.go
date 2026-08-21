package relaydex

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"testing"
)

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(req *http.Request) (*http.Response, error) {
	return f(req)
}

func newJSONResponse(statusCode int, body any) *http.Response {
	pr, pw := io.Pipe()
	go func() {
		_ = json.NewEncoder(pw).Encode(body)
		_ = pw.Close()
	}()
	return &http.Response{
		StatusCode: statusCode,
		Status:     http.StatusText(statusCode),
		Header:     http.Header{"Content-Type": []string{"application/json"}},
		Body:       pr,
	}
}

func TestGetQuoteBuildsRequest(t *testing.T) {
	t.Parallel()

	var sawRequest bool
	httpClient := &http.Client{Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
		sawRequest = true
		if r.Method != http.MethodPost {
			t.Fatalf("method = %q", r.Method)
		}
		if r.URL.Path != "/quote" {
			t.Fatalf("path = %q, want /quote", r.URL.Path)
		}
		if got := r.Header.Get("x-api-key"); got != "test-key" {
			t.Fatalf("api key header = %q", got)
		}
		if got := r.Header.Get("User-Agent"); got != "relay-test/1.0" {
			t.Fatalf("user-agent = %q", got)
		}
		if got := r.Header.Get("Content-Type"); !strings.HasPrefix(got, "application/json") {
			t.Fatalf("content-type = %q", got)
		}

		var body QuoteRequest
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Fatal(err)
		}
		if body.User != "0x0000000000000000000000000000000000000001" {
			t.Fatalf("user = %q", body.User)
		}
		if body.OriginChainID != 1 {
			t.Fatalf("originChainId = %v", body.OriginChainID)
		}
		if body.DestinationChainID != 8453 {
			t.Fatalf("destinationChainId = %v", body.DestinationChainID)
		}
		if body.TradeType != TradeTypeEXACTINPUT {
			t.Fatalf("tradeType = %q", body.TradeType)
		}
		return newJSONResponse(http.StatusOK, QuoteResponse{
			Steps: []Step{{
				ID:          "deposit",
				Action:      "Confirm transaction",
				Description: "Deposit funds",
				Kind:        "transaction",
			}},
		}), nil
	})}

	client, err := NewClientWithResponses(
		"https://example.test",
		WithHTTPClient(httpClient),
		WithRequestEditorFn(APIKeyEditor("test-key")),
		WithRequestEditorFn(UserAgentEditor("relay-test/1.0")),
	)
	if err != nil {
		t.Fatal(err)
	}

	out, err := client.GetQuoteWithResponse(context.Background(), QuoteRequest{
		User:                "0x0000000000000000000000000000000000000001",
		OriginChainID:       1,
		DestinationChainID:  8453,
		OriginCurrency:      "0x0000000000000000000000000000000000000000",
		DestinationCurrency: "0x0000000000000000000000000000000000000000",
		Amount:              "1000000000000000000",
		TradeType:           TradeTypeEXACTINPUT,
	})
	if err != nil {
		t.Fatal(err)
	}
	if !sawRequest {
		t.Fatal("client did not send request")
	}
	if out.JSON200 == nil || len(out.JSON200.Steps) != 1 || out.JSON200.Steps[0].ID != "deposit" {
		t.Fatalf("response = %#v", out.JSON200)
	}
}

func TestPathParameterIsEscaped(t *testing.T) {
	t.Parallel()

	httpClient := &http.Client{Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
		if r.URL.EscapedPath() != "/app-fees/0xabc%2Fwith%20space/balances" {
			t.Fatalf("escaped path = %q", r.URL.EscapedPath())
		}
		return newJSONResponse(http.StatusOK, AppFeeBalancesResponse{}), nil
	})}

	client, err := NewClientWithResponses("https://example.test", WithHTTPClient(httpClient))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := client.GetAppFeeBalancesWithResponse(context.Background(), "0xabc/with space"); err != nil {
		t.Fatal(err)
	}
}

func TestQueryParameter(t *testing.T) {
	t.Parallel()

	httpClient := &http.Client{Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
		if r.URL.Path != "/chains" {
			t.Fatalf("path = %q", r.URL.Path)
		}
		if got := r.URL.Query().Get("includeChains"); got != "1,8453" {
			t.Fatalf("includeChains = %q", got)
		}
		return newJSONResponse(http.StatusOK, ChainsResponse{}), nil
	})}

	client, err := NewClientWithResponses("https://example.test", WithHTTPClient(httpClient))
	if err != nil {
		t.Fatal(err)
	}
	includeChains := "1,8453"
	if _, err := client.GetChainsWithResponse(context.Background(), &GetChainsParams{
		IncludeChains: &includeChains,
	}); err != nil {
		t.Fatal(err)
	}
}

func TestGetRequestsV3BuildsAuthenticatedRequestAndDecodesResponse(t *testing.T) {
	t.Parallel()

	httpClient := &http.Client{Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
		if r.Method != http.MethodGet {
			t.Fatalf("method = %q", r.Method)
		}
		if r.URL.Path != "/requests/v3" {
			t.Fatalf("path = %q, want /requests/v3", r.URL.Path)
		}
		if got := r.Header.Get("x-api-key"); got != "test-key" {
			t.Fatalf("api key header = %q", got)
		}
		if got := r.URL.Query().Get("term"); got != "0xrequest-or-tx" {
			t.Fatalf("term = %q", got)
		}
		if got := r.URL.Query().Get("includeTotal"); got != "true" {
			t.Fatalf("includeTotal = %q", got)
		}
		if got := r.URL.Query().Get("status"); got != "depositing" {
			t.Fatalf("status = %q", got)
		}

		return newJSONResponse(http.StatusOK, map[string]any{
			"requests": []map[string]any{{
				"id":       "0xrequest",
				"status":   "submitted",
				"sender":   "0xsender",
				"features": []string{"app_fees"},
				"data": map[string]any{
					"failReason": nil,
					"inTxs": []map[string]any{{
						"txHash": "0xdeposit",
						"status": "success",
					}},
				},
			}},
			"total": 1,
		}), nil
	})}

	client, err := NewClientWithResponses(
		"https://example.test",
		WithHTTPClient(httpClient),
		WithRequestEditorFn(APIKeyEditor("test-key")),
	)
	if err != nil {
		t.Fatal(err)
	}

	resp, err := client.GetRequestsV3WithResponse(context.Background(), &GetRequestsV3Params{
		Term:         ptr("0xrequest-or-tx"),
		IncludeTotal: ptr(true),
		Status:       ptr(RequestFilterStatusDepositing),
	})
	if err != nil {
		t.Fatal(err)
	}
	if resp.JSON200 == nil || len(resp.JSON200.Requests) != 1 {
		t.Fatalf("JSON200 = %#v", resp.JSON200)
	}
	request := resp.JSON200.Requests[0]
	if request.Status == nil || *request.Status != RequestStatusSubmitted {
		t.Fatalf("status = %#v", request.Status)
	}
	if request.Data == nil || len(request.Data.InTxs) != 1 || request.Data.InTxs[0].TxHash == nil || *request.Data.InTxs[0].TxHash != "0xdeposit" {
		t.Fatalf("data = %#v", request.Data)
	}
	if resp.JSON200.Total == nil || *resp.JSON200.Total != 1 {
		t.Fatalf("total = %#v", resp.JSON200.Total)
	}
}

func TestNon2xxResponseIsReturned(t *testing.T) {
	t.Parallel()

	httpClient := &http.Client{Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
		return newJSONResponse(http.StatusBadRequest, QuoteError{Message: ptr("invalid request")}), nil
	})}

	client, err := NewClientWithResponses("https://example.test", WithHTTPClient(httpClient))
	if err != nil {
		t.Fatal(err)
	}

	resp, err := client.GetQuoteWithResponse(context.Background(), QuoteRequest{
		User:                "0x0000000000000000000000000000000000000001",
		OriginChainID:       1,
		DestinationChainID:  8453,
		OriginCurrency:      "0x0000000000000000000000000000000000000000",
		DestinationCurrency: "0x0000000000000000000000000000000000000000",
		Amount:              "1000000000000000000",
		TradeType:           TradeTypeEXACTINPUT,
	})
	if err != nil {
		t.Fatal(err)
	}
	if resp.StatusCode() != http.StatusBadRequest {
		t.Fatalf("status = %d", resp.StatusCode())
	}
	if resp.JSON400 == nil || resp.JSON400.Message == nil || *resp.JSON400.Message != "invalid request" {
		t.Fatalf("JSON400 = %#v", resp.JSON400)
	}
	if !strings.Contains(string(resp.Body), "invalid request") {
		t.Fatalf("body = %q", resp.Body)
	}
}

func ptr[T any](v T) *T {
	return &v
}
