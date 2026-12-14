package repository

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"financial-engine/internal/ports"

	"github.com/jackc/pgx/v5/pgxpool"
)

type AnalyticsPostgresRepository struct {
	db *pgxpool.Pool
}

func NewAnalyticsPostgresRepository(
	db *pgxpool.Pool,
) *AnalyticsPostgresRepository {
	return &AnalyticsPostgresRepository{db: db}
}

func (r *AnalyticsPostgresRepository) GetOverview(
	ctx context.Context,
	userID string,
	currency string,
	start time.Time,
	end time.Time,
) (ports.AnalyticsData, error) {
	var result ports.AnalyticsData

	if r == nil || r.db == nil {
		return result, errors.New(
			"analytics PostgreSQL repository is not initialized",
		)
	}

	userID = strings.TrimSpace(userID)
	currency = strings.ToUpper(strings.TrimSpace(currency))

	if userID == "" {
		return result, errors.New("user ID is required")
	}

	switch currency {
	case "NGN", "USD", "EUR":
	default:
		return result, errors.New("unsupported currency")
	}

	if !start.Before(end) {
		return result, errors.New("invalid analytics date range")
	}

	// Aggregate financial activity for wallets owned by this user.
	const summaryQuery = `
		WITH scoped_transactions AS (
			SELECT
				t.id,
				t.type,
				t.status,
				t.amount_minor,
				t.created_at,

				(sw.user_id = $1) AS source_owned,
				(dw.user_id = $1) AS destination_owned

			FROM financial_transactions t

			LEFT JOIN wallets sw
				ON sw.id = t.source_wallet_id

			LEFT JOIN wallets dw
				ON dw.id = t.destination_wallet_id

			WHERE
				t.currency = $2
				AND t.created_at >= $3
				AND t.created_at < $4
				AND (
					sw.user_id = $1
					OR dw.user_id = $1
				)
		),
		classified AS (
			SELECT *,
				CASE
					WHEN status = 'succeeded'
						AND (
							(type = 'deposit' AND destination_owned)
							OR (type = 'refund' AND destination_owned)
							OR (
								type = 'transfer'
								AND destination_owned
								AND NOT source_owned
							)
						)
					THEN amount_minor
					ELSE 0
				END AS income,

				CASE
					WHEN status = 'succeeded'
						AND (
							(
								type IN (
									'withdrawal',
									'payment',
									'bill_payment'
								)
								AND source_owned
							)
							OR (
								type = 'transfer'
								AND source_owned
								AND NOT destination_owned
							)
						)
					THEN amount_minor
					ELSE 0
				END AS expenses

			FROM scoped_transactions
		)

		SELECT
			COALESCE(SUM(income), 0),
			COALESCE(SUM(expenses), 0),

			COUNT(*) FILTER (
				WHERE status = 'succeeded'
				AND (income > 0 OR expenses > 0)
			),

			COALESCE(SUM(amount_minor) FILTER (
				WHERE status = 'succeeded'
				AND type = 'deposit'
				AND destination_owned
			), 0),

			COALESCE(SUM(amount_minor) FILTER (
				WHERE status = 'succeeded'
				AND type = 'transfer'
				AND destination_owned
				AND NOT source_owned
			), 0),

			COALESCE(SUM(amount_minor) FILTER (
				WHERE status = 'succeeded'
				AND type = 'withdrawal'
				AND source_owned
			), 0),

			COALESCE(SUM(amount_minor) FILTER (
				WHERE status = 'succeeded'
				AND type = 'transfer'
				AND source_owned
				AND NOT destination_owned
			), 0),

			COALESCE(SUM(amount_minor) FILTER (
				WHERE status = 'succeeded'
				AND type = 'payment'
				AND source_owned
			), 0),

			COALESCE(SUM(amount_minor) FILTER (
				WHERE status = 'succeeded'
				AND type = 'refund'
				AND destination_owned
			), 0),

			COUNT(*) FILTER (WHERE status = 'succeeded'),
			COUNT(*) FILTER (WHERE status = 'pending'),
			COUNT(*) FILTER (WHERE status = 'processing'),
			COUNT(*) FILTER (WHERE status = 'failed')

		FROM classified
	`

	err := r.db.QueryRow(
		ctx,
		summaryQuery,
		userID,
		currency,
		start,
		end,
	).Scan(
		&result.TotalIncome,
		&result.TotalExpenses,
		&result.TransactionCount,
		&result.Deposits,
		&result.IncomingTransfers,
		&result.Withdrawals,
		&result.OutgoingTransfers,
		&result.Payments,
		&result.Refunds,
		&result.SuccessfulTransactions,
		&result.PendingTransactions,
		new(int64), // Processing count; add to AnalyticsData below.
		&result.FailedTransactions,
	)

	if err != nil {
		return result, fmt.Errorf(
			"aggregate financial analytics: %w",
			err,
		)
	}

	result.NetMovement = result.TotalIncome - result.TotalExpenses

	// Retrieve daily income and expense activity.
	const activityQuery = `
		SELECT
			(t.created_at AT TIME ZONE 'Africa/Lagos')::date AS activity_date,

			COALESCE(SUM(
				CASE
					WHEN t.status = 'succeeded'
					AND (
						(t.type IN ('deposit', 'refund') AND dw.user_id = $1)
						OR (
							t.type = 'transfer'
							AND dw.user_id = $1
							AND sw.user_id IS DISTINCT FROM $1
						)
					)
					THEN t.amount_minor
					ELSE 0
				END
			), 0) AS income,

			COALESCE(SUM(
				CASE
					WHEN t.status = 'succeeded'
					AND (
						(t.type IN ('withdrawal', 'payment', 'bill_payment')
							AND sw.user_id = $1)
						OR (
							t.type = 'transfer'
							AND sw.user_id = $1
							AND dw.user_id IS DISTINCT FROM $1
						)
					)
					THEN t.amount_minor
					ELSE 0
				END
			), 0) AS expenses

		FROM financial_transactions t

		LEFT JOIN wallets sw
			ON sw.id = t.source_wallet_id

		LEFT JOIN wallets dw
			ON dw.id = t.destination_wallet_id

		WHERE
			t.currency = $2
			AND t.created_at >= $3
			AND t.created_at < $4
			AND (
				sw.user_id = $1
				OR dw.user_id = $1
			)

		GROUP BY activity_date
		ORDER BY activity_date
	`

	rows, err := r.db.Query(
		ctx,
		activityQuery,
		userID,
		currency,
		start,
		end,
	)
	if err != nil {
		return result, fmt.Errorf(
			"retrieve daily financial activity: %w",
			err,
		)
	}
	defer rows.Close()

	for rows.Next() {
		var item ports.DailyActivity

		if err := rows.Scan(
			&item.Date,
			&item.Income,
			&item.Expenses,
		); err != nil {
			return result, fmt.Errorf(
				"scan daily financial activity: %w",
				err,
			)
		}

		result.Activity = append(result.Activity, item)
	}

	if err := rows.Err(); err != nil {
		return result, fmt.Errorf(
			"iterate daily financial activity: %w",
			err,
		)
	}

	return result, nil
}
