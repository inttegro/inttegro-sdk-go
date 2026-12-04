package discount

import (
	"github.com/inttegro/inttegro-sdk-go/v14/coupon"
	"github.com/inttegro/inttegro-sdk-go/v14/customdata"
)

type CreateParams struct {
	Profile    coupon.Profile    `json:"profile"`
	Conditions []map[string]any  `json:"conditions"`
	AppliesTo  []map[string]any  `json:"applies_to"`
	Benefit    map[string]any    `json:"benefit"`
	Reference  string            `json:"reference,omitempty"`
	CustomData *customdata.Input `json:"custom_data,omitempty"`
}

type CatalogTarget struct {
	Type string `json:"type"`
	ID   string `json:"id"`
}

type UpdateParams struct {
	DiscountID          string          `json:"discount_id"`
	Profile             *coupon.Profile `json:"profile,omitempty"`
	Reference           *string         `json:"reference,omitempty"`
	AssignCatalogTarget *CatalogTarget  `json:"assign_catalog_target,omitempty"`
}

type PageParams struct {
	PageNumber int `json:"page_number"`
	PageSize   int `json:"page_size,omitempty"`
}

type ActionParams struct {
	DiscountID string `json:"discount_id"`
}
