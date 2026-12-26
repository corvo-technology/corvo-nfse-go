# corvo-nfse-go

Go SDK for the **[Corvo](https://corvo.tech) NFS-e API**: register companies, calculate taxes, issue Brazilian service invoices (NFS-e), follow them by webhook and download the PDF and XML.

- **Go 1.22+**, `net/http` only, **no dependencies**.
- Every call returns `(T, *CorvoError)`: API, network and timeout failures are values, never panics. The error carries the server's `Code`, the HTTP `Status`, the `RequestID` and the field-level `Details`.
- Cursor-paginated lists with an `Iterate` helper that walks every page.
- Idempotency keys for issuing an invoice and sending an email.
- HMAC-SHA256 webhook verification in constant time.

Full API reference: <https://corvo.tech/en/docs>. The machine-readable contract (OpenAPI) is at <https://corvo.tech/openapi.json>; a copy of version 0.7.0 is vendored in `spec/openapi.json` and the tests check that the SDK implements every one of its 128 operations.

## Install

```sh
go get github.com/corvo-technology/corvo-nfse-go
```

The package name is `corvonfse`.

## Quickstart

Start with a `corvo_test_...` key: invoices issued with it have no fiscal value.

```go
package main

import (
	"context"
	"fmt"
	"log"

	corvonfse "github.com/corvo-technology/corvo-nfse-go"
)

func main() {
	// APIKey falls back to CORVO_API_KEY; BaseURL to CORVO_BASE_URL
	// (default https://api.corvo.tech).
	client := corvonfse.NewClient(corvonfse.Options{APIKey: "corvo_test_..."})
	ctx := context.Background()

	companies, page, err := client.Companies.List(ctx, &corvonfse.ListParams{Limit: 10})
	if err != nil {
		log.Fatalf("%s (HTTP %d, request %s)", err.Code, err.Status, err.RequestID)
	}
	fmt.Println(len(companies), page.HasMore)
}
```

`NewClient` is the only call that panics: it fails fast on a missing API key, an invalid base URL, or a plain `http://` URL on a public host.

### Workspaces

One workspace for each company or client of your system, all using your plan and your API key. Creating one needs an **active paid plan** (with a test key too) and a `full_access` key.

```go
// 1. Create a workspace for a client and store its ID in your database.
ws, err := client.Workspaces.Create(ctx, corvonfse.WorkspaceCreateParams{
	Name:       "Cliente Exemplo",
	ExternalID: "cliente-42", // the same value again returns the same workspace
}, "")

// 2. Work in it. The new client shares the key and the connections; client is unchanged.
acme := client.WithWorkspace(ws.ID)
company, err := acme.Companies.Create(ctx, corvonfse.CompanyCreateParams{
	LegalName: "Empresa Exemplo Ltda", TaxID: "11222333000181",
	TaxRegime: corvonfse.TaxRegimeMEI, MunicipalityCode: "3550308",
})

// 3. Issue an invoice for it (check err after each call).
result, err := acme.Invoices.Create(ctx, corvonfse.InvoiceCreateParams{
	CompanyID:      company.ID,
	Service:        corvonfse.InvoiceServiceInput{Code: "010101", Description: "Consultoria"},
	Amount:         150.50,
	CompetenceDate: "2026-12-25",
}, "order-42")

// 4. Read the usage of the plan and of each workspace.
usage, err := client.Workspaces.Usage(ctx)
for _, row := range usage.Workspaces {
	fmt.Println(row.Name, row.Used)
}
```

Three ways to choose the workspace, from the weakest to the strongest: `Options.WorkspaceID` (every call of the client), `client.WithWorkspace(id)` (a derived client) and `corvonfse.ContextWithWorkspace(ctx, id)` (one call, or any group of calls sharing the context). The id passed to `WithWorkspace` or `ContextWithWorkspace` must not be empty or only spaces: the call sends no request and returns a `*CorvoError` with code `validation_error`, so an unfilled variable never acts on another workspace. To go back to the key's own workspace, use `client.WithoutWorkspace()` or `corvonfse.ContextWithoutWorkspace(ctx)`. `Options.WorkspaceID` left empty means not configured (no header). The header is never sent by `Workspaces`, `Plans` and `Health`.

Each workspace only sees its own data: the ID of something from another workspace answers `404`, as does a workspace that is not yours (`ERROR_WORKSPACE_NOT_FOUND`).

Change a monthly limit with `Workspaces.Update`: leave `MonthlyLimit` nil to keep it, `corvonfse.Some(50)` to set it, `corvonfse.Null[int]()` to remove it.

Webhook events say where they happened: unmarshal the body (after `VerifySignature`) into `corvonfse.WebhookPayload` and read `WorkspaceID`.

### Register a company

```go
company, err := client.Companies.Create(ctx, corvonfse.CompanyCreateParams{
	LegalName:          "Empresa Exemplo Ltda",
	TaxID:              "11222333000181",
	TaxRegime:          corvonfse.TaxRegimeSimplesNacional, // MEI or Simples Nacional: the only regimes Corvo serves
	SimplesRate:        "6.54",                             // required for Simples Nacional: effective DAS rate (%), ignored for MEI
	MunicipalityCode:   "3550308", // IBGE code, 7 digits
	DefaultServiceCode: "010101",  // optional: used when an invoice omits service.code
})
```

In `live`, also upload the A1 certificate. The company is ready when `company.Status` is `"ready"` and `company.SetupGaps` is empty.

### Estimate the taxes before issuing

Nothing is issued, stored or charged.

```go
estimate, err := client.Invoices.Calculate(ctx, corvonfse.InvoiceCreateParams{
	CompanyTaxID:   "11222333000181",
	Service:        corvonfse.InvoiceServiceInput{Description: "Consultoria"},
	Amount:         1500,
	CompetenceDate: "2026-10-16",
})
// estimate.Status is "ready" or "blocked": a fiscal gap is data, not an error.
```

### Issue an invoice

Issuing is asynchronous: a successful call means the request was accepted, not that the invoice is authorized. Follow the status with `Invoices.Get` or webhooks.

```go
result, err := client.Invoices.Create(ctx, corvonfse.InvoiceCreateParams{
	CompanyTaxID: "11222333000181", // or CompanyID
	// Customer is optional: leave it nil for an invoice without one.
	Customer:       &corvonfse.InvoiceCustomerInput{TaxID: "52998224725", Name: "Cliente", Email: "cliente@example.com"},
	Service:        corvonfse.InvoiceServiceInput{Description: "Consultoria"}, // code and city default to the company's
	Amount:         150.50,
	CompetenceDate: "2026-10-16",
}, "order-42") // idempotency key: the same key never issues twice
invoice := result.Invoice // queued; follow it with Invoices.Get or webhooks
```

`Options.Type` `InvoiceTypeSchedule` or `InvoiceTypeRecurring` does not issue an invoice: the API creates a **schedule** and `result.Schedule` is set (`result.IsSchedule()`). The note exists only when the schedule runs (09:00 America/Sao_Paulo, Monday to Friday). `CompetenceDate` is the first run and must be from tomorrow on.

```go
result, err := client.Invoices.Create(ctx, corvonfse.InvoiceCreateParams{
	CompanyTaxID:   "11222333000181",
	Service:        corvonfse.InvoiceServiceInput{Description: "Mensalidade"},
	Amount:         300,
	CompetenceDate: "2026-12-01",
	Options: &corvonfse.InvoiceCreateOptions{
		Type:       corvonfse.InvoiceTypeRecurring,
		Recurrence: &corvonfse.InvoiceRecurrence{Frequency: corvonfse.FrequencyMonthly},
	},
}, "")
runs, _, err := client.Schedules.ListRuns(ctx, result.Schedule.ID, nil)
```

To declare a deduction from the ISS base, set `Deduction` (greater than 0 and less than `Amount` minus `Discount`). The invoice is still issued for the full `Amount`, and you are responsible for the declared value.

### Issue up to 50 invoices at once

`CreateBatch` takes 1 to 50 items (they can belong to different companies). Items are checked one by one: valid ones are saved together, invalid ones come back `rejected` and are not saved. Set `IdempotencyKey` on each item, so repeating the batch after a timeout returns the saved ones with `Replayed`.

```go
summary, err := client.Invoices.CreateBatch(ctx, []corvonfse.InvoiceBatchItem{
	{
		InvoiceCreateParams: corvonfse.InvoiceCreateParams{
			CompanyTaxID:   "11222333000181",
			Service:        corvonfse.InvoiceServiceInput{Description: "Consultoria"},
			Amount:         150.50,
			CompetenceDate: "2026-10-16",
		},
		IdempotencyKey: "sheet-row-2",
	},
})
for _, r := range summary.Results {
	if r.Status == "rejected" {
		fmt.Println(r.Index, r.Error.Code, r.Error.Message)
	}
}
```

The route allows 10 batches per minute per tenant (`429` with `Retry-After`).

### NF-e and NFC-e (products)

NF-e (model 55) and NFC-e (model 65) use the same `/invoices` routes as the NFS-e, told apart by `type`. They run in the test environment only for now: a live key answers `NFE_PRODUCTION_DISABLED`. Corvo does not calculate the taxes of products: you inform CFOP, NCM and CSOSN. The NFS-e methods (`Create`, `Get`, `List`, `Cancel`) are unchanged; the product methods have their own names.

```go
// 1. Fill the company once (IE, CRT, series).
crt := 1
_, err := client.Companies.UpdateNfeSettings(ctx, companyID, corvonfse.NfeSettingsUpdateParams{
	CRT: &crt, StateRegistration: "111222333444",
})

nfe := corvonfse.NfeCreateParams{
	CompanyID:  companyID,
	ExternalID: "ORDER-9",
	Items: []corvonfse.NfeItem{{
		Code: "A1", Description: "T-shirt", NCM: "61091000", CFOP: "5102",
		Unit: "UN", Quantity: 2, UnitPrice: 50,
		Tax: &corvonfse.NfeItemTax{CSOSN: "102"},
	}},
	Payments: []corvonfse.NfePayment{{TPag: "01", Amount: 100}},
	Recipient: corvonfse.NfeRecipient{
		TaxID: "12345678909", Name: "Maria Silva", IndIeDest: 9,
		Address: corvonfse.NfeAddress{Street: "Rua A", Number: "1", District: "Centro",
			Zip: "01310100", CityCode: "3550308", City: "Sao Paulo", State: "SP"},
	},
}

// 2. Estimate the totals, and dry-run everything (nothing is sent or charged).
calc, err := client.Invoices.CalculateProducts(ctx, corvonfse.ProductCalculateParams{
	Type: corvonfse.TypeNfe, CompanyID: companyID,
	Items: []corvonfse.ProductCalculateItem{{NCM: "61091000", CFOP: "5102", Quantity: 2, UnitPrice: 50}},
})
check, err := client.Invoices.ValidateNfe(ctx, nfe, false) // true also returns the preview XML

// 3. Issue (the Idempotency-Key is required), then follow it until "authorized".
res, err := client.Invoices.CreateNfe(ctx, nfe, "order-9-nfe")
doc, err := client.Invoices.GetDocument(ctx, res.Document.ID)
if doc.Nfe != nil && doc.Nfe.Status == corvonfse.NfeStatusAuthorized {
	fmt.Println(doc.Nfe.AccessKey)
}

// 4. Cancel, or send a correction letter (CC-e, NF-e only).
_, err = client.Invoices.CancelNfe(ctx, res.Document.ID, corvonfse.NfeCancelParams{
	Justification: "Order cancelled by the customer before delivery",
})
event, err := client.Invoices.Correct(ctx, res.Document.ID, "Fix the delivery address to Rua das Flores, 20")
```

An NFC-e is the same with `CreateNfce(ctx, corvonfse.NfceCreateParams{...}, key)`: the recipient is optional, `IndPres` is 1, 4 or 5, and `Contingency: "offline"` issues it off-line (the answer already has `AccessKey`, `QRCode`, `PDFURL` and `XMLURL`). It has no correction letter, and should be cancelled within 30 minutes.

Find a note by your own reference, of any type:

```go
doc, err := client.Invoices.GetByExternalID(ctx, "ORDER-9") // 404 when none, 409 EXTERNAL_ID_AMBIGUOUS when many
switch doc.Type {
case "nfse":
	fmt.Println(doc.Invoice.Status)
case "nfe", "nfce":
	fmt.Println(doc.Nfe.Status)
}
```

Lists: `ListNfe` / `IterateNfe` (`Type: corvonfse.TypeNfe` or `TypeNfce`), and `ListAll` / `IterateAll` for every type in one short shape (`InvoiceSummary`). `InvoiceListParams.ExternalID` still filters the NFS-e. A rejected note is fixed with `ResubmitNfe` / `ResubmitNfce` (same number) or given up with `Discard`; `Sync` asks the SEFAZ again when a note is in `manual_review`; `NfeTimeline` is its history. Skipped numbers: `NumberGaps`, `Inutilize` and `ListInutilizations`. The webhook events `nfe.*` and `nfce.*` are in `WebhookEvents`, and `Deliveries.List` takes `DocumentID`. Product favorites use `ServiceFavorites.Create` with `Kind: "product"`; saved customers keep `Address`, `IndIeDest` and `StateRegistration` for the NF-e recipient.

### Sales through a marketplace

Save the platform once, then name it on the NF-e. The CNPJ may be alphanumeric.

```go
market, err := client.NfeMarketplaces.Save(ctx, companyID, corvonfse.NfeMarketplaceSaveParams{
	Name: "Loja Exemplo", CNPJ: "11222333000181", StoreID: "minha-loja",
})
nfe.IndPres = 2
nfe.Intermediary = &corvonfse.NfeIntermediary{CNPJ: market.CNPJ, ID: market.StoreID}
check, err := client.Invoices.ValidateNfe(ctx, nfe, false)
if check.Warnings != nil { // warnings never block the note
	for _, w := range *check.Warnings {
		fmt.Println(w.Code, w.Message)
	}
}
```

### MEI yearly limit

```go
limit, err := client.MEILimit.Get(ctx, companyID, 0) // 0: the current year
if limit.Applicable {
	fmt.Println(limit.Status, limit.Remaining)
}
// What was billed outside Corvo (replaces the previous value).
limit, err = client.MEILimit.SetManualRevenue(ctx, companyID, corvonfse.MeiManualRevenueParams{Year: 2026, Amount: 12500.50})
```

### Office mode (accounting firms)

Off by default. One certificate of the office issues for many companies, each with its power of attorney.

```go
on := true
_, err := client.Settings.Update(ctx, corvonfse.SettingsUpdateParams{ProxyMode: &on})

pfx, _ := os.ReadFile("office.pfx")
cert, err := client.Certificates.UploadOffice(ctx, pfx, os.Getenv("CERT_PASSWORD"), "")

batch, err := client.Companies.CreateBatch(ctx, corvonfse.CompanyBatchParams{
	CertificateID: cert.ID,
	Items: []corvonfse.CompanyBatchItem{
		{CNPJ: "11222333000181"}, // regime from the public registry
		{CNPJ: "11444777000161", Regime: corvonfse.TaxRegimeSimplesNacional, Aliquota: "6.54"},
	},
})
for _, row := range batch.Results {
	if row.Status == "error" {
		fmt.Println(row.CNPJ, row.Code)
	}
}

// Companies whose power of attorney the government refused.
companies, _, err := client.Companies.ListByProxyStatus(ctx, corvonfse.ProxyStatusProblem, nil)
```

At renewal use `Certificates.ReplaceOffice`: every company moves to the new certificate at once.

### Cancel an invoice

```go
invoice, err := client.Invoices.Cancel(ctx, invoiceID, corvonfse.InvoiceCancelParams{
	Reason:      corvonfse.CancellationIssueError, // or CancellationServiceNotProvided, CancellationOther
	Description: "Wrong amount on the invoice",
})
```

- `queued`: cancelled at once, `Status` is `cancelled` with `CancelledAt` set.
- `authorized`: `Status` is `cancelling` while the cancellation is processed at the Sefin. The issuance credit is not refunded.
- `processing`: stays `processing` with `CancellationRequestedAt` set and is cancelled once authorized.

`Description` (15 to 255 characters) is required for an authorized or processing invoice and optional for a queued one. Read the invoice again (or listen to the `nfse.invoice.cancelled` and `nfse.invoice.cancellation_rejected` webhooks) to see the outcome: `cancelled`, or back to `authorized` with `LastErrorCode` when the cancellation was rejected.

### Look up a CNPJ, customers and favorite services

```go
profile, err := client.CNPJ.Lookup(ctx, "11222333000181") // legal name, address, MEI/Simples

customers, page, err := client.Customers.Search(ctx, &corvonfse.CustomerSearchParams{Search: "Ana"})
_, err = client.Customers.Update(ctx, "52998224725", corvonfse.CustomerUpdateParams{
	Email: corvonfse.Null[string](), // an explicit null clears the e-mail
})

fav, err := client.ServiceFavorites.Create(ctx, companyID, corvonfse.ServiceFavoriteCreateParams{
	Label: "Consultoria", ServiceCode: "010101", Description: "Consultoria em TI",
})
```

### Send the monthly package to the accountant

```go
_, err := client.AccountantPackage.Update(ctx, companyID, corvonfse.AccountantPackageUpdateParams{
	AccountantEmail: corvonfse.Some("contador@example.com"),
})
sent, err := client.AccountantPackage.Send(ctx, companyID, "2026-10") // sent.Status
zip, err := client.InvoicePackage.Download(ctx, companyID, "2026-10", nil) // zip.Buffer
```

### Import invoices from a spreadsheet

```go
started, err := client.Imports.Start(ctx, csvBytes, "notas.csv", companyID)
// poll until job.Status == corvonfse.ImportReady, fix rows, then emit
job, err := client.Imports.Get(ctx, started.ID)
job, err = client.Imports.Emit(ctx, started.ID, &corvonfse.ImportEmitParams{})
```

### Substitute an invoice, resolve manual review

```go
newInvoice, err := client.Invoices.Substitute(ctx, invoiceID, corvonfse.InvoiceSubstituteParams{
	Description: "Valor corrigido", // why
}, "sub-1")
_, err = client.Invoices.Review(ctx, corvonfse.InvoiceReviewParams{
	Action: corvonfse.ReviewRetry, InvoiceIDs: []string{id},
})
```

### Lists and iteration

```go
items, page, err := client.Companies.List(ctx, &corvonfse.ListParams{Limit: 100})

err = client.Invoices.Iterate(ctx, &corvonfse.InvoiceListParams{
	Status: corvonfse.InvoiceStatusAuthorized,
}, func(inv corvonfse.Invoice) bool {
	fmt.Println(inv.ID)
	return true // return false to stop early
})
```

### Download the PDF or XML

The invoice must be `authorized` and have its documents ready.

```go
pdf, err := client.Invoices.PDF(ctx, invoice.ID)
if err == nil {
	_ = os.WriteFile("nfse.pdf", pdf.Buffer, 0o644) // also pdf.MimeType and pdf.FileName
}
```

### Verify webhook signatures

```go
body, _ := io.ReadAll(r.Body) // the raw bytes: do not parse and re-serialize first
if !corvonfse.VerifySignature(body, r.Header.Get("X-Corvo-Signature"), secret) {
	http.Error(w, "invalid signature", http.StatusBadRequest)
	return
}
// Deduplicate by event id: the same event can be delivered more than once.
```

`VerifySignature` never panics: a malformed header, an empty secret or a mismatch return `false`.

## Resources

| Field | Operations |
| --- | --- |
| `client.Workspaces` | `Create`, `List`, `Iterate`, `Get`, `Update`, `Usage` |
| `client.Companies` | `Create`, `CreateBatch`, `Get`, `Update`, `Remove`, `List`, `Iterate`, `ListByProxyStatus`, `IterateByProxyStatus`, `NfeSettings`, `UpdateNfeSettings` |
| `client.NfeMarketplaces` | `List`, `Save`, `Remove` |
| `client.MEILimit` | `Get`, `SetManualRevenue` |
| `client.Settings` | `Get`, `Update` (office mode) |
| `client.DPSSequence` | `Get`, `Set`, `Check`, `Confirm` (continue the DPS numbering) |
| `client.FiscalProfiles` | `List`, `Upsert`, `Approve` |
| `client.ServiceTaxProfiles` | `List`, `Create`, `Update`, `Remove`, `Approve` |
| `client.AccountantPackage` | `Get`, `Update`, `Send`, `ListSends` |
| `client.InvoicePackage` | `Summary`, `Download` (month ZIP) |
| `client.CNPJ` | `Lookup` |
| `client.Customers` | `Search`, `Iterate`, `Get`, `Update`, `Remove` |
| `client.ServiceFavorites` | `List`, `Create`, `Remove` |
| `client.Schedules` | `List`, `Iterate`, `Get`, `Update`, `Pause`, `Resume`, `Cancel`, `ListRuns` |
| `client.Imports` | `Start`, `List`, `Get`, `Emit`, `ListRows`, `IterateRows`, `UpdateRow`, `Discard`, `DownloadTemplate`, `DownloadErrors` |
| `client.Integrations` | `ListProviders` |
| `client.IntegrationConnections` | `List`, `Create`, `Get`, `Validate`, `UpdateCredentials`, `Activate`, `Pause`, `Disconnect`, `ListRules`, `ReplaceRules`, `ListEvents`, `ListOperations` |
| `client.IntegrationOperations` | `CompleteCustomer`, `Retry`, `ListPending`, `Get`, `Resolve`, `Ignore` |
| `client.FiscalPortal` | `Status` |
| `client.Certificates` | `Upload`, `List`, `Remove`; office mode: `ListOffice`, `IterateOffice`, `UploadOffice`, `ReplaceOffice`, `RemoveOffice` |
| `client.Invoices` | `Create`, `CreateBatch`, `Calculate`, `Get`, `List`, `Iterate`, `Events`, `PDF`, `XML`, `DownloadURL`, `SendEmail`, `Substitute`, `Review`, `Overview`, `Cancel`; NF-e/NFC-e: `CreateNfe`, `CreateNfce`, `ValidateNfe`, `ValidateNfce`, `CalculateProducts`, `GetDocument`, `GetByExternalID`, `ListNfe`, `IterateNfe`, `ListAll`, `IterateAll`, `NfeTimeline`, `CancelNfe`, `Correct`, `ResubmitNfe`, `ResubmitNfce`, `Discard`, `Sync`, `Inutilize`, `ListInutilizations`, `IterateInutilizations`, `NumberGaps` |
| `client.Webhooks` | `List`, `Create`, `Remove`, `Test` + `Deliveries.List/Iterate/Stats/Retry` |
| `client.Credits` | `Balance`, `Plans`, `History`, `IterateHistory`, `PreviewPurchase` |
| `client.Billing` | `Plan`, `Usage` |
| `client.Plans` | `List`, `Get`, `Quote` (public price catalog) |
| `client.Health` | `Live`, `Ready` |

Changing plans and the billing portal exist only in the dashboard, so they are not in the SDK. Every method takes a `context.Context` first.

## Plans and credits

Plan slugs are `free`, `solo`, `equipe`, `empresa` and `escala` (plus `self-hosted` on a self-hosted instance). Treat the slug as an open string and read the allowances from the plan. `Credits.Balance` returns `Balance` (plan notes left plus loose notes), `PlanRemaining` and `AvulsoBalance`; there is no overage billing. `Billing.Plan` answers `NO_PLAN_ASSIGNED` (404) for a workspace without a plan.

A `corvo_test_` key only sees the test environment: it cannot reach live webhooks or integration connections, so use a `corvo_live_` key to manage those. Webhook URLs that resolve to private networks are rejected.

## Configuration

| Option | Env fallback | Default |
| --- | --- | --- |
| `APIKey` | `CORVO_API_KEY` | required |
| `BaseURL` | `CORVO_BASE_URL` | `https://api.corvo.tech` |
| `Prefix` | none | `v1` |
| `WorkspaceID` | none | none (the key's workspace) |
| `Timeout` | none | 30s per request |
| `AllowInsecureHTTP` | none | `false` (loopback and private hosts are always allowed) |
| `HTTPClient` | none | pooled `*http.Client` |

## Behavior

- **Auth.** Every request sends `X-API-Key`. Keys are `corvo_test_...` or `corvo_live_...` and belong to one account and environment; the key decides the environment. `Corvo-Workspace` is sent only when a workspace is set (see Workspaces).
- **Responses.** Single resources and list items come back as the API's `data`; lists add `pagination`. Optional fields that are absent map to their zero value.
- **Errors.** Network failures, timeouts, non-2xx responses and malformed JSON all return a `*CorvoError`. `Code` is the API's `ERROR_*` code, falling back to `http_<status>`; local validation (empty workspace id) uses `validation_error`, transport failures use `network_error`, `timeout` and `invalid_json`. On `429`, `RetryAfter` holds the seconds to wait. `Iterate` reports a failed page the same way.

## Development

```sh
go build ./...
go vet ./...
go test ./...    # unit tests with httptest + contract coverage of spec/openapi.json
golangci-lint run
```

`TestContractCoverage` loads `spec/openapi.json` and fails when an operation of the contract is not implemented; see `spec/README.md` to update it. The live test in `test/contract/` runs only when `CORVO_API_KEY` and `CORVO_BASE_URL` point to a reachable instance.

## License

[MIT](LICENSE) © Corvo Technology
