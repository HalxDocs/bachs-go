package bachs

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"testing"
)

// These tests cover the error and alias branches added during the deep audit,
// so the new code paths are exercised rather than merely compiled.

func TestAuditNewAccountMethodsOnAPIError(t *testing.T) {
	c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
		io.WriteString(w, `{"detail":"boom","error_code":"INTERNAL_SERVER_ERROR"}`)
	})
	ctx := context.Background()

	if _, _, err := c.ConnectedAccounts.CreateLoginLink(ctx, "acct_1"); err == nil {
		t.Error("CreateLoginLink: want error")
	}
	if _, _, err := c.ConnectedAccounts.SendDashboardInvite(ctx, "acct_1"); err == nil {
		t.Error("SendDashboardInvite: want error")
	}
	if _, _, err := c.ConnectedAccounts.GetClosureCheck(ctx, "acct_1"); err == nil {
		t.Error("GetClosureCheck: want error")
	}
	if _, _, err := c.ConnectedAccounts.Delete(ctx, "acct_1", DeleteConnectedAccountRequest{}); err == nil {
		t.Error("Delete: want error")
	}
}

func TestAuditDashboardFeaturesMarshal(t *testing.T) {
	b, err := json.Marshal(DashboardFeatures{
		ViewPayments:            true,
		PayoutSchedule:          boolPtr(false),
		ManualPayouts:           boolPtr(true),
		ChangePayoutDestination: boolPtr(false),
		Refunds:                 boolPtr(true),
	})
	if err != nil {
		t.Fatal(err)
	}
	var got map[string]any
	if err := json.Unmarshal(b, &got); err != nil {
		t.Fatal(err)
	}
	if _, present := got["view_payments"]; present {
		t.Errorf("view_payments must not be sent: %s", b)
	}
	if len(got) != 4 || got["payout_schedule"] != false || got["refunds"] != true {
		t.Errorf("features = %s", b)
	}
}

func TestAuditPayoutAliasBranches(t *testing.T) {
	var badPayout Payout
	if err := json.Unmarshal([]byte(`{`), &badPayout); err == nil {
		t.Error("Payout.UnmarshalJSON: want malformed JSON error")
	}
	var badCreate CreateWithdrawalResponse
	if err := json.Unmarshal([]byte(`{`), &badCreate); err == nil {
		t.Error("CreateWithdrawalResponse.UnmarshalJSON: want malformed JSON error")
	}

	var p Payout
	if err := json.Unmarshal([]byte(`{"id":"pay_1"}`), &p); err != nil {
		t.Fatal(err)
	}
	if p.ID != "pay_1" || p.WithdrawalID != "pay_1" {
		t.Errorf("payout alias = %+v", p)
	}
	var p2 Payout
	if err := json.Unmarshal([]byte(`{"id":"pay_1","withdrawal_id":"wd_1"}`), &p2); err != nil {
		t.Fatal(err)
	}
	if p2.WithdrawalID != "wd_1" {
		t.Errorf("existing WithdrawalID overwritten: %+v", p2)
	}
	var r CreateWithdrawalResponse
	if err := json.Unmarshal([]byte(`{"id":"pay_1"}`), &r); err != nil {
		t.Fatal(err)
	}
	if r.ID != "pay_1" || r.WithdrawalID != "pay_1" {
		t.Errorf("response alias = %+v", r)
	}
}

func TestAuditMarshalCreateWithdrawalQuoteAndAlias(t *testing.T) {
	got := CreateWithdrawalRequest{
		PayoutDestinationID: "pd_legacy",
		QuoteID:             "pqt_1",
		Reference:           "ref-1",
		Metadata:            map[string]any{"k": "v"},
	}.marshalCreateWithdrawal()
	if got["destination"] != "pd_legacy" || got["quote_id"] != "pqt_1" {
		t.Errorf("request = %v", got)
	}
	if _, present := got["amount"]; present {
		t.Errorf("amount must be absent with a quote: %v", got)
	}
	if got["metadata"].(map[string]any)["k"] != "v" {
		t.Errorf("metadata = %v", got["metadata"])
	}
}

func TestAuditWithdrawalValidation(t *testing.T) {
	c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		t.Error("request should not reach the server")
	})
	ctx := context.Background()

	if _, _, err := c.Payouts.CreateWithdrawal(ctx, CreateWithdrawalRequest{Amount: "1.00"}); err == nil {
		t.Error("missing destination should fail locally")
	}
	if _, _, err := c.Payouts.CreateWithdrawal(ctx, CreateWithdrawalRequest{
		Destination: "pd_1", Amount: "1.00", QuoteID: "pqt_1",
	}); err == nil {
		t.Error("amount and quote together should fail locally")
	}
	if _, _, err := c.Payouts.CreateWithdrawal(ctx, CreateWithdrawalRequest{Destination: "pd_1"}); err == nil {
		t.Error("missing amount and quote should fail locally")
	}
}

func TestAuditBoolAndSeatValidation(t *testing.T) {
	v := Bool(false)
	if v == nil || *v {
		t.Errorf("Bool(false) = %v", v)
	}
	if err := (UpdateSubscriptionRequest{Seats: -1}).validate(); err == nil {
		t.Error("negative seats should fail validation locally")
	}
}
