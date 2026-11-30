package payout

import "time"

type ScheduleParams struct {
	DestinationID string     `json:"destination_id"`
	ExecuteAfter  *time.Time `json:"execute_after,omitempty"`
	MaxAmount     int64      `json:"max_amount,omitempty"`
	Reference     string     `json:"reference"`
}

// PayoutPageParams specifies pagination for listing payouts.
type PageParams struct {
	// PageNumber is the page to retrieve (optional, default: 1).
	// Pages are 1-indexed.
	PageNumber int `json:"page_number"`

	// PageSize is the number of payouts per page (optional, default: 256).
	// Maximum 256.
	PageSize int `json:"page_size,omitempty"`
}

// AmountRangeInput is an inclusive GHS payout range expressed in pesewas.
type AmountRangeInput struct {
	Min int64 `json:"min"`
	Max int64 `json:"max"`
}

// AmountLimitsInput is the closed currency-specific payout-limit input.
type AmountLimitsInput struct {
	GHS AmountRangeInput `json:"ghs"`
}

// LimitsInput contains typed payout amount limits.
type LimitsInput struct {
	Amount AmountLimitsInput `json:"amount"`
}

// SetLimitsParams is the complete request for setting payout limits.
type SetLimitsParams struct {
	Limits LimitsInput `json:"limits"`
}

// BTAgingSpecID identifies a supported balance-transaction aging rule.
type BTAgingSpecID string

const (
	BTAgingSpecIDImmediate BTAgingSpecID = "bt_aging_spec_immediate"
	BTAgingSpecID24Hourly  BTAgingSpecID = "bt_aging_spec_24_hourly"
	BTAgingSpecID48Hourly  BTAgingSpecID = "bt_aging_spec_48_hourly"
	BTAgingSpecID168Hourly BTAgingSpecID = "bt_aging_spec_168_hourly"
)

// BTAgingSpecSelection selects the payout aging rule by its stable ID.
type BTAgingSpecSelection struct {
	ID BTAgingSpecID `json:"id"`
}

// SetBTAgingSpecParams is the complete request for setting payout aging.
type SetBTAgingSpecParams struct {
	BTAgingSpec BTAgingSpecSelection `json:"bt_aging_spec"`
}
