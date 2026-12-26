package corvonfse

import (
	"context"
	"net/http"
	"net/url"
)

// Workspaces manages the workspaces that use your plan. It needs a full_access
// key, and its calls never send the Corvo-Workspace header, even on a client
// bound to a workspace.
type Workspaces struct {
	t *Transport
}

func workspaceListQuery(params *WorkspaceListParams) url.Values {
	query := url.Values{}
	if params == nil {
		return query
	}
	queryAdd(query, "externalId", params.ExternalID)
	queryAddInt(query, "limit", params.Limit)
	queryAdd(query, "cursor", params.Cursor)
	return query
}

// Create creates a workspace that uses your plan. It needs an active paid plan,
// with a test key too. No API key is created: keep using yours, with
// Client.WithWorkspace or ContextWithWorkspace. The same ExternalID or
// idempotencyKey again returns the existing workspace, unchanged.
// POST /workspaces — unwrap "data". Returns 201, or 200 when it already existed.
func (w *Workspaces) Create(ctx context.Context, params WorkspaceCreateParams, idempotencyKey string) (Workspace, *CorvoError) {
	return requestJSON[Workspace](ctx, w.t, requestSpec{
		method:         http.MethodPost,
		path:           "/workspaces",
		jsonBody:       params,
		idempotencyKey: idempotencyKey,
	})
}

// List returns one page of the workspaces that use your plan, newest first. The
// workspace of the plan itself is not listed.
// GET /workspaces — unwrap "none".
func (w *Workspaces) List(ctx context.Context, params *WorkspaceListParams) ([]Workspace, Pagination, *CorvoError) {
	return requestPage[Workspace](ctx, w.t, "/workspaces", workspaceListQuery(params))
}

// Iterate walks every page of List, calling fn per item until it returns false
// or all pages are consumed. A page failure — including the first — is returned
// as *CorvoError.
func (w *Workspaces) Iterate(ctx context.Context, params *WorkspaceListParams, fn func(Workspace) bool) *CorvoError {
	return iteratePages[Workspace](ctx, w.t, "/workspaces", workspaceListQuery(params), fn)
}

// Get reads a workspace by ID. GET /workspaces/:id — unwrap "data".
func (w *Workspaces) Get(ctx context.Context, id string) (Workspace, *CorvoError) {
	return requestJSON[Workspace](ctx, w.t, requestSpec{
		method: http.MethodGet,
		path:   "/workspaces/" + url.PathEscape(id),
	})
}

// Update changes the name, the external ID or the monthly limit of a workspace.
// PATCH /workspaces/:id — unwrap "data".
func (w *Workspaces) Update(ctx context.Context, id string, params WorkspaceUpdateParams) (Workspace, *CorvoError) {
	return requestJSON[Workspace](ctx, w.t, requestSpec{
		method:   http.MethodPatch,
		path:     "/workspaces/" + url.PathEscape(id),
		jsonBody: params,
	})
}

// Usage returns the notes used in the billing period by your plan and by each
// workspace (permission billing.view).
// GET /workspaces/usage — unwrap "data".
func (w *Workspaces) Usage(ctx context.Context) (WorkspaceUsageReport, *CorvoError) {
	return requestJSON[WorkspaceUsageReport](ctx, w.t, requestSpec{
		method: http.MethodGet,
		path:   "/workspaces/usage",
	})
}
