# X post — bachs-go synced + audited

Ready-to-paste posts. **`X_POST_URL`** is a placeholder — paste the live X
post URL into `CHANGELOG.md` once published.

**Links**

- Repo: https://github.com/HalxDocs/bachs-go
- Releases: https://github.com/HalxDocs/bachs-go/releases/tag/v1.9.0 (v1.9.0 · v1.8.0 · v1.7.0)
- Changelog: https://github.com/HalxDocs/bachs-go/blob/main/CHANGELOG.md
- Install: `go get github.com/HalxDocs/bachs-go@v1.9.0`

---

## Single post (280 chars)

```
bachs-go synced + audited against Bachs. Payouts, Connect, webhooks, seats + card data fixed. v1.7-1.9, atomic commits, 99.4% tests, verified in sandbox.

go get github.com/HalxDocs/bachs-go@v1.9.0
https://github.com/HalxDocs/bachs-go
```

## Thread (each tweet ≤ 280 chars)

**1/**
```
bachs-go (Go SDK for Bachs payments) is caught up + audited.

~8 weeks behind. Checked every endpoint, event, error code, Connect/payout shape against docs + OpenAPI + live sandbox. An independent re-review caught 4 more real defects.

https://github.com/HalxDocs/bachs-go
```

**2/**
```
Biggest find: payouts.

v1.7.0 only fixed the URL, not the contract. v1.9.0 sends exactly what POST /v1/payouts reads + decodes what it returns:

• destination
• amount XOR quote_id
• id, fee, total_debited, source_currency

go get github.com/HalxDocs/bachs-go@v1.9.0
```

**3/**
```
v1.7.0 fixes:
• WithConnectedAccount sent X-Connected-Account-ID; API reads X-Account-Id. Acting-as-account calls silently ran as your platform.
• Payout create hit dead /payouts/withdrawals (405); correct route POST /v1/payouts.
• Virtual accounts can pick their bank.
```

**4/**
```
Payouts got:
• narration (100 chars) + session_id
• find payout by your reference
• created/completed + failure fields
• destination routing fields (sort_code, routing_number…)
• payout_destination.approved / .rejected events
• fee + total_debited for reconciliation
```

**5/**
```
Connect accounts got:
• dashboards + what users may change
• login links + dashboard invites
• liveness + payout-destination links
• international payouts flag
• capability withdrawal + status detail
• removal + closure checks
• app.deauthorized + account.tasks_requested
```

**6/**
```
Payments + billing got:
• card fingerprint + cardholder name
• sender_bank_code + narration
• subscription seat counts + per-item change
• payment_method.saved event
• ~40 documented error codes
• full Connect event typed payloads
```

**7/**
```
v1.9.0 audit — my diff re-checked vs official OpenAPI:
• payout can't send ignored fields
• payout response keeps alias WithdrawalID; adds ID
• blockers are {kind, detail}
• international can omit requested:false
• view_payments never marshaled
• seats can't go below 1
```

**8/**
```
Verified, not asserted:
• gofmt · vet · build · test -race
• coverage 99.4% + webhook 100%
• live sandbox reproduction
• key never written to disk
• atomic commits; README + CHANGELOG
• GitHub releases; module proxy

go get github.com/HalxDocs/bachs-go@v1.9.0
```

**9/**
```
Migration (v1.9.0):
• CapabilityRequest.Requested → *bool; bachs.Bool(true); nil=omit
• Blockers → []ClosureBlocker{kind,detail}
• Fingerprint → *string
• CreateWithdrawal → Destination + Amount|QuoteID; old fields inert
• Full notes: CHANGELOG.md
```

**10/**
```
Links
Repo: https://github.com/HalxDocs/bachs-go
Release v1.9.0: https://github.com/HalxDocs/bachs-go/releases/tag/v1.9.0
Changelog: …/blob/main/CHANGELOG.md
X post: X_POST_URL

#golang #payments #api #sdk #bachs #fintech
```

## Suggested standalone long-form post (X Premium)

```
bachs-go — Go SDK for Bachs payments — is now caught up + audited.

The SDK was ~8 weeks behind. I checked every endpoint, webhook event, error code and payout/Connect shape against the live docs, the published OpenAPI specs, and real sandbox calls. A separate full re-review then caught four more real defects. Everything is fixed, tested, verified, documented and released — in small atomic commits.

Shipped:

v1.7.0
• WithConnectedAccount now sends X-Account-Id (old header silently ignored; acting-as-account calls ran as platform)
• Payout creation fixed: POST /v1/payouts instead of dead /payouts/withdrawals
• Virtual accounts can choose their bank (bank_code; Globus / Bank78 / Nombank verified live)
• Payouts: narration, session_id, find by reference
• Typed refund payloads

v1.8.0
• Connected-account dashboards (light/full), login links, dashboard invites, what users can change
• International payouts flag; capability status; withdrawal; liveness + payout-destination links
• Account removal + closure checks
• Webhook enable/disable + disabled reason
• New event types + typed payloads
• Card fingerprint + cardholder name
• Subscription seat counts + per-item changes
• Bank routing fields; ~40 documented error codes

v1.9.0 (deep audit, independently re-checked vs official OpenAPI + docs + sandbox)
• Payout create request/response contract fixed exactly: destination + amount XOR quote_id; correct response id/fee/total_debited; no ignored fields sent; local validation
• Closure check blockers decoded correctly (kind + detail)
• International payouts can be requested without requested:false (API rejects it); read-only view_payments never sent
• Card fields corrected; seat counts can't go below 1
• Legacy aliases keep old callers working; old fields kept inert, not removed

Quality: gofmt + vet + build + race tested + coverage 99.4% + webhook 100%; README + Keep-a-Changelog; GitHub releases; module proxy; key never written to disk.

go get github.com/HalxDocs/bachs-go@v1.9.0
https://github.com/HalxDocs/bachs-go

#golang #payments #api #sdk #bachs #fintech
```
