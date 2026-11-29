package test

import (
	"context"
	"net/http"
	"strings"
	"testing"

	corvonfse "github.com/corvo-technology/corvo-nfse-go"
)

const nfeJSON = `{"id":"n-1","type":"nfe","model":55,"companyId":"c-1","environment":"test","externalId":"PED-9",
"status":"authorized","stage":"completed","number":12,"series":1,"natOp":"Venda","accessKey":"3526",
"cStat":"100","xMotivo":"Autorizado","totals":{"vProd":100,"vNF":100,"vDesc":0,"vFrete":0,"vOutro":0,"vSeg":0},
"lastError":null,"fiscalEvents":[{"id":"e-1","documentId":"n-1","type":"correction","tpEvento":"110110","sequence":1,"status":"registered"}],
"items":[{"code":"A1"}],"payment":{},"recipient":{"name":"Maria"}}`

func nfeItem() corvonfse.NfeItem {
	origin := 0
	return corvonfse.NfeItem{
		Code: "A1", Description: "Camiseta", NCM: "61091000", CFOP: "5102", Unit: "UN",
		Quantity: 2, UnitPrice: 50, Tax: &corvonfse.NfeItemTax{CSOSN: "102", Origin: &origin},
	}
}

func nfeParams() corvonfse.NfeCreateParams {
	return corvonfse.NfeCreateParams{
		CompanyID: "c-1",
		Items:     []corvonfse.NfeItem{nfeItem()},
		Payments:  []corvonfse.NfePayment{{TPag: "01", Amount: 100}},
		Recipient: corvonfse.NfeRecipient{
			TaxID: "12345678909", Name: "Maria", IndIeDest: 9,
			Address: corvonfse.NfeAddress{Street: "Rua A", Number: "1", District: "Centro", Zip: "01310100", CityCode: "3550308", City: "Sao Paulo", State: "SP"},
		},
		ExternalID: "PED-9",
	}
}

func TestCreateNfeSendsTypeAndIdempotencyKey(t *testing.T) {
	var call capture
	client, _ := newTestClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		call = record(r)
		writeJSON(w, http.StatusAccepted, `{"data":{"id":"n-1","type":"nfe","status":"queued"}}`)
	}))
	result, err := client.Invoices.CreateNfe(context.Background(), nfeParams(), "k-1")
	if err != nil {
		t.Fatalf("createNfe: %v", err)
	}
	if call.method != http.MethodPost || call.path != "/v1/invoices" {
		t.Errorf("expected POST /v1/invoices, got %s %s", call.method, call.path)
	}
	if call.header.Get("Idempotency-Key") != "k-1" {
		t.Errorf("expected the Idempotency-Key header, got %q", call.header.Get("Idempotency-Key"))
	}
	for _, f := range []string{`"type":"nfe"`, `"ncm":"61091000"`, `"cfop":"5102"`, `"csosn":"102"`, `"indIeDest":9`, `"tPag":"01"`, `"cityCode":"3550308"`, `"externalId":"PED-9"`} {
		if !strings.Contains(call.body, f) {
			t.Errorf("expected body to contain %s, got %s", f, call.body)
		}
	}
	if result.IsSchedule() || result.Document == nil || result.Document.Status != corvonfse.NfeStatusQueued || result.Document.Type != corvonfse.TypeNfe {
		t.Errorf("unexpected result %+v", result)
	}
}

func TestCreateNfceOfflineAndSchedule(t *testing.T) {
	var body string
	client, _ := newTestClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body = record(r).body
		writeJSON(w, http.StatusCreated, `{"data":{"id":"n-2","type":"nfce","status":"contingency_pending","accessKey":"35","qrCode":"qr","pdfUrl":"p","xmlUrl":"x"}}`)
	}))
	result, err := client.Invoices.CreateNfce(context.Background(), corvonfse.NfceCreateParams{
		CompanyID: "c-1", Items: []corvonfse.NfeItem{nfeItem()},
		Payments:    []corvonfse.NfePayment{{TPag: "03", Amount: 100, Card: &corvonfse.NfeCard{TBand: "01", CAut: "123", TpIntegra: 2}}},
		Contingency: "offline",
	}, "k-2")
	if err != nil {
		t.Fatalf("createNfce: %v", err)
	}
	for _, f := range []string{`"type":"nfce"`, `"contingency":"offline"`, `"tBand":"01"`} {
		if !strings.Contains(body, f) {
			t.Errorf("expected body to contain %s, got %s", f, body)
		}
	}
	if strings.Contains(body, `"recipient"`) {
		t.Errorf("recipient is optional for the NFC-e, got %s", body)
	}
	if result.Document == nil || result.Document.AccessKey != "35" || result.Document.QRCode != "qr" || result.Document.PDFURL != "p" {
		t.Errorf("unexpected offline result %+v", result.Document)
	}

	client, _ = newTestClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusAccepted, `{"data":{"id":"s-1","type":"nfe","kind":"once","status":"active","anchor_on":"2026-12-01","company_id":"c-1"}}`)
	}))
	params := nfeParams()
	params.Options = &corvonfse.NfeScheduleOptions{Type: "SCHEDULE"}
	params.CompetenceDate = "2026-12-01"
	result, err = client.Invoices.CreateNfe(context.Background(), params, "k-3")
	if err != nil {
		t.Fatalf("createNfe schedule: %v", err)
	}
	if !result.IsSchedule() || result.Schedule.Type != "nfe" || result.Document != nil {
		t.Errorf("expected a schedule, got %+v", result)
	}
}

func TestValidateNfeIncludeXML(t *testing.T) {
	var call capture
	client, _ := newTestClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		call = record(r)
		writeJSON(w, http.StatusOK, `{"data":{"valid":true,"accessKeyPreview":"3526","xml":"<NFe/>"}}`)
	}))
	v, err := client.Invoices.ValidateNfe(context.Background(), nfeParams(), true)
	if err != nil {
		t.Fatalf("validate: %v", err)
	}
	if call.path != "/v1/invoices/validate" || call.query != "includeXml=true" || !strings.Contains(call.body, `"type":"nfe"`) {
		t.Errorf("unexpected request %s ?%s %s", call.path, call.query, call.body)
	}
	if !v.Valid || v.XML != "<NFe/>" || v.AccessKeyPreview != "3526" {
		t.Errorf("unexpected validation %+v", v)
	}
	if call.header.Get("Idempotency-Key") != "" {
		t.Errorf("validate does not take an Idempotency-Key")
	}
}

func TestCalculateProducts(t *testing.T) {
	var call capture
	client, _ := newTestClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		call = record(r)
		writeJSON(w, http.StatusOK, `{"data":{"items":[{"nItem":1,"vProd":"10.00","vTotTrib":null,"icmsSn":{"csosn":"101","pCredSN":"1.25","vCredICMSSN":"0.13"},"approximateTaxes":null,"ibsCbs":null,"warnings":[]}],"totals":{"vProd":"10.00","vTotTrib":null,"vTotTribPercent":null,"vCredICMSSN":"0.13","ibsCbs":null},"warnings":[{"code":"W1","message":"m"}]}}`)
	}))
	calc, err := client.Invoices.CalculateProducts(context.Background(), corvonfse.ProductCalculateParams{
		Type: corvonfse.TypeNfce, CompanyID: "c-1",
		Items: []corvonfse.ProductCalculateItem{{NCM: "61091000", CFOP: "5102", Quantity: 1, UnitPrice: 10}},
	})
	if err != nil {
		t.Fatalf("calculate: %v", err)
	}
	if call.path != "/v1/invoices/calculate" || !strings.Contains(call.body, `"type":"nfce"`) {
		t.Errorf("unexpected request %s %s", call.path, call.body)
	}
	if len(calc.Items) != 1 || calc.Items[0].ICMSSN.CSOSN != "101" || calc.Items[0].ICMSSN.VCredICMSSN != "0.13" ||
		calc.Items[0].VTotTrib != nil || calc.Totals.VProd != "10.00" || len(calc.Warnings) != 1 {
		t.Errorf("unexpected calculation %+v", calc)
	}
}

func TestGetDocumentUnionByType(t *testing.T) {
	client, _ := newTestClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasSuffix(r.URL.Path, "nfse-1") {
			writeJSON(w, http.StatusOK, `{"data":{"id":"nfse-1","type":"nfse","status":"authorized"}}`)
			return
		}
		writeJSON(w, http.StatusOK, `{"data":`+nfeJSON+`}`)
	}))
	doc, err := client.Invoices.GetDocument(context.Background(), "n-1")
	if err != nil {
		t.Fatalf("getDocument: %v", err)
	}
	if doc.Type != "nfe" || doc.Nfe == nil || doc.Invoice != nil || doc.ID() != "n-1" {
		t.Fatalf("expected an NF-e, got %+v", doc)
	}
	n := doc.Nfe
	if n.Number != 12 || n.Totals.VNF != 100 || n.Status != corvonfse.NfeStatusAuthorized || n.LastError != nil ||
		len(n.FiscalEvents) != 1 || n.FiscalEvents[0].Type != "correction" || n.ExternalID != "PED-9" {
		t.Errorf("unexpected NF-e %+v", n)
	}
	doc, err = client.Invoices.GetDocument(context.Background(), "nfse-1")
	if err != nil {
		t.Fatalf("getDocument nfse: %v", err)
	}
	if doc.Type != "nfse" || doc.Invoice == nil || doc.Nfe != nil || doc.Invoice.ID != "nfse-1" {
		t.Errorf("expected an NFS-e, got %+v", doc)
	}
}

func TestGetByExternalIDEscapesAndHandlesAmbiguity(t *testing.T) {
	var call capture
	client, _ := newTestClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		call = record(r)
		if strings.HasSuffix(r.URL.Path, "dup") {
			writeJSON(w, http.StatusConflict, `{"statusCode":409,"code":"EXTERNAL_ID_AMBIGUOUS","message":"more than one","details":[{"id":"a-1","type":"nfe","status":"authorized","createdAt":"2026-11-01T10:00:00.000Z"},{"id":"a-2","type":"nfse","status":"issued","createdAt":"2026-11-02T10:00:00.000Z"}]}`)
			return
		}
		writeJSON(w, http.StatusOK, `{"data":`+nfeJSON+`}`)
	}))
	doc, err := client.Invoices.GetByExternalID(context.Background(), "PED/9 x")
	if err != nil {
		t.Fatalf("getByExternalId: %v", err)
	}
	if call.path != "/v1/invoices/external/PED/9 x" || doc.Nfe == nil {
		t.Errorf("unexpected %s %+v", call.path, doc)
	}
	_, err = client.Invoices.GetByExternalID(context.Background(), "dup")
	cerr := requireError(t, err)
	if cerr.Status != http.StatusConflict {
		t.Errorf("expected 409, got %d", cerr.Status)
	}
	if len(cerr.Details) != 2 || cerr.Details[0].ID != "a-1" || cerr.Details[0].Type != "nfe" ||
		cerr.Details[1].Status != "issued" || cerr.Details[1].CreatedAt != "2026-11-02T10:00:00.000Z" {
		t.Errorf("expected the two matches in Details, got %+v", cerr.Details)
	}
}

func TestListNfeAndListAll(t *testing.T) {
	var calls []capture
	client, _ := newTestClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls = append(calls, record(r))
		if strings.Contains(r.URL.RawQuery, "type=all") {
			writeJSON(w, http.StatusOK, `{"data":[{"id":"a","type":"nfce","status":"authorized","amount":"10.00"}],"pagination":{"limit":50,"hasMore":false}}`)
			return
		}
		writeJSON(w, http.StatusOK, `{"data":[`+nfeJSON+`],"pagination":{"limit":50,"hasMore":false}}`)
	}))
	notes, _, err := client.Invoices.ListNfe(context.Background(), &corvonfse.NfeListParams{Type: corvonfse.TypeNfe, ExternalID: "PED-9", Status: corvonfse.NfeStatusAuthorized})
	if err != nil {
		t.Fatalf("listNfe: %v", err)
	}
	if len(notes) != 1 || notes[0].ID != "n-1" {
		t.Errorf("unexpected notes %+v", notes)
	}
	for _, f := range []string{"type=nfe", "externalId=PED-9", "status=authorized"} {
		if !strings.Contains(calls[0].query, f) {
			t.Errorf("expected %s in %s", f, calls[0].query)
		}
	}
	all, _, err := client.Invoices.ListAll(context.Background(), nil)
	if err != nil {
		t.Fatalf("listAll: %v", err)
	}
	if len(all) != 1 || all[0].Type != "nfce" || all[0].Amount != "10.00" {
		t.Errorf("unexpected summary %+v", all)
	}
}

func TestNfeLifecycleCalls(t *testing.T) {
	var calls []capture
	client, _ := newTestClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		c := record(r)
		calls = append(calls, c)
		switch {
		case strings.HasSuffix(c.path, "/corrections"):
			writeJSON(w, http.StatusAccepted, `{"data":{"id":"e-2","documentId":"n-1","type":"correction","sequence":2,"status":"pending"}}`)
		case strings.HasSuffix(c.path, "/events"):
			writeJSON(w, http.StatusOK, `{"data":[{"at":"2026-11-27T10:00:00Z","kind":"status","status":"authorized"}]}`)
		case c.method == http.MethodPut:
			writeJSON(w, http.StatusAccepted, `{"data":{"id":"n-1","type":"nfe","status":"queued"}}`)
		default:
			writeJSON(w, http.StatusOK, `{"data":`+nfeJSON+`}`)
		}
	}))
	ctx := context.Background()
	if _, err := client.Invoices.CancelNfe(ctx, "n-1", corvonfse.NfeCancelParams{Justification: "Pedido cancelado pelo cliente"}); err != nil {
		t.Fatalf("cancel: %v", err)
	}
	ev, err := client.Invoices.Correct(ctx, "n-1", "Corrigir o endereco de entrega")
	if err != nil || ev.Sequence != 2 || ev.Type != "correction" {
		t.Fatalf("correct: %v %+v", err, ev)
	}
	if _, err := client.Invoices.Discard(ctx, "n-1"); err != nil {
		t.Fatalf("discard: %v", err)
	}
	if _, err := client.Invoices.Sync(ctx, "n-1"); err != nil {
		t.Fatalf("sync: %v", err)
	}
	if acc, err := client.Invoices.ResubmitNfe(ctx, "n-1", nfeParams()); err != nil || acc.Status != corvonfse.NfeStatusQueued {
		t.Fatalf("resubmit: %v %+v", err, acc)
	}
	tl, err := client.Invoices.NfeTimeline(ctx, "n-1")
	if err != nil || len(tl) != 1 || tl[0].Kind != "status" {
		t.Fatalf("timeline: %v %+v", err, tl)
	}
	want := []string{"POST /v1/invoices/n-1/cancel", "POST /v1/invoices/n-1/corrections", "POST /v1/invoices/n-1/discard",
		"POST /v1/invoices/n-1/sync", "PUT /v1/invoices/n-1", "GET /v1/invoices/n-1/events"}
	for i, w := range want {
		if got := calls[i].method + " " + calls[i].path; got != w {
			t.Errorf("call %d: expected %s, got %s", i, w, got)
		}
	}
	if !strings.Contains(calls[0].body, `"justification":"Pedido cancelado pelo cliente"`) {
		t.Errorf("unexpected cancel body %s", calls[0].body)
	}
	if !strings.Contains(calls[1].body, `"correction":"Corrigir o endereco de entrega"`) {
		t.Errorf("unexpected correction body %s", calls[1].body)
	}
}

func TestInutilizationsAndNumberGaps(t *testing.T) {
	var calls []capture
	client, _ := newTestClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		c := record(r)
		calls = append(calls, c)
		switch {
		case c.method == http.MethodPost:
			writeJSON(w, http.StatusAccepted, `{"data":{"id":"i-1","model":55,"series":1,"start":10,"end":12,"status":"pending"}}`)
		case strings.HasSuffix(c.path, "/number-gaps"):
			writeJSON(w, http.StatusOK, `{"data":[{"companyId":"c-1","series":1,"start":5,"end":6}]}`)
		default:
			writeJSON(w, http.StatusOK, `{"data":[{"id":"i-1","status":"homologada"}],"pagination":{"limit":50,"hasMore":false}}`)
		}
	}))
	ctx := context.Background()
	in, err := client.Invoices.Inutilize(ctx, corvonfse.NfeInutilizeParams{Type: corvonfse.TypeNfe, CompanyID: "c-1", Series: 1, Start: 10, End: 12, Justification: "Numeracao pulada por falha"}, "k-9")
	if err != nil || in.Status != "pending" || in.End != 12 {
		t.Fatalf("inutilize: %v %+v", err, in)
	}
	if calls[0].header.Get("Idempotency-Key") != "k-9" {
		t.Errorf("expected the Idempotency-Key header")
	}
	for _, f := range []string{`"type":"nfe"`, `"start":10`, `"end":12`, `"series":1`} {
		if !strings.Contains(calls[0].body, f) {
			t.Errorf("expected %s in %s", f, calls[0].body)
		}
	}
	list, _, err := client.Invoices.ListInutilizations(ctx, &corvonfse.NfeInutilizationListParams{Type: corvonfse.TypeNfce, Status: "homologada"})
	if err != nil || len(list) != 1 || !strings.Contains(calls[1].query, "type=nfce") || !strings.Contains(calls[1].query, "status=homologada") {
		t.Fatalf("list: %v %+v %s", err, list, calls[1].query)
	}
	gaps, err := client.Invoices.NumberGaps(ctx, corvonfse.TypeNfe, "c-1")
	if err != nil || len(gaps) != 1 || gaps[0].Start != 5 || calls[2].query != "companyId=c-1&type=nfe" {
		t.Fatalf("gaps: %v %+v %s", err, gaps, calls[2].query)
	}
}

func TestNfeSettings(t *testing.T) {
	var calls []capture
	client, _ := newTestClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls = append(calls, record(r))
		writeJSON(w, http.StatusOK, `{"data":{"companyId":"c-1","crt":1,"defaultCsosn":"102","defaultSeries":1,"nfceDefaultSeries":1,
		"missing":["state_registration"],"pCredSN":null,"readiness":{"ready":false,"status":"ie_suggested","message":"m","missing":[],"registrations":[{"enabled":true,"stateRegistration":"111"}],"suggestedStateRegistration":"111"}}}`)
	}))
	ctx := context.Background()
	s, err := client.Companies.NfeSettings(ctx, "c-1")
	if err != nil || s.CRT != 1 || s.Missing[0] != "state_registration" || s.Readiness == nil || s.Readiness.Status != "ie_suggested" || s.Readiness.Registrations[0].StateRegistration != "111" {
		t.Fatalf("get: %v %+v", err, s)
	}
	if _, err := client.Companies.NfeSettingsCheckSefaz(ctx, "c-1"); err != nil {
		t.Fatalf("get check: %v", err)
	}
	if calls[1].query != "check=sefaz" {
		t.Errorf("expected check=sefaz, got %q", calls[1].query)
	}
	calls = append(calls[:1], calls[2:]...)
	crt := 4
	if _, err := client.Companies.UpdateNfeSettings(ctx, "c-1", corvonfse.NfeSettingsUpdateParams{CRT: &crt, StateRegistration: "111", PCredSN: corvonfse.Null[float64]()}); err != nil {
		t.Fatalf("update: %v", err)
	}
	if calls[0].method != http.MethodGet || calls[1].method != http.MethodPut || calls[1].path != "/v1/companies/c-1/nfe-settings" {
		t.Errorf("unexpected calls %+v", calls)
	}
	for _, f := range []string{`"crt":4`, `"stateRegistration":"111"`, `"pCredSN":null`} {
		if !strings.Contains(calls[1].body, f) {
			t.Errorf("expected %s in %s", f, calls[1].body)
		}
	}
}

func TestOverviewHasEveryType(t *testing.T) {
	client, _ := newTestClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, `{"data":{"period":"7d","from":"a","to":"b","timezone":"x","counts":{"authorized":3,"processing":0,"rejected":0},"dailyActivity":[],
		"recentInvoices":[{"id":"1","type":"nfse","status":"authorized"},{"id":"2","type":"nfce","status":"authorized","amount":"9.90","recipientName":"Maria"}]}}`)
	}))
	o, err := client.Invoices.Overview(context.Background(), corvonfse.OverviewPeriod7d)
	if err != nil {
		t.Fatalf("overview: %v", err)
	}
	if o.Counts.Authorized != 3 || len(o.RecentItems) != 2 || o.RecentItems[1].Nfe == nil || o.RecentItems[1].Nfe.RecipientName != "Maria" {
		t.Errorf("unexpected items %+v", o.RecentItems)
	}
	if len(o.RecentInvoices) != 1 || o.RecentInvoices[0].ID != "1" {
		t.Errorf("RecentInvoices keeps only the NFS-e, got %+v", o.RecentInvoices)
	}
}

func TestDPSCheckConfirmAndIntegrationOperations(t *testing.T) {
	var calls []capture
	client, _ := newTestClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		c := record(r)
		calls = append(calls, c)
		switch {
		case strings.HasSuffix(c.path, "/dps-sequence/check"):
			writeJSON(w, http.StatusOK, `{"data":{"series":"00001","nextNumber":5,"usedNumbers":[5,6],"suggestedNext":7,"moreMayBeUsed":false,"checkedAt":null}}`)
		case strings.HasSuffix(c.path, "/resolve"):
			writeJSON(w, http.StatusOK, `{"data":{"operation":{"id":"o-1","fiscalStatus":"submitted"},"outcome":{"operationId":"o-1","state":"processed"}}}`)
		case strings.HasSuffix(c.path, "/o-1") && c.method == http.MethodGet:
			writeJSON(w, http.StatusOK, `{"data":{"id":"o-1","provider":"woovi","sendEmail":true,"service":{"code":"010101","description":"x"},"lastError":null}}`)
		case c.path == "/v1/integrations/operations":
			writeJSON(w, http.StatusOK, `{"data":[{"id":"o-1","connectionId":"cn-1","provider":"woovi","environment":"test"}]}`)
		default:
			writeJSON(w, http.StatusOK, `{"data":{"id":"o-1","lastNumber":9,"series":"00001"}}`)
		}
	}))
	ctx := context.Background()
	check, err := client.DPSSequence.Check(ctx, "c-1")
	if err != nil || check.SuggestedNext != 7 || len(check.UsedNumbers) != 2 {
		t.Fatalf("check: %v %+v", err, check)
	}
	last := int64(9)
	if _, err := client.DPSSequence.Confirm(ctx, "c-1", &last); err != nil || !strings.Contains(calls[1].body, `"lastNumber":9`) {
		t.Fatalf("confirm: %v %s", err, calls[1].body)
	}
	if _, err := client.DPSSequence.Confirm(ctx, "c-1", nil); err != nil || strings.Contains(calls[2].body, "lastNumber") {
		t.Fatalf("confirm without number: %v %s", err, calls[2].body)
	}
	pending, err := client.IntegrationOperations.ListPending(ctx, corvonfse.EnvironmentTest, 20)
	if err != nil || len(pending) != 1 || pending[0].Provider != "woovi" || calls[3].query != "environment=test&limit=20" {
		t.Fatalf("listPending: %v %+v %s", err, pending, calls[3].query)
	}
	detail, err := client.IntegrationOperations.Get(ctx, "o-1")
	if err != nil || !detail.SendEmail || detail.Service.Code != "010101" {
		t.Fatalf("get: %v %+v", err, detail)
	}
	resolved, err := client.IntegrationOperations.Resolve(ctx, "o-1", corvonfse.IntegrationResolveParams{
		Customer: &corvonfse.IntegrationSaleCustomer{TaxID: "12345678909", Name: "Maria"},
		Service:  &corvonfse.IntegrationSaleService{Code: "010101"},
	})
	if err != nil || resolved.Outcome.State != "processed" || !strings.Contains(calls[5].body, `"taxId":"12345678909"`) {
		t.Fatalf("resolve: %v %+v %s", err, resolved, calls[5].body)
	}
	if _, err := client.IntegrationOperations.Ignore(ctx, "o-1", "duplicada"); err != nil || calls[6].path != "/v1/integrations/operations/o-1/ignore" || !strings.Contains(calls[6].body, `"reason":"duplicada"`) {
		t.Fatalf("ignore: %v %+v", err, calls[6])
	}
}

func TestProductFavoritesCustomersAndDeliveries(t *testing.T) {
	var calls []capture
	client, _ := newTestClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls = append(calls, record(r))
		if strings.HasPrefix(r.URL.Path, "/v1/webhooks/deliveries") {
			writeJSON(w, http.StatusOK, `{"data":[],"pagination":{"limit":50,"hasMore":false}}`)
			return
		}
		writeJSON(w, http.StatusOK, `{"data":{"id":"f-1","kind":"product","ncm":"61091000","cfop":"5102","unitPrice":49.9,"csosn":"102","origin":0,"serviceCode":null,
		"taxId":"123","name":"M","indIeDest":1,"stateRegistration":"111","address":{"street":"R","number":"1","district":"C","zip":"01310100","cityCode":"3550308","city":"SP","state":"SP"}}}`)
	}))
	ctx := context.Background()
	unit := 49.9
	fav, err := client.ServiceFavorites.Create(ctx, "c-1", corvonfse.ServiceFavoriteCreateParams{Kind: "product", Description: "Camiseta", NCM: "61091000", CFOP: "5102", UnitPrice: &unit, CSOSN: "102"})
	if err != nil || fav.Kind != "product" || fav.NCM != "61091000" || fav.UnitPrice == nil || *fav.UnitPrice != 49.9 {
		t.Fatalf("favorite: %v %+v", err, fav)
	}
	if strings.Contains(calls[0].body, `"label"`) || strings.Contains(calls[0].body, `"serviceCode"`) || !strings.Contains(calls[0].body, `"kind":"product"`) {
		t.Errorf("a product favorite has no label or serviceCode: %s", calls[0].body)
	}
	ie := 1
	cust, err := client.Customers.Update(ctx, "123", corvonfse.CustomerUpdateParams{
		IndIeDest: corvonfse.Some(ie), StateRegistration: corvonfse.Null[string](),
		Address: corvonfse.Some(corvonfse.CustomerAddress{Street: "R", Number: "1", District: "C", Zip: "01310100", CityCode: "3550308", City: "SP", State: "SP"}),
	})
	if err != nil || cust.IndIeDest == nil || *cust.IndIeDest != 1 || cust.Address == nil || cust.Address.CityCode != "3550308" || cust.StateRegistration != "111" {
		t.Fatalf("customer: %v %+v", err, cust)
	}
	for _, f := range []string{`"indIeDest":1`, `"stateRegistration":null`, `"cityCode":"3550308"`} {
		if !strings.Contains(calls[1].body, f) {
			t.Errorf("expected %s in %s", f, calls[1].body)
		}
	}
	_, _, err = client.Webhooks.Deliveries.List(ctx, &corvonfse.DeliveryListParams{DocumentID: "n-1"})
	if err != nil || calls[2].query != "document_id=n-1" {
		t.Fatalf("deliveries: %v %s", err, calls[2].query)
	}
}

func TestWebhookEventsCoverProductDocuments(t *testing.T) {
	seen := map[corvonfse.WebhookEvent]bool{}
	for _, e := range corvonfse.WebhookEvents {
		seen[e] = true
	}
	for _, e := range []corvonfse.WebhookEvent{"nfe.document.authorized", "nfe.document.corrected", "nfe.inutilization.completed",
		"nfce.document.cancelled", "nfce.contingency.deadline_near", "nfe.contingency.entered", "nfe.contingency.exited"} {
		if !seen[e] {
			t.Errorf("missing webhook event %s", e)
		}
	}
}
