# X post — bachs-go synced + audited (single full post)

Ready-to-paste **single** post (X Premium long-form; no thread). **`X_POST_URL`**
placeholder for the live X post URL is referenced in `CHANGELOG.md`; it is not
needed inside the post.

**Links**

- Repo: https://github.com/HalxDocs/bachs-go
- Releases: v1.9.0 · v1.8.0 · v1.7.0
- Changelog: https://github.com/HalxDocs/bachs-go/blob/main/CHANGELOG.md
- Install: `go get github.com/HalxDocs/bachs-go@v1.9.0`

---

```md
bachs-go — Go SDK for Bachs payments — is now caught up + audited.

The SDK was ~8 weeks behind. I checked every endpoint, webhook event, error code and payout/Connect shape against the live docs, the published OpenAPI specs, and real sandbox calls. A separate full re-review then caught four more real defects. Everything is fixed, tested, verified, documented and released — in small atomic commits. All shapes are verified, nothing speculative.

Shipped today (v1.7.0 + v1.8.0 + v1.9.0)

v1.7.0
• WithConnectedAccount now sends X-Account-Id. The old X-Connected-Account-ID was silently ignored, so every "act as account" request silently ran as your platform.
• Payout creation fixed: POST /v1/payouts, not dead /payouts/withdrawals (was 405).
• Virtual accounts can choose their bank (bank_code; Globus, Bank78, Nombank verified live).
• Payouts support narration, session_id (NIP session for Nigerian bank payouts), and find-payout-by-your-reference (GET /v1/payouts?reference=).
• Typed refund payloads: refund.created / paid / failed share one shape.

v1.8.0
• Connected-account dashboards: light + full modes; which settings the person may change; dashboard access; login links; dashboard invites.
• Account links: liveness + payout_destination, plus onboarding/update; liveness_owed on the account.
• International payouts flag; capability status detail; capability withdrawal; international outputs.
• Account lifecycle: closure checks + soft removal.
• Webhooks: enable/disable endpoint; disabled_at + disabled_reason.
• Event coverage + typed payloads: payout_destination.approved / rejected, payment_method.saved, app.deauthorized, account.tasks_requested, capability.updated, account.updated.
• Payment details: card fingerprint + cardholder name; sender_bank_code + narration.
• Billing: subscription seat counts + per-item changes.
• Payout destinations: sort_code, routing_number and related bank rails.
• ~40 documented error codes.

v1.9.0 — deep audit, independently re-checked vs official OpenAPI + docs + sandbox

Payouts. The create-payout request can no longer send fields the API ignores. It sends exactly what POST /v1/payouts reads:
• destination
• amount OR quote_id (exactly one)
• optional reference, narration, metadata
Local validation rejects a missing destination or amount/quote conflict. The response decodes the documented payout object: id, status, amount, currency, source_currency, fee, total_debited, destination, reference, narration, session_id, failure_reason, created_at, completed_at. Legacy alias WithdrawalID still populates from id; old request fields are kept inert, not removed.

Connected accounts. Closure-check blockers decode correctly as {kind, detail}; it previously failed precisely when an account couldn't close. CapabilityRequest.Requested is now *bool, so an international payouts request can omit requested; sending requested:false with international:true is rejected with 422. A caller must not send read-only view_payments; it's never marshaled. The other dashboard switches send false correctly. Negative seat counts are rejected locally. Card details keep cardholder_name; fingerprint is nullable. Nothing already verified was broken.

Quality. gofmt · go vet · go build · go test -race -count=1 · coverage 99.4% + webhook 100%. Every live-verified fix was reproduced against sandbox first; shapes checked against official OpenAPI, API reference, event docs, error reference. One bug/feature per commit; README + Keep-a-Changelog; GitHub Releases; module proxy; API key never written to disk.

Migration (v1.9.0)
• CapabilityRequest.Requested → *bool. Use bachs.Bool(true); nil leaves it out. (also added helper Bool)
• ClosureCheck.Blockers → []ClosureBlocker{kind, detail}
• Fingerprint fields → *string (nullable)
• CreateWithdrawalRequest → Destination + Amount OR QuoteID. Replace legacy from_currency/to_currency/payment_method/email/payout_destination_id/… PayoutDestinationID still maps to destination; everything else no longer sent.
• Full notes: CHANGELOG.md

Get it
go get github.com/HalxDocs/bachs-go@v1.9.0

Links
Repo: https://github.com/HalxDocs/bachs-go
Release v1.9.0: https://github.com/HalxDocs/bachs-go/releases/tag/v1.9.0
Release v1.8.0: https://github.com/HalxDocs/bachs-go/releases/tag/v1.8.0
Release v1.7.0: https://github.com/HalxDocs/bachs-go/releases/tag/v1.7.0
Changelog: https://github.com/HalxDocs/bachs-go/blob/main/CHANGELOG.md

#golang #payments #api #sdk #bachs #fintech #webhooks #connect
```
