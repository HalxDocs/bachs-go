package bachs

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/url"
	"time"
)

// PayoutService provides methods for withdrawing funds from your organization
// balance to a bank account, mobile-money wallet, or crypto wallet: managing
// payout destinations, quoting and creating withdrawals, and resolving bank
// accounts before you pay them. Source: https://docs.bachs.io/for-you/payins-payouts
type PayoutService struct {
	service
}

// SupportedPayoutCurrencies is the response of Payouts.GetSupportedCurrencies:
// the currencies a given payout method can withdraw into.
type SupportedPayoutCurrencies struct {
	// Method requested, normalized to uppercase (for example
	// "BANK_TRANSFER", "MOBILE_MONEY", "CRYPTO").
	Method string `json:"method"`

	// Currencies available for this payout method (for example "NGN").
	Currencies []string `json:"currencies"`
}

// PayoutQuote is a short-lived quote for a payout before it is created,
// showing the fees and exchange rate baked into the amounts.
type PayoutQuote struct {
	// QuoteID identifies the quote. Pass it when creating the withdrawal to
	// lock in the quoted amounts.
	QuoteID string `json:"quote_id"`

	// FromCurrency is the currency debited from your balance.
	FromCurrency string `json:"from_currency"`

	// ToCurrency is the destination currency the recipient receives.
	ToCurrency string `json:"to_currency"`

	// FromAmount is the quoted amount in the source currency.
	FromAmount string `json:"from_amount"`

	// ToAmount is the quoted amount in the destination currency.
	ToAmount string `json:"to_amount"`

	// ExchangeRate applied to the quote.
	ExchangeRate string `json:"exchange_rate"`

	// ExpiresAt is when the quote stops being usable.
	ExpiresAt time.Time `json:"expires_at"`
}

// PayoutDestination is a configured payout destination (bank account, mobile
// money, or crypto wallet) your organization can withdraw to. Only usable
// destinations (IsUsable, reviewed Status) can receive payouts; check before
// withdrawing. Source:
// https://docs.bachs.io/guides/payouts/payout-using-api
type PayoutDestination struct {
	// ID of the destination (for example "pd_...").
	ID string `json:"id"`

	// Name is the human-readable name the owner gave this destination.
	// Called "label" in older requests; the response always uses name.
	Name string `json:"name"`

	// Type is "bank_account", "mobile_money", or "crypto_wallet".
	Type string `json:"type"`

	// Currency the destination receives (for example "NGN").
	Currency string `json:"currency"`

	// Status is the review state (for example "approved"). Proceed only
	// when IsUsable is true.
	Status string `json:"status"`

	// StatusReason explains a non-approved status. Null otherwise.
	StatusReason *string `json:"status_reason"`

	// IsUsable reports whether the destination can receive payouts now.
	IsUsable bool `json:"is_usable"`

	// IsDefault reports whether this is the currency's default destination
	// for automatic payouts. Promote one with UpdateDestination.
	IsDefault bool `json:"is_default"`

	// AccountNumber for bank accounts.
	AccountNumber *string `json:"account_number"`

	// AccountName registered on the bank account. Null until the account
	// resolves to a verified name.
	AccountName *string `json:"account_name"`

	// BankCode for bank accounts (for example "058").
	BankCode *string `json:"bank_code"`

	// BankName for bank accounts.
	BankName *string `json:"bank_name"`

	// Scheme is the bank rail (for example "ach"). Required for USD and CAD
	// banks.
	Scheme *string `json:"scheme"`

	// RoutingNumber for scheme-routed banks.
	RoutingNumber *string `json:"routing_number"`

	// SortCode for Faster Payments banks.
	SortCode *string `json:"sort_code"`

	// IBAN for SEPA banks.
	IBAN *string `json:"iban"`

	// SwiftBIC identifies the bank for SEPA. It does not select a SWIFT
	// payout.
	SwiftBIC *string `json:"swift_bic"`

	// BankAddress describes the bank branch (not the owner's address).
	BankAddress *PayoutBankAddress `json:"bank_address"`

	// InstitutionNumber for Canadian banks.
	InstitutionNumber *string `json:"institution_number"`

	// TransitNumber for Canadian banks.
	TransitNumber *string `json:"transit_number"`

	// InteracEmail for Interac destinations.
	InteracEmail *string `json:"interac_email"`

	// PhoneNumber for mobile-money destinations.
	PhoneNumber *string `json:"phone_number"`

	// MobileProvider for mobile-money destinations (for example "MTN").
	MobileProvider *string `json:"mobile_provider"`

	// WalletAddress for crypto destinations.
	WalletAddress *string `json:"wallet_address"`

	// Network for crypto destinations (for example "TRC20").
	Network *string `json:"network"`

	// ReviewedAt is when the destination cleared review. Null while under
	// review.
	ReviewedAt *time.Time `json:"reviewed_at"`

	// CreatedAt is when the destination was created.
	CreatedAt time.Time `json:"created_at"`

	// UpdatedAt is when the destination was last updated.
	UpdatedAt time.Time `json:"updated_at"`
}

// PayoutBankAddress describes a bank branch for scheme-routed destinations.
type PayoutBankAddress struct {
	// Line1 is the branch street address.
	Line1 *string `json:"line1,omitempty"`

	// City of the branch.
	City *string `json:"city,omitempty"`

	// State of the branch.
	State *string `json:"state,omitempty"`

	// PostalCode of the branch.
	PostalCode *string `json:"postal_code,omitempty"`

	// Country of the branch (two-letter code).
	Country *string `json:"country,omitempty"`
}

// PayoutDestinationList is the response of Payouts.ListDestinations. The
// endpoint returns a flat destinations array with a total rather than the
// standard items/pagination envelope.
type PayoutDestinationList struct {
	// Destinations on this page.
	Destinations []PayoutDestination `json:"destinations"`

	// Total number of configured destinations.
	Total int `json:"total"`
}

// CreatePayoutDestinationRequest is the payload for
// Payouts.CreateDestination. Only the fields relevant to the destination
// type are used; the rest are ignored. Store the returned destination ID
// and reuse it for future payouts.
type CreatePayoutDestinationRequest struct {
	// Type is "bank_account", "mobile_money", or "crypto_wallet".
	Type string `json:"type,omitempty"`

	// DestinationType is a deprecated alias for Type, kept for backward
	// compatibility. Type wins when both are set.
	DestinationType string `json:"destination_type,omitempty"`

	// Currency the destination receives (for example "NGN").
	Currency string `json:"currency"`

	// Name is a human-readable name for this destination.
	Name string `json:"name,omitempty"`

	// Label is a deprecated alias for Name, kept for backward
	// compatibility. Name wins when both are set.
	Label string `json:"label,omitempty"`

	// AccountNumber for bank accounts.
	AccountNumber string `json:"account_number,omitempty"`

	// AccountName registered on the bank account.
	AccountName string `json:"account_name,omitempty"`

	// BankCode for bank accounts (from Reference.ListBanks).
	BankCode string `json:"bank_code,omitempty"`

	// BankName for bank accounts.
	BankName string `json:"bank_name,omitempty"`

	// RoutingNumber for scheme-routed US bank accounts (ABA routing number).
	RoutingNumber string `json:"routing_number,omitempty"`

	// SortCode for UK Faster Payments bank accounts.
	SortCode string `json:"sort_code,omitempty"`

	// Scheme is the bank rail (for example "ach"). Required for USD and CAD
	// banks.
	Scheme string `json:"scheme,omitempty"`

	// BankAddress describes the bank branch for scheme-routed banks.
	BankAddress *PayoutBankAddress `json:"bank_address,omitempty"`

	// PhoneNumber for mobile-money destinations.
	PhoneNumber string `json:"phone_number,omitempty"`

	// MobileProvider for mobile-money destinations.
	MobileProvider string `json:"mobile_provider,omitempty"`

	// WalletAddress for crypto destinations.
	WalletAddress string `json:"wallet_address,omitempty"`

	// Network for crypto destinations.
	Network string `json:"network,omitempty"`

	// Metadata is key-value data stored on the destination.
	Metadata map[string]any `json:"metadata,omitempty"`
}

// marshalCreateDestination renders the request with the canonical type/name
// keys: Type wins over DestinationType, Name wins over Label (verified live:
// canonical keys take precedence and aliases are tolerated).
func (r CreatePayoutDestinationRequest) marshalCreateDestination() map[string]any {
	out := map[string]any{}
	put := func(key, value string) {
		if value != "" {
			out[key] = value
		}
	}
	if r.Type != "" {
		put("type", r.Type)
	} else {
		put("type", r.DestinationType)
	}
	put("currency", r.Currency)
	if r.Name != "" {
		put("name", r.Name)
	} else {
		put("name", r.Label)
	}
	put("account_number", r.AccountNumber)
	put("account_name", r.AccountName)
	put("bank_code", r.BankCode)
	put("bank_name", r.BankName)
	put("routing_number", r.RoutingNumber)
	put("sort_code", r.SortCode)
	put("scheme", r.Scheme)
	if r.BankAddress != nil {
		out["bank_address"] = r.BankAddress
	}
	put("phone_number", r.PhoneNumber)
	put("mobile_provider", r.MobileProvider)
	put("wallet_address", r.WalletAddress)
	put("network", r.Network)
	if r.Metadata != nil {
		out["metadata"] = r.Metadata
	}
	return out
}

// UpdatePayoutDestinationRequest is the payload for
// Payouts.UpdateDestination: renaming a destination or making it the
// default. Only the fields you send are changed; changing routing or holder
// details puts the destination back under review. Sending no supported
// field is rejected with BAD_REQUEST.
type UpdatePayoutDestinationRequest struct {
	// Name replaces the destination's name.
	Name *string `json:"name,omitempty"`

	// IsDefault promotes the destination to the default for its currency,
	// used by automatic payouts.
	IsDefault *bool `json:"is_default,omitempty"`

	// AccountName replaces the registered holder name.
	AccountName *string `json:"account_name,omitempty"`

	// AccountNumber replaces the account number.
	AccountNumber *string `json:"account_number,omitempty"`

	// BankCode replaces the bank code.
	BankCode *string `json:"bank_code,omitempty"`

	// BankName replaces the bank name.
	BankName *string `json:"bank_name,omitempty"`

	// RoutingNumber replaces the ABA routing number of a US bank account.
	RoutingNumber *string `json:"routing_number,omitempty"`

	// SortCode replaces the sort code of a UK bank account.
	SortCode *string `json:"sort_code,omitempty"`

	// PhoneNumber replaces the mobile-money number.
	PhoneNumber *string `json:"phone_number,omitempty"`

	// MobileProvider replaces the mobile-money provider.
	MobileProvider *string `json:"mobile_provider,omitempty"`

	// WalletAddress replaces the crypto wallet.
	WalletAddress *string `json:"wallet_address,omitempty"`

	// Network replaces the crypto network.
	Network *string `json:"network,omitempty"`
}

// DeletePayoutDestinationResponse is the result of Payouts.DeleteDestination.
type DeletePayoutDestinationResponse struct {
	// ID of the destination that was deleted.
	ID string `json:"id"`

	// Deleted is true when the destination was deleted.
	Deleted bool `json:"deleted"`
}

// BankAccountResolution is the resolved name on a bank account, returned by
// Payouts.ResolveBankAccount when the account number and bank code match.
type BankAccountResolution struct {
	// AccountNumber resolved.
	AccountNumber string `json:"account_number"`

	// AccountName registered on the account.
	AccountName string `json:"account_name"`

	// BankCode resolved.
	BankCode string `json:"bank_code"`

	// BankName resolved.
	BankName string `json:"bank_name"`
}

// ResolveBankAccountResponse is the result of Payouts.ResolveBankAccount.
// Data is nil when the account could not be resolved; Error carries why.
type ResolveBankAccountResponse struct {
	// Status is true when the lookup succeeded.
	Status bool `json:"status"`

	// Message explains the result.
	Message string `json:"message"`

	// Data holds the resolved account details on a successful match.
	Data *BankAccountResolution `json:"data"`

	// Error explains a failed lookup.
	Error *string `json:"error"`
}

// Bank is one supported bank for bank-account payouts, returned by
// Payouts.ListBanks. Use its Code when resolving or paying an account.
type Bank struct {
	// Name of the bank.
	Name string `json:"name"`

	// Slug is a URL-safe identifier for the bank.
	Slug string `json:"slug"`

	// Code to use in resolve-account and withdrawal requests.
	Code string `json:"code"`

	// NIBSSBankCode is the central-bank routing code, when published.
	NIBSSBankCode *string `json:"nibss_bank_code"`

	// Country the bank operates in (two-letter ISO 3166-1).
	Country string `json:"country"`
}

// BankList is the response of Payouts.ListBanks.
type BankList struct {
	// Status is true when the list was retrieved.
	Status bool `json:"status"`

	// Message explains the result.
	Message string `json:"message"`

	// Data holds the banks on a successful response.
	Data []Bank `json:"data"`

	// Error explains a failed response.
	Error *string `json:"error"`
}

// Payout is a withdrawal of funds from your organization balance to one of
// your payout destinations.
type Payout struct {
	// ID is the payout ID (for example "pay_..."), the field the API returns
	// on create, retrieve and list. Use it to look a payout up.
	ID string `json:"id"`

	// WithdrawalID is a legacy alias for ID, kept so older callers keep
	// working. It is filled from ID when the API response has no
	// withdrawal_id (which it never does today).
	WithdrawalID string `json:"withdrawal_id"`

	// OrganizationID the withdrawal belongs to.
	OrganizationID string `json:"organization_id"`

	// Reference is the client reference supplied at creation.
	Reference *string `json:"reference"`

	// Narration is the short note sent to the recipient's bank statement.
	// Null when the payout was created without one.
	Narration *string `json:"narration"`

	// SessionID is the NIP session ID of a completed Nigerian bank payout.
	// The recipient's bank uses it to trace the transfer. Null otherwise.
	SessionID *string `json:"session_id"`

	// Amount withdrawn in Currency.
	Amount string `json:"amount"`

	// Currency is the destination currency: Amount is denominated in it.
	Currency string `json:"currency"`

	// SourceCurrency is the balance currency debited. Fee and TotalDebited are
	// denominated in it; it equals Currency on a same-currency payout.
	SourceCurrency *string `json:"source_currency"`

	// Fee charged for this payout, in SourceCurrency.
	Fee *string `json:"fee"`

	// TotalDebited is the gross amount removed from the balance, in
	// SourceCurrency. Reconcile against this rather than Amount.
	TotalDebited *string `json:"total_debited"`

	// FailureReason is set only when Status is "failed".
	FailureReason *string `json:"failure_reason"`

	// Status is "pending_submission", "pending_collection", "processing",
	// "manual_review", "successful", "failed", "cancelled", "expired", or
	// "reconciled".
	Status string `json:"status"`

	// FromCurrency, for multi-currency withdrawals, is the debited currency.
	FromCurrency *string `json:"from_currency"`

	// ToCurrency, for multi-currency withdrawals, is the paid-out currency.
	ToCurrency *string `json:"to_currency"`

	// FromAmount, for multi-currency withdrawals, is the debited amount.
	FromAmount *string `json:"from_amount"`

	// ToAmount, for multi-currency withdrawals, is the paid-out amount.
	ToAmount *string `json:"to_amount"`

	// ExchangeRate applied to a multi-currency withdrawal.
	ExchangeRate *string `json:"exchange_rate"`

	// Destination is a display string for where the funds went (for example
	// "058 • 0123456789").
	Destination *string `json:"destination"`

	// QuoteID of the quote this withdrawal was created against, if any.
	QuoteID *string `json:"quote_id"`

	// PayoutMethod used (for example "BANK_TRANSFER").
	PayoutMethod *string `json:"payout_method"`

	// ProviderReference from the payout provider, once assigned.
	ProviderReference *string `json:"provider_reference"`

	// Metadata is key-value data stored on the withdrawal.
	Metadata map[string]any `json:"metadata"`

	// RejectionReason explains a rejected withdrawal.
	RejectionReason *string `json:"rejection_reason"`

	// ParentWithdrawalID is set when this withdrawal is part of a batch.
	ParentWithdrawalID *string `json:"parent_withdrawal_id"`

	// BatchIndex is this withdrawal's position in its batch.
	BatchIndex *int `json:"batch_index"`

	// BatchTotal is the size of the batch this withdrawal belongs to.
	BatchTotal *int `json:"batch_total"`

	// CreatedAt is when the withdrawal was created.
	CreatedAt time.Time `json:"created_at"`

	// ApprovedAt is when the withdrawal was approved, if it was.
	ApprovedAt *time.Time `json:"approved_at"`

	// CompletedAt is when the withdrawal finished, if it did.
	CompletedAt *time.Time `json:"completed_at"`

	// UpdatedAt is when the withdrawal was last updated.
	UpdatedAt *time.Time `json:"updated_at"`
}

// UnmarshalJSON keeps the legacy WithdrawalID field usable: the API returns
// only "id", so copy it across for callers written before v1.9.0.
func (p *Payout) UnmarshalJSON(data []byte) error {
	type wire Payout
	var w wire
	if err := json.Unmarshal(data, &w); err != nil {
		return err
	}
	*p = Payout(w)
	if p.ID != "" && p.WithdrawalID == "" {
		p.WithdrawalID = p.ID
	}
	return nil
}

// CreateWithdrawalRequest is the payload for Payouts.CreateWithdrawal. The API
// requires Destination and exactly one of Amount or QuoteID; a cross-currency
// payout passes QuoteID with no Amount. The legacy fields below are kept for
// source compatibility but are no longer sent: the API ignores them and
// requires these six fields instead. Source:
// https://docs.bachs.io/api-reference/payouts/create-payout
type CreateWithdrawalRequest struct {
	// Destination is the ID of a usable saved payout destination (pd_...).
	Destination string `json:"destination"`

	// PayoutDestinationID is a deprecated alias for Destination. Destination
	// wins when both are set.
	PayoutDestinationID string `json:"-"`

	// Amount the destination should receive, in the destination's currency.
	// The fee is charged on top. Omit when QuoteID is set.
	Amount string `json:"amount,omitempty"`

	// QuoteID from Payouts.CreateQuote funds a cross-currency payout; it
	// fixes both sides, so Amount must be omitted.
	QuoteID string `json:"quote_id,omitempty"`

	// Reference is your unique ID for the payout (letters, digits, '.', '-'
	// and '_'; at most 128 characters).
	Reference string `json:"reference,omitempty"`

	// Narration is a short note for the recipient's bank statement. At most
	// 100 characters; many banks show only the first few. Verified live: an
	// over-long value is refused with VALIDATION_ERROR.
	Narration string `json:"narration,omitempty"`

	// Metadata is key-value data attached to the payout.
	Metadata map[string]any `json:"metadata,omitempty"`

	// Deprecated fields kept for source compatibility. They are not sent.
	FromCurrency  string `json:"-"`
	ToCurrency    string `json:"-"`
	PaymentMethod string `json:"-"`
	Email         string `json:"-"`
	PaymentRail   string `json:"-"`
	AccountNumber string `json:"-"`
	BankCode      string `json:"-"`
	PhoneNumber   string `json:"-"`
	WalletAddress string `json:"-"`
	Network       string `json:"-"`
	Memo          string `json:"-"`
	Description   string `json:"-"`
}

// marshalCreateWithdrawal renders only the fields the payout API reads.
func (r CreateWithdrawalRequest) marshalCreateWithdrawal() map[string]any {
	out := map[string]any{}
	dest := r.Destination
	if dest == "" {
		dest = r.PayoutDestinationID
	}
	if dest != "" {
		out["destination"] = dest
	}
	if r.Amount != "" {
		out["amount"] = r.Amount
	}
	if r.QuoteID != "" {
		out["quote_id"] = r.QuoteID
	}
	if r.Reference != "" {
		out["reference"] = r.Reference
	}
	if r.Narration != "" {
		out["narration"] = r.Narration
	}
	if r.Metadata != nil {
		out["metadata"] = r.Metadata
	}
	return out
}

// CreateWithdrawalResponse is the result of Payouts.CreateWithdrawal: the
// same payout object returned by Get and List. WithdrawalID is a legacy alias
// for ID, filled in when decoding.
type CreateWithdrawalResponse struct {
	// ID is the payout ID (for example "pay_...").
	ID string `json:"id"`

	// WithdrawalID is a legacy alias for ID.
	WithdrawalID string `json:"withdrawal_id"`

	// Status is "pending", "processing", "completed", or "failed".
	Status string `json:"status"`

	// Amount is what the destination receives, in Currency.
	Amount string `json:"amount"`

	// Currency is the destination currency.
	Currency string `json:"currency"`

	// SourceCurrency is the balance debited; Fee and TotalDebited use it.
	SourceCurrency *string `json:"source_currency"`

	// Fee charged for this payout, in SourceCurrency.
	Fee *string `json:"fee"`

	// TotalDebited is the gross amount removed from the balance.
	TotalDebited *string `json:"total_debited"`

	// Destination is the saved destination ID.
	Destination *string `json:"destination"`

	// Reference and Narration echo what was sent at creation.
	Reference *string `json:"reference"`
	Narration *string `json:"narration"`

	// SessionID is the NIP session ID of a completed Nigerian bank payout.
	SessionID *string `json:"session_id"`

	// FailureReason is set only on a failed payout.
	FailureReason *string `json:"failure_reason"`

	// ProviderReference, once assigned by the payout provider.
	ProviderReference *string `json:"provider_reference"`

	// CreatedAt and CompletedAt are the payout timestamps.
	CreatedAt   *time.Time `json:"created_at"`
	CompletedAt *time.Time `json:"completed_at"`
}

func (r *CreateWithdrawalResponse) UnmarshalJSON(data []byte) error {
	type wire CreateWithdrawalResponse
	var w wire
	if err := json.Unmarshal(data, &w); err != nil {
		return err
	}
	*r = CreateWithdrawalResponse(w)
	if r.ID != "" && r.WithdrawalID == "" {
		r.WithdrawalID = r.ID
	}
	return nil
}

// CreatePayoutQuoteRequest is the payload for Payouts.CreateQuote.
type CreatePayoutQuoteRequest struct {
	// FromCurrency is the currency debited from your balance.
	FromCurrency string `json:"from_currency"`

	// ToCurrency is the currency the destination receives.
	ToCurrency string `json:"to_currency"`

	// Amount to withdraw, as a decimal string.
	Amount string `json:"amount"`

	// PayoutMethod, when quoting for a specific method (for example
	// "BANK_TRANSFER").
	PayoutMethod string `json:"payout_method,omitempty"`
}

// GetSupportedCurrencies returns the currencies a given payout method can
// withdraw into. method is one of "BANK_TRANSFER", "MOBILE_MONEY", or
// "CRYPTO".
func (s *PayoutService) GetSupportedCurrencies(ctx context.Context, method string) (*SupportedPayoutCurrencies, *ResponseMeta, error) {
	q := url.Values{}
	q.Set("method", method)

	var out SupportedPayoutCurrencies
	meta, err := s.request(ctx, http.MethodGet, "/payouts/supported-currencies?"+q.Encode(), nil, &out)
	if err != nil {
		return nil, meta, err
	}
	return &out, meta, nil
}

// CreateQuote quotes a payout before you create it, showing the fees and
// exchange rate. The quote expires; create the withdrawal while it is valid
// to lock in the quoted amounts.
func (s *PayoutService) CreateQuote(ctx context.Context, req CreatePayoutQuoteRequest, opts ...RequestOption) (*PayoutQuote, *ResponseMeta, error) {
	var out PayoutQuote
	meta, err := s.request(ctx, http.MethodPost, "/payouts/quotes", req, &out, opts...)
	if err != nil {
		return nil, meta, err
	}
	return &out, meta, nil
}

// ListDestinations lists the payout destinations configured for your
// organization.
func (s *PayoutService) ListDestinations(ctx context.Context) (*PayoutDestinationList, *ResponseMeta, error) {
	var out PayoutDestinationList
	meta, err := s.request(ctx, http.MethodGet, "/payouts/destinations", nil, &out)
	if err != nil {
		return nil, meta, err
	}
	return &out, meta, nil
}

// GetDestination returns a single payout destination by ID.
func (s *PayoutService) GetDestination(ctx context.Context, destinationID string) (*PayoutDestination, *ResponseMeta, error) {
	var out PayoutDestination
	meta, err := s.request(ctx, http.MethodGet, "/payouts/destinations/"+url.PathEscape(destinationID), nil, &out)
	if err != nil {
		return nil, meta, err
	}
	return &out, meta, nil
}

// CreateDestination adds a payout destination (bank account, mobile money, or
// crypto wallet) where you can withdraw funds. Check IsUsable before paying
// into it: creating a destination does not always make it usable
// immediately.
func (s *PayoutService) CreateDestination(ctx context.Context, req CreatePayoutDestinationRequest, opts ...RequestOption) (*PayoutDestination, *ResponseMeta, error) {
	var out PayoutDestination
	meta, err := s.request(ctx, http.MethodPost, "/payouts/destinations", req.marshalCreateDestination(), &out, opts...)
	if err != nil {
		return nil, meta, err
	}
	return &out, meta, nil
}

// UpdateDestination renames a destination, promotes it to the default for
// its currency, or changes its details (which puts it back under review).
// Only the fields you send are changed; sending no supported field is
// rejected. Withdrawals already in flight are unaffected.
func (s *PayoutService) UpdateDestination(ctx context.Context, destinationID string, req UpdatePayoutDestinationRequest) (*PayoutDestination, *ResponseMeta, error) {
	var out PayoutDestination
	meta, err := s.request(ctx, http.MethodPatch, "/payouts/destinations/"+url.PathEscape(destinationID), req, &out)
	if err != nil {
		return nil, meta, err
	}
	return &out, meta, nil
}

// DeleteDestination removes a payout destination. Withdrawals already in
// flight are unaffected.
func (s *PayoutService) DeleteDestination(ctx context.Context, destinationID string) (*DeletePayoutDestinationResponse, *ResponseMeta, error) {
	var out DeletePayoutDestinationResponse
	meta, err := s.request(ctx, http.MethodDelete, "/payouts/destinations/"+url.PathEscape(destinationID), nil, &out)
	if err != nil {
		return nil, meta, err
	}
	return &out, meta, nil
}

// ResolveBankAccount validates a bank account (account number plus bank code)
// before you create a payout destination for it. Data is nil on a mismatch,
// not an error.
func (s *PayoutService) ResolveBankAccount(ctx context.Context, bankCode, accountNumber string, opts ...RequestOption) (*ResolveBankAccountResponse, *ResponseMeta, error) {
	req := struct {
		BankCode      string `json:"bank_code"`
		AccountNumber string `json:"account_number"`
	}{BankCode: bankCode, AccountNumber: accountNumber}

	var out ResolveBankAccountResponse
	meta, err := s.request(ctx, http.MethodPost, "/payouts/resolve-account", req, &out, opts...)
	if err != nil {
		return nil, meta, err
	}
	return &out, meta, nil
}

// ListBanks lists the banks supported for bank-account payouts, optionally
// filtered by country code (for example "NG"). Use a bank's Code when
// resolving an account or naming it as a destination.
func (s *PayoutService) ListBanks(ctx context.Context, countryCode string) (*BankList, *ResponseMeta, error) {
	path := "/payouts/banks"
	if countryCode != "" {
		q := url.Values{}
		q.Set("country_code", countryCode)
		path += "?" + q.Encode()
	}

	var out BankList
	meta, err := s.request(ctx, http.MethodGet, path, nil, &out)
	if err != nil {
		return nil, meta, err
	}
	return &out, meta, nil
}

// List returns a page of payout withdrawals for your organization, newest
// first. Filter with ListParams.StatusFilter, or with ListParams.Reference to
// find the payout created under your own reference (at most one result).
func (s *PayoutService) List(ctx context.Context, params ListParams) (*Page[Payout], *ResponseMeta, error) {
	var env pageEnvelope[Payout]
	meta, err := s.request(ctx, http.MethodGet, queryPath("/payouts", params), nil, &env)
	if err != nil {
		return nil, meta, err
	}
	return env.page(), meta, nil
}

// Get returns a single payout withdrawal by ID.
func (s *PayoutService) Get(ctx context.Context, withdrawalID string) (*Payout, *ResponseMeta, error) {
	var out Payout
	meta, err := s.request(ctx, http.MethodGet, "/payouts/"+url.PathEscape(withdrawalID), nil, &out)
	if err != nil {
		return nil, meta, err
	}
	return &out, meta, nil
}

// CreateWithdrawal creates a payout withdrawal request and starts payout
// processing. Idempotency keys are supported, so retrying a timed-out
// request cannot double-pay.
func (s *PayoutService) CreateWithdrawal(ctx context.Context, req CreateWithdrawalRequest, opts ...RequestOption) (*CreateWithdrawalResponse, *ResponseMeta, error) {
	if req.Destination == "" && req.PayoutDestinationID == "" {
		return nil, nil, errors.New("bachs: CreateWithdrawal needs Destination (a saved pd_... destination)")
	}
	if (req.Amount == "") == (req.QuoteID == "") {
		return nil, nil, errors.New("bachs: CreateWithdrawal needs exactly one of Amount or QuoteID")
	}
	var out CreateWithdrawalResponse
	meta, err := s.request(ctx, http.MethodPost, "/payouts", req.marshalCreateWithdrawal(), &out, opts...)
	if err != nil {
		return nil, meta, err
	}
	return &out, meta, nil
}
