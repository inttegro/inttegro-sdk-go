package discount

import (
	"time"

	"github.com/inttegro/inttegro-sdk-go/v15/coupon"
	"github.com/inttegro/inttegro-sdk-go/v15/customdata"
)

type Discount struct {
	ID         string           `json:"id"`
	Profile    coupon.Profile   `json:"profile"`
	Reference  string           `json:"reference,omitempty"`
	Conditions []map[string]any `json:"conditions"`
	AppliesTo  []map[string]any `json:"applies_to"`
	Benefit    map[string]any   `json:"benefit"`
	Active     bool             `json:"active"`
	CustomData *customdata.Data `json:"custom_data,omitempty"`
	CreatedAt  time.Time        `json:"created_at"`
	UpdatedAt  *time.Time       `json:"updated_at,omitempty"`
	ArchivedAt *time.Time       `json:"archived_at,omitempty"`
}

type Page struct {
	Number    int        `json:"number"`
	Size      int        `json:"size"`
	Discounts []Discount `json:"discounts"`
}
