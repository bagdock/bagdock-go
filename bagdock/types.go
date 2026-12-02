package bagdock

import "fmt"

// ApiError is the error every non-2xx response decodes into.
type ApiError struct {
	StatusCode int    `json:"-"`
	Code       string `json:"code"`
	Message    string `json:"message"`
	RequestID  string `json:"request_id,omitempty"`
}

func (e *ApiError) Error() string {
	return fmt.Sprintf("bagdock: %d %s — %s", e.StatusCode, e.Code, e.Message)
}

// PaginatedResponse is the list envelope every list endpoint returns:
// {"object": "list", "data": [...], "has_more": bool}.
type PaginatedResponse[T any] struct {
	Object     string `json:"object"`
	Data       []T    `json:"data"`
	HasMore    bool   `json:"has_more"`
	TotalCount *int   `json:"total_count,omitempty"`
}
