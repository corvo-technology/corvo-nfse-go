package corvonfse

// Workspace is a workspace that uses your plan, one for each company or client
// of your system. Its ID goes in the Corvo-Workspace header (see
// Client.WithWorkspace).
type Workspace struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	// ExternalID is your own reference, empty when there is none.
	ExternalID string `json:"externalId"`
	// MonthlyLimit is the notes per billing period, nil when there is no limit.
	MonthlyLimit *int `json:"monthlyLimit"`
	// Used is the notes used in the current billing period.
	Used int `json:"used"`
	// Remaining is the notes left under MonthlyLimit, nil without a limit.
	Remaining *int   `json:"remaining"`
	CreatedAt string `json:"createdAt"`
}

// WorkspaceCreateParams are the fields accepted by Workspaces.Create.
type WorkspaceCreateParams struct {
	// Name has 2 to 60 characters.
	Name string `json:"name"`
	// ExternalID is your own reference (up to 100 characters), unique among
	// the workspaces of your plan.
	ExternalID string `json:"externalId,omitempty"`
	// MonthlyLimit is the notes per billing period (1 to 999999); nil means no
	// limit.
	MonthlyLimit *int `json:"monthlyLimit,omitempty"`
}

// WorkspaceUpdateParams are the fields accepted by Workspaces.Update. Fields
// left unset are not changed.
type WorkspaceUpdateParams struct {
	Name       string `json:"name,omitempty"`
	ExternalID string `json:"externalId,omitempty"`
	// MonthlyLimit: nil leaves it unchanged, Some(n) sets it and Null[int]()
	// removes the limit.
	MonthlyLimit *Nullable[int] `json:"monthlyLimit,omitempty"`
}

// WorkspaceListParams are the filters accepted by Workspaces.List and
// Workspaces.Iterate. A nil *WorkspaceListParams is treated as the zero value.
type WorkspaceListParams struct {
	// ExternalID keeps only the workspace with this reference.
	ExternalID string
	// Limit is the page size (1–1000, default 50). Zero uses the default.
	Limit  int
	Cursor string
}

// WorkspaceUsageReport is the notes used in the billing period by your plan and
// by each workspace. With the key of a workspace that uses another one, it has
// only that workspace's numbers.
type WorkspaceUsageReport struct {
	PeriodStart string `json:"periodStart"`
	PeriodEnd   string `json:"periodEnd"`
	// Included is the notes of the plan in the period; nil with the key of a
	// workspace that uses another one.
	Included *int `json:"included"`
	// Used is the notes used in the period, all rows together.
	Used       int                 `json:"used"`
	Remaining  *int                `json:"remaining"`
	Workspaces []WorkspaceUsageRow `json:"workspaces"`
}

// WorkspaceUsageRow is the usage of one workspace.
type WorkspaceUsageRow struct {
	ID           string `json:"id"`
	Name         string `json:"name"`
	ExternalID   string `json:"externalId"`
	MonthlyLimit *int   `json:"monthlyLimit"`
	Used         int    `json:"used"`
	Remaining    *int   `json:"remaining"`
	// IsPrincipal is true for the workspace of the plan itself.
	IsPrincipal bool `json:"isPrincipal"`
}
