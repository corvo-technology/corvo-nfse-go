package corvonfse

// TaxRegime is one of the Brazilian corporate tax regimes accepted when
// creating a company. Corvo serves only MEI and Simples Nacional: any other
// value is rejected with 422 ERROR_TAX_REGIME_NOT_SUPPORTED.
type TaxRegime string

const (
	TaxRegimeMEI             TaxRegime = "MEI"
	TaxRegimeSimplesNacional TaxRegime = "Simples Nacional"
	// TaxRegimeLucroPresumido and TaxRegimeLucroReal are in the contract's
	// enum, but Corvo only issues for MEI and Simples Nacional.
	TaxRegimeLucroPresumido TaxRegime = "Lucro Presumido"
	TaxRegimeLucroReal      TaxRegime = "Lucro Real"
)

// CompanyAddressInput is the address supplied when creating or updating a
// company. All fields are optional. State is the two-letter UF and Zip the CEP
// (8 digits, with or without punctuation).
type CompanyAddressInput struct {
	Street     string `json:"street,omitempty"`
	Number     string `json:"number,omitempty"`
	Complement string `json:"complement,omitempty"`
	District   string `json:"district,omitempty"`
	City       string `json:"city,omitempty"`
	State      string `json:"state,omitempty"`
	Zip        string `json:"zip,omitempty"`
}

// ProxyStatus says, in the office mode, whether the power of attorney of the
// office certificate was last seen working. It is an open string: the API may
// add values.
type ProxyStatus string

const (
	// ProxyStatusUnknown is also the status of a company that issues with its
	// own certificate.
	ProxyStatusUnknown ProxyStatus = "unknown"
	ProxyStatusOK      ProxyStatus = "ok"
	ProxyStatusProblem ProxyStatus = "problem"
)

// CompanyCreateParams are the fields accepted by Companies.Create.
type CompanyCreateParams struct {
	LegalName string `json:"legalName"`
	// TaxID is the CNPJ.
	TaxID     string    `json:"taxId"`
	TaxRegime TaxRegime `json:"taxRegime"`
	// MunicipalityCode is the IBGE code of the company's city (7 digits).
	MunicipalityCode string `json:"municipalityCode"`
	TradeName        string `json:"tradeName,omitempty"`
	// MunicipalReg is stored, but only sent on the invoice when
	// SendMunicipalReg is true.
	MunicipalReg string `json:"municipalReg,omitempty"`
	// SendMunicipalReg defaults to false: turn it on only if the city
	// registered the company in the national registry.
	SendMunicipalReg *bool `json:"sendMunicipalReg,omitempty"`
	// DefaultServiceCode is the national service code (6 digits) used when an
	// invoice omits service.code.
	DefaultServiceCode string `json:"defaultServiceCode,omitempty"`
	SimpleNational     *bool  `json:"simpleNational,omitempty"`
	SpecialRegime      string `json:"specialRegime,omitempty"`
	// SimplesRate is required for Simples Nacional and ignored for MEI: the
	// effective total rate (%) of your DAS, as in the PGDAS-D, e.g. "6.54"
	// (0 to 100, at most 2 decimals).
	SimplesRate string `json:"simplesRate,omitempty"`
	// SimplesIssRate (Simples Nacional only) is the effective ISS rate (%) of
	// your bracket (1.80 to 5.00), needed when a customer withholds ISS.
	SimplesIssRate string               `json:"simplesIssRate,omitempty"`
	Address        *CompanyAddressInput `json:"address,omitempty"`
	// DPSSeries (1 to 99999) is the DPS series the company starts with; empty
	// follows the workspace default (see Settings.Get).
	DPSSeries string `json:"dpsSeries,omitempty"`
	// OpeningDate (YYYY-MM-DD) is when the CNPJ opened; it sizes the MEI limit
	// of the first year. Empty is filled from the public CNPJ registry.
	OpeningDate string `json:"openingDate,omitempty"`
}

// CompanyUpdateParams are the fields accepted by Companies.Update. Fields
// left at their zero value are omitted from the request, leaving the
// server-side value unchanged.
type CompanyUpdateParams struct {
	// The CNPJ (taxId) cannot be changed, so it is not accepted here.
	LegalName          string    `json:"legalName,omitempty"`
	TradeName          string    `json:"tradeName,omitempty"`
	MunicipalReg       string    `json:"municipalReg,omitempty"`
	SendMunicipalReg   *bool     `json:"sendMunicipalReg,omitempty"`
	MunicipalityCode   string    `json:"municipalityCode,omitempty"`
	DefaultServiceCode string    `json:"defaultServiceCode,omitempty"`
	TaxRegime          TaxRegime `json:"taxRegime,omitempty"`
	SimpleNational     *bool     `json:"simpleNational,omitempty"`
	SpecialRegime      string    `json:"specialRegime,omitempty"`
	// SimplesRate updates the Simples rate (%), e.g. "6.54", for example every
	// month. Leave empty to keep the current value. Ignored for MEI.
	SimplesRate string `json:"simplesRate,omitempty"`
	// SimplesIssRate updates the ISS rate (%) of the Simples bracket.
	SimplesIssRate string               `json:"simplesIssRate,omitempty"`
	Address        *CompanyAddressInput `json:"address,omitempty"`
	// CertificateID is the certificate the company issues with: an office
	// certificate or its own. Null[string]() detaches an office certificate.
	// The key also needs nfse.certificates.view.
	CertificateID *Nullable[string] `json:"certificateId,omitempty"`
	// OpeningDate (YYYY-MM-DD) is when the CNPJ opened; Null[string]() removes it.
	OpeningDate *Nullable[string] `json:"openingDate,omitempty"`
}

// Company is a fiscal company (emitente) registered with the API. Optional
// fields are absent from the JSON when unset and map to their zero value.
// SetupGaps lists what is still pending (municipality_code, certificate).
type Company struct {
	ID                  string    `json:"id"`
	TenantID            string    `json:"tenantId"`
	LegalName           string    `json:"legalName"`
	TradeName           string    `json:"tradeName"`
	TaxID               string    `json:"taxId"`
	MunicipalReg        string    `json:"municipalReg"`
	SendMunicipalReg    bool      `json:"sendMunicipalReg"`
	DefaultServiceCode  string    `json:"defaultServiceCode"`
	MunicipalityCode    string    `json:"municipalityCode"`
	TaxRegime           TaxRegime `json:"taxRegime"`
	SimpleNational      bool      `json:"simpleNational"`
	SpecialRegime       string    `json:"specialRegime"`
	AddressStreet       string    `json:"addressStreet"`
	AddressNumber       string    `json:"addressNumber"`
	AddressComplement   string    `json:"addressComplement"`
	AddressDistrict     string    `json:"addressDistrict"`
	AddressCity         string    `json:"addressCity"`
	AddressState        string    `json:"addressState"`
	AddressZip          string    `json:"addressZip"`
	FiscalSchemaVersion string    `json:"fiscalSchemaVersion"`
	Environment         string    `json:"environment"`
	Status              string    `json:"status"`
	CreatedAt           string    `json:"createdAt"`
	UpdatedAt           string    `json:"updatedAt"`
	DeletedAt           string    `json:"deletedAt"`
	SetupGaps           []string  `json:"setupGaps"`
	SimplesRate         string    `json:"simplesRate"`
	SimplesIssRate      string    `json:"simplesIssRate"`
	// MunicipalityAgreement is what the Receita says about the municipality's
	// adhesion to the national system.
	MunicipalityAgreement *MunicipalityAgreement `json:"municipalityAgreement"`
	// Warnings are registry warnings (TAX_REGIME_REGISTRY_MISMATCH,
	// MEI_MUNICIPALITY_MISMATCH).
	Warnings []RegistryWarning `json:"warnings"`
	// CertificateID is the certificate the company issues with, empty when it
	// has none. DPSSeries is its DPS series.
	CertificateID string `json:"certificateId"`
	DPSSeries     string `json:"dpsSeries"`
	OpeningDate   string `json:"openingDate"`
	// ProxyStatus, ProxyCheckedAt and ProxyLastError belong to the office mode.
	ProxyStatus    ProxyStatus `json:"proxyStatus"`
	ProxyCheckedAt string      `json:"proxyCheckedAt"`
	ProxyLastError string      `json:"proxyLastError"`
}

// MunicipalityAgreement is the municipality's adhesion to the national NFS-e
// system. Status is not_checked, active, inactive, unknown or not_found.
type MunicipalityAgreement struct {
	AgreementType string `json:"agreementType"`
	CheckedAt     string `json:"checkedAt"`
	Status        string `json:"status"`
}

// RegistryWarning is a mismatch between the company and the public registry.
type RegistryWarning struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

// CompanyBatchItem is one row of Companies.CreateBatch. Only CNPJ is required.
// Without Regime it is taken from the public registry; a Simples Nacional row
// needs Aliquota, the effective total DAS rate (%), e.g. "6.54".
type CompanyBatchItem struct {
	CNPJ     string    `json:"cnpj"`
	Regime   TaxRegime `json:"regime,omitempty"`
	Aliquota string    `json:"aliquota,omitempty"`
}

// CompanyBatchParams are the fields accepted by Companies.CreateBatch (1 to
// 100 rows).
type CompanyBatchParams struct {
	Items []CompanyBatchItem `json:"items"`
	// CertificateID points every company of the call to one office certificate.
	CertificateID string `json:"certificateId,omitempty"`
}

// CompanyBatchRow is the answer for one row. Status is "created", "exists" or
// "error"; Code says why a row failed (an open string, for example
// CNPJ_INVALID, REGIME_REQUIRED or QUOTA_EXCEEDED). CompanyID is set when the
// company was created, also on CERTIFICATE_LINK_FAILED.
type CompanyBatchRow struct {
	CNPJ      string `json:"cnpj"`
	Status    string `json:"status"`
	Code      string `json:"code"`
	Message   string `json:"message"`
	CompanyID string `json:"companyId"`
}

// CompanyBatchResult is the answer of Companies.CreateBatch. Results has one
// entry per row, in the order sent.
type CompanyBatchResult struct {
	Results []CompanyBatchRow `json:"results"`
	Created int               `json:"created"`
	Exists  int               `json:"exists"`
	Errors  int               `json:"errors"`
}

// MeiRevenue is the revenue of a year, in reais, by origin.
type MeiRevenue struct {
	Total  float64 `json:"total"`
	Corvo  float64 `json:"corvo"`
	Portal float64 `json:"portal"`
	Manual float64 `json:"manual"`
}

// MeiLimit is the yearly MEI revenue limit of a company. When Applicable is
// false (the company is not a MEI) only Year is also set. Status is ok, near,
// exceeded or tolerance_exceeded (an open string).
type MeiLimit struct {
	Applicable     bool       `json:"applicable"`
	Year           int        `json:"year"`
	Limit          float64    `json:"limit"`
	ToleranceLimit float64    `json:"toleranceLimit"`
	Remaining      float64    `json:"remaining"`
	PercentUsed    float64    `json:"percentUsed"`
	Proportional   bool       `json:"proportional"`
	OpeningDate    string     `json:"openingDate"`
	Status         string     `json:"status"`
	Note           string     `json:"note"`
	Revenue        MeiRevenue `json:"revenue"`
}

// MeiManualRevenueParams are the fields accepted by MEILimit.SetManualRevenue.
// Amount, in reais, replaces the previous value; 0 clears it.
type MeiManualRevenueParams struct {
	Year   int     `json:"year"`
	Amount float64 `json:"amount"`
}

// Settings are the workspace settings of the office mode. DefaultDPSSeries is
// empty when the default of the mode applies.
type Settings struct {
	ProxyMode                 bool   `json:"proxyMode"`
	ProxyModeAvailable        bool   `json:"proxyModeAvailable"`
	DefaultDPSSeries          string `json:"defaultDpsSeries"`
	EffectiveDefaultDPSSeries string `json:"effectiveDefaultDpsSeries"`
}

// SettingsUpdateParams are the fields accepted by Settings.Update; a nil field
// is not changed. Null[string]() on DefaultDPSSeries goes back to the default.
type SettingsUpdateParams struct {
	ProxyMode        *bool             `json:"proxyMode,omitempty"`
	DefaultDPSSeries *Nullable[string] `json:"defaultDpsSeries,omitempty"`
}
