package corvonfse

// Detail is a single entry of the `details` array of an error body: a
// field-level validation error (Field, Code, Message) or, on the 409
// EXTERNAL_ID_AMBIGUOUS of Invoices.GetByExternalID, one matching note (ID,
// Type, Status, CreatedAt).
type Detail struct {
	Field   string `json:"field,omitempty"`
	Code    string `json:"code,omitempty"`
	Message string `json:"message,omitempty"`

	ID        string `json:"id,omitempty"`
	Type      string `json:"type,omitempty"`
	Status    string `json:"status,omitempty"`
	CreatedAt string `json:"createdAt,omitempty"`
}

// CorvoError is the error type returned by every SDK operation.
//
// It is never nil on success: callers check `err != nil`. API, network and
// timeout failures are returned as *CorvoError — the SDK never panics for
// them (NewClient panics only on misconfiguration: missing API key or a
// public http:// base URL).
//
// Status is the HTTP status (0 for network/timeout). Code is stable
// (ERROR_VALIDATION, ERROR_COMPANY_NOT_FOUND, ...), falling back to
// "http_<status>" for unrecognised failures and to "network_error" or
// "timeout" for transport failures, and to "validation_error" when the SDK
// refuses a call before sending it. RequestID matches the X-Request-Id
// header. RetryAfter is populated on 429 responses (seconds).
type CorvoError struct {
	Status     int      `json:"statusCode"`
	Code       string   `json:"code"`
	Message    string   `json:"message"`
	Details    []Detail `json:"details,omitempty"`
	RequestID  string   `json:"requestId"`
	RetryAfter int      `json:"retryAfter,omitempty"`
}

// Error implements the error interface as "<code>: <message>".
func (e *CorvoError) Error() string {
	if e == nil {
		return ""
	}
	return e.Code + ": " + e.Message
}
