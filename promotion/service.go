package promotion

import (
	"context"

	"github.com/inttegro/inttegro-sdk-go/v14/internal/transport"
	"github.com/inttegro/inttegro-sdk-go/v14/request"
)

type Service struct{ client transport.Client }

func (s *Service) Create(ctx context.Context, params CreateParams, opts ...request.Option) (*Promotion, error) {
	return s.write(ctx, "/promos/create", params, opts...)
}
func (s *Service) Lookup(ctx context.Context, promoID string) (*Promotion, error) {
	var resp struct {
		Promo Promotion `json:"promo"`
	}
	if err := s.client.Do(ctx, "POST", "/promos/lookup", ActionParams{PromoID: promoID}, &resp); err != nil {
		return nil, err
	}
	return &resp.Promo, nil
}
func (s *Service) Update(ctx context.Context, params UpdateParams, opts ...request.Option) (*Promotion, error) {
	return s.write(ctx, "/promos/update", params, opts...)
}
func (s *Service) Page(ctx context.Context, params PageParams) (*Page, error) {
	var resp struct {
		Page Page `json:"page"`
	}
	if err := s.client.Do(ctx, "POST", "/promos/page", params, &resp); err != nil {
		return nil, err
	}
	return &resp.Page, nil
}
func (s *Service) Activate(ctx context.Context, promoID string, opts ...request.Option) (*Promotion, error) {
	return s.write(ctx, "/promos/activate", ActionParams{PromoID: promoID}, opts...)
}
func (s *Service) Deactivate(ctx context.Context, promoID string, opts ...request.Option) (*Promotion, error) {
	return s.write(ctx, "/promos/deactivate", ActionParams{PromoID: promoID}, opts...)
}
func (s *Service) AdjustSchedule(ctx context.Context, params AdjustScheduleParams, opts ...request.Option) (*Promotion, error) {
	return s.write(ctx, "/promos/adjust_schedule", params, opts...)
}
func (s *Service) Archive(ctx context.Context, promoID string, opts ...request.Option) (*Promotion, error) {
	return s.write(ctx, "/promos/archive", ActionParams{PromoID: promoID}, opts...)
}
func (s *Service) write(ctx context.Context, path string, params any, opts ...request.Option) (*Promotion, error) {
	var resp struct {
		Promo Promotion `json:"promo"`
	}
	if err := s.client.DoJSON(ctx, path, params, request.Apply(opts), &resp); err != nil {
		return nil, err
	}
	return &resp.Promo, nil
}
func NewService(client transport.Client) *Service { return &Service{client: client} }
