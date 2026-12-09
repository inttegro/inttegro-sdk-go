# Changelog

## Unreleased

## 15.0.0 - 2026-12-09

- Breaking: changed the module and import path to `github.com/inttegro/inttegro-sdk-go/v15`.
- Breaking: renamed `bankaccount.Config` to `bankaccount.BankAccount` and `wallet.Config` to `wallet.Wallet`.
- Breaking: aligned balance-transaction models to the public contract, including payment amount partitions.
- Defaulted balance-transaction pagination to page 1 with page size 20 when callers omit those fields.

## 14.2.0 - 2026-12-04

- Added typed coupon, discount, and promotion resources covering their complete
  public operation sets.

## 14.1.0 - 2026-12-02

- Added strongly typed payout settings operations for configuring GHS amount
  limits and selecting the balance-transaction aging specification.

## 14.0.0 - 2026-11-23

- Breaking: changed the module and import path to
  `github.com/inttegro/inttegro-sdk-go/v15`.
- Breaking: removed provider-specific Chime delivery-event fields, legacy OTP
  gateway selection, and private document-delivery failure details.
- Replaced known `map[string]any` request and response shapes with typed
  application capability, financial-account, payment-method, and document
  delivery models.
- Added typed priced-bundle Buy-link inputs.
- Added typed lookup of effective, non-secret Chime delivery settings.

## 13.1.0 - 2026-11-07

- Added typed response-projection metadata with resource-level `Pick` and
  `Omit` helpers.
- Restricted idempotency keys to request metadata and the `Idempotency-Key`
  header.

## 13.0.0 - 2026-11-06

- Breaking: changed the module and import path to
  `github.com/inttegro/inttegro-sdk-go/v13`.
- Breaking: renamed the children-policy and operating-policy balance-transaction
  aging identifier from `public_id` to `id` to match the public API contract.
- Added active children-policy projections to typed application create, lookup,
  and update responses.
- Added immutable version lookup and page history for children and operating
  policies.
- Added typed payout balance-transaction allocation statuses.

## 12.1.0 - 2026-11-05

- Added typed private-beta children-policy lookup and operating-policy create,
  lookup, and versioned update endpoints.
- Added typed operating-policy selection to application create and update,
  together with gated operating-policy projections on application responses.

## 12.0.0 - 2026-10-14

- Breaking: changed the module and import path to
  `github.com/inttegro/inttegro-sdk-go/v12`.
- Breaking: replaced the legacy flat payout minimum with typed
  `Limits.Amount.Min` and `Limits.Amount.Max` values.
- Breaking: reshaped application placement relationships around a typed parent
  identity.
- Added typed payment and payout capability lookup for the authenticated app.
- Added payment receipt data separately from invoice data.

## 11.0.1 - 2026-10-05

- Corrected release verification and provenance metadata for the new
  `github.com/inttegro/inttegro-sdk-go/v11` module path.

## 11.0.0 - 2026-10-05

- Breaking: replaced the payout status `invalid` with `failed`.
- Breaking: changed the module and import path to
  `github.com/inttegro/inttegro-sdk-go/v11`.
- Added typed payout failure details with a stable reason, caller-safe detail,
  retry guidance, and a separate lifecycle timestamp.
- Added the application-scoped financial-account fingerprint to typed
  responses.

## 10.4.0 - 2026-10-03

- Added typed hosted Buy-page text overrides to Purchase Intent create,
  update, and response models, including explicit default restoration.

## 10.3.1 - 2026-10-02

- Restored the SDK's broad Inttegro API positioning while keeping the concrete
  checkout examples in the integration guide.

## 10.3.0 - 2026-10-02

- Breaking: changed the module and import path to
  `github.com/inttegro/inttegro-sdk-go/v10` to match the repository's Inttegro
  organization ownership.
- Updated release verification and provenance to publish the Inttegro-owned
  module identity.

## 10.2.0 - 2026-10-01

- Added typed fixed and customer-selected catalog price definitions, suggested
  contribution amounts, and order line items that couple a catalog price with
  the amount selected by the customer.

## 10.1.0 - 2026-09-27

- Added the required application-scoped customer fingerprint to typed customer
  responses for possible duplicate-record detection.

## 10.0.0 - 2026-09-23

- Breaking: replaced payout `BalanceTransactions` ID strings with typed
  contribution values containing the source transaction's original amount and
  the exact amount allocated to the payout.
- Breaking: changed the module path to
  `github.com/zebodotdev/inttegro-sdk-go/v10`.
- Added complete payment balance-transaction allocation history together with
  available, pending, and spent amount partitions.

## 9.1.0 - 2026-09-21

- Added typed search across customers, financial accounts, orders, payouts, and
  products, including filters, facets, sorting, cursor pagination, totals, and
  freshness metadata.
- Added typed verification purposes for OTP initiation requests.

## 9.0.0 - 2026-09-16

- Breaking: replaced raw customer address and custom-data maps with named,
  validated `customer.Address` and `customdata` values.
- Added distinct custom-data response, request-input, and merge-patch types so
  open-ended JSON remains supported without ambiguous mutation semantics.
- Changed the module path to `github.com/zebodotdev/inttegro-sdk-go/v9`.

## 8.0.0 - 2026-09-14

- Breaking: replaced payout maps and generic payloads with named request,
  response, settings, page, error, and destination types.
- Breaking: changed the module path to `github.com/zebodotdev/inttegro-sdk-go/v8`.
- Made `GHS` the explicit supported payout-destination field and exposed payout
  timestamps as `time.Time` values.
- Removed server-internal purchase-intent activity response models and exposed
  refund order and cancellation context.

## 7.1.0 - 2026-09-12

- Added opt-in response envelopes that expose status, headers, request IDs,
  retry hints, and response metadata without changing existing resource return
  values.
- Added fluent domain helpers for common resource state and actionability checks.

## 7.0.1 - 2026-09-10

- Fixed release verification and provenance metadata for the v7 module path.

## 7.0.0 - 2026-09-10

- Breaking: replaced generic maps with named resource types for balances,
  purchase intents, products, payment methods, payments, and orders.
- Breaking: exposed API timestamps as `time.Time` values and accepted
  `time.Time` values for timestamp request fields.
- Breaking: changed the module path to `github.com/zebodotdev/inttegro-sdk-go/v7`.

## 6.0.0 - 2026-09-09

- Breaking: renamed every resource package's primary object after its domain,
  such as `payment.Payment`, `product.Product`, and `order.Order`.
- Breaking: changed the module path to `github.com/zebodotdev/inttegro-sdk-go/v6`.
- Removed the generic `Resource` type name without compatibility aliases.

## 5.0.2 - 2026-09-08

- Split large resource package files into focused files for services, request
  parameters, resources, enums, and domain-specific supporting types.
- Added source-organization checks that reject monolithic package files while
  preserving the complete v5 public API and wire behavior.

## 5.0.1 - 2026-09-08

- Grouped each resource enum's constants into one idiomatic declaration.
- Added source-shape checks that reject singleton parenthesized constant blocks
  and constants of one exported type split across multiple declarations.

## 5.0.0 - 2026-09-08

- Breaking: moved resource services, request parameters, models, and lifecycle
  values into their singular resource packages as real named Go definitions.
- Breaking: removed all root resource mirrors, deprecated compatibility aliases,
  and the plural `bankaccounts`, `paymentmethods`, and `wallets` packages.
- Breaking: changed the module path to `github.com/zebodotdev/inttegro-sdk-go/v5`.
- Added `request.Meta` and `request.WithIdempotencyKey` for cross-resource
  request controls.

## 4.5.0 - 2026-09-08

- Added singular resource packages with short domain-scoped names such as
  `product.TypeDigital`, `purchaseintent.StatusActive`,
  `refund.CreateParams`, and `order.Resource`.
- Kept the existing root resource names and client service fields source
  compatible for the remainder of v4.

## 4.4.1 - 2026-09-06

- Omit zero billing details from Order creation and validate contact fields only when billing details are supplied, matching the optional public API field.
- Decode canonical Product category, media, attributes, and price activity into the source-compatible v4 Product representation.

## 4.4.0 - 2026-09-06

- Added opt-in, typed error reporting to application-owned collectors with privacy-safe payloads, stable fingerprints, isolated reporter failures, and no reporting work when unconfigured.

## 4.3.1 - 2026-09-04

- Added the MIT license to the released module source so package documentation can be displayed by pkg.go.dev.

## 4.3.0 - 2026-09-04

- Added vendor-neutral OpenTelemetry spans for logical SDK operations, HTTP attempts, response receipt, decoding, and safe failure categories.
- Added W3C trace-context propagation plus global or per-client tracer-provider and propagator configuration.
- Kept request bodies, credentials, resource identifiers, dynamic URLs, and error details out of telemetry.

## 4.2.0 - 2026-09-03

- Added focused `wallets` and `bankaccounts` packages for financial-account variants.
- Added a `paymentmethods` package for shared mobile-money network values.
- Preserved the existing root names as type aliases for source compatibility.

## 4.1.0 - 2026-09-03

- Added the referenced product ID to returned catalog prices.

## 4.0.1 - 2026-09-03

- Corrected the order creation example to use the typed `OrderLineItemParams` request variant.

## 4.0.0 - 2026-09-03

- Breaking: replaced `OrderPaymentStatus` with the domain-level `PaymentStatus` type.
- Breaking: separated request `money.AmountParams` and `PriceParams` from returned `money.Amount`, `Price`, and `CatalogPrice` values.
- Added typed order line-item request variants and corrected purchase-intent price shapes.

## 3.0.0 - 2026-09-03

- Breaking: price creation now accepts the canonical nested `money.AmountParams` instead of
  the obsolete flat currency and integer amount fields.
- Chime page parameters now expose the API's customer and recipient filters.
- Corrected README examples and terminology to show direct domain return values.

## 2.0.0 - 2026-09-03

- Breaking: resource methods now return domain objects and pages directly instead of response wrappers.
- Breaking: removed response-oriented exported types, including the raw HTTP response from file downloads.
- Breaking: renamed payment method and payment result types to semantic names.

## 1.0.0 - 2026-09-01

- Breaking: renamed the module and package to `github.com/zebodotdev/inttegro-sdk-go` and `inttegro`.
- Aligned documentation, examples, and the transport user agent with the public Inttegro service name.
