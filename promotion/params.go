package promotion

import (
	"time"

	"github.com/inttegro/inttegro-sdk-go/v14/coupon"
	"github.com/inttegro/inttegro-sdk-go/v14/customdata"
)

type ScheduleParams struct {
	StartsAt   time.Time  `json:"starts_at"`
	EndsAt     *time.Time `json:"ends_at,omitempty"`
	Visibility string     `json:"visibility"`
}

type CreateParams struct {
	Type       string            `json:"type"`
	Coupon     *Target           `json:"coupon,omitempty"`
	Discount   *Target           `json:"discount,omitempty"`
	Profile    coupon.Profile    `json:"profile"`
	Schedule   ScheduleParams    `json:"schedule"`
	Activation map[string]string `json:"activation"`
	Priority   int               `json:"priority"`
	CustomData *customdata.Input `json:"custom_data,omitempty"`
}

type UpdateParams struct {
	PromoID    string            `json:"promo_id"`
	Profile    *coupon.Profile   `json:"profile,omitempty"`
	Schedule   *ScheduleParams   `json:"schedule,omitempty"`
	Activation map[string]string `json:"activation,omitempty"`
	Priority   *int              `json:"priority,omitempty"`
	CustomData *customdata.Input `json:"custom_data,omitempty"`
}

type PageParams struct {
	PageNumber     int    `json:"page_number"`
	PageSize       int    `json:"page_size,omitempty"`
	IncludeTargets bool   `json:"include_targets,omitempty"`
	TargetType     string `json:"target_type,omitempty"`
	TargetID       string `json:"target_id,omitempty"`
}

type ActionParams struct {
	PromoID string `json:"promo_id"`
}

type AdjustScheduleParams struct {
	PromoID string    `json:"promo_id"`
	EndsAt  time.Time `json:"ends_at"`
	Reason  string    `json:"reason,omitempty"`
}
