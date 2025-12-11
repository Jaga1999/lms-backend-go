package domain

// PaginationRequest represents common pagination parameters
type PaginationRequest struct {
	Page  int `form:"page" json:"page"`
	Limit int `form:"limit" json:"limit"`
}

// PaginationMetadata contains pagination information in responses
type PaginationMetadata struct {
	Total      int64 `json:"total"`
	Page       int   `json:"page"`
	Limit      int   `json:"limit"`
	TotalPages int   `json:"total_pages"`
	HasNext    bool  `json:"has_next"`
	HasPrev    bool  `json:"has_prev"`
}

// PaginatedResponse is a generic wrapper for paginated responses
type PaginatedResponse struct {
	Success    bool                `json:"success"`
	Data       interface{}         `json:"data"`
	Pagination *PaginationMetadata `json:"pagination,omitempty"`
	Error      *ErrorDetail        `json:"error,omitempty"`
}

// SortRequest represents sorting parameters
type SortRequest struct {
	SortBy    string `form:"sort_by" json:"sort_by"`
	SortOrder string `form:"sort_order" json:"sort_order"` // asc or desc
}

// GetOffset calculates the offset for database queries
func (p *PaginationRequest) GetOffset() int {
	if p.Page < 1 {
		p.Page = 1
	}
	return (p.Page - 1) * p.Limit
}

// Validate validates and sets defaults for pagination
func (p *PaginationRequest) Validate() {
	if p.Page < 1 {
		p.Page = 1
	}
	if p.Limit < 1 {
		p.Limit = 20
	}
	if p.Limit > 100 {
		p.Limit = 100
	}
}

// Validate validates sort parameters
func (s *SortRequest) Validate(allowedFields []string) bool {
	if s.SortBy == "" {
		return true
	}

	// Check if sort field is allowed
	allowed := false
	for _, field := range allowedFields {
		if s.SortBy == field {
			allowed = true
			break
		}
	}
	if !allowed {
		return false
	}

	// Validate sort order
	if s.SortOrder != "" && s.SortOrder != "asc" && s.SortOrder != "desc" {
		return false
	}
	if s.SortOrder == "" {
		s.SortOrder = "desc"
	}

	return true
}

// NewPaginationMetadata creates pagination metadata
func NewPaginationMetadata(total int64, page, limit int) *PaginationMetadata {
	totalPages := int(total) / limit
	if int(total)%limit > 0 {
		totalPages++
	}

	return &PaginationMetadata{
		Total:      total,
		Page:       page,
		Limit:      limit,
		TotalPages: totalPages,
		HasNext:    page < totalPages,
		HasPrev:    page > 1,
	}
}
