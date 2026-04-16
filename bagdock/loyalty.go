package bagdock

import (
	"context"
	"fmt"
)

type LoyaltyService struct {
	client *Client
}

func (s *LoyaltyService) ListMembers(ctx context.Context) (*PaginatedResponse[map[string]any], error) {
	var result PaginatedResponse[map[string]any]
	err := s.client.do(ctx, "GET", "/loyalty/members", nil, &result)
	return &result, err
}

func (s *LoyaltyService) GetMember(ctx context.Context, id string) (map[string]any, error) {
	var result map[string]any
	err := s.client.do(ctx, "GET", fmt.Sprintf("/loyalty/members/%s", id), nil, &result)
	return result, err
}

func (s *LoyaltyService) AwardPoints(ctx context.Context, data map[string]any) (map[string]any, error) {
	var result map[string]any
	err := s.client.do(ctx, "POST", "/loyalty/points/award", data, &result)
	return result, err
}

func (s *LoyaltyService) ListRewards(ctx context.Context) (*PaginatedResponse[map[string]any], error) {
	var result PaginatedResponse[map[string]any]
	err := s.client.do(ctx, "GET", "/loyalty/rewards", nil, &result)
	return &result, err
}
