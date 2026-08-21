# Relay Go SDK

Go SDK generated from the local `openapi.yaml` for the Relay API.

The specification is aligned with the public Relay documentation and its
published OpenAPI schema. The Requests API uses `GET /requests/v3`; the
deprecated `GET /requests/v2` operation is not generated.

## Usage

```go
package main

import (
	"context"
	"log"

	relaydex "github.com/kieran091/relaydex"
)

func main() {
	client, err := relaydex.NewClientWithResponses(
		relaydex.ProductionURL,
		relaydex.WithRequestEditorFn(relaydex.APIKeyEditor("YOUR_RELAY_API_KEY")),
	)
	if err != nil {
		log.Fatal(err)
	}

	quote, err := client.GetQuoteWithResponse(context.Background(), relaydex.QuoteRequest{
		User:                "0x0000000000000000000000000000000000000001",
		OriginChainID:       1,
		DestinationChainID:  8453,
		OriginCurrency:      "0x0000000000000000000000000000000000000000",
		DestinationCurrency: "0x0000000000000000000000000000000000000000",
		Amount:              "1000000000000000000",
		TradeType:           relaydex.TradeTypeEXACTINPUT,
	})
	if err != nil {
		log.Fatal(err)
	}
	if quote.JSON200 == nil {
		log.Fatalf("quote failed with status %d: %s", quote.StatusCode(), quote.Body)
	}
	log.Println(len(quote.JSON200.Steps))
}
```

## Configuration

```go
client, err := relaydex.NewClientWithResponses(
	relaydex.TestnetURL,
	relaydex.WithRequestEditorFn(relaydex.APIKeyEditor("YOUR_RELAY_API_KEY")),
	relaydex.WithRequestEditorFn(relaydex.UserAgentEditor("my-app/1.0")),
)
```

## Requests v3

Requests v3 requires an API key. Configure it once with `APIKeyEditor`, then
use the generated filter parameters:

```go
includeTotal := true
term := "0xtransaction-or-request-id"

requests, err := client.GetRequestsV3WithResponse(ctx, &relaydex.GetRequestsV3Params{
	Term:         &term,
	IncludeTotal: &includeTotal,
})
if err != nil {
	log.Fatal(err)
}
if requests.JSON200 == nil {
	log.Fatalf("requests failed with status %d: %s", requests.StatusCode(), requests.Body)
}
```

Requests v3 is a breaking replacement for v2. Notable response changes include
`inTxs[].hash`/`outTxs[].hash` becoming `txHash`, `submitted` and `depositing`
statuses, consolidated route/fee/app-fee data, and nullable failure reasons.
See Relay's [migration guide](https://docs.relay.link/references/api/api_guides/migrating-to-requests-v3)
for the complete field mapping and sunset timeline.

The generated `ClientWithResponses` returns response wrappers containing the
HTTP status, raw body, and typed JSON fields such as `JSON200` when the response
matches a schema.

## Regenerating

After updating `openapi.yaml`, regenerate the SDK with:

```sh
go tool oapi-codegen -config oapi-codegen.yaml openapi.yaml
go test ./...
```

The generator is pinned in `go.mod` via Go's tool dependency support.
