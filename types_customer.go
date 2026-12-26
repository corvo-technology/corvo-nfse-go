package corvonfse

// CnpjProfile is the registration data of a CNPJ (Receita Federal).
// MEI and Simples are nil when the registry does not say.
type CnpjProfile struct {
	Active  bool          `json:"active"`
	Address PostalAddress `json:"address"`
	// CNAE is the main activity; SuggestedServiceCode is a suggestion for the
	// service code (confirm it before using it). Both are nil when unknown.
	CNAE                 *CnaeEntry  `json:"cnae"`
	SecondaryCNAEs       []CnaeEntry `json:"secondaryCnaes"`
	SuggestedServiceCode *CnaeEntry  `json:"suggestedServiceCode"`
	LegalName            string      `json:"legalName"`
	MEI                  *bool       `json:"mei"`
	MunicipalityCode     string      `json:"municipalityCode"`
	Simples              *bool       `json:"simples"`
	Situation            string      `json:"situation"`
	TradeName            string      `json:"tradeName"`
	// OpeningDate (YYYY-MM-DD) is when the CNPJ opened, empty when unknown.
	OpeningDate string `json:"openingDate"`
}

// CnaeEntry is an economic activity (CNAE) or a service code with its text.
type CnaeEntry struct {
	Code        string `json:"code"`
	Description string `json:"description"`
}

// PostalAddress is a full Brazilian address.
type PostalAddress struct {
	City       string `json:"city"`
	Complement string `json:"complement"`
	District   string `json:"district"`
	Number     string `json:"number"`
	State      string `json:"state"`
	Street     string `json:"street"`
	Zip        string `json:"zip"`
}

// SavedCustomer is a customer saved from accepted invoices.
type SavedCustomer struct {
	// Address, IndIeDest and StateRegistration fill the NF-e recipient. They
	// are nil/empty when not saved.
	Address           *CustomerAddress `json:"address"`
	IndIeDest         *int             `json:"indIeDest"`
	StateRegistration string           `json:"stateRegistration"`
	CreatedAt         string           `json:"createdAt"`
	Email             string           `json:"email"`
	LastUsedAt        string           `json:"lastUsedAt"`
	Name              string           `json:"name"`
	TaxID             string           `json:"taxId"`
	UpdatedAt         string           `json:"updatedAt"`
	// ID identifies the customer. A customer abroad has an empty TaxID and is
	// addressed by ID; its NIF, country and address are in Foreign.
	ID      string                `json:"id"`
	Foreign *SavedForeignCustomer `json:"foreign"`
}

// SavedForeignCustomer is the data of a saved customer abroad. NoTaxIDReason
// ("exempt" or "not_required") is set when there is no TaxID (NIF).
type SavedForeignCustomer struct {
	Country       string `json:"country"`
	TaxID         string `json:"taxId"`
	NoTaxIDReason string `json:"noTaxIdReason"`
	PostalCode    string `json:"postalCode"`
	City          string `json:"city"`
	Region        string `json:"region"`
	Street        string `json:"street"`
	Number        string `json:"number"`
	District      string `json:"district"`
	Complement    string `json:"complement"`
}

// CustomerSearchParams are the filters accepted by Customers.Search and
// Customers.Iterate. A nil pointer is treated as the zero value.
type CustomerSearchParams struct {
	// Search matches part of the name or of the e-mail, or the first digits of
	// the CPF/CNPJ or of the NIF of a customer abroad (punctuation is ignored).
	// Up to 100 characters.
	Search string
	Limit  int
	// Cursor is the opaque cursor of the previous page (here, the offset of
	// the next page): pass it back untouched.
	Cursor string
}

// CustomerUpdateParams are the fields accepted by Customers.Update. A nil
// field is left out; Null[string]() clears the e-mail.
type CustomerUpdateParams struct {
	Name  string            `json:"name,omitempty"`
	Email *Nullable[string] `json:"email,omitempty"`
	// Address, IndIeDest (1 contributor, 2 exempt, 9 non-contributor) and
	// StateRegistration fill the NF-e recipient; Null clears them.
	Address           *Nullable[CustomerAddress] `json:"address,omitempty"`
	IndIeDest         *Nullable[int]             `json:"indIeDest,omitempty"`
	StateRegistration *Nullable[string]          `json:"stateRegistration,omitempty"`
}

// CustomerAddress is the full address saved for a customer (used as the NF-e
// recipient address).
type CustomerAddress struct {
	Street     string `json:"street"`
	Number     string `json:"number"`
	District   string `json:"district"`
	Zip        string `json:"zip"`
	CityCode   string `json:"cityCode"`
	City       string `json:"city"`
	State      string `json:"state"`
	Complement string `json:"complement,omitempty"`
}

// ServiceFavorite is a favorite service saved for a company.
type ServiceFavorite struct {
	// Kind is "service" (fills the NFS-e) or "product" (fills NF-e and NFC-e
	// items). The product fields are empty on a service, and ServiceCode on a
	// product.
	Kind             string   `json:"kind"`
	Code             string   `json:"code"`
	GTIN             string   `json:"gtin"`
	NCM              string   `json:"ncm"`
	CEST             string   `json:"cest"`
	CFOP             string   `json:"cfop"`
	Unit             string   `json:"unit"`
	UnitPrice        *float64 `json:"unitPrice"`
	CSOSN            string   `json:"csosn"`
	Origin           *int     `json:"origin"`
	AmountCents      *int     `json:"amountCents"`
	CompanyID        string   `json:"companyId"`
	CreatedAt        string   `json:"createdAt"`
	Description      string   `json:"description"`
	ID               string   `json:"id"`
	Label            string   `json:"label"`
	MunicipalityCode string   `json:"municipalityCode"`
	ServiceCode      string   `json:"serviceCode"`
	TenantID         string   `json:"tenantId"`
}

// ServiceFavoriteCreateParams are the fields accepted by
// ServiceFavorites.Create.
type ServiceFavoriteCreateParams struct {
	// Kind is "service" (default) or "product". A service needs Label and
	// ServiceCode; a product needs NCM and uses Description as its name.
	Kind        string `json:"kind,omitempty"`
	Label       string `json:"label,omitempty"`
	ServiceCode string `json:"serviceCode,omitempty"`
	Description string `json:"description"`
	// Product fields: Code (your own), GTIN, NCM (8 digits), CEST, CFOP, Unit,
	// UnitPrice (reais), CSOSN (102, 101, 400 or 500) and Origin (0 to 8).
	Code      string   `json:"code,omitempty"`
	GTIN      string   `json:"gtin,omitempty"`
	NCM       string   `json:"ncm,omitempty"`
	CEST      string   `json:"cest,omitempty"`
	CFOP      string   `json:"cfop,omitempty"`
	Unit      string   `json:"unit,omitempty"`
	UnitPrice *float64 `json:"unitPrice,omitempty"`
	CSOSN     string   `json:"csosn,omitempty"`
	Origin    *int     `json:"origin,omitempty"`
	// AmountCents is the default amount, in centavos (nil for none).
	AmountCents      *int   `json:"amountCents,omitempty"`
	MunicipalityCode string `json:"municipalityCode,omitempty"`
}

// AccountantSettings is the accountant e-mail of the monthly package.
// Email is empty when the monthly send is off.
type AccountantSettings struct {
	Email         string `json:"email"`
	LastSentMonth string `json:"lastSentMonth"`
}

// AccountantSettingsUpdate is the answer of AccountantPackage.Update.
// TestEmailSent reports that a test e-mail went to the new address.
type AccountantSettingsUpdate struct {
	Email         string `json:"email"`
	LastSentMonth string `json:"lastSentMonth"`
	TestEmailSent bool   `json:"testEmailSent"`
}

// AccountantPackageUpdateParams are the fields accepted by
// AccountantPackage.Update. Null[string]() turns the monthly send off.
type AccountantPackageUpdateParams struct {
	AccountantEmail *Nullable[string] `json:"accountantEmail,omitempty"`
}

// AccountantSendResult is the answer of AccountantPackage.Send. Status is
// sent, skipped-test, skipped-no-email, skipped-empty, skipped-too-large or
// skipped-already-sent.
type AccountantSendResult struct {
	Status string `json:"status"`
}

// AccountantSend is one attempt to send the package to the accountant.
// Status is sent, skipped-empty, skipped-too-large or failed; Trigger is
// scheduled, manual or mcp-or-api.
type AccountantSend struct {
	CreatedAt    string `json:"createdAt"`
	ID           string `json:"id"`
	InvoiceCount int    `json:"invoiceCount"`
	Month        string `json:"month"`
	Recipient    string `json:"recipient"`
	Status       string `json:"status"`
	TotalCents   int    `json:"totalCents"`
	Trigger      string `json:"trigger"`
}

// PackageSummary is the count and total of the month package.
type PackageSummary struct {
	CompanyName  string `json:"companyName"`
	CompanyTaxID string `json:"companyTaxId"`
	Count        int    `json:"count"`
	Limit        int    `json:"limit"`
	Month        string `json:"month"`
	// Total is a decimal string with two places, such as "1234.50".
	Total string `json:"total"`
}

// DPSSequenceInfo is the DPS numbering of a company.
type DPSSequenceInfo struct {
	LastNumber int64  `json:"lastNumber"`
	Series     string `json:"series"`
}

// DPSSequenceSetParams are the fields accepted by DPSSequence.Set. LastNumber
// is the last DPS number issued elsewhere (nil keeps the current one). A number
// below the current one fails with DPS_NUMBER_BELOW_CURRENT.
type DPSSequenceSetParams struct {
	LastNumber *int `json:"lastNumber,omitempty"`
	// Series (1 to 99999) changes the DPS series, only before the company
	// reserves its first DPS number (ERROR_DPS_SERIES_LOCKED after that).
	Series string `json:"series,omitempty"`
}

// PortalStatus tells whether the national NFS-e portal is answering for the
// environment of the key.
type PortalStatus struct {
	Available bool `json:"available"`
	// Authorities are the NF-e authorities already used by emissions; Connection
	// is what the last connection probe saw.
	Authorities []PortalAuthority `json:"authorities"`
	Connection  *PortalConnection `json:"connection"`
	Environment Environment       `json:"environment"`
	RetryAt     string            `json:"retryAt"`
	Since       string            `json:"since"`
}

// PortalAuthority is the circuit state of one NF-e authority, named
// "nfe-<authority>-<tpAmb>" (for example "nfe-sp-2").
type PortalAuthority struct {
	Authority string `json:"authority"`
	Available bool   `json:"available"`
	RetryAt   string `json:"retryAt"`
	Since     string `json:"since"`
}

// PortalConnection is what the connection tests see. State is ok, portal_down,
// gov_unreachable_from_us, no_internet or emission_failures; OurSide is true
// when the trouble is on the Corvo side.
type PortalConnection struct {
	Authorities []PortalConnectionAuthority `json:"authorities"`
	OurSide     bool                        `json:"ourSide"`
	Since       string                      `json:"since"`
	State       string                      `json:"state"`
}

// PortalConnectionAuthority is the last probe of one enabled SEFAZ authority.
type PortalConnectionAuthority struct {
	Authority string `json:"authority"`
	CheckedAt string `json:"checkedAt"`
	Reachable bool   `json:"reachable"`
}

// DPSNumberingCheck is the answer of DPSSequence.Check. UsedNumbers are the
// numbers, from NextNumber on, that the government already has; SuggestedNext
// is the first number that is free for sure; MoreMayBeUsed is true when every
// number asked was used.
type DPSNumberingCheck struct {
	CheckedAt     string  `json:"checkedAt"`
	MoreMayBeUsed bool    `json:"moreMayBeUsed"`
	NextNumber    int64   `json:"nextNumber"`
	Series        string  `json:"series"`
	SuggestedNext int64   `json:"suggestedNext"`
	UsedNumbers   []int64 `json:"usedNumbers"`
}
