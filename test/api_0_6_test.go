package test

import (
	"context"
	"encoding/json"
	"io"
	"mime"
	"mime/multipart"
	"net/http"
	"strings"
	"testing"

	corvonfse "github.com/corvo-technology/corvo-nfse-go"
)

// respond builds a client whose server records the request and answers with
// status and body.
func respond(t *testing.T, status int, body string) (*corvonfse.Client, *capture) {
	t.Helper()
	got := &capture{}
	client, _ := newTestClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		*got = record(r)
		writeJSON(w, status, body)
	}))
	return client, got
}

// newOperations has one case per operation added by contract 0.5.0 and 0.6.0.
// check runs the call and verifies what was decoded.
var newOperations = []struct {
	name, method, path, query, body, response string
	call                                      func(ctx context.Context, c *corvonfse.Client) (bool, *corvonfse.CorvoError)
}{
	{
		name: "Certificates.ListOffice", method: "GET", path: "/v1/certificates", query: "cursor=abc&limit=2",
		response: `{"data":[{"id":"c1","purpose":"proxy","holderName":"Escritorio Exemplo","companiesCount":3}],"pagination":{"limit":2,"hasMore":false}}`,
		call: func(ctx context.Context, c *corvonfse.Client) (bool, *corvonfse.CorvoError) {
			items, page, err := c.Certificates.ListOffice(ctx, &corvonfse.ListParams{Limit: 2, Cursor: "abc"})
			return len(items) == 1 && items[0].CompaniesCount == 3 && items[0].Purpose == corvonfse.CertificatePurposeProxy && page.Limit == 2, err
		},
	},
	{
		name: "Certificates.RemoveOffice", method: "DELETE", path: "/v1/certificates/c1", response: `{"data":null}`,
		call: func(ctx context.Context, c *corvonfse.Client) (bool, *corvonfse.CorvoError) {
			err := c.Certificates.RemoveOffice(ctx, "c1")
			return err == nil, err
		},
	},
	{
		name: "Companies.CreateBatch", method: "POST", path: "/v1/companies/batch",
		body:     `{"items":[{"cnpj":"11222333000181","regime":"MEI"},{"cnpj":"11444777000161","aliquota":"6.54"}],"certificateId":"c1"}`,
		response: `{"data":{"results":[{"cnpj":"11222333000181","status":"created","companyId":"co1"},{"cnpj":"11444777000161","status":"error","code":"SOMETHING_NEW"}],"created":1,"exists":0,"errors":1}}`,
		call: func(ctx context.Context, c *corvonfse.Client) (bool, *corvonfse.CorvoError) {
			r, err := c.Companies.CreateBatch(ctx, corvonfse.CompanyBatchParams{
				CertificateID: "c1",
				Items: []corvonfse.CompanyBatchItem{
					{CNPJ: "11222333000181", Regime: corvonfse.TaxRegimeMEI},
					{CNPJ: "11444777000161", Aliquota: "6.54"},
				},
			})
			return r.Created == 1 && r.Errors == 1 && r.Results[0].CompanyID == "co1" && r.Results[1].Code == "SOMETHING_NEW", err
		},
	},
	{
		name: "Companies.ListByProxyStatus", method: "GET", path: "/v1/companies", query: "limit=5&proxyStatus=problem",
		response: `{"data":[{"id":"co1","certificateId":null,"proxyStatus":"a_new_status","dpsSeries":"2"}],"pagination":{"limit":5,"hasMore":false}}`,
		call: func(ctx context.Context, c *corvonfse.Client) (bool, *corvonfse.CorvoError) {
			items, _, err := c.Companies.ListByProxyStatus(ctx, corvonfse.ProxyStatusProblem, &corvonfse.ListParams{Limit: 5})
			return len(items) == 1 && items[0].ProxyStatus == "a_new_status" && items[0].CertificateID == "" && items[0].DPSSeries == "2", err
		},
	},
	{
		name: "MEILimit.Get", method: "GET", path: "/v1/companies/co1/mei-limit", query: "year=2026",
		response: `{"data":{"applicable":true,"year":2026,"limit":81000,"remaining":1000.5,"status":"near","revenue":{"total":79999.5,"manual":10}}}`,
		call: func(ctx context.Context, c *corvonfse.Client) (bool, *corvonfse.CorvoError) {
			r, err := c.MEILimit.Get(ctx, "co1", 2026)
			return r.Applicable && r.Remaining == 1000.5 && r.Revenue.Manual == 10 && r.Status == "near", err
		},
	},
	{
		name: "MEILimit.SetManualRevenue", method: "PUT", path: "/v1/companies/co1/mei-limit/manual-revenue",
		body: `{"year":2026,"amount":0}`, response: `{"data":{"applicable":false,"year":2026}}`,
		call: func(ctx context.Context, c *corvonfse.Client) (bool, *corvonfse.CorvoError) {
			r, err := c.MEILimit.SetManualRevenue(ctx, "co1", corvonfse.MeiManualRevenueParams{Year: 2026})
			return !r.Applicable && r.Year == 2026, err
		},
	},
	{
		name: "NfeMarketplaces.List", method: "GET", path: "/v1/companies/co1/nfe-marketplaces",
		response: `{"data":[{"id":"m1","name":"Loja Exemplo","storeId":"minha-loja"}]}`,
		call: func(ctx context.Context, c *corvonfse.Client) (bool, *corvonfse.CorvoError) {
			r, err := c.NfeMarketplaces.List(ctx, "co1")
			return len(r) == 1 && r[0].StoreID == "minha-loja", err
		},
	},
	{
		name: "NfeMarketplaces.Save", method: "POST", path: "/v1/companies/co1/nfe-marketplaces",
		body:     `{"name":"Loja Exemplo","cnpj":"11222333000181","storeId":"minha-loja"}`,
		response: `{"data":{"id":"m1","cnpj":"11222333000181"}}`,
		call: func(ctx context.Context, c *corvonfse.Client) (bool, *corvonfse.CorvoError) {
			r, err := c.NfeMarketplaces.Save(ctx, "co1", corvonfse.NfeMarketplaceSaveParams{Name: "Loja Exemplo", CNPJ: "11222333000181", StoreID: "minha-loja"})
			return r.ID == "m1", err
		},
	},
	{
		name: "NfeMarketplaces.Remove", method: "DELETE", path: "/v1/companies/co1/nfe-marketplaces/m1", response: `{"data":{"deleted":true}}`,
		call: func(ctx context.Context, c *corvonfse.Client) (bool, *corvonfse.CorvoError) {
			return c.NfeMarketplaces.Remove(ctx, "co1", "m1")
		},
	},
	{
		name: "Settings.Get", method: "GET", path: "/v1/settings",
		response: `{"data":{"proxyMode":true,"defaultDpsSeries":null,"effectiveDefaultDpsSeries":"2","proxyModeAvailable":true}}`,
		call: func(ctx context.Context, c *corvonfse.Client) (bool, *corvonfse.CorvoError) {
			r, err := c.Settings.Get(ctx)
			return r.ProxyMode && r.DefaultDPSSeries == "" && r.EffectiveDefaultDPSSeries == "2", err
		},
	},
	{
		name: "Settings.Update", method: "PATCH", path: "/v1/settings",
		body: `{"proxyMode":false,"defaultDpsSeries":null}`, response: `{"data":{"proxyMode":false}}`,
		call: func(ctx context.Context, c *corvonfse.Client) (bool, *corvonfse.CorvoError) {
			off := false
			r, err := c.Settings.Update(ctx, corvonfse.SettingsUpdateParams{ProxyMode: &off, DefaultDPSSeries: corvonfse.Null[string]()})
			return !r.ProxyMode, err
		},
	},
}

func TestNewOperations(t *testing.T) {
	for _, op := range newOperations {
		op := op
		t.Run(op.name, func(t *testing.T) {
			client, got := respond(t, http.StatusOK, op.response)
			ok, err := op.call(context.Background(), client)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if !ok {
				t.Error("response was not decoded as expected")
			}
			if got.method != op.method || got.path != op.path || got.query != op.query {
				t.Errorf("expected %s %s?%s, got %s %s?%s", op.method, op.path, op.query, got.method, got.path, got.query)
			}
			if got.body != op.body {
				t.Errorf("expected body %s, got %s", op.body, got.body)
			}
		})
		t.Run(op.name+"/error", func(t *testing.T) {
			client, _ := respond(t, http.StatusUnprocessableEntity,
				`{"statusCode":422,"code":"ERROR_PROXY_MODE_DISABLED","message":"off","requestId":"req-1"}`)
			_, err := op.call(context.Background(), client)
			err = requireError(t, err)
			if err.Status != 422 || err.Code != "ERROR_PROXY_MODE_DISABLED" || err.RequestID != "req-1" {
				t.Errorf("unexpected error: %+v", err)
			}
		})
	}
}

// readUpload parses the multipart body of a certificate upload.
func readUpload(t *testing.T, got *capture) (fileName, file, password string) {
	t.Helper()
	_, params, err := mime.ParseMediaType(got.header.Get("Content-Type"))
	if err != nil {
		t.Fatalf("content type: %v", err)
	}
	reader := multipart.NewReader(strings.NewReader(got.body), params["boundary"])
	for {
		part, err := reader.NextPart()
		if err == io.EOF {
			return
		}
		if err != nil {
			t.Fatalf("multipart: %v", err)
		}
		content, err := io.ReadAll(part)
		if err != nil {
			t.Fatalf("multipart: %v", err)
		}
		if part.FormName() == "file" {
			fileName, file = part.FileName(), string(content)
		} else {
			password = string(content)
		}
	}
}

func TestOfficeCertificateUploads(t *testing.T) {
	const answer = `{"data":{"id":"c2","holderName":"Escritorio Exemplo","movedCompanies":4,"holderChanged":true}}`
	ctx := context.Background()

	client, got := respond(t, http.StatusCreated, answer)
	uploaded, err := client.Certificates.UploadOffice(ctx, []byte("p12-bytes"), "secret", "")
	if err != nil || uploaded.ID != "c2" {
		t.Fatalf("upload: %v %+v", err, uploaded)
	}
	name, file, password := readUpload(t, got)
	if got.method != "POST" || got.path != "/v1/certificates" || name != "certificate.p12" || file != "p12-bytes" || password != "secret" {
		t.Errorf("unexpected upload: %s %s %q %q %q", got.method, got.path, name, file, password)
	}

	client, got = respond(t, http.StatusOK, answer)
	replaced, err := client.Certificates.ReplaceOffice(ctx, "c1", []byte("new"), "secret", "a.pfx")
	if err != nil || replaced.ID != "c2" || replaced.MovedCompanies != 4 || !replaced.HolderChanged {
		t.Fatalf("replace: %v %+v", err, replaced)
	}
	name, file, _ = readUpload(t, got)
	if got.method != "POST" || got.path != "/v1/certificates/c1/replace" || name != "a.pfx" || file != "new" {
		t.Errorf("unexpected replace: %s %s %q %q", got.method, got.path, name, file)
	}

	client, _ = respond(t, http.StatusConflict, `{"code":"ERROR_CERTIFICATE_ALREADY_EXISTS","message":"dup"}`)
	_, err = client.Certificates.UploadOffice(ctx, []byte("p12"), "secret", "")
	if requireError(t, err).Code != "ERROR_CERTIFICATE_ALREADY_EXISTS" {
		t.Errorf("unexpected error: %v", err)
	}
	_, err = client.Certificates.ReplaceOffice(ctx, "c1", []byte("p12"), "secret", "")
	if requireError(t, err).Status != http.StatusConflict {
		t.Errorf("unexpected error: %v", err)
	}
}

func TestNewRequestFields(t *testing.T) {
	encode := func(v any) string {
		b, err := json.Marshal(v)
		if err != nil {
			t.Fatal(err)
		}
		return string(b)
	}
	nfe := encode(corvonfse.NfeCreateParams{IndPres: 2, Intermediary: &corvonfse.NfeIntermediary{CNPJ: "11222333000181", ID: "minha-loja"}})
	for _, want := range []string{`"type":"nfe"`, `"indPres":2`, `"intermediary":{"cnpj":"11222333000181","id":"minha-loja"}`} {
		if !strings.Contains(nfe, want) {
			t.Errorf("NfeCreateParams: missing %s in %s", want, nfe)
		}
	}
	if plain := encode(corvonfse.NfeCreateParams{}); strings.Contains(plain, "indPres") || strings.Contains(plain, "intermediary") {
		t.Errorf("unset fields must be left out: %s", plain)
	}
	if got := encode(corvonfse.CompanyUpdateParams{CertificateID: corvonfse.Null[string]()}); got != `{"certificateId":null}` {
		t.Errorf("detach: got %s", got)
	}
	if got := encode(corvonfse.DPSSequenceSetParams{Series: "2"}); got != `{"series":"2"}` {
		t.Errorf("series: got %s", got)
	}

	client, got := respond(t, http.StatusOK, `{"data":[],"pagination":{}}`)
	if _, _, err := client.Invoices.ListAll(context.Background(), &corvonfse.InvoiceSummaryListParams{Origin: "schedule"}); err != nil {
		t.Fatal(err)
	}
	if got.query != "origin=schedule&type=all" {
		t.Errorf("ListAll query: %s", got.query)
	}
}

func TestNewResponseFields(t *testing.T) {
	ctx := context.Background()

	client, _ := respond(t, http.StatusOK, `{"data":{"id":"i1","certificate":{"id":"c1"},"authorizedBy":{"type":"api_key","label":"API"},"warnings":[{"code":"MEI_LIMIT_EXCEEDED","message":"x"}],"serviceSnapshot":{"foreignTrade":{"amountInCurrency":10.5}}}}`)
	invoice, err := client.Invoices.Get(ctx, "i1")
	if err != nil || invoice.Certificate == nil || invoice.Certificate.ID != "c1" || invoice.AuthorizedBy.Type != "api_key" ||
		len(invoice.Warnings) != 1 || invoice.ServiceSnapshot.ForeignTrade["amountInCurrency"] != 10.5 {
		t.Errorf("invoice: %v %+v", err, invoice)
	}

	client, _ = respond(t, http.StatusOK, `{"data":{"valid":true,"warnings":[{"code":"IBPT_NCM_NOT_FOUND","message":"x"}]}}`)
	check, err := client.Invoices.ValidateNfe(ctx, corvonfse.NfeCreateParams{}, false)
	if err != nil || check.Warnings == nil || (*check.Warnings)[0].Code != "IBPT_NCM_NOT_FOUND" {
		t.Errorf("validation: %v %+v", err, check)
	}

	client, _ = respond(t, http.StatusOK, `{"data":{"id":"u1","taxId":null,"foreign":{"country":"US","noTaxIdReason":"exempt"}}}`)
	customer, err := client.Customers.Get(ctx, "u1")
	if err != nil || customer.ID != "u1" || customer.TaxID != "" || customer.Foreign == nil || customer.Foreign.Country != "US" {
		t.Errorf("customer: %v %+v", err, customer)
	}
}
