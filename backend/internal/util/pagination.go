package util

import (
	"math"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
)

// PaginationParams holds validated pagination and sorting parameters.
type PaginationParams struct {
	Page     int
	PageSize int
	SortBy   string
	SortDir  string
}

// Offset returns the SQL/Ent offset for the current page.
func (p PaginationParams) Offset() int {
	return (p.Page - 1) * p.PageSize
}

// PaginatedResponse wraps paginated list data with metadata.
type PaginatedResponse[T any] struct {
	Items      []T `json:"items"`
	Total      int `json:"total"`
	Page       int `json:"page"`
	PageSize   int `json:"page_size"`
	TotalPages int `json:"total_pages"`
}

// NewPaginatedResponse constructs a PaginatedResponse.
func NewPaginatedResponse[T any](items []T, total, page, pageSize int) PaginatedResponse[T] {
	if items == nil {
		items = []T{}
	}
	totalPages := 0
	if pageSize > 0 && total > 0 {
		totalPages = int(math.Ceil(float64(total) / float64(pageSize)))
	}
	return PaginatedResponse[T]{
		Items:      items,
		Total:      total,
		Page:       page,
		PageSize:   pageSize,
		TotalPages: totalPages,
	}
}

// ParsePagination parses and validates page, page_size, sort_by, and sort_dir query parameters.
// allowedSorts maps client sort keys to internal field names.
func ParsePagination(c *gin.Context, allowedSorts map[string]string, defaultSort string) PaginationParams {
	page := 1
	if raw := strings.TrimSpace(c.Query("page")); raw != "" {
		if parsed, err := strconv.Atoi(raw); err == nil && parsed > 0 {
			page = parsed
		}
	}

	pageSize := 10
	if raw := strings.TrimSpace(c.Query("page_size")); raw != "" {
		if parsed, err := strconv.Atoi(raw); err == nil && parsed > 0 {
			if parsed > 100 {
				parsed = 100
			}
			pageSize = parsed
		}
	}

	sortBy := defaultSort
	if rawSort := strings.ToLower(strings.TrimSpace(c.Query("sort_by"))); rawSort != "" {
		if mapped, ok := allowedSorts[rawSort]; ok {
			sortBy = mapped
		}
	}

	sortDir := "desc"
	if strings.EqualFold(strings.TrimSpace(c.Query("sort_dir")), "asc") {
		sortDir = "asc"
	}

	return PaginationParams{
		Page:     page,
		PageSize: pageSize,
		SortBy:   sortBy,
		SortDir:  sortDir,
	}
}
