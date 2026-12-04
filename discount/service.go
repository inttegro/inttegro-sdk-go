package discount

import (
	"context"

	"github.com/inttegro/inttegro-sdk-go/v14/internal/transport"
	"github.com/inttegro/inttegro-sdk-go/v14/request"
)

type Service struct{ client transport.Client }

func (s *Service) Create(ctx context.Context, params CreateParams, opts ...request.Option) (*Discount, error) {
	return s.write(ctx, "/discounts/create", params, opts...)
}
func (s *Service) Lookup(ctx context.Context, discountID string) (*Discount, error) {
	var resp struct {
		Discount Discount `json:"discount"`
	}
	if err := s.client.Do(ctx, "POST", "/discounts/lookup", ActionParams{DiscountID: discountID}, &resp); err != nil {
		return nil, err
	}
	return &resp.Discount, nil
}
func (s *Service) Update(ctx context.Context, params UpdateParams, opts ...request.Option) (*Discount, error) {
	return s.write(ctx, "/discounts/update", params, opts...)
}
func (s *Service) Page(ctx context.Context, params PageParams) (*Page, error) {
	var resp struct {
		Page Page `json:"page"`
	}
	if err := s.client.Do(ctx, "POST", "/discounts/page", params, &resp); err != nil {
		return nil, err
	}
	return &resp.Page, nil
}
func (s *Service) Archive(ctx context.Context, discountID string, opts ...request.Option) (*Discount, error) {
	return s.write(ctx, "/discounts/archive", ActionParams{DiscountID: discountID}, opts...)
}
func (s *Service) write(ctx context.Context, path string, params any, opts ...request.Option) (*Discount, error) {
	var resp struct {
		Discount Discount `json:"discount"`
	}
	if err := s.client.DoJSON(ctx, path, params, request.Apply(opts), &resp); err != nil {
		return nil, err
	}
	return &resp.Discount, nil
}
func NewService(client transport.Client) *Service { return &Service{client: client} }
