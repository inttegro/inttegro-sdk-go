package inttegro

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"testing"

	"github.com/inttegro/inttegro-sdk-go/v14/payout"
)

func TestPayoutsUseCanonicalTypedContracts(t *testing.T) {
	var setDestinationsBody struct {
		Destinations payout.Destinations `json:"destinations"`
	}
	var setLimitsBody payout.SetLimitsParams
	var setBTAgingSpecBody payout.SetBTAgingSpecParams
	client, close := newTestClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case "/payouts/set_destinations":
			if err := json.NewDecoder(r.Body).Decode(&setDestinationsBody); err != nil {
				t.Fatalf("decode set destinations request: %v", err)
			}
			_, _ = io.WriteString(w, `{"settings":{"destinations":{"ghs":"fa_ghs"},"id":"ps_123","limits":{"amount":{"ghs":{"min":{"value":25000},"max":{"value":9999999}}}}}}`)
		case "/payouts/set_limits":
			if err := json.NewDecoder(r.Body).Decode(&setLimitsBody); err != nil {
				t.Fatalf("decode set limits request: %v", err)
			}
			_, _ = io.WriteString(w, `{"settings":{"limits":{"amount":{"ghs":{"min":{"value":25000},"max":{"value":500000}}}}}}`)
		case "/payouts/set_bt_aging_spec":
			if err := json.NewDecoder(r.Body).Decode(&setBTAgingSpecBody); err != nil {
				t.Fatalf("decode set aging request: %v", err)
			}
			_, _ = io.WriteString(w, `{"settings":{"limits":{"amount":{"ghs":{"min":{"value":25000},"max":{"value":500000}}}}}}`)
		case "/payouts/settings":
			_, _ = io.WriteString(w, `{"settings":{"destinations":{"ghs":"fa_ghs"},"fx_enabled":true,"limits":{"amount":{"ghs":{"min":{"value":25000},"max":{"value":9999999}}}},"schedule":{"aging_spec":{"abide":"strict","public_id":"bt_aging_spec_168_hourly","label":"Seven days","t_plus":"168h"},"description":"Weekly payouts","interval":"weekly","name":"Weekly","schedule_on":"monday","type":"automatic"}}}`)
		case "/payouts/page":
			_, _ = io.WriteString(w, `{"page":{"number":1,"size":1,"payouts":[`+canonicalPayoutJSON+`]}}`)
		default:
			_, _ = io.WriteString(w, `{"payout":`+canonicalPayoutJSON+`}`)
		}
	}))
	if client == nil {
		return
	}
	defer close()

	ctx := context.Background()
	got, err := client.Payouts.Lookup(ctx, "po_123")
	if err != nil {
		t.Fatalf("Lookup() error = %v", err)
	}
	if got.Error == nil || got.Error.Type != "temporarily_unavailable" || got.Error.OccurredAt.IsZero() {
		t.Fatalf("typed payout error = %#v", got.Error)
	}
	if got.Status != payout.StatusFailed || got.Failure == nil ||
		got.Failure.Reason != payout.FailureReasonTemporarilyUnavailable || !got.Failure.Retryable {
		t.Fatalf("typed payout failure = %#v", got)
	}
	if len(got.BalanceTransactions) != 1 || got.BalanceTransactions[0].ID != "bt_123" ||
		got.BalanceTransactions[0].Amount.Value != 20000 ||
		got.BalanceTransactions[0].AllocatedAmount.Value != 12500 ||
		got.BalanceTransactions[0].Status != payout.BalanceTransactionStatusReserved {
		t.Fatalf("balance transactions = %#v", got.BalanceTransactions)
	}
	batch, _ := got.CustomData.Get("batch")
	if batch != "weekly" || got.SentAt == nil || got.FailedAt == nil {
		t.Fatalf("typed payout metadata/timestamps = %#v", got)
	}

	settings, err := client.Payouts.Settings(ctx)
	if err != nil {
		t.Fatalf("Settings() error = %v", err)
	}
	if settings.Destinations.GHS != "fa_ghs" || settings.Limits.Amount.GHS.Min.Value != 25000 || settings.Limits.Amount.GHS.Max.Value != 9999999 || settings.Schedule == nil || settings.Schedule.AgingSpec.PublicID != "bt_aging_spec_168_hourly" || settings.Schedule.AgingSpec.TPlus != "168h" {
		t.Fatalf("typed lookup settings = %#v", settings)
	}

	mutation, err := client.Payouts.SetDestinations(ctx, payout.Destinations{GHS: "fa_ghs"})
	if err != nil {
		t.Fatalf("SetDestinations() error = %v", err)
	}
	if setDestinationsBody.Destinations.GHS != "fa_ghs" || mutation.Destinations == nil || mutation.Destinations.GHS != "fa_ghs" || mutation.Limits.Amount.GHS.Min.Value != 25000 {
		t.Fatalf("typed destination request/response = %#v / %#v", setDestinationsBody, mutation)
	}

	limitsMutation, err := client.Payouts.SetLimits(ctx, payout.SetLimitsParams{Limits: payout.LimitsInput{Amount: payout.AmountLimitsInput{GHS: payout.AmountRangeInput{Min: 25000, Max: 500000}}}})
	if err != nil || setLimitsBody.Limits.Amount.GHS.Max != 500000 || limitsMutation.Limits.Amount.GHS.Max.Value != 500000 {
		t.Fatalf("typed limits request/response = %#v / %#v / %v", setLimitsBody, limitsMutation, err)
	}

	_, err = client.Payouts.SetBTAgingSpec(ctx, payout.SetBTAgingSpecParams{BTAgingSpec: payout.BTAgingSpecSelection{ID: payout.BTAgingSpecID48Hourly}})
	if err != nil || setBTAgingSpecBody.BTAgingSpec.ID != payout.BTAgingSpecID48Hourly {
		t.Fatalf("typed aging request = %#v / %v", setBTAgingSpecBody, err)
	}

	page, err := client.Payouts.Page(ctx, payout.PageParams{PageNumber: 1, PageSize: 256})
	if err != nil {
		t.Fatalf("Page() error = %v", err)
	}
	if page.Number != 1 || page.Size != 1 || len(page.Payouts) != 1 || page.Payouts[0].ID != "po_123" {
		t.Fatalf("typed payout page = %#v", page)
	}
}

const canonicalPayoutJSON = `{
  "amount":{"currency":"ghs","value":12500},
  "balance_transactions":[{"id":"bt_123","amount":{"currency":"ghs","value":20000},"allocated_amount":{"currency":"ghs","value":12500},"status":"reserved"}],
  "custom_data":{"batch":"weekly"},
  "destination_id":"fa_ghs",
  "error":{"cause":"temporarily_unavailable","message":"Payout processing was temporarily unavailable.","occurred_at":"2026-09-14T09:05:00Z","type":"temporarily_unavailable"},
  "execute_after":"2026-09-14T09:00:00Z",
  "failed_at":"2026-09-14T09:05:00Z",
  "failure":{"detail":"Payout processing was temporarily unavailable.","reason":"temporarily_unavailable","retryable":true},
  "id":"po_123",
  "initiated_at":"2026-09-14T08:55:00Z",
  "max_amount":{"currency":"ghs","value":12500},
  "sent_at":"2026-09-14T09:01:00Z",
  "status":"failed"
}`
