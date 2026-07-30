package models

// PaginatedResponse wraps paginated list results.
type PaginatedResponse struct {
	Data    interface{} `json:"data"`
	Total   int         `json:"total"`
	Page    int         `json:"page"`
	PerPage int         `json:"per_page"`
}

// ApplicationQueryParams holds filters/search/pagination for applications.
type ApplicationQueryParams struct {
	Page          int
	PerPage       int
	Search        string
	RoleID        string
	Status        string
	ReplyReceived string // "true", "false", or ""
	UpdatedFrom   string
	UpdatedTo     string
}

// RoleQueryParams holds filters/search/pagination for roles.
type RoleQueryParams struct {
	Page        int
	PerPage     int
	Search      string
	CompanyID   string
	Source      string
	CreatedFrom string
	CreatedTo   string
}

// CompanyQueryParams holds search/pagination for companies.
type CompanyQueryParams struct {
	Page    int
	PerPage int
	Search  string
}

// CommunicationQueryParams holds pagination for communications.
type CommunicationQueryParams struct {
	Page          int
	PerPage       int
	ApplicationID string
}
