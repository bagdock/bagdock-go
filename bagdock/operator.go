package bagdock

import (
	"context"
	"fmt"
)

type OperatorService struct {
	client *Client
}

func (s *OperatorService) ListFacilities(ctx context.Context) (*PaginatedResponse[map[string]any], error) {
	var result PaginatedResponse[map[string]any]
	err := s.client.do(ctx, "GET", "/operator/facilities", nil, &result)
	return &result, err
}

func (s *OperatorService) GetFacility(ctx context.Context, id string) (map[string]any, error) {
	var result map[string]any
	err := s.client.do(ctx, "GET", fmt.Sprintf("/operator/facilities/%s", id), nil, &result)
	return result, err
}

func (s *OperatorService) ListContacts(ctx context.Context) (*PaginatedResponse[map[string]any], error) {
	var result PaginatedResponse[map[string]any]
	err := s.client.do(ctx, "GET", "/operator/contacts", nil, &result)
	return &result, err
}

func (s *OperatorService) CreateContact(ctx context.Context, data map[string]any) (map[string]any, error) {
	var result map[string]any
	err := s.client.do(ctx, "POST", "/operator/contacts", data, &result)
	return result, err
}

func (s *OperatorService) ListListings(ctx context.Context) (*PaginatedResponse[map[string]any], error) {
	var result PaginatedResponse[map[string]any]
	err := s.client.do(ctx, "GET", "/operator/listings", nil, &result)
	return &result, err
}

func (s *OperatorService) ListTenancies(ctx context.Context) (*PaginatedResponse[map[string]any], error) {
	var result PaginatedResponse[map[string]any]
	err := s.client.do(ctx, "GET", "/operator/tenancies", nil, &result)
	return &result, err
}

func (s *OperatorService) ListUnits(ctx context.Context) (*PaginatedResponse[map[string]any], error) {
	var result PaginatedResponse[map[string]any]
	err := s.client.do(ctx, "GET", "/operator/units", nil, &result)
	return &result, err
}

func (s *OperatorService) ListInvoices(ctx context.Context) (*PaginatedResponse[map[string]any], error) {
	var result PaginatedResponse[map[string]any]
	err := s.client.do(ctx, "GET", "/operator/invoices", nil, &result)
	return &result, err
}
