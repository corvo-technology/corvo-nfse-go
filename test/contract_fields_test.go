package test

import (
	"encoding/json"
	"os"
	"reflect"
	"sort"
	"strings"
	"testing"

	corvonfse "github.com/corvo-technology/corvo-nfse-go"
)

// schemaTypes maps component schemas of the contract to the SDK type that
// carries them. TestContractFields fails when a schema has a property without a
// matching json tag. NfeRequest is the body of both NF-e and NFC-e, so it is
// checked apart.
var schemaTypes = map[string]any{
	"ApproximateTaxRates":        corvonfse.ApproximateTaxRates{},
	"Certificate":                corvonfse.Certificate{},
	"CnpjProfile":                corvonfse.CnpjProfile{},
	"Company":                    corvonfse.Company{},
	"CompanyBatchItem":           corvonfse.CompanyBatchItem{},
	"CompanyBatchResult":         corvonfse.CompanyBatchResult{},
	"CreateCompaniesBatch":       corvonfse.CompanyBatchParams{},
	"CreateCompany":              corvonfse.CompanyCreateParams{},
	"CreateServiceTaxProfile":    corvonfse.ServiceTaxProfileCreateParams{},
	"ForeignTrade":               corvonfse.ForeignTrade{},
	"IntegrationOperationDetail": corvonfse.IntegrationOperationDetail{},
	"Invoice":                    corvonfse.Invoice{},
	"InvoiceCustomerAddress":     corvonfse.InvoiceCustomerAddress{},
	"InvoiceRequester":           corvonfse.InvoiceRequester{},
	"InvoiceService":             corvonfse.InvoiceServiceInput{},
	"InvoiceSummary":             corvonfse.InvoiceSummary{},
	"MeiLimit":                   corvonfse.MeiLimit{},
	"MeiLimitWarning":            corvonfse.CalculationWarning{},
	"NfeAccepted":                corvonfse.NfeAccepted{},
	"NfeIntermediary":            corvonfse.NfeIntermediary{},
	"NfeMarketplace":             corvonfse.NfeMarketplace{},
	"NfeValidation":              corvonfse.NfeValidation{},
	"ProxyCertificate":           corvonfse.ProxyCertificate{},
	"SaveNfeMarketplace":         corvonfse.NfeMarketplaceSaveParams{},
	"SavedCustomer":              corvonfse.SavedCustomer{},
	"SavedForeignCustomer":       corvonfse.SavedForeignCustomer{},
	"ServiceSnapshot":            corvonfse.InvoiceServiceSnapshot{},
	"ServiceTaxProfile":          corvonfse.ServiceTaxProfile{},
	"SetDpsSequence":             corvonfse.DPSSequenceSetParams{},
	"SetMeiManualRevenue":        corvonfse.MeiManualRevenueParams{},
	"Settings":                   corvonfse.Settings{},
	"SigningCertificate":         corvonfse.SigningCertificate{},
	"UpdateCompany":              corvonfse.CompanyUpdateParams{},
	"UpdateServiceTaxProfile":    corvonfse.ServiceTaxProfileUpdateParams{},
	"UpdateTenantSettings":       corvonfse.SettingsUpdateParams{},
	"UpsertFiscalProfile":        corvonfse.FiscalProfileUpsertParams{},
	"CreateWorkspace":            corvonfse.WorkspaceCreateParams{},
	"UpdateWorkspace":            corvonfse.WorkspaceUpdateParams{},
	"Workspace":                  corvonfse.Workspace{},
	"WorkspaceUsageReport":       corvonfse.WorkspaceUsageReport{},
	"WorkspaceUsageRow":          corvonfse.WorkspaceUsageRow{},
	"WebhookDelivery":            corvonfse.WebhookDelivery{},
	"WebhookEvent":               corvonfse.WebhookPayload{},
	"QuotaStatus":                corvonfse.QuotaStatus{},
	"CreditTransaction":          corvonfse.CreditTransaction{},
}

func jsonTags(t reflect.Type, into map[string]bool) {
	for i := 0; i < t.NumField(); i++ {
		f := t.Field(i)
		name, _, _ := strings.Cut(f.Tag.Get("json"), ",")
		if f.Anonymous && name == "" {
			jsonTags(f.Type, into)
			continue
		}
		if name != "" && name != "-" {
			into[name] = true
		}
	}
}

type schemaNode struct {
	Properties map[string]json.RawMessage `json:"properties"`
}

func loadSchemas(t *testing.T) map[string]schemaNode {
	t.Helper()
	raw, err := os.ReadFile("../spec/openapi.json")
	if err != nil {
		t.Fatalf("read spec/openapi.json: %v", err)
	}
	var doc struct {
		Components struct {
			Schemas map[string]schemaNode `json:"schemas"`
		} `json:"components"`
	}
	if err := json.Unmarshal(raw, &doc); err != nil {
		t.Fatalf("parse spec/openapi.json: %v", err)
	}
	return doc.Components.Schemas
}

func checkProperties(t *testing.T, name string, schema schemaNode, value any, skip ...string) {
	t.Helper()
	tags := map[string]bool{}
	jsonTags(reflect.TypeOf(value), tags)
	for _, s := range skip {
		tags[s] = true
	}
	var missing []string
	for property := range schema.Properties {
		if !tags[property] {
			missing = append(missing, property)
		}
	}
	sort.Strings(missing)
	if len(missing) > 0 {
		t.Errorf("%s: %T lacks %v", name, value, missing)
	}
}

func TestContractFields(t *testing.T) {
	schemas := loadSchemas(t)
	for name, value := range schemaTypes {
		schema, ok := schemas[name]
		if !ok || len(schema.Properties) == 0 {
			t.Errorf("schema %q is not in the contract or has no properties", name)
			continue
		}
		checkProperties(t, name, schema, value)
	}
	// "type" is added by MarshalJSON.
	checkProperties(t, "NfeRequest", schemas["NfeRequest"], corvonfse.NfeCreateParams{}, "type")
}
