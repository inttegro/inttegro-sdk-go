package inttegro

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"reflect"
	"testing"

	"github.com/inttegro/inttegro-sdk-go/v15/balancetransaction"
	"github.com/inttegro/inttegro-sdk-go/v15/payment"
)

func TestBalanceTransactionPageSendsPaginationDefaults(t *testing.T) {
	tests := []struct {
		name   string
		params balancetransaction.PageParams
		want   map[string]any
	}{
		{
			name: "zero value",
			want: map[string]any{"page_number": float64(1), "page_size": float64(20)},
		},
		{
			name:   "page size only",
			params: balancetransaction.PageParams{PageSize: 256},
			want:   map[string]any{"page_number": float64(1), "page_size": float64(256)},
		},
		{
			name:   "page number only",
			params: balancetransaction.PageParams{PageNumber: 4},
			want:   map[string]any{"page_number": float64(4), "page_size": float64(20)},
		},
		{
			name:   "explicit values",
			params: balancetransaction.PageParams{PageNumber: 7, PageSize: 64},
			want:   map[string]any{"page_number": float64(7), "page_size": float64(64)},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var got map[string]any
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.URL.Path != "/balance_transactions/page" {
					t.Fatalf("path = %q, want /balance_transactions/page", r.URL.Path)
				}
				if err := json.NewDecoder(r.Body).Decode(&got); err != nil {
					t.Fatalf("decode request: %v", err)
				}
				w.Header().Set("Content-Type", "application/json")
				_, _ = io.WriteString(w, `{"page":{"number":1,"size":0,"transactions":[]}}`)
			}))
			defer server.Close()

			client := NewClient("sk_test", WithBaseURL(server.URL))
			if _, err := client.BalanceTransactions.Page(context.Background(), tt.params); err != nil {
				t.Fatalf("Page() error = %v", err)
			}
			if !reflect.DeepEqual(got, tt.want) {
				t.Fatalf("outgoing JSON = %#v, want %#v", got, tt.want)
			}
		})
	}
}

func TestBalanceTransactionDeserializesSemanticSources(t *testing.T) {
	tests := []struct {
		name       string
		body       string
		wantType   balancetransaction.Type
		wantSource string
	}{
		{
			name:       "payment",
			body:       `{"id":"bt_payment","type":"payment","payment_id":"py_123","order_id":"or_123","amount":{"currency":"GHS","value":2500,"available":1500,"pending":1000,"spent":0},"available_amount":{"currency":"GHS","value":1500},"pending_amount":{"currency":"GHS","value":1000},"spent_amount":{"currency":"GHS","value":0},"allocations":[{"id":"bta_123","type":"payout","status":"pending","payout":{"id":"po_123","amount":{"currency":"GHS","value":1000}},"created_at":"2026-08-31T12:01:00Z","updated_at":"2026-08-31T12:01:00Z"}],"created_at":"2026-08-31T12:00:00Z"}`,
			wantType:   balancetransaction.TypePayment,
			wantSource: "py_123",
		},
		{
			name:       "refund",
			body:       `{"id":"bt_refund","type":"refund","refund_id":"rf_123","order_id":"or_123","amount":{"currency":"GHS","value":500},"created_at":"2026-08-31T12:01:00Z"}`,
			wantType:   balancetransaction.TypeRefund,
			wantSource: "rf_123",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var txn balancetransaction.BalanceTransaction
			if err := json.Unmarshal([]byte(tt.body), &txn); err != nil {
				t.Fatalf("unmarshal balance transaction: %v", err)
			}
			if txn.Type != tt.wantType {
				t.Fatalf("type = %q, want %q", txn.Type, tt.wantType)
			}
			if sourceID, ok := txn.SourceID(); !ok || sourceID != tt.wantSource {
				t.Fatalf("SourceID() = (%q, %t), want (%q, true)", sourceID, ok, tt.wantSource)
			}
			if txn.ID == "" || txn.OrderID == "" || txn.Amount.Currency == "" || txn.CreatedAt.IsZero() {
				t.Fatalf("required fields were not decoded: %#v", txn)
			}
			if tt.name == "payment" {
				if txn.Amount.Available == nil || *txn.Amount.Available != 1500 {
					t.Fatalf("amount.available = %v, want 1500", txn.Amount.Available)
				}
				if txn.Amount.Spent == nil || *txn.Amount.Spent != 0 {
					t.Fatalf("amount.spent = %v, want present zero", txn.Amount.Spent)
				}
				if len(txn.Allocations) != 1 || txn.Allocations[0].Payout == nil {
					t.Fatalf("allocations were not decoded: %#v", txn.Allocations)
				}
				if txn.AvailableAmount == nil || txn.PendingAmount == nil || txn.SpentAmount == nil {
					t.Fatalf("allocation amounts were not decoded: %#v", txn)
				}
			}
		})
	}
}

func TestBalanceTransactionSourceIDRejectsContradictoryReferences(t *testing.T) {
	txn := balancetransaction.BalanceTransaction{
		Type:      balancetransaction.TypeRefund,
		PaymentID: "py_123",
		RefundID:  "rf_123",
	}
	if sourceID, ok := txn.SourceID(); ok || sourceID != "" {
		t.Fatalf("SourceID() = (%q, %t), want empty/false", sourceID, ok)
	}
}

func TestPaymentDeserializesCanonicalEmbeddedBalanceTransaction(t *testing.T) {
	var payment payment.Payment
	body := `{"id":"py_123","balance_transaction":{"id":"bt_payment","type":"payment","payment_id":"py_123","order_id":"or_123","amount":{"currency":"GHS","value":2500},"created_at":"2026-08-31T12:00:00Z"}}`
	if err := json.Unmarshal([]byte(body), &payment); err != nil {
		t.Fatalf("unmarshal payment: %v", err)
	}
	if payment.BalanceTransaction == nil {
		t.Fatal("embedded balance transaction is nil")
	}
	if sourceID, ok := payment.BalanceTransaction.SourceID(); !ok || sourceID != payment.ID {
		t.Fatalf("embedded SourceID() = (%q, %t), want (%q, true)", sourceID, ok, payment.ID)
	}
}
