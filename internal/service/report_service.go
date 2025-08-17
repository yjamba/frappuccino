package service

import (
	"context"
	"fmt"
	"strings"

	"frappuccino/internal/dal"
	"frappuccino/internal/models"
	"frappuccino/pkg/logger"
)

// ReportService interface defines report business logic
type ReportService interface {
	GetTotalSales(ctx context.Context) (*models.TotalSalesResponse, error)
	GetPopularItems(ctx context.Context) (*models.PopularItemsResponse, error)
	GetOrderedItemsByPeriod(ctx context.Context, period, month, year string) (*models.OrderedItemsByPeriodResponse, error)
	GetNumberOfOrderedItems(ctx context.Context, startDate, endDate *string) (models.NumberOfOrderedItemsResponse, error)
}

type reportService struct {
	reportRepo dal.ReportRepository
}

// NewReportService creates a new report service
func NewReportService(reportRepo dal.ReportRepository) ReportService {
	return &reportService{
		reportRepo: reportRepo,
	}
}

// GetTotalSales returns the total sales amount
func (s *reportService) GetTotalSales(ctx context.Context) (*models.TotalSalesResponse, error) {
	totalSales, err := s.reportRepo.GetTotalSales(ctx)
	if err != nil {
		logger.Error("Failed to get total sales", "error", err)
		return nil, fmt.Errorf("failed to get total sales: %w", err)
	}

	response := &models.TotalSalesResponse{
		TotalSales: totalSales,
	}

	logger.Info("Retrieved total sales", "amount", totalSales)
	return response, nil
}

// GetPopularItems returns popular menu items
func (s *reportService) GetPopularItems(ctx context.Context) (*models.PopularItemsResponse, error) {
	items, err := s.reportRepo.GetPopularItems(ctx)
	if err != nil {
		logger.Error("Failed to get popular items", "error", err)
		return nil, fmt.Errorf("failed to get popular items: %w", err)
	}

	response := models.PopularItemsResponse(items)
	logger.Info("Retrieved popular items", "count", len(items))
	return &response, nil
}

// GetOrderedItemsByPeriod returns order statistics for a specific period
func (s *reportService) GetOrderedItemsByPeriod(ctx context.Context, period, month, year string) (*models.OrderedItemsByPeriodResponse, error) {
	// Validate period parameter
	if err := s.validatePeriodParams(period, month, year); err != nil {
		return nil, fmt.Errorf("validation failed: %w", err)
	}

	response, err := s.reportRepo.GetOrderedItemsByPeriod(ctx, period, month, year)
	if err != nil {
		logger.Error("Failed to get ordered items by period", "error", err, "period", period, "month", month, "year", year)
		return nil, fmt.Errorf("failed to get ordered items by period: %w", err)
	}

	logger.Info("Retrieved ordered items by period", "period", period, "month", month, "year", year, "count", len(response.OrderedItems))
	return response, nil
}

// GetNumberOfOrderedItems returns the count of ordered items within a date range
func (s *reportService) GetNumberOfOrderedItems(ctx context.Context, startDate, endDate *string) (models.NumberOfOrderedItemsResponse, error) {
	// Validate date parameters if provided
	if err := s.validateDateParams(startDate, endDate); err != nil {
		return nil, fmt.Errorf("validation failed: %w", err)
	}

	result, err := s.reportRepo.GetNumberOfOrderedItems(ctx, startDate, endDate)
	if err != nil {
		logger.Error("Failed to get number of ordered items", "error", err, "startDate", startDate, "endDate", endDate)
		return nil, fmt.Errorf("failed to get number of ordered items: %w", err)
	}

	response := models.NumberOfOrderedItemsResponse(result)

	var logFields []interface{}
	logFields = append(logFields, "count", len(result))
	if startDate != nil {
		logFields = append(logFields, "startDate", *startDate)
	}
	if endDate != nil {
		logFields = append(logFields, "endDate", *endDate)
	}

	logger.Info("Retrieved number of ordered items", logFields...)
	return response, nil
}

// validatePeriodParams validates period-related parameters
func (s *reportService) validatePeriodParams(period, month, year string) error {
	// Validate period
	validPeriods := []string{"day", "month"}
	if !contains(validPeriods, period) {
		return fmt.Errorf("invalid period '%s'. Must be one of: %s", period, strings.Join(validPeriods, ", "))
	}

	// If period is "day", month is required
	if period == "day" {
		if month == "" {
			return fmt.Errorf("month parameter is required when period is 'day'")
		}

		// Validate month name
		validMonths := []string{
			"january", "february", "march", "april", "may", "june",
			"july", "august", "september", "october", "november", "december",
		}
		if !contains(validMonths, strings.ToLower(month)) {
			return fmt.Errorf("invalid month '%s'. Must be a valid month name", month)
		}
	}

	// Validate year if provided (basic validation)
	if year != "" && len(year) != 4 {
		return fmt.Errorf("invalid year format '%s'. Must be YYYY format", year)
	}

	return nil
}

// validateDateParams validates date parameters
func (s *reportService) validateDateParams(startDate, endDate *string) error {
	// Basic date format validation
	if startDate != nil && *startDate != "" {
		if err := s.validateDateFormat(*startDate); err != nil {
			return fmt.Errorf("invalid startDate: %w", err)
		}
	}

	if endDate != nil && *endDate != "" {
		if err := s.validateDateFormat(*endDate); err != nil {
			return fmt.Errorf("invalid endDate: %w", err)
		}
	}

	return nil
}

// validateDateFormat validates basic date format
func (s *reportService) validateDateFormat(date string) error {
	// Accept various date formats
	if len(date) < 8 || len(date) > 10 {
		return fmt.Errorf("invalid date format '%s'. Expected formats: YYYY-MM-DD, DD.MM.YYYY", date)
	}

	// Basic format checks
	if strings.Contains(date, "-") {
		// YYYY-MM-DD format
		parts := strings.Split(date, "-")
		if len(parts) != 3 {
			return fmt.Errorf("invalid date format '%s'. Expected YYYY-MM-DD", date)
		}
	} else if strings.Contains(date, ".") {
		// DD.MM.YYYY format
		parts := strings.Split(date, ".")
		if len(parts) != 3 {
			return fmt.Errorf("invalid date format '%s'. Expected DD.MM.YYYY", date)
		}
	} else {
		return fmt.Errorf("invalid date format '%s'. Expected YYYY-MM-DD or DD.MM.YYYY", date)
	}

	return nil
}

// Helper function to check if slice contains string
func contains(slice []string, item string) bool {
	for _, s := range slice {
		if s == item {
			return true
		}
	}
	return false
}
