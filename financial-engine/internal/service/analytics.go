package service

import (
	"context"
	"errors"
	"fmt"
	"time"

	"financial-engine/internal/ports"
)

const analyticsTimezone = "Africa/Lagos"

type AnalyticsService struct {
	repository ports.AnalyticsRepository
}

func NewAnalyticsService(repository ports.AnalyticsRepository) *AnalyticsService {
	return &AnalyticsService{
		repository: repository,
	}
}

// Response types

type AnalyticsRange struct {
	Start    string `json:"start"`
	End      string `json:"end"`
	Timezone string `json:"timezone"`
}

type AnalyticsSummary struct {
	TotalIncome      int64 `json:"total_income"`
	TotalExpenses    int64 `json:"total_expenses"`
	NetMovement      int64 `json:"net_movement"`
	TransactionCount int64 `json:"transaction_count"`
}

type AnalyticsBreakdown struct {
	Deposits          int64 `json:"deposits"`
	IncomingTransfers int64 `json:"incoming_transfers"`
	Withdrawals       int64 `json:"withdrawals"`
	OutgoingTransfers int64 `json:"outgoing_transfers"`
	Payments          int64 `json:"payments"`
	Refunds           int64 `json:"refunds"`
}

type AnalyticsActivity struct {
	Date     string `json:"date"`
	Income   int64  `json:"income"`
	Expenses int64  `json:"expenses"`
}

type AnalyticsTransactionStatus struct {
	Successful int64 `json:"successful"`
	Pending    int64 `json:"pending"`
	Processing int64 `json:"processing"`
	Failed     int64 `json:"failed"`
}

type AnalyticsOverview struct {
	Currency          string                     `json:"currency"`
	Period            string                     `json:"period"`
	Range             AnalyticsRange             `json:"range"`
	Summary           AnalyticsSummary           `json:"summary"`
	Breakdown         AnalyticsBreakdown         `json:"breakdown"`
	Activity          []AnalyticsActivity        `json:"activity"`
	TransactionStatus AnalyticsTransactionStatus `json:"transaction_status"`
}

// GetOverview retrieves analytics for one customer, currency and period.
func (s *AnalyticsService) GetOverview(
	ctx context.Context,
	userID string,
	currency string,
	period string,
) (AnalyticsOverview, error) {

	if s == nil || s.repository == nil {
		return AnalyticsOverview{}, errors.New("analytics repository is not configured")
	}

	if userID == "" {
		return AnalyticsOverview{}, errors.New("user ID is required")
	}

	currency = normalizeCurrency(currency)

	if currency != "NGN" && currency != "USD" && currency != "EUR" {
		return AnalyticsOverview{}, fmt.Errorf("unsupported currency: %s", currency)
	}

	location, err := time.LoadLocation(analyticsTimezone)
	if err != nil {
		return AnalyticsOverview{}, fmt.Errorf("load analytics timezone: %w", err)
	}

	now := time.Now().In(location)

	start, end, err := analyticsPeriodRange(period, now, location)
	if err != nil {
		return AnalyticsOverview{}, err
	}

	data, err := s.repository.GetOverview(
		ctx,
		userID,
		currency,
		start,
		end,
	)
	if err != nil {
		return AnalyticsOverview{}, fmt.Errorf("retrieve analytics: %w", err)
	}

	overview := AnalyticsOverview{
		Currency: currency,
		Period:   period,

		Range: AnalyticsRange{
			Start:    start.Format("2006-01-02"),
			End:      end.AddDate(0, 0, -1).Format("2006-01-02"),
			Timezone: analyticsTimezone,
		},

		Summary: AnalyticsSummary{
			TotalIncome:      data.TotalIncome,
			TotalExpenses:    data.TotalExpenses,
			NetMovement:      data.NetMovement,
			TransactionCount: data.TransactionCount,
		},

		Breakdown: AnalyticsBreakdown{
			Deposits:          data.Deposits,
			IncomingTransfers: data.IncomingTransfers,
			Withdrawals:       data.Withdrawals,
			OutgoingTransfers: data.OutgoingTransfers,
			Payments:          data.Payments,
			Refunds:           data.Refunds,
		},

		TransactionStatus: AnalyticsTransactionStatus{
			Successful: data.SuccessfulTransactions,
			Pending:    data.PendingTransactions,
			Processing: data.ProcessingTransactions,
			Failed:     data.FailedTransactions,
		},
	}

	overview.Activity = fillDailyActivity(data.Activity, start, end)

	return overview, nil
}

func normalizeCurrency(currency string) string {
	// Avoid adding dependencies just for currency normalization.
	// Currency codes are case-insensitive.
	if currency == "" {
		return ""
	}

	return upper(currency)
}

func upper(value string) string {
	result := []byte(value)

	for i, character := range result {
		if character >= 'a' && character <= 'z' {
			result[i] = character - ('a' - 'A')
		}
	}

	return string(result)
}

// analyticsPeriodRange returns [start, end), with end exclusive.
func analyticsPeriodRange(
	period string,
	now time.Time,
	location *time.Location,
) (time.Time, time.Time, error) {

	localNow := now.In(location)

	switch period {
	case "week":
		// Monday is the first day of the week.
		daysSinceMonday := (int(localNow.Weekday()) + 6) % 7

		start := time.Date(
			localNow.Year(),
			localNow.Month(),
			localNow.Day()-daysSinceMonday,
			0, 0, 0, 0,
			location,
		)

		return start, start.AddDate(0, 0, 7), nil

	case "month":
		start := time.Date(
			localNow.Year(),
			localNow.Month(),
			1,
			0, 0, 0, 0,
			location,
		)

		return start, start.AddDate(0, 1, 0), nil

	case "year":
		start := time.Date(
			localNow.Year(),
			time.January,
			1,
			0, 0, 0, 0,
			location,
		)

		return start, start.AddDate(1, 0, 0), nil

	default:
		return time.Time{}, time.Time{}, fmt.Errorf(
			"unsupported analytics period: %s",
			period,
		)
	}
}

// fillDailyActivity adds zero-value dates missing from the database result.
func fillDailyActivity(
	dailyData []ports.DailyActivity,
	start time.Time,
	end time.Time,
) []AnalyticsActivity {

	activityByDate := make(map[string]ports.DailyActivity)

	for _, item := range dailyData {
		date := item.Date.Format("2006-01-02")
		activityByDate[date] = item
	}

	result := make([]AnalyticsActivity, 0)

	for day := start; day.Before(end); day = day.AddDate(0, 0, 1) {
		date := day.Format("2006-01-02")

		item, exists := activityByDate[date]

		if !exists {
			result = append(result, AnalyticsActivity{
				Date:     date,
				Income:   0,
				Expenses: 0,
			})
			continue
		}

		result = append(result, AnalyticsActivity{
			Date:     date,
			Income:   item.Income,
			Expenses: item.Expenses,
		})
	}

	return result
}
