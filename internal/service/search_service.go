package service

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	"frappuccino/internal/dal"
	"frappuccino/internal/models"
	"frappuccino/pkg/logger"
)

// SearchService interface defines search business logic
type SearchService interface {
	SearchFullText(ctx context.Context, query, filter string, minPrice, maxPrice *float64) (*models.SearchResult, error)
}

type searchService struct {
	reportRepo dal.ReportRepository
}

// NewSearchService creates a new search service
func NewSearchService(reportRepo dal.ReportRepository) SearchService {
	return &searchService{
		reportRepo: reportRepo,
	}
}

// SearchFullText performs full-text search across the system
func (s *searchService) SearchFullText(ctx context.Context, query, filter string, minPrice, maxPrice *float64) (*models.SearchResult, error) {
	// Validate input parameters
	if err := s.validateSearchParams(query, filter, minPrice, maxPrice); err != nil {
		return nil, fmt.Errorf("search validation failed: %w", err)
	}

	// Normalize filter parameter
	normalizedFilter := s.normalizeFilter(filter)

	// Perform the search through repository
	result, err := s.reportRepo.SearchFullText(ctx, query, normalizedFilter, minPrice, maxPrice)
	if err != nil {
		logger.Error("Failed to perform full-text search",
			"error", err,
			"query", query,
			"filter", filter,
			"minPrice", minPrice,
			"maxPrice", maxPrice)
		return nil, fmt.Errorf("search failed: %w", err)
	}

	// Log search results
	logger.Info("Full-text search completed",
		"query", query,
		"filter", normalizedFilter,
		"menu_items_found", len(result.MenuItems),
		"orders_found", len(result.Orders),
		"total_matches", result.TotalMatches)

	return result, nil
}

// validateSearchParams validates search input parameters
func (s *searchService) validateSearchParams(query, filter string, minPrice, maxPrice *float64) error {
	// Validate query
	if strings.TrimSpace(query) == "" {
		return fmt.Errorf("search query cannot be empty")
	}

	if len(query) > 100 {
		return fmt.Errorf("search query too long (max 100 characters)")
	}

	// Validate filter
	if filter != "" {
		validFilters := map[string]bool{
			"all":    true,
			"menu":   true,
			"orders": true,
		}

		filters := strings.Split(filter, ",")
		for _, f := range filters {
			f = strings.TrimSpace(f)
			if !validFilters[f] {
				return fmt.Errorf("invalid filter '%s'. Valid filters: all, menu, orders", f)
			}
		}
	}

	// Validate price range
	if minPrice != nil && *minPrice < 0 {
		return fmt.Errorf("minimum price cannot be negative")
	}

	if maxPrice != nil && *maxPrice < 0 {
		return fmt.Errorf("maximum price cannot be negative")
	}

	if minPrice != nil && maxPrice != nil && *minPrice > *maxPrice {
		return fmt.Errorf("minimum price cannot be greater than maximum price")
	}

	return nil
}

// normalizeFilter normalizes the filter parameter
func (s *searchService) normalizeFilter(filter string) string {
	if filter == "" {
		return "all"
	}

	// Remove duplicates and normalize
	filters := strings.Split(filter, ",")
	seen := make(map[string]bool)
	var normalized []string

	for _, f := range filters {
		f = strings.TrimSpace(strings.ToLower(f))
		if f != "" && !seen[f] {
			seen[f] = true
			normalized = append(normalized, f)
		}
	}

	// If "all" is present, return just "all"
	for _, f := range normalized {
		if f == "all" {
			return "all"
		}
	}

	return strings.Join(normalized, ",")
}

// Helper functions for price parsing (if needed elsewhere)
func ParsePriceFromString(priceStr string) (*float64, error) {
	if priceStr == "" {
		return nil, nil
	}

	price, err := strconv.ParseFloat(priceStr, 64)
	if err != nil {
		return nil, fmt.Errorf("invalid price format: %s", priceStr)
	}

	if price < 0 {
		return nil, fmt.Errorf("price cannot be negative: %f", price)
	}

	return &price, nil
}
