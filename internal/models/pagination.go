package models

// PaginatedResponse wraps paginated list results.
type PaginatedResponse struct {
	Data     interface{} `json:"data"`
	Total    int         `json:"total"`
	Offset   int         `json:"offset"`
	PageSize int         `json:"page_size"`
}

// ApplicationQueryParams holds filters/search/pagination for applications.
type ApplicationQueryParams struct {
	Offset        int
	PageSize      int
	Search        string
	RoleID        string
	Status        string
	ReplyReceived string // "true", "false", or ""
	UpdatedFrom   string
	UpdatedTo     string
}

// RoleQueryParams holds filters/search/pagination for roles.
type RoleQueryParams struct {
	Offset      int
	PageSize    int
	Search      string
	CompanyID   string
	Source      string
	CreatedFrom string
	CreatedTo   string
}

// CompanyQueryParams holds search/pagination for companies.
type CompanyQueryParams struct {
	Offset   int
	PageSize int
	Search  string
}

// CommunicationQueryParams holds pagination for communications.
type CommunicationQueryParams struct {
	Offset        int
	PageSize      int
	ApplicationID string
}
