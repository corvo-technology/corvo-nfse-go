# Changelog

## 0.4.0

Follows the public API contract 0.4.0 (vendored in `spec/openapi.json`). The SDK now covers all 111 operations. Nothing breaking: every existing method keeps its signature and result.

### Added

- NF-e (model 55) and NFC-e (model 65), same `/invoices` routes selected by `type`: `Invoices.CreateNfe`, `CreateNfce`, `ValidateNfe`, `ValidateNfce` (dry-run, optional preview XML), `CalculateProducts`, `GetDocument` (union by `Type`: `Invoice` or `Nfe`), `GetByExternalID` (exact; 404 and 409 `EXTERNAL_ID_AMBIGUOUS` come as `*CorvoError`), `ListNfe`, `IterateNfe`, `ListAll`, `IterateAll`, `NfeTimeline`, `CancelNfe`, `Correct` (CC-e), `ResubmitNfe`, `ResubmitNfce`, `Discard`, `Sync`, `Inutilize`, `ListInutilizations`, `IterateInutilizations` and `NumberGaps`.
- Types for them: `NfeCreateParams`, `NfceCreateParams` (items with NCM, CFOP, CSOSN, `PCredSN`, discount, freight, insurance and other; recipient; payments with card; scheduling options for the NF-e), `NfeAccepted`, `Nfe`, `NfeEvent`, `NfeTotals`, `NfeError`, `InvoiceDocument`, `InvoiceSummary`, `NfeInutilization`, `NfeNumberGap` and more.
- `Companies.NfeSettings` and `UpdateNfeSettings` (IE, CRT, series, defaults, readiness).
- `DPSSequence.Check` and `Confirm`; `IntegrationOperations.ListPending`, `Get`, `Resolve` and `Ignore`.
- 30 webhook events: `nfe.document.*`, `nfe.inutilization.*`, `nfce.document.*`, `nfce.inutilization.*` and the contingency events (`WebhookEvents` has 42). `WebhookDelivery` has `InvoiceID` and `DocumentID`; `DeliveryListParams` has `InvoiceID` and `DocumentID`.
- Product favorites (`ServiceFavorite.Kind`, NCM, CFOP, CSOSN, unit and price) and NF-e recipient data on saved customers (`Address`, `IndIeDest`, `StateRegistration`, also in `CustomerUpdateParams`).
- `Invoice.Type`, `Schedule.Type`, `ScheduleListParams.Type`, `InvoiceListParams.Origin`, `InvoiceEmailParams.RegenerateLink`, `CnpjProfile` CNAE fields and a suggested service code, `PortalStatus.Authorities` and `Connection`, `IntegrationProvider.WebhookEvents`, more fields on `IntegrationOperation`.
- `Companies.NfeSettingsCheckSefaz` (`check=sefaz`: readiness with the live SEFAZ answer).
- `ProductCalculation` (and `ProductCalculationItem`, `CalculationWarning`...): `Invoices.CalculateProducts` now returns the product estimate in its own shape instead of the NFS-e `InvoiceCalculation`.
- `Detail` also carries `ID`, `Type`, `Status` and `CreatedAt`: on the 409 `EXTERNAL_ID_AMBIGUOUS` of `GetByExternalID`, `CorvoError.Details` lists the matching notes.
- `InvoiceOverview.RecentItems`: the newest notes of every type.

### Notes

- `Invoices.Get`, `Create`, `List`, `Cancel` and `Calculate` stay NFS-e only. Use `GetDocument` when the type is not known, and the `*Nfe` methods for products.
- `ServiceFavoriteCreateParams.Label` and `ServiceCode` are now omitted when empty (a product has neither).
- `InvoiceOverview.RecentInvoices` keeps only the NFS-e of the newest notes (it used to break on an NF-e line).
- NF-e and NFC-e run in the test environment only for now (a live key answers `NFE_PRODUCTION_DISABLED`).

## 0.3.0

Follows the public API contract 0.3.0 (OpenAPI at <https://corvo.tech/openapi.json>, vendored in `spec/openapi.json`). The SDK now covers all 94 operations.

### Breaking

- `Invoices.Create` returns `InvoiceCreateResult` (`Invoice` or `Schedule`): `Options.Type` `SCHEDULE` and the new `RECURRING` answer with a schedule (snake_case fields), not an invoice.
- `Invoices.SendEmail` takes `*InvoiceEmailParams` (optional destination) before the idempotency key.
- `CreditBalance`: removed `OverageUnits`, `OverageAmountCents` and `TenantID`; added `PlanRemaining` and `AvulsoBalance`; `Balance` is an `int` and includes loose notes. `CreditTransaction.Amount` is an `int`.
- `BillingUsage`: removed `OverageUnits` and `OverageAmountCents`; added `AvulsoBalance`. `BillingSubscription` gained `StripePortalAvailable`, `StripeSubscription` and `PixSubscription`.
- Plan slugs are now `free`, `self-hosted`, `solo`, `equipe`, `empresa` and `escala` (they were `developer`, `growth`, `scale`, `volume`). Slugs are open strings.
- `ThroughputRPS` of `CreditPlan` is a `float64`; `WebhookDelivery.ResponseBody` is a `string`.
- `InvoiceCustomerInput.TaxID` is optional (a foreign customer has none).

### Added

- Resources: `CNPJ`, `Customers`, `ServiceFavorites`, `AccountantPackage`, `InvoicePackage`, `DPSSequence`, `FiscalPortal`, `Schedules`, `Imports` (multipart upload, template and errors CSV), `FiscalProfiles`, `ServiceTaxProfiles`, `Integrations`, `IntegrationConnections`, `IntegrationOperations`.
- `Invoices.Substitute`, `Invoices.Review`, `Invoices.Overview`, `Credits.PreviewPurchase` (`GET /credits/purchase/preview`, replaces the retired POST).
- `InvoiceListParams.CustomerTaxID`; `purchaseOrder` and `notes`; foreign customers; `options.recurrence`; webhook event `nfse.invoice.taker_rejected` (12 events); `Webhook.Environment`.
- New fields on `Invoice` (`SubstitutesInvoiceID`, `SubstitutionDescription`, `PortalFlag`), `InvoiceEvent` (`Source`, `PortalEvent`, `PortalNsu`) and `Company` (`MunicipalityAgreement`, `Warnings`).
- `Nullable[T]` (`Some`, `Null`) to send an explicit JSON `null` in updates.
- `User-Agent: corvo-nfse-go/<version>` on every request.
- `TestContractCoverage`: loads `spec/openapi.json` and fails when an operation is missing or calls the wrong method or path.

### Changed

- Public price catalog: `Plans.List` and `Plans.Get` (`GET /plans`, `GET /plans/{slug}`, no API key) return `PlanPrice` and take the billing `cycle` (`monthly` or `annual`); `Plans.List` takes `*PlansParams`, `Plans.Get` takes the cycle as its last argument.
- `PackageSummary.Total` is a string decimal such as `"1234.50"` (it was a number).
- `CompanyUpdateParams` no longer has `TaxID`: the CNPJ cannot be changed.
- `Invoice.NFSENumber`, `Invoice.DPSNumber` and `DPSSequenceInfo.LastNumber` are `int64`.
- Nullable fields of the contract (company address, `tradeName`, rates, invoice e-mail status, cancellation reason, portal flag, and `classification`, `applicability` and `calculation` of a calculation) decode as empty or nil.
- `Imports.Emit` and `Invoices.SendEmail` send no body when there are no parameters.

- Error `details` that is an object (not an array) no longer breaks error parsing.
- CI: Go 1.22, 1.23 and stable with `-race`, gofmt check and golangci-lint.

## 0.2.0

Batches, cancel, deduction, Simples rates; MEI and Simples Nacional only.
