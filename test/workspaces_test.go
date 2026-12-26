package test

import (
	"context"
	"encoding/json"
	"net/http"
	"sync"
	"testing"

	corvonfse "github.com/corvo-technology/corvo-nfse-go"
)

const (
	wsA = "11111111-1111-4111-8111-111111111111"
	wsB = "22222222-2222-4222-8222-222222222222"
	wsC = "33333333-3333-4333-8333-333333333333"
)

const workspaceJSON = `{"data":{"id":"` + wsA + `","name":"Cliente Exemplo","externalId":"cli-1",
"monthlyLimit":100,"used":3,"remaining":97,"createdAt":"2026-12-25T12:00:00Z"}}`

// recorder answers every request with body and keeps what it received.
type recorder struct {
	mu   sync.Mutex
	got  []capture
	body string
}

func (rec *recorder) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	c := record(r)
	rec.mu.Lock()
	rec.got = append(rec.got, c)
	rec.mu.Unlock()
	body := rec.body
	if body == "" {
		body = `{"data":null}`
	}
	writeJSON(w, http.StatusOK, body)
}

func (rec *recorder) last(t *testing.T) capture {
	t.Helper()
	rec.mu.Lock()
	defer rec.mu.Unlock()
	if len(rec.got) == 0 {
		t.Fatal("no request received")
	}
	return rec.got[len(rec.got)-1]
}

func TestWorkspacesRequests(t *testing.T) {
	ctx := context.Background()
	limit := 100
	cases := []struct {
		name, method, path, query, body, idempotencyKey string
		call                                            func(c *corvonfse.Client) *corvonfse.CorvoError
	}{
		{
			name: "create with every field", method: "POST", path: "/v1/workspaces",
			body: `{"name":"Cliente Exemplo","externalId":"cli-1","monthlyLimit":100}`, idempotencyKey: "key-1",
			call: func(c *corvonfse.Client) *corvonfse.CorvoError {
				_, err := c.Workspaces.Create(ctx, corvonfse.WorkspaceCreateParams{Name: "Cliente Exemplo", ExternalID: "cli-1", MonthlyLimit: &limit}, "key-1")
				return err
			},
		},
		{
			name: "create with the name only", method: "POST", path: "/v1/workspaces", body: `{"name":"Cliente Exemplo"}`,
			call: func(c *corvonfse.Client) *corvonfse.CorvoError {
				_, err := c.Workspaces.Create(ctx, corvonfse.WorkspaceCreateParams{Name: "Cliente Exemplo"}, "")
				return err
			},
		},
		{
			name: "list", method: "GET", path: "/v1/workspaces", query: "cursor=abc&externalId=cli-1&limit=10",
			call: func(c *corvonfse.Client) *corvonfse.CorvoError {
				_, _, err := c.Workspaces.List(ctx, &corvonfse.WorkspaceListParams{ExternalID: "cli-1", Limit: 10, Cursor: "abc"})
				return err
			},
		},
		{
			name: "get", method: "GET", path: "/v1/workspaces/" + wsA,
			call: func(c *corvonfse.Client) *corvonfse.CorvoError {
				_, err := c.Workspaces.Get(ctx, wsA)
				return err
			},
		},
		{
			name: "update keeps the limit", method: "PATCH", path: "/v1/workspaces/" + wsA, body: `{"name":"Novo Nome"}`,
			call: func(c *corvonfse.Client) *corvonfse.CorvoError {
				_, err := c.Workspaces.Update(ctx, wsA, corvonfse.WorkspaceUpdateParams{Name: "Novo Nome"})
				return err
			},
		},
		{
			name: "update removes the limit", method: "PATCH", path: "/v1/workspaces/" + wsA, body: `{"monthlyLimit":null}`,
			call: func(c *corvonfse.Client) *corvonfse.CorvoError {
				_, err := c.Workspaces.Update(ctx, wsA, corvonfse.WorkspaceUpdateParams{MonthlyLimit: corvonfse.Null[int]()})
				return err
			},
		},
		{
			name: "update sets the limit", method: "PATCH", path: "/v1/workspaces/" + wsA,
			body: `{"externalId":"cli-2","monthlyLimit":50}`,
			call: func(c *corvonfse.Client) *corvonfse.CorvoError {
				_, err := c.Workspaces.Update(ctx, wsA, corvonfse.WorkspaceUpdateParams{ExternalID: "cli-2", MonthlyLimit: corvonfse.Some(50)})
				return err
			},
		},
		{
			name: "usage", method: "GET", path: "/v1/workspaces/usage",
			call: func(c *corvonfse.Client) *corvonfse.CorvoError {
				_, err := c.Workspaces.Usage(ctx)
				return err
			},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			rec := &recorder{}
			client, _ := newTestClient(t, rec)
			if err := tc.call(client.WithWorkspace(wsB)); err != nil {
				t.Fatal(err)
			}
			got := rec.last(t)
			if got.method != tc.method || got.path != tc.path || got.query != tc.query {
				t.Errorf("got %s %s?%s", got.method, got.path, got.query)
			}
			if got.body != tc.body {
				t.Errorf("body: got %s, want %s", got.body, tc.body)
			}
			if got.header.Get("Idempotency-Key") != tc.idempotencyKey {
				t.Errorf("Idempotency-Key: got %q", got.header.Get("Idempotency-Key"))
			}
			contentType := ""
			if tc.body != "" {
				contentType = "application/json"
			}
			if got.header.Get("Content-Type") != contentType || got.header.Get("X-API-Key") != apiKey {
				t.Errorf("unexpected headers: %v", got.header)
			}
			if _, sent := got.header["Corvo-Workspace"]; sent {
				t.Error("Corvo-Workspace must never be sent on /workspaces")
			}
		})
	}
}

func TestWorkspacesResponses(t *testing.T) {
	ctx := context.Background()
	rec := &recorder{body: workspaceJSON}
	client, _ := newTestClient(t, rec)
	ws, err := client.Workspaces.Create(ctx, corvonfse.WorkspaceCreateParams{Name: "Cliente Exemplo"}, "")
	if err != nil {
		t.Fatal(err)
	}
	if ws.ID != wsA || ws.ExternalID != "cli-1" || ws.Used != 3 || ws.MonthlyLimit == nil || *ws.MonthlyLimit != 100 ||
		ws.Remaining == nil || *ws.Remaining != 97 {
		t.Errorf("unexpected workspace: %+v", ws)
	}

	rec = &recorder{body: `{"data":{"periodStart":"2026-12-01T00:00:00Z","periodEnd":"2027-01-01T00:00:00Z",
"included":null,"used":4,"remaining":null,"workspaces":[{"id":"` + wsA + `","name":"Cliente Exemplo","externalId":null,
"monthlyLimit":null,"used":4,"remaining":null,"isPrincipal":true}]}}`}
	client, _ = newTestClient(t, rec)
	usage, err := client.Workspaces.Usage(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if usage.Included != nil || usage.Used != 4 || len(usage.Workspaces) != 1 {
		t.Fatalf("unexpected usage: %+v", usage)
	}
	if row := usage.Workspaces[0]; !row.IsPrincipal || row.MonthlyLimit != nil || row.ExternalID != "" {
		t.Errorf("unexpected row: %+v", row)
	}
}

func TestWorkspaceHeaderSources(t *testing.T) {
	rec := &recorder{}
	_, server := newTestClient(t, rec)
	plain := corvonfse.NewClient(corvonfse.Options{APIKey: apiKey, BaseURL: server.URL})
	withDefault := corvonfse.NewClient(corvonfse.Options{APIKey: apiKey, BaseURL: server.URL, WorkspaceID: wsA})
	derived := withDefault.WithWorkspace(wsB)
	ctx := context.Background()

	cases := []struct {
		name   string
		client *corvonfse.Client
		ctx    context.Context
		want   string
	}{
		{"absent", plain, ctx, ""},
		{"client option", withDefault, ctx, wsA},
		{"derived client", derived, ctx, wsB},
		{"derived from plain", plain.WithWorkspace(wsB), ctx, wsB},
		{"original unchanged by deriving", plain, ctx, ""},
		{"default unchanged by deriving", withDefault, ctx, wsA},
		{"per call", plain, corvonfse.ContextWithWorkspace(ctx, wsC), wsC},
		{"per call overrides the option", withDefault, corvonfse.ContextWithWorkspace(ctx, wsC), wsC},
		{"per call overrides the derived client", derived, corvonfse.ContextWithWorkspace(ctx, wsC), wsC},
		{"per call removes it", withDefault, corvonfse.ContextWithoutWorkspace(ctx), ""},
		{"derived client removes it", withDefault.WithoutWorkspace(), ctx, ""},
		{"context removes the derived one", derived, corvonfse.ContextWithoutWorkspace(ctx), ""},
		{"binding again after removing", withDefault.WithoutWorkspace().WithWorkspace(wsB), ctx, wsB},
		{"valid context wins over an empty client", plain.WithWorkspace(""), corvonfse.ContextWithWorkspace(ctx, wsC), wsC},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, _ = tc.client.Companies.Get(tc.ctx, "id-1")
			values := rec.last(t).header.Values("Corvo-Workspace")
			switch {
			case tc.want == "" && len(values) != 0:
				t.Errorf("expected no header, got %v", values)
			case tc.want != "" && (len(values) != 1 || values[0] != tc.want):
				t.Errorf("expected %s, got %v", tc.want, values)
			}
		})
	}
}

// Neither a client default nor a per-call value reaches the routes whose
// contract does not list the header.
func TestWorkspaceHeaderNeverSentWhereNotAccepted(t *testing.T) {
	rec := &recorder{}
	client, _ := newTestClient(t, rec)
	bound := client.WithWorkspace(wsA)
	ctx := corvonfse.ContextWithWorkspace(context.Background(), wsB)
	calls := map[string]func(){
		"workspaces create": func() { _, _ = bound.Workspaces.Create(ctx, corvonfse.WorkspaceCreateParams{}, "") },
		"workspaces list":   func() { _, _, _ = bound.Workspaces.List(ctx, nil) },
		"workspaces iterate": func() {
			_ = bound.Workspaces.Iterate(ctx, nil, func(corvonfse.Workspace) bool { return true })
		},
		"workspaces get":    func() { _, _ = bound.Workspaces.Get(ctx, wsA) },
		"workspaces update": func() { _, _ = bound.Workspaces.Update(ctx, wsA, corvonfse.WorkspaceUpdateParams{}) },
		"workspaces usage":  func() { _, _ = bound.Workspaces.Usage(ctx) },
		"plans list":        func() { _, _, _ = bound.Plans.List(ctx, nil) },
		"plans get":         func() { _, _ = bound.Plans.Get(ctx, "solo", "") },
		"plans quote":       func() { _, _ = bound.Plans.Quote(ctx, 10) },
		"health live":       func() { _, _ = bound.Health.Live(ctx) },
		"health ready":      func() { _, _ = bound.Health.Ready(ctx) },
	}
	for name, call := range calls {
		call()
		if got := rec.last(t); got.header.Get("Corvo-Workspace") != "" {
			t.Errorf("%s: sent Corvo-Workspace on %s", name, got.path)
		}
	}
	// "credits/plans" only looks like /plans: it does take the header.
	_, _, _ = bound.Credits.Plans(context.Background(), nil)
	if got := rec.last(t); got.header.Get("Corvo-Workspace") != wsA {
		t.Errorf("expected the header on %s", got.path)
	}
}

func TestWorkspaceHeaderPaginationRetryDownloadUpload(t *testing.T) {
	var mu sync.Mutex
	var got []capture
	client, _ := newTestClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		c := record(r)
		mu.Lock()
		got = append(got, c)
		n := len(got)
		mu.Unlock()
		switch {
		case n == 1:
			writeJSON(w, http.StatusTooManyRequests, `{"code":"ERROR_RATE_LIMIT_EXCEEDED"}`)
		case r.URL.Path == "/v1/companies" && r.URL.Query().Get("cursor") == "":
			writeJSON(w, http.StatusOK, `{"data":[{}],"pagination":{"hasMore":true,"nextCursor":"next"}}`)
		case r.URL.Path == "/v1/companies":
			writeJSON(w, http.StatusOK, `{"data":[{}],"pagination":{"hasMore":false}}`)
		default:
			writeJSON(w, http.StatusOK, `{"data":null}`)
		}
	}))

	for name, run := range map[string]func(c *corvonfse.Client, ctx context.Context){
		"derived client": func(c *corvonfse.Client, ctx context.Context) { exercise(t, c.WithWorkspace(wsA), ctx) },
		"context": func(c *corvonfse.Client, ctx context.Context) {
			exercise(t, c, corvonfse.ContextWithWorkspace(ctx, wsA))
		},
	} {
		t.Run(name, func(t *testing.T) {
			got = nil
			run(client, context.Background())
			// 429, retry, 2 pages, PDF, multipart upload.
			if len(got) != 6 {
				t.Fatalf("expected 6 requests, got %d", len(got))
			}
			for _, c := range got {
				if c.header.Get("Corvo-Workspace") != wsA {
					t.Errorf("%s %s?%s lost the workspace", c.method, c.path, c.query)
				}
			}
		})
	}
}

// exercise makes a call that is rate limited, retries it, then paginates,
// downloads and uploads.
func exercise(t *testing.T, c *corvonfse.Client, ctx context.Context) {
	t.Helper()
	_, err := c.Invoices.Create(ctx, corvonfse.InvoiceCreateParams{}, "order-1")
	if requireError(t, err).Status != http.StatusTooManyRequests {
		t.Fatalf("expected 429, got %v", err)
	}
	if _, err := c.Invoices.Create(ctx, corvonfse.InvoiceCreateParams{}, "order-1"); err != nil {
		t.Fatal(err)
	}
	items := 0
	if err := c.Companies.Iterate(ctx, nil, func(corvonfse.Company) bool { items++; return true }); err != nil || items != 2 {
		t.Fatalf("iterate: %d items, %v", items, err)
	}
	if _, err := c.Invoices.PDF(ctx, "id-1"); err != nil {
		t.Fatal(err)
	}
	if _, err := c.Certificates.Upload(ctx, "id-1", []byte("p12"), "pw", ""); err != nil {
		t.Fatal(err)
	}
}

// Run with -race: clients and contexts for different workspaces share one
// *http.Client, and each request must carry only its own.
func TestWorkspaceConcurrency(t *testing.T) {
	var mu sync.Mutex
	seen := map[string]string{} // path → header
	client, _ := newTestClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		seen[r.URL.Path] = r.Header.Get("Corvo-Workspace")
		mu.Unlock()
		writeJSON(w, http.StatusOK, `{"data":null}`)
	}))
	workspaces := []string{wsA, wsB, wsC, ""} // "" is the key's workspace
	var wg sync.WaitGroup
	want := map[string]string{}
	for i := 0; i < 40; i++ {
		id := workspaces[i%len(workspaces)]
		derivedPath, contextPath := "derived-"+string(rune('A'+i)), "context-"+string(rune('A'+i))
		want["/v1/companies/"+derivedPath], want["/v1/companies/"+contextPath] = id, id
		wg.Add(2)
		go func() {
			defer wg.Done()
			c := client.WithoutWorkspace()
			if id != "" {
				c = client.WithWorkspace(id)
			}
			_, _ = c.Companies.Get(context.Background(), derivedPath)
		}()
		go func() {
			defer wg.Done()
			ctx := corvonfse.ContextWithoutWorkspace(context.Background())
			if id != "" {
				ctx = corvonfse.ContextWithWorkspace(ctx, id)
			}
			_, _ = client.Companies.Get(ctx, contextPath)
		}()
	}
	wg.Wait()
	mu.Lock()
	defer mu.Unlock()
	for path, id := range want {
		if got, ok := seen[path]; !ok || got != id {
			t.Errorf("%s: got %q (received %v), want %q", path, got, ok, id)
		}
	}
}

// An empty or blank id fails before any request, on every kind of call.
func TestWorkspaceBlankIDSendsNothing(t *testing.T) {
	rec := &recorder{}
	client, server := newTestClient(t, rec)
	ctx := context.Background()
	bound := client.WithWorkspace(wsA)
	blankOption := corvonfse.NewClient(corvonfse.Options{APIKey: apiKey, BaseURL: server.URL, WorkspaceID: "  "})

	sources := map[string]struct {
		client *corvonfse.Client
		ctx    context.Context
	}{
		"empty client":   {bound.WithWorkspace(""), ctx},
		"blank client":   {bound.WithWorkspace(" \t\n"), ctx},
		"blank option":   {blankOption, ctx},
		"empty context":  {bound, corvonfse.ContextWithWorkspace(ctx, "")},
		"blank context":  {client, corvonfse.ContextWithWorkspace(ctx, "   ")},
		"context wins":   {client.WithWorkspace(wsB), corvonfse.ContextWithWorkspace(ctx, "")},
		"no context":     {client.WithWorkspace(""), nil},
		"nil parent ctx": {client, corvonfse.ContextWithWorkspace(nil, "")}, //nolint:staticcheck // nil is accepted
	}
	for name, source := range sources {
		c, ctx := source.client, source.ctx
		calls := map[string]func() *corvonfse.CorvoError{
			"json": func() *corvonfse.CorvoError {
				_, err := c.Invoices.Create(ctx, corvonfse.InvoiceCreateParams{}, "order-1")
				return err
			},
			"upload": func() *corvonfse.CorvoError {
				_, err := c.Certificates.Upload(ctx, "id-1", []byte("p12"), "pw", "")
				return err
			},
			"download": func() *corvonfse.CorvoError {
				_, err := c.Invoices.PDF(ctx, "id-1")
				return err
			},
			"page": func() *corvonfse.CorvoError {
				_, _, err := c.Companies.List(ctx, nil)
				return err
			},
			"iterate": func() *corvonfse.CorvoError {
				return c.Companies.Iterate(ctx, nil, func(corvonfse.Company) bool {
					t.Error("iterate yielded an item")
					return true
				})
			},
		}
		for kind, call := range calls {
			err := call()
			if err == nil || err.Code != "validation_error" || err.Status != 0 {
				t.Errorf("%s/%s: got %v", name, kind, err)
			}
		}
	}
	if len(rec.got) != 0 {
		t.Errorf("expected no request, got %d", len(rec.got))
	}
}

// Routes without the header are not affected by a blank id.
func TestWorkspaceBlankIDWhereNotAccepted(t *testing.T) {
	rec := &recorder{}
	client, _ := newTestClient(t, rec)
	bad := client.WithWorkspace("")
	ctx := corvonfse.ContextWithWorkspace(context.Background(), " ")
	if _, err := bad.Workspaces.Usage(ctx); err != nil {
		t.Fatal(err)
	}
	if got := rec.last(t); got.header.Get("Corvo-Workspace") != "" {
		t.Errorf("sent the header on %s", got.path)
	}
}

func TestWorkspaceErrorCodes(t *testing.T) {
	codes := map[string]int{
		"ERROR_WORKSPACE_NOT_FOUND":           404,
		"ERROR_WORKSPACE_KEY_NOT_ALLOWED":     403,
		"ERROR_WORKSPACE_HEADER_NOT_ALLOWED":  400,
		"ERROR_WORKSPACE_PLAN_REQUIRED":       403,
		"ERROR_WORKSPACE_PLAN_SHARED":         403,
		"ERROR_WORKSPACE_EXTERNAL_ID_TAKEN":   409,
		"ERROR_WORKSPACE_PENDING_DELETION":    409,
		"ERROR_WORKSPACE_SHARING_UNAVAILABLE": 400,
		"ERROR_WORKSPACE_LIMIT_REACHED":       402,
		"ERROR_ACCOUNT_DELETION_PENDING":      409,
	}
	for code, status := range codes {
		client, _ := newTestClient(t, http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			writeJSON(w, status, `{"code":"`+code+`","message":"Falha","requestId":"req-1"}`)
		}))
		_, err := client.Workspaces.Get(context.Background(), wsA)
		if e := requireError(t, err); e.Code != code || e.Status != status || e.RequestID != "req-1" {
			t.Errorf("%s: got %+v", code, e)
		}
	}
}

func TestWorkspaceIDInWebhooks(t *testing.T) {
	var event corvonfse.WebhookPayload
	body := `{"id":"evt_1","type":"nfse.invoice.authorized","environment":"test","createdAt":"2026-12-25T12:00:00Z",
"workspaceId":"` + wsA + `","data":{"invoiceId":"id-1"}}`
	if err := json.Unmarshal([]byte(body), &event); err != nil {
		t.Fatal(err)
	}
	if event.WorkspaceID != wsA || event.Type != "nfse.invoice.authorized" || event.Data["invoiceId"] != "id-1" {
		t.Errorf("unexpected event: %+v", event)
	}
	var delivery corvonfse.WebhookDelivery
	if err := json.Unmarshal([]byte(`{"id":"d-1","workspaceId":"`+wsB+`"}`), &delivery); err != nil || delivery.WorkspaceID != wsB {
		t.Errorf("unexpected delivery: %+v, %v", delivery, err)
	}
}
