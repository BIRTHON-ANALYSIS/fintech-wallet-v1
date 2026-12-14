package ports

import (
	"context"
	"time"
)

// AnalyticsRepository defines read-only financial reporting operations.
type AnalyticsRepository interface {
	GetOverview(
		ctx context.Context,
		userID string,
		currency string,
		start time.Time,
		end time.Time,
	) (AnalyticsData, error)
}

// AnalyticsData contains aggregated financial activity.
type AnalyticsData struct {
	TotalIncome      int64
	TotalExpenses    int64
	NetMovement      int64
	TransactionCount int64

	Deposits          int64
	IncomingTransfers int64
	Withdrawals       int64
	OutgoingTransfers int64
	Payments          int64
	Refunds           int64

	SuccessfulTransactions int64
	PendingTransactions    int64
	ProcessingTransactions int64
	FailedTransactions     int64

	Activity []DailyActivity
}

// DailyActivity represents one day's financial activity.
type DailyActivity struct {
	Date     time.Time
	Income   int64
	Expenses int64
}
