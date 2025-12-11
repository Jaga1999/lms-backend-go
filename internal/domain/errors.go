package domain

import "errors"

// Common validation errors
var (
	ErrInvalidPagination = errors.New("invalid pagination parameters")
	ErrInvalidFilter     = errors.New("invalid filter value")
	ErrInvalidSortField  = errors.New("invalid sort field")
	ErrInvalidLevel      = errors.New("invalid level: must be beginner, intermediate, or advanced")
	ErrSearchTooShort    = errors.New("search query must be at least 2 characters")
	ErrSearchTooLong     = errors.New("search query must be less than 100 characters")
)
