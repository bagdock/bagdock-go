package bagdock

import (
	"context"
	"fmt"
)

type MarketplaceService struct {
	client *Client
}

func (s *MarketplaceService) Search(ctx context.Context) (*PaginatedResponse[map[string]any], error) {
	var result PaginatedResponse[map[string]any]
	err := s.client.do(ctx, "GET", "/marketplace/search", nil, &result)
	return &result, err
}

func (s *MarketplaceService) GetListing(ctx context.Context, id string) (map[string]any, error) {
	var result map[string]any
	err := s.client.do(ctx, "GET", fmt.Sprintf("/marketplace/listings/%s", id), nil, &result)
	return result, err
}

func (s *MarketplaceService) CreateRental(ctx context.Context, data map[string]any) (map[string]any, error) {
	var result map[string]any
	err := s.client.do(ctx, "POST", "/marketplace/rentals", data, &result)
	return result, err
}

func (s *MarketplaceService) GetRental(ctx context.Context, id string) (map[string]any, error) {
	var result map[string]any
	err := s.client.do(ctx, "GET", fmt.Sprintf("/marketplace/rentals/%s", id), nil, &result)
	return result, err
}
