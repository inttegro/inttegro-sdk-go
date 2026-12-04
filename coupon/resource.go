package coupon

import (
	"time"

	"github.com/inttegro/inttegro-sdk-go/v14/customdata"
	"github.com/inttegro/inttegro-sdk-go/v14/money"
)

type Profile struct {
	Name  string `json:"name"`
	About string `json:"about,omitempty"`
}

type Duration struct {
	Value int    `json:"value"`
	Unit  string `json:"unit"`
}

type PromoDefaults struct {
	Duration Duration `json:"duration"`
}

type PercentOff struct {
	Percentage string `json:"percentage"`
}

type AmountOff struct {
	Amount money.Amount `json:"amount"`
}

type Benefit struct {
	Type       string      `json:"type"`
	PercentOff *PercentOff `json:"percent_off,omitempty"`
	AmountOff  *AmountOff  `json:"amount_off,omitempty"`
}

type Coupon struct {
	ID            string           `json:"id"`
	Code          string           `json:"code"`
	Profile       Profile          `json:"profile"`
	Reference     string           `json:"reference,omitempty"`
	Active        bool             `json:"active"`
	Benefits      []Benefit        `json:"benefits"`
	PromoDefaults PromoDefaults    `json:"promo_defaults"`
	CustomData    *customdata.Data `json:"custom_data,omitempty"`
	CreatedAt     time.Time        `json:"created_at"`
	UpdatedAt     *time.Time       `json:"updated_at,omitempty"`
	ArchivedAt    *time.Time       `json:"archived_at,omitempty"`
}

type Page struct {
	Number  int      `json:"number"`
	Size    int      `json:"size"`
	Coupons []Coupon `json:"coupons"`
}
