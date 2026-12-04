package promotion

import (
	"time"

	"github.com/inttegro/inttegro-sdk-go/v14/coupon"
	"github.com/inttegro/inttegro-sdk-go/v14/customdata"
	"github.com/inttegro/inttegro-sdk-go/v14/discount"
)

type Schedule struct {
	StartsAt   time.Time `json:"starts_at"`
	EndsAt     time.Time `json:"ends_at"`
	Visibility string    `json:"visibility"`
}

type Target struct {
	ID string `json:"id"`
}

type Promotion struct {
	ID                  string            `json:"id"`
	Type                string            `json:"type"`
	Coupon              *Target           `json:"coupon,omitempty"`
	Discount            *Target           `json:"discount,omitempty"`
	Profile             coupon.Profile    `json:"profile"`
	Schedule            Schedule          `json:"schedule"`
	Activation          map[string]string `json:"activation"`
	Priority            int               `json:"priority"`
	Status              string            `json:"status"`
	CustomData          *customdata.Data  `json:"custom_data,omitempty"`
	ScheduleAdjustments []map[string]any  `json:"schedule_adjustments,omitempty"`
	CreatedAt           time.Time         `json:"created_at"`
	UpdatedAt           *time.Time        `json:"updated_at,omitempty"`
	FirstActivatedAt    *time.Time        `json:"first_activated_at,omitempty"`
	ActivatedAt         *time.Time        `json:"activated_at,omitempty"`
	DeactivatedAt       *time.Time        `json:"deactivated_at,omitempty"`
	ArchivedAt          *time.Time        `json:"archived_at,omitempty"`
}

type Page struct {
	Number    int                 `json:"number"`
	Size      int                 `json:"size"`
	Promos    []Promotion         `json:"promos"`
	Coupons   []coupon.Coupon     `json:"coupons"`
	Discounts []discount.Discount `json:"discounts"`
}
