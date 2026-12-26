# Changelog

## 0.7.0

Follows the public API contract 0.7.0: workspaces (vendored in `spec/openapi.json`). The SDK covers all 128 operations. No existing method or type was removed or changed signature. Requires an API with contract 0.7.0; without a workspace set, requests are the same as before.

### Added

- `Workspaces.Create`, `List`, `Iterate`, `Get`, `Update` and `Usage`, with `Workspace`, `WorkspaceCreateParams`, `WorkspaceUpdateParams` (`MonthlyLimit` is a `*Nullable[int]`), `WorkspaceListParams`, `WorkspaceUsageReport` and `WorkspaceUsageRow`.
- The `Corvo-Workspace` header: `Options.WorkspaceID`, `Client.WithWorkspace` and `ContextWithWorkspace`, with `Client.WithoutWorkspace` and `ContextWithoutWorkspace` to go back to the workspace of the API key. An empty or blank id given to `WithWorkspace` or `ContextWithWorkspace` sends no request and returns a `*CorvoError` with code `validation_error`.
- `WebhookPayload`, the body of a webhook event, with `WorkspaceID`; `WebhookDelivery.WorkspaceID`.
- `QuotaStatus.Shared` and `AvulsoBalance` (the latter was already in contract 0.6.0).

### Notes

- New values of open strings: `QuotaStatus.Reason` `workspace_limit_reached`, `CreditTransaction.Source` `shared`.
- New error codes, returned in `CorvoError.Code`: `ERROR_WORKSPACE_NOT_FOUND`, `ERROR_WORKSPACE_KEY_NOT_ALLOWED`, `ERROR_WORKSPACE_HEADER_NOT_ALLOWED`, `ERROR_WORKSPACE_PLAN_REQUIRED`, `ERROR_WORKSPACE_PLAN_SHARED`, `ERROR_WORKSPACE_EXTERNAL_ID_TAKEN`, `ERROR_WORKSPACE_PENDING_DELETION`, `ERROR_WORKSPACE_SHARING_UNAVAILABLE`, `ERROR_WORKSPACE_LIMIT_REACHED` and `ERROR_ACCOUNT_DELETION_PENDING`.
- The API rate limit is now 300 requests per minute per key and workspace, up to 1200 per key.
- `Client`, `Options`, `QuotaStatus` and `WebhookDelivery` gained fields: only unkeyed struct literals of them would stop compiling.

## 0.6.0

Follows the public API contract 0.6.0, plus its "Unreleased" additions (vendored in `spec/openapi.json`; there is no SDK 0.5.0). The SDK covers all 123 operations. No existing method or type was removed or changed signature.

### Added

- NF-e marketplaces: `NfeMarketplaces.List`, `Save`, `Remove`; `NfeCreateParams.IndPres` and `Intermediary`.
- MEI yearly limit: `MEILimit.Get`, `SetManualRevenue`; `OpeningDate` on companies and `CnpjProfile`; `Warnings` on `Invoice`, `NfeAccepted` and `NfeValidation`.
- Office mode: `Settings.Get`, `Update`; `Certificates.ListOffice`, `IterateOffice`, `UploadOffice`, `ReplaceOffice`, `RemoveOffice`; `Companies.CreateBatch`, `ListByProxyStatus`, `IterateByProxyStatus`.
- `Company.CertificateID`, `DPSSeries`, `ProxyStatus`, `ProxyCheckedAt`, `ProxyLastError`; `CompanyCreateParams.DPSSeries`; `CompanyUpdateParams.CertificateID`; `DPSSequenceSetParams.Series`; `Certificate.Purpose`; `Invoice.Certificate` and `AuthorizedBy`.
- Customer abroad: `SavedCustomer.ID` and `Foreign`.
- `InvoiceServiceInput.ForeignTrade` (and `InvoiceServiceSnapshot.ForeignTrade`); `CityCode`, `Number`, `District` and `Complement` on `InvoiceCustomerAddress`.
- `ServiceTaxProfile.PisCofinsCst` and `ApproximateTaxRates`, also in create and update.
- `InvoiceSummary.CustomerName`, `Description`, `ItemCount`, `ScheduledFor`, `PortalFlag`, `ErrorCode`, `ErrorMessage`; `InvoiceSummaryListParams.Origin`.
- `IntegrationOperationDetail.RemembersCustomer`.
- `TestContractFields`: fails when a mapped schema of the contract has a property the SDK type lacks.

### Notes

- The CNPJ may be alphanumeric. The SDK sends it as given.
- A customer abroad has an empty `TaxID`; pass its `ID` to `Customers.Get`, `Update` and `Remove`.
- `Certificate.CompanyID` is empty for an office certificate.
- `FiscalProfileUpsertParams.SimplesApuracao` also accepts `ISS_MUNICIPAL`.
- Enum values and error codes are open strings.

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
