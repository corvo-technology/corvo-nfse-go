package corvonfse

import (
	"context"
	"encoding/json"
	"net/http"
	"net/url"
)

// NF-e (model 55) and NFC-e (model 65) share the /invoices routes with the
// NFS-e and are told apart by "type". The NFS-e methods of Invoices (Create,
// Get, List, Cancel and so on) keep working for NFS-e only; the methods below
// serve the products. Both run in the test environment only for now: a live
// key answers NFE_PRODUCTION_DISABLED.

func invoicePath(id string) string {
	return "/invoices/" + url.PathEscape(id)
}

// createDocument posts a note and reads the answer: a note, or a schedule.
func (i *Invoices) createDocument(ctx context.Context, body any, idempotencyKey string) (NfeCreateResult, *CorvoError) {
	var result NfeCreateResult
	raw, cerr := requestJSON[json.RawMessage](ctx, i.t, requestSpec{
		method:         http.MethodPost,
		path:           "/invoices",
		jsonBody:       body,
		idempotencyKey: idempotencyKey,
	})
	if cerr != nil {
		return result, cerr
	}
	if len(raw) == 0 {
		return result, nil
	}
	var probe struct {
		AnchorOn *string `json:"anchor_on"`
	}
	_ = json.Unmarshal(raw, &probe)
	if probe.AnchorOn != nil {
		var schedule Schedule
		if err := json.Unmarshal(raw, &schedule); err != nil {
			return result, invalidJSON(http.StatusAccepted, "")
		}
		result.Schedule = &schedule
		return result, nil
	}
	var accepted NfeAccepted
	if err := json.Unmarshal(raw, &accepted); err != nil {
		return result, invalidJSON(http.StatusAccepted, "")
	}
	result.Document = &accepted
	return result, nil
}

// CreateNfe issues an NF-e (model 55). The Idempotency-Key is required by the
// API for NF-e: the same key returns the first result (Replayed true). With
// Options set the result is a Schedule.
// POST /invoices (type "nfe") — unwrap "data". Returns 202.
func (i *Invoices) CreateNfe(ctx context.Context, params NfeCreateParams, idempotencyKey string) (NfeCreateResult, *CorvoError) {
	return i.createDocument(ctx, params, idempotencyKey)
}

// CreateNfce issues an NFC-e (model 65). An NFC-e issued off-line
// (Contingency "offline", or automatically when the SEFAZ is out of reach)
// answers with the access key, QR Code and file links already set.
// POST /invoices (type "nfce") — unwrap "data".
func (i *Invoices) CreateNfce(ctx context.Context, params NfceCreateParams, idempotencyKey string) (NfeCreateResult, *CorvoError) {
	return i.createDocument(ctx, params, idempotencyKey)
}

func validatePath(includeXML bool) (string, url.Values) {
	query := url.Values{}
	if includeXML {
		query.Set("includeXml", "true")
	}
	return "/invoices/validate", query
}

func (i *Invoices) validate(ctx context.Context, body any, includeXML bool) (NfeValidation, *CorvoError) {
	path, query := validatePath(includeXML)
	return requestJSON[NfeValidation](ctx, i.t, requestSpec{
		method:   http.MethodPost,
		path:     path,
		query:    query,
		jsonBody: body,
	})
}

// ValidateNfe checks an NF-e without sending it (dry-run): it runs the same
// checks as issuing, sends nothing to the SEFAZ, reserves no number and
// charges nothing. includeXML also returns the preview XML.
// POST /invoices/validate — unwrap "data".
func (i *Invoices) ValidateNfe(ctx context.Context, params NfeCreateParams, includeXML bool) (NfeValidation, *CorvoError) {
	return i.validate(ctx, params, includeXML)
}

// ValidateNfce is the dry-run of an NFC-e. See ValidateNfe.
// POST /invoices/validate — unwrap "data".
func (i *Invoices) ValidateNfce(ctx context.Context, params NfceCreateParams, includeXML bool) (NfeValidation, *CorvoError) {
	return i.validate(ctx, params, includeXML)
}

// CalculateProducts estimates the totals of an NF-e or NFC-e without issuing,
// storing or charging anything. Corvo does not calculate the taxes of products:
// the issuer informs CFOP, NCM and CSOSN.
// POST /invoices/calculate (type "nfe" or "nfce") — unwrap "data".
func (i *Invoices) CalculateProducts(ctx context.Context, params ProductCalculateParams) (ProductCalculation, *CorvoError) {
	return requestJSON[ProductCalculation](ctx, i.t, requestSpec{
		method:   http.MethodPost,
		path:     "/invoices/calculate",
		jsonBody: params,
	})
}

// GetDocument reads a note of any type by ID: check Type, then use Invoice
// (nfse) or Nfe (nfe and nfce). GET /invoices/:id — unwrap "data".
func (i *Invoices) GetDocument(ctx context.Context, id string) (InvoiceDocument, *CorvoError) {
	return requestJSON[InvoiceDocument](ctx, i.t, requestSpec{
		method: http.MethodGet,
		path:   invoicePath(id),
	})
}

// GetByExternalID reads a note of any type by your own reference
// (externalId), exact match. It answers 404 when none has it and 409
// EXTERNAL_ID_AMBIGUOUS when more than one does (then list with
// InvoiceListParams.ExternalID).
// GET /invoices/external/:externalId — unwrap "data".
func (i *Invoices) GetByExternalID(ctx context.Context, externalID string) (InvoiceDocument, *CorvoError) {
	return requestJSON[InvoiceDocument](ctx, i.t, requestSpec{
		method: http.MethodGet,
		path:   "/invoices/external/" + url.PathEscape(externalID),
	})
}

func nfeListQuery(params *NfeListParams) url.Values {
	query := url.Values{}
	if params == nil {
		return query
	}
	queryAdd(query, "type", string(params.Type))
	queryAdd(query, "companyId", params.CompanyID)
	queryAdd(query, "status", string(params.Status))
	queryAdd(query, "externalId", params.ExternalID)
	queryAddInt(query, "limit", params.Limit)
	queryAdd(query, "cursor", params.Cursor)
	return query
}

// ListNfe returns one page of NF-e (Type TypeNfe) or NFC-e (Type TypeNfce).
// GET /invoices?type=nfe|nfce — unwrap "none".
func (i *Invoices) ListNfe(ctx context.Context, params *NfeListParams) ([]Nfe, Pagination, *CorvoError) {
	return requestPage[Nfe](ctx, i.t, "/invoices", nfeListQuery(params))
}

// IterateNfe walks every page of NF-e or NFC-e matching params, calling fn per
// item until it returns false or all pages are consumed.
func (i *Invoices) IterateNfe(ctx context.Context, params *NfeListParams, fn func(Nfe) bool) *CorvoError {
	return iteratePages[Nfe](ctx, i.t, "/invoices", nfeListQuery(params), fn)
}

func summaryListQuery(params *InvoiceSummaryListParams) url.Values {
	query := url.Values{}
	query.Set("type", "all")
	if params == nil {
		return query
	}
	queryAdd(query, "companyId", params.CompanyID)
	queryAdd(query, "status", params.Status)
	queryAdd(query, "externalId", params.ExternalID)
	queryAdd(query, "origin", params.Origin)
	queryAddInt(query, "limit", params.Limit)
	queryAdd(query, "cursor", params.Cursor)
	return query
}

// ListAll returns one page of notes of every type (NFS-e, NF-e and NFC-e) in
// one short shape. GET /invoices?type=all — unwrap "none".
func (i *Invoices) ListAll(ctx context.Context, params *InvoiceSummaryListParams) ([]InvoiceSummary, Pagination, *CorvoError) {
	return requestPage[InvoiceSummary](ctx, i.t, "/invoices", summaryListQuery(params))
}

// IterateAll walks every page of ListAll, calling fn per item until it returns
// false or all pages are consumed.
func (i *Invoices) IterateAll(ctx context.Context, params *InvoiceSummaryListParams, fn func(InvoiceSummary) bool) *CorvoError {
	return iteratePages[InvoiceSummary](ctx, i.t, "/invoices", summaryListQuery(params), fn)
}

// NfeTimeline returns the history of an NF-e or NFC-e (status changes and
// events such as cancellation and correction letters).
// GET /invoices/:id/events — unwrap "data".
func (i *Invoices) NfeTimeline(ctx context.Context, id string) ([]NfeTimelineEntry, *CorvoError) {
	return requestJSON[[]NfeTimelineEntry](ctx, i.t, requestSpec{
		method: http.MethodGet,
		path:   invoicePath(id) + "/events",
	})
}

// CancelNfe cancels an authorized NF-e or NFC-e. The answer is the note,
// "cancelling" until the SEFAZ registers the event. An NFC-e should be
// cancelled within 30 minutes of the authorization.
// POST /invoices/:id/cancel — unwrap "data". Returns 202.
func (i *Invoices) CancelNfe(ctx context.Context, id string, params NfeCancelParams) (Nfe, *CorvoError) {
	return requestJSON[Nfe](ctx, i.t, requestSpec{
		method:   http.MethodPost,
		path:     invoicePath(id) + "/cancel",
		jsonBody: params,
	})
}

// Correct sends a correction letter (CC-e) of an NF-e: 15 to 1000 characters,
// up to 20 per note. It fixes text only, never amounts, taxes, parties or
// dates. An NFC-e has none (INVOICE_OPERATION_NOT_SUPPORTED).
// POST /invoices/:id/corrections — unwrap "data". Returns 202.
func (i *Invoices) Correct(ctx context.Context, id string, correction string) (NfeEvent, *CorvoError) {
	return requestJSON[NfeEvent](ctx, i.t, requestSpec{
		method: http.MethodPost,
		path:   invoicePath(id) + "/corrections",
		jsonBody: struct {
			Correction string `json:"correction"`
		}{Correction: correction},
	})
}

// ResubmitNfe corrects a rejected NF-e and sends it again, with the same
// number. PUT /invoices/:id — unwrap "data".
func (i *Invoices) ResubmitNfe(ctx context.Context, id string, params NfeCreateParams) (NfeAccepted, *CorvoError) {
	return requestJSON[NfeAccepted](ctx, i.t, requestSpec{
		method:   http.MethodPut,
		path:     invoicePath(id),
		jsonBody: params,
	})
}

// ResubmitNfce corrects a rejected NFC-e and sends it again, with the same
// number. A note issued off-line accepts only the description, barcode, NCM,
// CEST, unit and additionalInfo (NFCE_CONTINGENCY_FIELD_LOCKED otherwise).
// PUT /invoices/:id — unwrap "data".
func (i *Invoices) ResubmitNfce(ctx context.Context, id string, params NfceCreateParams) (NfeAccepted, *CorvoError) {
	return requestJSON[NfeAccepted](ctx, i.t, requestSpec{
		method:   http.MethodPut,
		path:     invoicePath(id),
		jsonBody: params,
	})
}

// Discard gives up a rejected NF-e or NFC-e. Its number then needs an
// inutilization. POST /invoices/:id/discard — unwrap "data".
func (i *Invoices) Discard(ctx context.Context, id string) (Nfe, *CorvoError) {
	return requestJSON[Nfe](ctx, i.t, requestSpec{
		method: http.MethodPost,
		path:   invoicePath(id) + "/discard",
	})
}

// Sync asks the SEFAZ about the note by its access key; use it on a note in
// manual_review. POST /invoices/:id/sync — unwrap "data".
func (i *Invoices) Sync(ctx context.Context, id string) (Nfe, *CorvoError) {
	return requestJSON[Nfe](ctx, i.t, requestSpec{
		method: http.MethodPost,
		path:   invoicePath(id) + "/sync",
	})
}

// Inutilize tells the SEFAZ that a range of numbers will never be used. The
// answer is "pending"; the result arrives in ListInutilizations and in the
// webhooks nfe.inutilization.completed and nfe.inutilization.rejected. It
// cannot be undone.
// POST /invoices/inutilizations — unwrap "data".
func (i *Invoices) Inutilize(ctx context.Context, params NfeInutilizeParams, idempotencyKey string) (NfeInutilization, *CorvoError) {
	return requestJSON[NfeInutilization](ctx, i.t, requestSpec{
		method:         http.MethodPost,
		path:           "/invoices/inutilizations",
		jsonBody:       params,
		idempotencyKey: idempotencyKey,
	})
}

func inutilizationListQuery(params *NfeInutilizationListParams) url.Values {
	query := url.Values{}
	if params == nil {
		return query
	}
	queryAdd(query, "type", string(params.Type))
	queryAdd(query, "companyId", params.CompanyID)
	queryAdd(query, "status", params.Status)
	queryAddInt(query, "limit", params.Limit)
	queryAdd(query, "cursor", params.Cursor)
	return query
}

// ListInutilizations returns one page of NF-e or NFC-e inutilizations. Type is
// required. GET /invoices/inutilizations — unwrap "none".
func (i *Invoices) ListInutilizations(ctx context.Context, params *NfeInutilizationListParams) ([]NfeInutilization, Pagination, *CorvoError) {
	return requestPage[NfeInutilization](ctx, i.t, "/invoices/inutilizations", inutilizationListQuery(params))
}

// IterateInutilizations walks every page of ListInutilizations.
func (i *Invoices) IterateInutilizations(ctx context.Context, params *NfeInutilizationListParams, fn func(NfeInutilization) bool) *CorvoError {
	return iteratePages[NfeInutilization](ctx, i.t, "/invoices/inutilizations", inutilizationListQuery(params), fn)
}

// NumberGaps lists the numbering gaps per company and series of NF-e
// (TypeNfe) or NFC-e (TypeNfce). companyID is optional.
// GET /invoices/number-gaps — unwrap "data".
func (i *Invoices) NumberGaps(ctx context.Context, docType NfeType, companyID string) ([]NfeNumberGap, *CorvoError) {
	query := url.Values{}
	queryAdd(query, "type", string(docType))
	queryAdd(query, "companyId", companyID)
	return requestJSON[[]NfeNumberGap](ctx, i.t, requestSpec{
		method: http.MethodGet,
		path:   "/invoices/number-gaps",
		query:  query,
	})
}

// NfeMarketplaces manages the marketplaces a company sells on, to fill the NF-e
// Intermediary.
type NfeMarketplaces struct {
	t *Transport
}

func marketplacesPath(companyID string) string {
	return "/companies/" + url.PathEscape(companyID) + "/nfe-marketplaces"
}

// List returns the saved marketplaces (not paginated).
// GET /companies/:companyId/nfe-marketplaces — unwrap "data".
func (m *NfeMarketplaces) List(ctx context.Context, companyID string) ([]NfeMarketplace, *CorvoError) {
	return requestJSON[[]NfeMarketplace](ctx, m.t, requestSpec{
		method: http.MethodGet,
		path:   marketplacesPath(companyID),
	})
}

// Save saves a marketplace; the same CNPJ updates the saved one (up to 30 per
// company). POST /companies/:companyId/nfe-marketplaces — unwrap "data".
func (m *NfeMarketplaces) Save(ctx context.Context, companyID string, params NfeMarketplaceSaveParams) (NfeMarketplace, *CorvoError) {
	return requestJSON[NfeMarketplace](ctx, m.t, requestSpec{
		method:   http.MethodPost,
		path:     marketplacesPath(companyID),
		jsonBody: params,
	})
}

// Remove deletes a saved marketplace and reports whether the API acknowledged
// it; issued NF-e keep their intermediary.
// DELETE /companies/:companyId/nfe-marketplaces/:marketplaceId — unwrap "data".
func (m *NfeMarketplaces) Remove(ctx context.Context, companyID string, marketplaceID string) (bool, *CorvoError) {
	result, err := requestJSON[struct {
		Deleted bool `json:"deleted"`
	}](ctx, m.t, requestSpec{
		method: http.MethodDelete,
		path:   marketplacesPath(companyID) + "/" + url.PathEscape(marketplaceID),
	})
	return result.Deleted, err
}
