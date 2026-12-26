package corvonfse

// CertificatePurpose tells a company certificate from an office one (open
// string).
type CertificatePurpose string

const (
	CertificatePurposeCompany CertificatePurpose = "company"
	CertificatePurposeProxy   CertificatePurpose = "proxy"
)

// Certificate is an A1 (PKCS#12) digital certificate registered on a
// company, used to sign fiscal documents.
type Certificate struct {
	ID           string `json:"id"`
	CompanyID    string `json:"companyId"`
	SerialNumber string `json:"serialNumber"`
	Issuer       string `json:"issuer"`
	Subject      string `json:"subject"`
	Fingerprint  string `json:"fingerprint"`
	ValidFrom    string `json:"validFrom"`
	ValidUntil   string `json:"validUntil"`
	Status       string `json:"status"`
	CreatedAt    string `json:"createdAt"`
	// Purpose is "proxy" for an office certificate: CompanyID is then empty and
	// Subject has only the name of the holder.
	Purpose CertificatePurpose `json:"purpose"`
}

// ProxyCertificate is an office certificate, shared by many companies. It never
// carries the CPF or CNPJ of the holder. HolderKind is cpf, cnpj or unknown;
// Status is active, expired or revoked.
type ProxyCertificate struct {
	ID             string             `json:"id"`
	Purpose        CertificatePurpose `json:"purpose"`
	Status         string             `json:"status"`
	SerialNumber   string             `json:"serialNumber"`
	Issuer         string             `json:"issuer"`
	ValidFrom      string             `json:"validFrom"`
	ValidUntil     string             `json:"validUntil"`
	HolderName     string             `json:"holderName"`
	HolderKind     string             `json:"holderKind"`
	CompaniesCount int                `json:"companiesCount"`
	CreatedAt      string             `json:"createdAt"`
}

// ReplacedProxyCertificate is the answer of Certificates.ReplaceOffice.
// HolderChanged is true when the new certificate belongs to another holder:
// check that the power of attorney also covers it.
type ReplacedProxyCertificate struct {
	ProxyCertificate
	MovedCompanies int  `json:"movedCompanies"`
	HolderChanged  bool `json:"holderChanged"`
}
