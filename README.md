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

## Configuration

| Option | Type | Default | Description |
|--------|------|---------|-------------|
| `apiKey` | `string` | — | **Required.** Your Bagdock API key |
| `WithBaseURL(url)` | `ClientOption` | `https://api.bagdock.com/api/v1` | API base URL |
| `WithTimeout(d)` | `ClientOption` | `30s` | Request timeout |
| `WithHTTPClient(c)` | `ClientOption` | Default | Custom HTTP client |

## License

MIT — see [LICENSE](LICENSE)
