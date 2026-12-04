package coupon

import (
	"context"

	"github.com/inttegro/inttegro-sdk-go/v14/internal/transport"
	"github.com/inttegro/inttegro-sdk-go/v14/request"
)

type Service struct{ client transport.Client }

func (s *Service) Create(ctx context.Context, params CreateParams, opts ...request.Option) (*Coupon, error) {
	return s.write(ctx, "/coupons/create", params, opts...)
}

func (s *Service) Lookup(ctx context.Context, couponID string) (*Coupon, error) {
	var resp struct {
		Coupon Coupon `json:"coupon"`
	}
	if err := s.client.Do(ctx, "POST", "/coupons/lookup", ActionParams{CouponID: couponID}, &resp); err != nil {
		return nil, err
	}
	return &resp.Coupon, nil
}

func (s *Service) Update(ctx context.Context, params UpdateParams, opts ...request.Option) (*Coupon, error) {
	return s.write(ctx, "/coupons/update", params, opts...)
}

func (s *Service) Page(ctx context.Context, params PageParams) (*Page, error) {
	var resp struct {
		Page Page `json:"page"`
	}
	if err := s.client.Do(ctx, "POST", "/coupons/page", params, &resp); err != nil {
		return nil, err
	}
	return &resp.Page, nil
}

func (s *Service) Archive(ctx context.Context, couponID string, opts ...request.Option) (*Coupon, error) {
	return s.write(ctx, "/coupons/archive", ActionParams{CouponID: couponID}, opts...)
}

func (s *Service) write(ctx context.Context, path string, params any, opts ...request.Option) (*Coupon, error) {
	var resp struct {
		Coupon Coupon `json:"coupon"`
	}
	if err := s.client.DoJSON(ctx, path, params, request.Apply(opts), &resp); err != nil {
		return nil, err
	}
	return &resp.Coupon, nil
}

func NewService(client transport.Client) *Service { return &Service{client: client} }
