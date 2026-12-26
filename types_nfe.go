package corvonfse

import (
	"bytes"
	"encoding/json"
)

// NfeType selects the document model: NF-e (model 55) or NFC-e (model 65).
type NfeType string

const (
	TypeNfe  NfeType = "nfe"
	TypeNfce NfeType = "nfce"
)

// NfeStatus is the state of an NF-e or NFC-e.
type NfeStatus string

const (
	NfeStatusQueued                 NfeStatus = "queued"
	NfeStatusContingencyPending     NfeStatus = "contingency_pending"
	NfeStatusProcessing             NfeStatus = "processing"
	NfeStatusAuthorized             NfeStatus = "authorized"
	NfeStatusRejected               NfeStatus = "rejected"
	NfeStatusDenied                 NfeStatus = "denied"
	NfeStatusRetryPending           NfeStatus = "retry_pending"
	NfeStatusReconciliationRequired NfeStatus = "reconciliation_required"
	NfeStatusManualReview           NfeStatus = "manual_review"
	NfeStatusCancelling             NfeStatus = "cancelling"
	NfeStatusCancelled              NfeStatus = "cancelled"
	NfeStatusDiscarded              NfeStatus = "discarded"
)

// NfeItemTax are the tax fields of an item. Corvo does not calculate taxes: the
// issuer informs them. Leave a field empty to follow the defaults of the
// company (see Companies.NfeSettings). CSOSN is 102, 101, 400 or 500.
type NfeItemTax struct {
	CofinsCST string `json:"cofinsCst,omitempty"`
	CSOSN     string `json:"csosn,omitempty"`
	Origin    *int   `json:"origin,omitempty"`
	// PCredSN is the Simples Nacional credit rate (%), for CSOSN 101.
	PCredSN         *float64 `json:"pCredSN,omitempty"`
	PisCST          string   `json:"pisCst,omitempty"`
	PST             *float64 `json:"pST,omitempty"`
	VBCSTRet        *float64 `json:"vBCSTRet,omitempty"`
	VCredICMSSN     *float64 `json:"vCredICMSSN,omitempty"`
	VICMSSTRet      *float64 `json:"vICMSSTRet,omitempty"`
	VICMSSubstituto *float64 `json:"vICMSSubstituto,omitempty"`
}

// NfeItem is one product of an NF-e or NFC-e. NCM has 8 digits and CFOP 4.
// Amounts are in reais.
type NfeItem struct {
	Code        string      `json:"code"`
	Description string      `json:"description"`
	NCM         string      `json:"ncm"`
	CFOP        string      `json:"cfop"`
	Unit        string      `json:"unit"`
	Quantity    float64     `json:"quantity"`
	UnitPrice   float64     `json:"unitPrice"`
	CEST        string      `json:"cest,omitempty"`
	GTIN        string      `json:"gtin,omitempty"`
	Discount    float64     `json:"discount,omitempty"`
	Freight     float64     `json:"freight,omitempty"`
	Insurance   float64     `json:"insurance,omitempty"`
	Other       float64     `json:"other,omitempty"`
	VTotTrib    float64     `json:"vTotTrib,omitempty"`
	Tax         *NfeItemTax `json:"tax,omitempty"`
}

// NfeAddress is the address of a recipient. Zip has 8 digits and CityCode is
// the 7-digit IBGE code.
type NfeAddress struct {
	Street     string `json:"street"`
	Number     string `json:"number"`
	District   string `json:"district"`
	Zip        string `json:"zip"`
	CityCode   string `json:"cityCode"`
	City       string `json:"city"`
	State      string `json:"state"`
	Complement string `json:"complement,omitempty"`
}

// NfeRecipient is the recipient (destinatario) of an NF-e. IndIeDest is 1
// (contributor), 2 (exempt) or 9 (non-contributor).
type NfeRecipient struct {
	TaxID             string     `json:"taxId"`
	Name              string     `json:"name"`
	IndIeDest         int        `json:"indIeDest"`
	Address           NfeAddress `json:"address"`
	Email             string     `json:"email,omitempty"`
	StateRegistration string     `json:"stateRegistration,omitempty"`
}

// NfceRecipient is the optional consumer of an NFC-e.
type NfceRecipient struct {
	TaxID   string      `json:"taxId,omitempty"`
	Name    string      `json:"name,omitempty"`
	Email   string      `json:"email,omitempty"`
	Address *NfeAddress `json:"address,omitempty"`
}

// NfeCard describes a card payment. TpIntegra is 1 (integrated) or 2 (not).
type NfeCard struct {
	CAut      string `json:"cAut,omitempty"`
	CNPJ      string `json:"cnpj,omitempty"`
	TBand     string `json:"tBand,omitempty"`
	TpIntegra int    `json:"tpIntegra,omitempty"`
}

// NfePayment is one payment of the note. TPag is the SEFAZ payment code, for
// example "01" (cash) or "17" (Pix).
type NfePayment struct {
	TPag   string   `json:"tPag"`
	Amount float64  `json:"amount"`
	Card   *NfeCard `json:"card,omitempty"`
}

// NfeScheduleRecurrence is the recurrence of a scheduled NF-e.
type NfeScheduleRecurrence struct {
	// Frequency is WEEKLY, BIWEEKLY or MONTHLY.
	Frequency string `json:"frequency"`
	EndsOn    string `json:"endsOn,omitempty"`
}

// NfeScheduleOptions turns an NF-e request into a schedule. Type is SCHEDULE
// (once) or RECURRING (needs Recurrence). An NFC-e cannot be scheduled.
type NfeScheduleOptions struct {
	Type       string                 `json:"type"`
	Recurrence *NfeScheduleRecurrence `json:"recurrence,omitempty"`
}

// NfeIntermediary is the marketplace a sale was made on: its CNPJ and ID, your
// name or id as a seller there (idCadIntTran). See NfeMarketplaces.
type NfeIntermediary struct {
	CNPJ string `json:"cnpj"`
	ID   string `json:"id"`
}

// NfeMarketplace is a marketplace saved for a company.
type NfeMarketplace struct {
	ID        string `json:"id"`
	CompanyID string `json:"companyId"`
	Name      string `json:"name"`
	CNPJ      string `json:"cnpj"`
	StoreID   string `json:"storeId"`
	CreatedAt string `json:"createdAt"`
}

// NfeMarketplaceSaveParams are the fields accepted by NfeMarketplaces.Save.
type NfeMarketplaceSaveParams struct {
	Name    string `json:"name"`
	CNPJ    string `json:"cnpj"`
	StoreID string `json:"storeId"`
}

// NfeCreateParams are the fields accepted by Invoices.CreateNfe and
// Invoices.ValidateNfe (an NF-e, model 55).
type NfeCreateParams struct {
	CompanyID  string       `json:"companyId"`
	Items      []NfeItem    `json:"items"`
	Payments   []NfePayment `json:"payments"`
	Recipient  NfeRecipient `json:"recipient"`
	ExternalID string       `json:"externalId,omitempty"`
	// NatOp is the nature of the operation; empty follows the company default.
	NatOp          string  `json:"natOp,omitempty"`
	AdditionalInfo string  `json:"additionalInfo,omitempty"`
	Change         float64 `json:"change,omitempty"`
	// FinNfe is the purpose code (1 normal).
	FinNfe    int   `json:"finNfe,omitempty"`
	SendEmail *bool `json:"sendEmail,omitempty"`
	// TpImp is the DANFE layout: 1 portrait, 2 landscape.
	TpImp int `json:"tpImp,omitempty"`
	// CompetenceDate (YYYY-MM-DD) and Options only to schedule.
	CompetenceDate string              `json:"competenceDate,omitempty"`
	Options        *NfeScheduleOptions `json:"options,omitempty"`
	// IndPres is the presence indicator: 1, 2, 3, 4, 5 or 9. Zero follows the
	// API default (1, or 2 with an Intermediary).
	IndPres      int              `json:"indPres,omitempty"`
	Intermediary *NfeIntermediary `json:"intermediary,omitempty"`
}

// MarshalJSON adds the discriminator "type": "nfe".
func (p NfeCreateParams) MarshalJSON() ([]byte, error) {
	type plain NfeCreateParams
	return json.Marshal(struct {
		Type NfeType `json:"type"`
		plain
	}{Type: TypeNfe, plain: plain(p)})
}

// NfceCreateParams are the fields accepted by Invoices.CreateNfce and
// Invoices.ValidateNfce (an NFC-e, model 65, sale to the final consumer).
type NfceCreateParams struct {
	CompanyID  string         `json:"companyId"`
	Items      []NfeItem      `json:"items"`
	Payments   []NfePayment   `json:"payments"`
	Recipient  *NfceRecipient `json:"recipient,omitempty"`
	ExternalID string         `json:"externalId,omitempty"`
	// Contingency is "offline" to issue off-line on purpose.
	Contingency    string  `json:"contingency,omitempty"`
	AdditionalInfo string  `json:"additionalInfo,omitempty"`
	Change         float64 `json:"change,omitempty"`
	// IndPres is the presence indicator: 1, 4 or 5.
	IndPres   int   `json:"indPres,omitempty"`
	SendEmail *bool `json:"sendEmail,omitempty"`
}

// MarshalJSON adds the discriminator "type": "nfce".
func (p NfceCreateParams) MarshalJSON() ([]byte, error) {
	type plain NfceCreateParams
	return json.Marshal(struct {
		Type NfeType `json:"type"`
		plain
	}{Type: TypeNfce, plain: plain(p)})
}

// NfeAccepted is the answer to issuing an NF-e or NFC-e: the note is queued.
// An NFC-e issued off-line is already complete: AccessKey, QRCode, PDFURL and
// XMLURL are set. Replayed is true when the Idempotency-Key was already used.
type NfeAccepted struct {
	ID       string    `json:"id"`
	Type     NfeType   `json:"type"`
	Status   NfeStatus `json:"status"`
	Replayed bool      `json:"replayed"`
	// Only for an NFC-e issued off-line.
	AccessKey string `json:"accessKey"`
	QRCode    string `json:"qrCode"`
	PDFURL    string `json:"pdfUrl"`
	XMLURL    string `json:"xmlUrl"`
	// Warnings is nil when there is none; they never block the note. It is a
	// pointer so that NfeAccepted stays comparable.
	Warnings *[]CalculationWarning `json:"warnings,omitempty"`
}

// NfeCreateResult is the answer of Invoices.CreateNfe and CreateNfce: a note
// (Document) or, for an NF-e with schedule options, a Schedule. Exactly one is
// set.
type NfeCreateResult struct {
	Document *NfeAccepted
	Schedule *Schedule
}

// IsSchedule reports whether the API created a schedule instead of a note.
func (r NfeCreateResult) IsSchedule() bool {
	return r.Schedule != nil
}

// NfeError is the last error of a note. Type says who acts: validation and
// configuration are yours to fix; communication is retried by Corvo.
type NfeError struct {
	Code    string `json:"code"`
	Hint    string `json:"hint"`
	Message string `json:"message"`
	Type    string `json:"type"`
}

// NfeTotals are the totals of a note, in reais.
type NfeTotals struct {
	VDesc  float64 `json:"vDesc"`
	VFrete float64 `json:"vFrete"`
	VNF    float64 `json:"vNF"`
	VOutro float64 `json:"vOutro"`
	VProd  float64 `json:"vProd"`
	VSeg   float64 `json:"vSeg"`
}

// NfeEvent is a cancellation or a correction letter (CC-e) of a note. Type is
// "cancellation" or "correction"; Status is pending, pending_check,
// registered or rejected.
type NfeEvent struct {
	ID         string `json:"id"`
	DocumentID string `json:"documentId"`
	Type       string `json:"type"`
	TpEvento   string `json:"tpEvento"`
	Sequence   int    `json:"sequence"`
	Status     string `json:"status"`
	CStat      string `json:"cStat"`
	XMotivo    string `json:"xMotivo"`
	Protocol   string `json:"protocol"`
	Text       string `json:"text"`
	CreatedAt  string `json:"createdAt"`
	UpdatedAt  string `json:"updatedAt"`
}

// Nfe is an NF-e (Type "nfe", model 55) or an NFC-e (Type "nfce", model 65).
// Nullable server fields map to their zero value when null. Items, Payment and
// Recipient are returned as sent by the API.
type Nfe struct {
	ID          string      `json:"id"`
	Type        NfeType     `json:"type"`
	Model       int         `json:"model"`
	CompanyID   string      `json:"companyId"`
	Environment Environment `json:"environment"`
	ExternalID  string      `json:"externalId"`
	Status      NfeStatus   `json:"status"`
	Stage       string      `json:"stage"`
	Number      int         `json:"number"`
	Series      int         `json:"series"`
	NatOp       string      `json:"natOp"`
	AccessKey   string      `json:"accessKey"`
	Protocol    string      `json:"protocol"`
	// CStat and XMotivo are the code and reason the SEFAZ answered.
	CStat          string           `json:"cStat"`
	XMotivo        string           `json:"xMotivo"`
	AdditionalInfo string           `json:"additionalInfo"`
	Attempt        int              `json:"attempt"`
	Items          []map[string]any `json:"items"`
	Payment        map[string]any   `json:"payment"`
	Recipient      map[string]any   `json:"recipient"`
	Totals         NfeTotals        `json:"totals"`
	LastError      *NfeError        `json:"lastError"`
	FiscalEvents   []NfeEvent       `json:"fiscalEvents"`
	// QRCode and URLChave are set on an NFC-e.
	QRCode   string `json:"qrCode"`
	URLChave string `json:"urlChave"`
	// EmissionType and the Contingency fields are set on an NFC-e issued
	// off-line.
	EmissionType          int    `json:"emissionType"`
	ContingencyAt         string `json:"contingencyAt"`
	ContingencyDeadlineAt string `json:"contingencyDeadlineAt"`
	ContingencyReason     string `json:"contingencyReason"`
	CancelReason          string `json:"cancelReason"`
	CancelRequestedAt     string `json:"cancelRequestedAt"`
	NextCheckAt           string `json:"nextCheckAt"`
	IssuedAt              string `json:"issuedAt"`
	AuthorizedAt          string `json:"authorizedAt"`
	// DocumentsStatus is pending or ready (DANFE and XML).
	DocumentsStatus  string `json:"documentsStatus"`
	DocumentsReady   bool   `json:"documentsReady"`
	DocumentsReadyAt string `json:"documentsReadyAt"`
	EmailStatus      string `json:"emailStatus"`
	EmailSentAt      string `json:"emailSentAt"`
	CreatedAt        string `json:"createdAt"`
	UpdatedAt        string `json:"updatedAt"`
}

// InvoiceDocument is an invoice of any type, as returned by Invoices.GetDocument
// and Invoices.GetByExternalID. Type tells which field is set: "nfse" sets
// Invoice; "nfe" and "nfce" set Nfe.
type InvoiceDocument struct {
	Type    string
	Invoice *Invoice
	Nfe     *Nfe
}

// UnmarshalJSON reads the discriminator "type"; a note without it is an NFS-e.
func (d *InvoiceDocument) UnmarshalJSON(data []byte) error {
	var probe struct {
		Type string `json:"type"`
	}
	if err := json.Unmarshal(data, &probe); err != nil {
		return err
	}
	*d = InvoiceDocument{Type: probe.Type}
	switch probe.Type {
	case string(TypeNfe), string(TypeNfce):
		var n Nfe
		if err := json.Unmarshal(data, &n); err != nil {
			return err
		}
		d.Nfe = &n
	default:
		if d.Type == "" {
			d.Type = "nfse"
		}
		var i Invoice
		if err := json.Unmarshal(data, &i); err != nil {
			return err
		}
		d.Invoice = &i
	}
	return nil
}

// ID is the identifier of the note, whatever its type.
func (d InvoiceDocument) ID() string {
	switch {
	case d.Nfe != nil:
		return d.Nfe.ID
	case d.Invoice != nil:
		return d.Invoice.ID
	}
	return ""
}

// NfeListParams are the filters accepted by Invoices.ListNfe and IterateNfe.
// Type is required: TypeNfe or TypeNfce.
type NfeListParams struct {
	Type       NfeType
	CompanyID  string
	Status     NfeStatus
	ExternalID string
	Limit      int
	Cursor     string
}

// InvoiceSummaryListParams are the filters accepted by Invoices.ListAll and
// IterateAll.
type InvoiceSummaryListParams struct {
	CompanyID  string
	Status     string
	ExternalID string
	Limit      int
	Cursor     string
	// Origin is integration, schedule or import (dashboard and api filter only
	// the NFS-e).
	Origin string
}

// InvoiceSummary is a short line of a note of any type (Invoices.ListAll).
// Type is nfse, nfe or nfce; Amount is a decimal string.
type InvoiceSummary struct {
	ID          string      `json:"id"`
	Type        string      `json:"type"`
	CompanyID   string      `json:"companyId"`
	Environment Environment `json:"environment"`
	ExternalID  string      `json:"externalId"`
	Status      string      `json:"status"`
	Number      int         `json:"number"`
	AccessKey   string      `json:"accessKey"`
	Amount      string      `json:"amount"`
	IssuedAt    string      `json:"issuedAt"`
	CreatedAt   string      `json:"createdAt"`
	// The fields below are empty (or zero) when the API answers null.
	// PortalFlag is for the NFS-e only; ErrorCode and ErrorMessage only on
	// rejected, denied and failed notes.
	CustomerName string `json:"customerName"`
	Description  string `json:"description"`
	ItemCount    int    `json:"itemCount"`
	ScheduledFor string `json:"scheduledFor"`
	PortalFlag   string `json:"portalFlag"`
	ErrorCode    string `json:"errorCode"`
	ErrorMessage string `json:"errorMessage"`
}

// OverviewNfeItem is the short line of an NF-e or NFC-e in the overview.
type OverviewNfeItem struct {
	ID            string      `json:"id"`
	Type          NfeType     `json:"type"`
	CompanyID     string      `json:"companyId"`
	Environment   Environment `json:"environment"`
	ExternalID    string      `json:"externalId"`
	Status        string      `json:"status"`
	Number        int         `json:"number"`
	AccessKey     string      `json:"accessKey"`
	Amount        string      `json:"amount"`
	RecipientName string      `json:"recipientName"`
	AuthorizedAt  string      `json:"authorizedAt"`
	CreatedAt     string      `json:"createdAt"`
}

// OverviewItem is one of the newest notes of the overview: Type "nfse" sets
// Invoice; "nfe" and "nfce" set Nfe.
type OverviewItem struct {
	Type    string
	Invoice *Invoice
	Nfe     *OverviewNfeItem
}

// UnmarshalJSON reads the discriminator "type"; an item without it is an NFS-e.
func (o *OverviewItem) UnmarshalJSON(data []byte) error {
	var probe struct {
		Type string `json:"type"`
	}
	if err := json.Unmarshal(data, &probe); err != nil {
		return err
	}
	*o = OverviewItem{Type: probe.Type}
	if probe.Type == string(TypeNfe) || probe.Type == string(TypeNfce) {
		var n OverviewNfeItem
		if err := json.Unmarshal(data, &n); err != nil {
			return err
		}
		o.Nfe = &n
		return nil
	}
	if o.Type == "" {
		o.Type = "nfse"
	}
	var i Invoice
	if err := json.Unmarshal(data, &i); err != nil {
		return err
	}
	o.Invoice = &i
	return nil
}

// UnmarshalJSON fills RecentItems (every type) and RecentInvoices (NFS-e only).
func (o *InvoiceOverview) UnmarshalJSON(data []byte) error {
	type plain InvoiceOverview
	aux := struct {
		*plain
		RecentInvoices []OverviewItem `json:"recentInvoices"`
	}{plain: (*plain)(o)}
	dec := json.NewDecoder(bytes.NewReader(data))
	if err := dec.Decode(&aux); err != nil {
		return err
	}
	o.RecentItems = aux.RecentInvoices
	o.RecentInvoices = nil
	for _, item := range aux.RecentInvoices {
		if item.Invoice != nil {
			o.RecentInvoices = append(o.RecentInvoices, *item.Invoice)
		}
	}
	return nil
}

// ProductCalculateItem is one item of Invoices.CalculateProducts. NCM and CFOP
// are required; the rest can be left empty for an estimate.
type ProductCalculateItem struct {
	NCM         string      `json:"ncm"`
	CFOP        string      `json:"cfop"`
	Quantity    float64     `json:"quantity"`
	UnitPrice   float64     `json:"unitPrice"`
	Code        string      `json:"code,omitempty"`
	Description string      `json:"description,omitempty"`
	Unit        string      `json:"unit,omitempty"`
	CEST        string      `json:"cest,omitempty"`
	GTIN        string      `json:"gtin,omitempty"`
	Origin      *int        `json:"origin,omitempty"`
	Discount    float64     `json:"discount,omitempty"`
	Freight     float64     `json:"freight,omitempty"`
	Insurance   float64     `json:"insurance,omitempty"`
	Other       float64     `json:"other,omitempty"`
	VTotTrib    float64     `json:"vTotTrib,omitempty"`
	Tax         *NfeItemTax `json:"tax,omitempty"`
}

// ProductCalculateRecipient is the optional recipient of Invoices.CalculateProducts.
type ProductCalculateRecipient struct {
	TaxID             string         `json:"taxId,omitempty"`
	Name              string         `json:"name,omitempty"`
	Email             string         `json:"email,omitempty"`
	IndIeDest         int            `json:"indIeDest,omitempty"`
	State             string         `json:"state,omitempty"`
	StateRegistration string         `json:"stateRegistration,omitempty"`
	Address           map[string]any `json:"address,omitempty"`
}

// ProductCalculateParams are the fields accepted by Invoices.CalculateProducts.
// Type is TypeNfe or TypeNfce.
type ProductCalculateParams struct {
	Type      NfeType                    `json:"type"`
	CompanyID string                     `json:"companyId"`
	Items     []ProductCalculateItem     `json:"items"`
	Recipient *ProductCalculateRecipient `json:"recipient,omitempty"`
}

// NfeCancelParams are the fields accepted by Invoices.CancelNfe. Justification
// has 15 to 255 characters. An NFC-e should be cancelled within 30 minutes of
// the authorization.
type NfeCancelParams struct {
	Justification string `json:"justification"`
}

// NfeValidation is the answer of the dry-run: nothing was sent, no number was
// reserved and nothing was charged. XML is set when includeXML was true.
type NfeValidation struct {
	AccessKeyPreview string `json:"accessKeyPreview"`
	Valid            bool   `json:"valid"`
	XML              string `json:"xml"`
	// Warnings is nil when there is none; they never make the note invalid. It
	// is a pointer so that NfeValidation stays comparable.
	Warnings *[]CalculationWarning `json:"warnings,omitempty"`
}

// NfeTimelineEntry is one line of the history of an NF-e or NFC-e. Kind is
// "status" or "event".
type NfeTimelineEntry struct {
	At       string `json:"at"`
	Kind     string `json:"kind"`
	Status   string `json:"status"`
	From     string `json:"from"`
	CStat    string `json:"cStat"`
	XMotivo  string `json:"xMotivo"`
	EventID  string `json:"eventId"`
	Sequence int    `json:"sequence"`
	TpEvento string `json:"tpEvento"`
	Text     string `json:"text"`
}

// NfeInutilizeParams are the fields accepted by Invoices.Inutilize. Type is
// TypeNfe or TypeNfce; Start and End are from 1 to 999999999 with Start before
// End; Justification has 15 to 255 characters. It cannot be undone.
type NfeInutilizeParams struct {
	Type          NfeType `json:"type"`
	CompanyID     string  `json:"companyId"`
	Series        int     `json:"series"`
	Start         int     `json:"start"`
	End           int     `json:"end"`
	Justification string  `json:"justification"`
}

// NfeInutilization is the inutilization of a range of numbers. Status is
// pending, homologada or rejected.
type NfeInutilization struct {
	ID            string      `json:"id"`
	CompanyID     string      `json:"companyId"`
	Environment   Environment `json:"environment"`
	Model         int         `json:"model"`
	Series        int         `json:"series"`
	Start         int         `json:"start"`
	End           int         `json:"end"`
	Justification string      `json:"justification"`
	Status        string      `json:"status"`
	CStat         string      `json:"cStat"`
	XMotivo       string      `json:"xMotivo"`
	Protocol      string      `json:"protocol"`
	Replayed      bool        `json:"replayed"`
	CreatedAt     string      `json:"createdAt"`
	UpdatedAt     string      `json:"updatedAt"`
}

// NfeInutilizationListParams are the filters accepted by
// Invoices.ListInutilizations and IterateInutilizations. Type is required.
type NfeInutilizationListParams struct {
	Type      NfeType
	CompanyID string
	// Status is pending, homologada or rejected.
	Status string
	Limit  int
	Cursor string
}

// NfeNumberGap is a range of numbers skipped in a series.
type NfeNumberGap struct {
	CompanyID string `json:"companyId"`
	Series    int    `json:"series"`
	Start     int    `json:"start"`
	End       int    `json:"end"`
}

// NfeSettings are the NF-e and NFC-e settings of a company. Missing lists what
// the company still needs (address_street, address_number, address_district,
// address_zip, address_city_code, address_state, state_registration, crt).
// CRT is 1 or 4 (0 when not set).
type NfeSettings struct {
	CompanyID           string        `json:"companyId"`
	CRT                 int           `json:"crt"`
	StateRegistration   string        `json:"stateRegistration"`
	DefaultCofinsCST    string        `json:"defaultCofinsCst"`
	DefaultCSOSN        string        `json:"defaultCsosn"`
	DefaultNatOp        string        `json:"defaultNatOp"`
	DefaultOrigin       int           `json:"defaultOrigin"`
	DefaultPisCST       string        `json:"defaultPisCst"`
	DefaultSeries       int           `json:"defaultSeries"`
	NfceDefaultSeries   int           `json:"nfceDefaultSeries"`
	NfceAutoOffline     bool          `json:"nfceAutoOffline"`
	PCredSN             *float64      `json:"pCredSN"`
	EnabledAt           string        `json:"enabledAt"`
	Missing             []string      `json:"missing"`
	Readiness           *NfeReadiness `json:"readiness"`
	RegistrationWarning string        `json:"registrationWarning"`
}

// NfeRegistration is a state registration found for the company.
type NfeRegistration struct {
	Enabled           bool   `json:"enabled"`
	StateRegistration string `json:"stateRegistration"`
}

// NfeReadiness says whether the company can issue NF-e. Status is ready,
// ie_suggested, ie_choose, no_registration, not_enabled, not_credentialed,
// ie_mismatch, unavailable, sefaz_rejected, no_certificate or
// company_incomplete.
type NfeReadiness struct {
	CompanyID                  string            `json:"companyId"`
	Ready                      bool              `json:"ready"`
	Status                     string            `json:"status"`
	Message                    string            `json:"message"`
	Missing                    []string          `json:"missing"`
	Registrations              []NfeRegistration `json:"registrations"`
	StateRegistration          string            `json:"stateRegistration"`
	SuggestedStateRegistration string            `json:"suggestedStateRegistration"`
	SefazCStat                 string            `json:"sefazCStat"`
	SefazReason                string            `json:"sefazReason"`
	CheckedAt                  string            `json:"checkedAt"`
}

// NfeSettingsUpdateParams are the fields accepted by Companies.UpdateNfeSettings;
// a nil or empty field is not changed. Use Null[float64]() on PCredSN to clear
// it.
type NfeSettingsUpdateParams struct {
	// CRT is 1 (Simples Nacional) or 4 (MEI).
	CRT               *int   `json:"crt,omitempty"`
	StateRegistration string `json:"stateRegistration,omitempty"`
	DefaultCofinsCST  string `json:"defaultCofinsCst,omitempty"`
	DefaultCSOSN      string `json:"defaultCsosn,omitempty"`
	DefaultNatOp      string `json:"defaultNatOp,omitempty"`
	DefaultOrigin     *int   `json:"defaultOrigin,omitempty"`
	DefaultPisCST     string `json:"defaultPisCst,omitempty"`
	DefaultSeries     *int   `json:"defaultSeries,omitempty"`
	NfceDefaultSeries *int   `json:"nfceDefaultSeries,omitempty"`
	// NfceAutoOffline is deprecated and ignored by the API.
	NfceAutoOffline *bool              `json:"nfceAutoOffline,omitempty"`
	PCredSN         *Nullable[float64] `json:"pCredSN,omitempty"`
}
