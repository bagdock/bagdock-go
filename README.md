```
  ----++                                ----++                    ---+++     
  ---+++                                ---++                     ---++      
 ----+---     -----     ---------  --------++ ------     -----   ----++----- 
 ---------+ --------++----------++--------+++--------+ --------++---++---++++
 ---+++---++ ++++---++---+++---++---+++---++---+++---++---++---++------++++  
----++ ---++--------++---++----++---++ ---++---++ ---+---++     -------++    
----+----+---+++---++---++----++---++----++---++---+++--++ --------+---++   
---------++--------+++--------+++--------++ -------+++ -------++---++----++  
 +++++++++   +++++++++- +++---++   ++++++++    ++++++    ++++++  ++++  ++++  
                     --------+++                                             
                       +++++++                                               
```

# bagdock-go

The official Go SDK for the Bagdock API — manage facilities, contacts, tenancies, invoices, marketplace listings, and loyalty programs with idiomatic Go error handling.

[![Go Reference](https://pkg.go.dev/badge/github.com/bagdock/bagdock-go.svg)](https://pkg.go.dev/github.com/bagdock/bagdock-go)
[![License: MIT](https://img.shields.io/badge/License-MIT-blue.svg)](LICENSE)

## Install

```bash
go get github.com/bagdock/bagdock-go
```

## Quick start

```go
package main

import (
    "context"
    "fmt"
    "os"

    bagdock "github.com/bagdock/bagdock-go/bagdock"
)

func main() {
    client := bagdock.New(os.Getenv("BAGDOCK_API_KEY"))

    facilities, err := client.Operator.ListFacilities(context.Background())
    if err != nil {
        panic(err)
    }
    fmt.Printf("Found %d facilities\n", len(facilities.Data))
}
```

## API reference

### `client.Operator`

| Method | Description |
|--------|-------------|
| `ListFacilities(ctx)` | List facilities |
| `GetFacility(ctx, id)` | Get a facility |
| `ListContacts(ctx)` | List contacts |
| `CreateContact(ctx, data)` | Create a contact |
| `ListListings(ctx)` | List listings |
| `ListTenancies(ctx)` | List tenancies |
| `ListUnits(ctx)` | List units |
| `ListInvoices(ctx)` | List invoices |

### `client.Marketplace`

| Method | Description |
|--------|-------------|
| `Search(ctx)` | Search marketplace locations |
| `GetListing(ctx, id)` | Get a listing |
| `CreateRental(ctx, data)` | Create a rental |
| `GetRental(ctx, id)` | Get a rental |

### `client.Loyalty`

| Method | Description |
|--------|-------------|
| `ListMembers(ctx)` | List loyalty members |
| `GetMember(ctx, id)` | Get a member |
| `AwardPoints(ctx, data)` | Award points |
| `ListRewards(ctx)` | List rewards |

## Error handling

```go
result, err := client.Operator.GetFacility(ctx, "fac_nonexistent")
if err != nil {
    var apiErr *bagdock.ApiError
    if errors.As(err, &apiErr) {
        fmt.Printf("API error %d: %s — %s\n", apiErr.StatusCode, apiErr.Code, apiErr.Message)
    }
}
```

## Authentication

The SDK supports three authentication modes: API keys, OAuth access tokens, and OAuth2 client credentials.

### API key

```go
client := bagdock.New("sk_live_...")
```

### OAuth access token

```go
client := bagdock.NewWithAccessToken("eyJhbGciOiJSUzI1NiIs...")
```

### Client credentials

```go
client := bagdock.NewWithClientCredentials(
    "oac_your_client_id",
    "bdok_secret_your_secret",
    []string{"facilities:read", "contacts:read"},
    nil, // default endpoints
)
```

### OAuth2 helpers

These helpers support authorization code (with PKCE) and device code flows. They are also useful for **connect webviews** in external integrations—such as access control, security, and insurance—where you need to obtain tokens without embedding long-lived secrets in user-facing code.

```go
import (
    "context"
    "fmt"

    bagdock "github.com/bagdock/bagdock-go/bagdock"
)

ctx := context.Background()

pkce, _ := bagdock.GeneratePKCE()
url := bagdock.BuildAuthorizeURL("oac_...", "https://your-app.com/callback", pkce.CodeChallenge, "openid contacts:read", "", nil)

tokens, _ := bagdock.ExchangeCode(ctx, "oac_...", code, redirectURI, pkce.CodeVerifier, "", nil)

device, _ := bagdock.DeviceAuthorize(ctx, "bagdock-cli", "developer:read", nil)
fmt.Printf("Open %s and enter: %s\n", device.VerificationURI, device.UserCode)
deviceTokens, _ := bagdock.PollDeviceToken(ctx, "bagdock-cli", device.DeviceCode, device.Interval, 600, nil)
```

## Configuration

| Option | Type | Default | Description |
|--------|------|---------|-------------|
| `bagdock.New(apiKey)` | `string` | — | API key client |
| `bagdock.NewWithAccessToken(token)` | `string` | — | OAuth access token client |
| `bagdock.NewWithClientCredentials(clientID, clientSecret, scopes, endpoints)` | `string`, `string`, `[]string`, `*Endpoints` | `nil` endpoints = defaults | OAuth2 client credentials client |
| `WithBaseURL(url)` | `ClientOption` | `https://api.bagdock.com/api/v1` | API base URL |
| `WithTimeout(d)` | `ClientOption` | `30s` | Request timeout |
| `WithHTTPClient(c)` | `ClientOption` | Default | Custom HTTP client |

## Documentation

- [Full documentation](https://bagdock.com/docs)
- [Go SDK quickstart](https://bagdock.com/docs/sdks/go)
- [API reference](https://bagdock.com/docs/api)
- [OAuth2 / OIDC guide](https://bagdock.com/docs/auth/oauth2)

## License

MIT — see [LICENSE](LICENSE)
