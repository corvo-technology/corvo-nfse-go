package corvonfse

import (
	"context"
	"net/http"
	"net/url"
)

// Companies manages fiscal companies (emitentes).
type Companies struct {
	t *Transport
}

func listQuery(q *ListParams) url.Values {
	query := url.Values{}
	if q == nil {
		return query
	}
	queryAddInt(query, "limit", q.Limit)
	queryAdd(query, "cursor", q.Cursor)
	return query
}

// Create registers a company. POST /companies — unwrap "data".
func (c *Companies) Create(ctx context.Context, params CompanyCreateParams) (Company, *CorvoError) {
	return requestJSON[Company](ctx, c.t, requestSpec{
		method:   http.MethodPost,
		path:     "/companies",
		jsonBody: params,
	})
}

// Get reads a company by ID. GET /companies/:id — unwrap "data".
func (c *Companies) Get(ctx context.Context, id string) (Company, *CorvoError) {
	return requestJSON[Company](ctx, c.t, requestSpec{
		method: http.MethodGet,
		path:   "/companies/" + url.PathEscape(id),
	})
}

// Update patches the given fields of a company. Unset fields are omitted
// and left unchanged server-side. PATCH /companies/:id — unwrap "data".
func (c *Companies) Update(ctx context.Context, id string, params CompanyUpdateParams) (Company, *CorvoError) {
	return requestJSON[Company](ctx, c.t, requestSpec{
		method:   http.MethodPatch,
		path:     "/companies/" + url.PathEscape(id),
		jsonBody: params,
	})
}

// Remove deletes a company. DELETE /companies/:id — 204 on success.
func (c *Companies) Remove(ctx context.Context, id string) *CorvoError {
	_, err := requestJSON[any](ctx, c.t, requestSpec{
		method: http.MethodDelete,
		path:   "/companies/" + url.PathEscape(id),
	})
	return err
}

// List returns one page of companies plus its pagination.
// GET /companies — unwrap "none".
func (c *Companies) List(ctx context.Context, params *ListParams) ([]Company, Pagination, *CorvoError) {
	return requestPage[Company](ctx, c.t, "/companies", listQuery(params))
}

// Iterate walks every page of companies, calling fn per item until it
// returns false or all pages are consumed. A page failure — including the
// first — is returned as *CorvoError.
func (c *Companies) Iterate(ctx context.Context, params *ListParams, fn func(Company) bool) *CorvoError {
	return iteratePages[Company](ctx, c.t, "/companies", listQuery(params), fn)
}

// NfeSettings reads the NF-e and NFC-e settings of a company (IE, CRT, series,
// defaults, what is missing and readiness).
// GET /companies/:id/nfe-settings — unwrap "data".
func (c *Companies) NfeSettings(ctx context.Context, id string) (NfeSettings, *CorvoError) {
	return requestJSON[NfeSettings](ctx, c.t, requestSpec{
		method: http.MethodGet,
		path:   "/companies/" + url.PathEscape(id) + "/nfe-settings",
	})
}

// NfeSettingsCheckSefaz is NfeSettings with check=sefaz: the API asks the SEFAZ
// now and fills readiness with the live answer.
// GET /companies/:id/nfe-settings?check=sefaz — unwrap "data".
func (c *Companies) NfeSettingsCheckSefaz(ctx context.Context, id string) (NfeSettings, *CorvoError) {
	return requestJSON[NfeSettings](ctx, c.t, requestSpec{
		method: http.MethodGet,
		path:   "/companies/" + url.PathEscape(id) + "/nfe-settings",
		query:  url.Values{"check": {"sefaz"}},
	})
}

// UpdateNfeSettings sets the NF-e and NFC-e settings of a company; fields left
// nil are not changed.
// PUT /companies/:id/nfe-settings — unwrap "data".
func (c *Companies) UpdateNfeSettings(ctx context.Context, id string, params NfeSettingsUpdateParams) (NfeSettings, *CorvoError) {
	return requestJSON[NfeSettings](ctx, c.t, requestSpec{
		method:   http.MethodPut,
		path:     "/companies/" + url.PathEscape(id) + "/nfe-settings",
		jsonBody: params,
	})
}

// CreateBatch registers up to 100 companies from their CNPJ (office mode). Each
// row is answered on its own, so check Results. 5 calls per minute.
// POST /companies/batch — unwrap "data".
func (c *Companies) CreateBatch(ctx context.Context, params CompanyBatchParams) (CompanyBatchResult, *CorvoError) {
	return requestJSON[CompanyBatchResult](ctx, c.t, requestSpec{
		method:   http.MethodPost,
		path:     "/companies/batch",
		jsonBody: params,
	})
}

func proxyStatusQuery(status ProxyStatus, params *ListParams) url.Values {
	query := listQuery(params)
	queryAdd(query, "proxyStatus", string(status))
	return query
}

// ListByProxyStatus is List filtered by ProxyStatus (office mode).
// GET /companies?proxyStatus= — unwrap "none".
func (c *Companies) ListByProxyStatus(ctx context.Context, status ProxyStatus, params *ListParams) ([]Company, Pagination, *CorvoError) {
	return requestPage[Company](ctx, c.t, "/companies", proxyStatusQuery(status, params))
}

// IterateByProxyStatus walks every page of ListByProxyStatus.
func (c *Companies) IterateByProxyStatus(ctx context.Context, status ProxyStatus, params *ListParams, fn func(Company) bool) *CorvoError {
	return iteratePages[Company](ctx, c.t, "/companies", proxyStatusQuery(status, params), fn)
}
