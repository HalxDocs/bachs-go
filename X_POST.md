# X post — bachs-go (single post, short)

Ready-to-paste. Only two links included: repo + changelog.

```md
**bachs-go is now fully synced + audited against Bachs** 🚀

The Go SDK was ~8 weeks behind. We re-checked every endpoint, webhook event, error code and payout/Connect shape against live docs, official OpenAPI + sandbox. Fixed what was wrong, added what was missing, verified what was claimed. Released **v1.7.0 · v1.8.0 · v1.9.0** in atomic commits.

### What changed

**Payouts**
- Create sends the real contract: `destination` + `amount` **or** `quote_id`
- Response decodes `id`, `fee`, `total_debited`, `session_id`, `narration`…
- `narration`, `session_id`, find payout by `reference`
- `payout_destination.approved` / `.rejected`

**Connect**
- `X-Account-Id` header (was silently ignored)
- Dashboards + login links + invites
- International payouts
- Capability requests, withdrawal, status detail
- Liveness + payout-destination links
- Account removal + closure checks

**Payments + billing**
- Card `fingerprint` + `cardholder_name`
- Subscription `seats` + `subscription_item_id`
- ~40 documented error codes
- Full event + payload coverage
- Webhook enable/disable + `disabled_at`

**Verified:** gofmt · vet · race · **99.4%** tests + **100%** webhook · live sandbox · docs + changelog · atomic commits

Repo → https://github.com/HalxDocs/bachs-go
Changelog → https://github.com/HalxDocs/bachs-go/blob/main/CHANGELOG.md

#golang #payments #api #sdk #bachs
```
