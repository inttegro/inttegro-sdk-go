package coupon

import (
	"github.com/inttegro/inttegro-sdk-go/v15/customdata"
	"github.com/inttegro/inttegro-sdk-go/v15/money"
)

type AmountOffParams struct {
	Amount money.AmountParams `json:"amount"`
}

type BenefitParams struct {
	Type       string           `json:"type"`
	PercentOff *PercentOff      `json:"percent_off,omitempty"`
	AmountOff  *AmountOffParams `json:"amount_off,omitempty"`
}

type CreateParams struct {
	Code          string            `json:"code"`
	Profile       Profile           `json:"profile"`
	Benefits      []BenefitParams   `json:"benefits"`
	PromoDefaults PromoDefaults     `json:"promo_defaults"`
	Reference     string            `json:"reference,omitempty"`
	CustomData    *customdata.Input `json:"custom_data,omitempty"`
}

type UpdateParams struct {
	CouponID      string         `json:"coupon_id"`
	Profile       *Profile       `json:"profile,omitempty"`
	Reference     *string        `json:"reference,omitempty"`
	PromoDefaults *PromoDefaults `json:"promo_defaults,omitempty"`
}

type PageParams struct {
	PageNumber int `json:"page_number"`
	PageSize   int `json:"page_size,omitempty"`
}

type ActionParams struct {
	CouponID string `json:"coupon_id"`
}
