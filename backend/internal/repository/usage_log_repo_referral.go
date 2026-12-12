package repository

import (
	"context"
	"database/sql"
	"fmt"
	"strings"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/pkg/usagestats"
)

const referralAccountCostSum = `COALESCE(SUM(COALESCE(ul.account_stats_cost, ul.total_cost) * COALESCE(ul.account_rate_multiplier, 1)), 0)`

func normalizeReferralStatsFilter(filters usagestats.ReferralStatsFilter) usagestats.ReferralStatsFilter {
	filters.Keyword = strings.TrimSpace(filters.Keyword)
	if _, err := time.LoadLocation(filters.Timezone); err != nil {
		filters.Timezone = "Asia/Shanghai"
	}
	return filters
}

// buildReferralWhere always starts with a bounded created_at range. All user
// supplied values are passed as parameters; the returned SQL has no raw keyword.
func buildReferralWhere(filters usagestats.ReferralStatsFilter) ([]string, []any) {
	filters.Keyword = strings.TrimSpace(filters.Keyword)
	filters.Note = strings.TrimSpace(filters.Note)
	conditions := []string{"ul.created_at >= $1", "ul.created_at < $2"}
	args := []any{filters.StartTime, filters.EndTime}
	if filters.Keyword != "" {
		args = append(args, "%"+escapeReferralLike(filters.Keyword)+"%")
		pos := len(args)
		conditions = append(conditions, fmt.Sprintf(`(u.email ILIKE $%d ESCAPE '\' OR u.username ILIKE $%d ESCAPE '\' OR u.notes ILIKE $%d ESCAPE '\')`, pos, pos, pos))
	}
	switch {
	case filters.Unassigned:
		conditions = append(conditions, "NULLIF(BTRIM(u.notes), '') IS NULL")
	case filters.Note != "":
		args = append(args, strings.TrimSpace(filters.Note))
		conditions = append(conditions, fmt.Sprintf("BTRIM(u.notes) = $%d", len(args)))
	}
	return conditions, args
}

func escapeReferralLike(value string) string {
	return strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`).Replace(value)
}

func referralWhereClause(conditions []string) string {
	return " WHERE " + strings.Join(conditions, " AND ")
}

func (r *usageLogRepository) GetReferralStats(ctx context.Context, filters usagestats.ReferralStatsFilter) (*usagestats.ReferralStatsResponse, error) {
	filters = normalizeReferralStatsFilter(filters)
	conditions, args := buildReferralWhere(filters)
	where := referralWhereClause(conditions)

	query := `SELECT
		COALESCE(NULLIF(BTRIM(u.notes), ''), '') AS channel_note,
		COUNT(DISTINCT ul.user_id) AS user_count,
		COUNT(*) AS requests,
		COALESCE(SUM(ul.input_tokens), 0),
		COALESCE(SUM(ul.output_tokens), 0),
		COALESCE(SUM(COALESCE(ul.cache_creation_tokens, 0) + COALESCE(ul.cache_read_tokens, 0)), 0),
		COALESCE(SUM(COALESCE(ul.input_tokens, 0) + COALESCE(ul.output_tokens, 0) + COALESCE(ul.cache_creation_tokens, 0) + COALESCE(ul.cache_read_tokens, 0)), 0),
		COALESCE(SUM(ul.total_cost), 0),
		COALESCE(SUM(ul.actual_cost), 0) AS actual_cost_sum,
		` + referralAccountCostSum + `,
		MAX(ul.created_at)
	FROM usage_logs ul
	JOIN users u ON u.id = ul.user_id` + where + `
	GROUP BY channel_note
	ORDER BY actual_cost_sum DESC, channel_note ASC`

	rows, err := r.sql.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("query referral channel stats: %w", err)
	}
	defer func() { _ = rows.Close() }()

	response := &usagestats.ReferralStatsResponse{
		Channels: make([]usagestats.ReferralChannelStat, 0),
		Ranking:  make([]usagestats.ReferralChannelStat, 0),
		Trend:    make([]usagestats.ReferralDailyStat, 0),
	}
	for rows.Next() {
		var item usagestats.ReferralChannelStat
		var lastActive sql.NullTime
		if err := rows.Scan(
			&item.Note, &item.UserCount, &item.Requests,
			&item.InputTokens, &item.OutputTokens, &item.CacheTokens, &item.TotalTokens,
			&item.TotalCost, &item.ActualCost, &item.AccountCost, &lastActive,
		); err != nil {
			return nil, fmt.Errorf("scan referral channel stat: %w", err)
		}
		item.Unassigned = item.Note == ""
		if lastActive.Valid {
			t := lastActive.Time
			item.LastActiveAt = &t
		}
		response.Channels = append(response.Channels, item)
		response.Totals.ChannelCount++
		response.Totals.ActiveUsers += item.UserCount
		response.Totals.Requests += item.Requests
		response.Totals.InputTokens += item.InputTokens
		response.Totals.OutputTokens += item.OutputTokens
		response.Totals.CacheTokens += item.CacheTokens
		response.Totals.TotalTokens += item.TotalTokens
		response.Totals.TotalCost += item.TotalCost
		response.Totals.ActualCost += item.ActualCost
		response.Totals.AccountCost += item.AccountCost
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate referral channel stats: %w", err)
	}
	if err := rows.Close(); err != nil {
		return nil, fmt.Errorf("close referral channel stats: %w", err)
	}

	for i := 0; i < len(response.Channels) && i < 5; i++ {
		response.Ranking = append(response.Ranking, response.Channels[i])
	}

	trendArgs := append(append([]any{}, args...), filters.Timezone)
	timezonePos := len(trendArgs)
	trendQuery := `SELECT
		TO_CHAR(ul.created_at AT TIME ZONE $` + fmt.Sprint(timezonePos) + `, 'YYYY-MM-DD') AS day,
		COUNT(*),
		COALESCE(SUM(COALESCE(ul.input_tokens, 0) + COALESCE(ul.output_tokens, 0) + COALESCE(ul.cache_creation_tokens, 0) + COALESCE(ul.cache_read_tokens, 0)), 0),
		COALESCE(SUM(ul.total_cost), 0),
		COALESCE(SUM(ul.actual_cost), 0)
	FROM usage_logs ul
	JOIN users u ON u.id = ul.user_id` + where + `
	GROUP BY day
	ORDER BY day ASC`
	trendRows, err := r.sql.QueryContext(ctx, trendQuery, trendArgs...)
	if err != nil {
		return nil, fmt.Errorf("query referral daily trend: %w", err)
	}
	defer func() { _ = trendRows.Close() }()
	for trendRows.Next() {
		var item usagestats.ReferralDailyStat
		if err := trendRows.Scan(&item.Date, &item.Requests, &item.TotalTokens, &item.TotalCost, &item.ActualCost); err != nil {
			return nil, fmt.Errorf("scan referral daily trend: %w", err)
		}
		response.Trend = append(response.Trend, item)
	}
	if err := trendRows.Err(); err != nil {
		return nil, fmt.Errorf("iterate referral daily trend: %w", err)
	}
	return response, nil
}

func (r *usageLogRepository) GetReferralUsers(ctx context.Context, filters usagestats.ReferralStatsFilter) ([]usagestats.ReferralUserStat, error) {
	filters = normalizeReferralStatsFilter(filters)
	conditions, args := buildReferralWhere(filters)
	query := `SELECT
		u.id,
		COALESCE(u.email, ''),
		COALESCE(u.username, ''),
		COALESCE(u.notes, ''),
		COUNT(*),
		COALESCE(SUM(ul.input_tokens), 0),
		COALESCE(SUM(ul.output_tokens), 0),
		COALESCE(SUM(COALESCE(ul.cache_creation_tokens, 0) + COALESCE(ul.cache_read_tokens, 0)), 0),
		COALESCE(SUM(COALESCE(ul.input_tokens, 0) + COALESCE(ul.output_tokens, 0) + COALESCE(ul.cache_creation_tokens, 0) + COALESCE(ul.cache_read_tokens, 0)), 0),
		COALESCE(SUM(ul.total_cost), 0),
		COALESCE(SUM(ul.actual_cost), 0) AS actual_cost_sum,
		` + referralAccountCostSum + `,
		MAX(ul.created_at)
	FROM usage_logs ul
	JOIN users u ON u.id = ul.user_id` + referralWhereClause(conditions) + `
	GROUP BY u.id, u.email, u.username, u.notes
	ORDER BY actual_cost_sum DESC, u.id ASC`

	rows, err := r.sql.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("query referral users: %w", err)
	}
	defer func() { _ = rows.Close() }()
	users := make([]usagestats.ReferralUserStat, 0)
	for rows.Next() {
		var item usagestats.ReferralUserStat
		var lastActive sql.NullTime
		if err := rows.Scan(
			&item.UserID, &item.Email, &item.Username, &item.Notes, &item.Requests,
			&item.InputTokens, &item.OutputTokens, &item.CacheTokens, &item.TotalTokens,
			&item.TotalCost, &item.ActualCost, &item.AccountCost, &lastActive,
		); err != nil {
			return nil, fmt.Errorf("scan referral user: %w", err)
		}
		if lastActive.Valid {
			t := lastActive.Time
			item.LastActiveAt = &t
		}
		users = append(users, item)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate referral users: %w", err)
	}
	return users, nil
}
