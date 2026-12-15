package repository

import (
	"context"
	"database/sql"
	"fmt"
	"sort"
	"strings"

	"github.com/lib/pq"

	"github.com/Wei-Shaw/sub2api/internal/pkg/usagestats"
)

const affiliateAccountCostSum = `COALESCE(SUM(COALESCE(ul.account_stats_cost, ul.total_cost) * COALESCE(ul.account_rate_multiplier, 1)), 0)`

func affiliateSearchSQL(keyword string, args *[]any, fields ...string) string {
	keyword = strings.TrimSpace(keyword)
	if keyword == "" {
		return ""
	}
	*args = append(*args, "%"+escapeReferralLike(keyword)+"%")
	pos := len(*args)
	parts := make([]string, 0, len(fields))
	for _, field := range fields {
		parts = append(parts, fmt.Sprintf("%s ILIKE $%d ESCAPE '\\'", field, pos))
	}
	return "(" + strings.Join(parts, " OR ") + ")"
}

func affiliateUsageWhere(filters usagestats.AffiliateStatsFilter, inviterID int64, args *[]any) string {
	conditions := []string{"ul.created_at >= $1", "ul.created_at < $2", "invitee_ua.inviter_id IS NOT NULL"}
	if search := affiliateSearchSQL(filters.Keyword, args,
		"inviter.email", "inviter.username", "inviter_ua.aff_code", "invitee.email", "invitee.username",
	); search != "" {
		conditions = append(conditions, search)
	}
	if inviterID > 0 {
		*args = append(*args, inviterID)
		conditions = append(conditions, fmt.Sprintf("invitee_ua.inviter_id = $%d", len(*args)))
	}
	return " WHERE " + strings.Join(conditions, " AND ")
}

func affiliateRebateWhere(filters usagestats.AffiliateStatsFilter, inviterID int64, args *[]any) string {
	conditions := []string{"al.action = 'accrue'", "al.created_at >= $1", "al.created_at < $2"}
	if search := affiliateSearchSQL(filters.Keyword, args,
		"inviter.email", "inviter.username", "inviter_ua.aff_code", "invitee.email", "invitee.username",
	); search != "" {
		conditions = append(conditions, search)
	}
	if inviterID > 0 {
		*args = append(*args, inviterID)
		conditions = append(conditions, fmt.Sprintf("al.user_id = $%d", len(*args)))
	}
	return " WHERE " + strings.Join(conditions, " AND ")
}

func affiliateRechargeWhere(filters usagestats.AffiliateStatsFilter, inviterID int64, args *[]any) string {
	conditions := []string{"o.status IN ('COMPLETED','PAID','RECHARGING')", "o.paid_at >= $1", "o.paid_at < $2", "invitee_ua.inviter_id IS NOT NULL"}
	if search := affiliateSearchSQL(filters.Keyword, args,
		"inviter.email", "inviter.username", "inviter_ua.aff_code", "invitee.email", "invitee.username",
	); search != "" {
		conditions = append(conditions, search)
	}
	if inviterID > 0 {
		*args = append(*args, inviterID)
		conditions = append(conditions, fmt.Sprintf("invitee_ua.inviter_id = $%d", len(*args)))
	}
	return " WHERE " + strings.Join(conditions, " AND ")
}

func affiliateUsageJoins() string {
	return ` FROM usage_logs ul
	JOIN user_affiliates invitee_ua ON invitee_ua.user_id = ul.user_id
	JOIN users invitee ON invitee.id = ul.user_id
	JOIN users inviter ON inviter.id = invitee_ua.inviter_id
	LEFT JOIN user_affiliates inviter_ua ON inviter_ua.user_id = inviter.id`
}

func affiliateRebateJoins() string {
	return ` FROM user_affiliate_ledger al
	JOIN users inviter ON inviter.id = al.user_id
	LEFT JOIN user_affiliates inviter_ua ON inviter_ua.user_id = inviter.id
	LEFT JOIN users invitee ON invitee.id = al.source_user_id`
}

func affiliateRechargeJoins() string {
	return ` FROM payment_orders o
	JOIN user_affiliates invitee_ua ON invitee_ua.user_id = o.user_id
	JOIN users invitee ON invitee.id = o.user_id
	JOIN users inviter ON inviter.id = invitee_ua.inviter_id
	LEFT JOIN user_affiliates inviter_ua ON inviter_ua.user_id = inviter.id`
}

func newAffiliateInviter(id int64) *usagestats.AffiliateInviterStat {
	return &usagestats.AffiliateInviterStat{InviterID: id}
}

func (r *usageLogRepository) loadInviterProfiles(ctx context.Context, items []usagestats.AffiliateInviterStat) error {
	if len(items) == 0 {
		return nil
	}
	ids := make([]int64, 0, len(items))
	byID := make(map[int64]*usagestats.AffiliateInviterStat, len(items))
	for i := range items {
		ids = append(ids, items[i].InviterID)
		byID[items[i].InviterID] = &items[i]
	}
	rows, err := r.sql.QueryContext(ctx, `SELECT u.id, COALESCE(u.email,''), COALESCE(u.username,''), COALESCE(ua.aff_code,''),
		(SELECT COUNT(*) FROM user_affiliates c WHERE c.inviter_id = u.id)
	FROM users u LEFT JOIN user_affiliates ua ON ua.user_id = u.id
	WHERE u.id = ANY($1)`, pq.Array(ids))
	if err != nil {
		return fmt.Errorf("query affiliate inviter profiles: %w", err)
	}
	defer func() { _ = rows.Close() }()
	for rows.Next() {
		var id int64
		var email, username, code string
		var totalInvited int64
		if err := rows.Scan(&id, &email, &username, &code, &totalInvited); err != nil {
			return fmt.Errorf("scan affiliate inviter profile: %w", err)
		}
		if item := byID[id]; item != nil {
			item.Email, item.Username, item.AffCode, item.TotalInvited = email, username, code, totalInvited
		}
	}
	return rows.Err()
}

func (r *usageLogRepository) GetAffiliateStats(ctx context.Context, filters usagestats.AffiliateStatsFilter) (*usagestats.AffiliateStatsResponse, error) {
	filters = normalizeReferralStatsFilter(filters)
	response := &usagestats.AffiliateStatsResponse{
		Inviters: make([]usagestats.AffiliateInviterStat, 0),
		Ranking:  make([]usagestats.AffiliateInviterStat, 0),
		Trend:    make([]usagestats.AffiliateDailyStat, 0),
	}
	byInviter := make(map[int64]*usagestats.AffiliateInviterStat)

	args := []any{filters.StartTime, filters.EndTime}
	where := affiliateUsageWhere(filters, 0, &args)
	query := `SELECT invitee_ua.inviter_id, COUNT(DISTINCT ul.user_id), COUNT(*),
		COALESCE(SUM(ul.input_tokens),0), COALESCE(SUM(ul.output_tokens),0),
		COALESCE(SUM(COALESCE(ul.cache_creation_tokens,0)+COALESCE(ul.cache_read_tokens,0)),0),
		COALESCE(SUM(COALESCE(ul.input_tokens,0)+COALESCE(ul.output_tokens,0)+COALESCE(ul.cache_creation_tokens,0)+COALESCE(ul.cache_read_tokens,0)),0),
		COALESCE(SUM(ul.total_cost),0), COALESCE(SUM(ul.actual_cost),0), ` + affiliateAccountCostSum + `, MAX(ul.created_at)` +
		affiliateUsageJoins() + where + ` GROUP BY invitee_ua.inviter_id`
	rows, err := r.sql.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("query affiliate usage summary: %w", err)
	}
	for rows.Next() {
		var item usagestats.AffiliateInviterStat
		var lastActive sql.NullTime
		if err := rows.Scan(&item.InviterID, &item.ActiveUsers, &item.Requests, &item.InputTokens, &item.OutputTokens,
			&item.CacheTokens, &item.TotalTokens, &item.TotalCost, &item.ActualCost, &item.AccountCost, &lastActive); err != nil {
			_ = rows.Close()
			return nil, fmt.Errorf("scan affiliate usage summary: %w", err)
		}
		if lastActive.Valid {
			t := lastActive.Time
			item.LastActiveAt = &t
		}
		copyItem := item
		byInviter[item.InviterID] = &copyItem
	}
	if err := rows.Err(); err != nil {
		_ = rows.Close()
		return nil, err
	}
	_ = rows.Close()

	rebateArgs := []any{filters.StartTime, filters.EndTime}
	rebateWhere := affiliateRebateWhere(filters, 0, &rebateArgs)
	rebateRows, err := r.sql.QueryContext(ctx, `SELECT al.user_id, COALESCE(SUM(al.amount),0)`+affiliateRebateJoins()+rebateWhere+` GROUP BY al.user_id`, rebateArgs...)
	if err != nil {
		return nil, fmt.Errorf("query affiliate rebate summary: %w", err)
	}
	for rebateRows.Next() {
		var id int64
		var amount float64
		if err := rebateRows.Scan(&id, &amount); err != nil {
			_ = rebateRows.Close()
			return nil, fmt.Errorf("scan affiliate rebate summary: %w", err)
		}
		item := byInviter[id]
		if item == nil {
			item = newAffiliateInviter(id)
			byInviter[id] = item
		}
		item.PeriodRebate = amount
	}
	if err := rebateRows.Err(); err != nil {
		_ = rebateRows.Close()
		return nil, err
	}
	_ = rebateRows.Close()

	rechargeArgs := []any{filters.StartTime, filters.EndTime}
	rechargeWhere := affiliateRechargeWhere(filters, 0, &rechargeArgs)
	rechargeRows, err := r.sql.QueryContext(ctx, `SELECT invitee_ua.inviter_id, COALESCE(SUM(o.amount),0)`+affiliateRechargeJoins()+rechargeWhere+` GROUP BY invitee_ua.inviter_id`, rechargeArgs...)
	if err != nil {
		return nil, fmt.Errorf("query affiliate recharge summary: %w", err)
	}
	for rechargeRows.Next() {
		var id int64
		var amount float64
		if err := rechargeRows.Scan(&id, &amount); err != nil {
			_ = rechargeRows.Close()
			return nil, fmt.Errorf("scan affiliate recharge summary: %w", err)
		}
		item := byInviter[id]
		if item == nil {
			item = newAffiliateInviter(id)
			byInviter[id] = item
		}
		item.PeriodRecharge = amount
	}
	if err := rechargeRows.Err(); err != nil {
		_ = rechargeRows.Close()
		return nil, err
	}
	_ = rechargeRows.Close()

	for _, item := range byInviter {
		response.Inviters = append(response.Inviters, *item)
	}
	if err := r.loadInviterProfiles(ctx, response.Inviters); err != nil {
		return nil, err
	}
	sort.Slice(response.Inviters, func(i, j int) bool {
		if response.Inviters[i].ActualCost != response.Inviters[j].ActualCost {
			return response.Inviters[i].ActualCost > response.Inviters[j].ActualCost
		}
		if response.Inviters[i].PeriodRebate != response.Inviters[j].PeriodRebate {
			return response.Inviters[i].PeriodRebate > response.Inviters[j].PeriodRebate
		}
		return response.Inviters[i].InviterID < response.Inviters[j].InviterID
	})
	for i := range response.Inviters {
		item := response.Inviters[i]
		response.Totals.InviterCount++
		response.Totals.InvitedUsers += item.TotalInvited
		response.Totals.ActiveUsers += item.ActiveUsers
		response.Totals.Requests += item.Requests
		response.Totals.InputTokens += item.InputTokens
		response.Totals.OutputTokens += item.OutputTokens
		response.Totals.CacheTokens += item.CacheTokens
		response.Totals.TotalTokens += item.TotalTokens
		response.Totals.TotalCost += item.TotalCost
		response.Totals.ActualCost += item.ActualCost
		response.Totals.AccountCost += item.AccountCost
		response.Totals.PeriodRecharge += item.PeriodRecharge
		response.Totals.PeriodRebate += item.PeriodRebate
		if i < 5 {
			response.Ranking = append(response.Ranking, item)
		}
	}
	if err := r.loadAffiliateTrend(ctx, filters, response); err != nil {
		return nil, err
	}
	return response, nil
}

func (r *usageLogRepository) loadAffiliateTrend(ctx context.Context, filters usagestats.AffiliateStatsFilter, response *usagestats.AffiliateStatsResponse) error {
	byDate := make(map[string]*usagestats.AffiliateDailyStat)
	args := []any{filters.StartTime, filters.EndTime}
	where := affiliateUsageWhere(filters, 0, &args)
	args = append(args, filters.Timezone)
	query := `SELECT TO_CHAR(ul.created_at AT TIME ZONE $` + fmt.Sprint(len(args)) + `,'YYYY-MM-DD'), COUNT(*),
		COALESCE(SUM(COALESCE(ul.input_tokens,0)+COALESCE(ul.output_tokens,0)+COALESCE(ul.cache_creation_tokens,0)+COALESCE(ul.cache_read_tokens,0)),0),
		COALESCE(SUM(ul.total_cost),0), COALESCE(SUM(ul.actual_cost),0)` + affiliateUsageJoins() + where + ` GROUP BY 1`
	rows, err := r.sql.QueryContext(ctx, query, args...)
	if err != nil {
		return fmt.Errorf("query affiliate usage trend: %w", err)
	}
	for rows.Next() {
		var item usagestats.AffiliateDailyStat
		if err := rows.Scan(&item.Date, &item.Requests, &item.TotalTokens, &item.TotalCost, &item.ActualCost); err != nil {
			_ = rows.Close()
			return err
		}
		copyItem := item
		byDate[item.Date] = &copyItem
	}
	_ = rows.Close()

	rebateArgs := []any{filters.StartTime, filters.EndTime}
	rebateWhere := affiliateRebateWhere(filters, 0, &rebateArgs)
	rebateArgs = append(rebateArgs, filters.Timezone)
	rebateQuery := `SELECT TO_CHAR(al.created_at AT TIME ZONE $` + fmt.Sprint(len(rebateArgs)) + `,'YYYY-MM-DD'), COALESCE(SUM(al.amount),0)` +
		affiliateRebateJoins() + rebateWhere + ` GROUP BY 1`
	rebateRows, err := r.sql.QueryContext(ctx, rebateQuery, rebateArgs...)
	if err != nil {
		return fmt.Errorf("query affiliate rebate trend: %w", err)
	}
	for rebateRows.Next() {
		var date string
		var amount float64
		if err := rebateRows.Scan(&date, &amount); err != nil {
			_ = rebateRows.Close()
			return err
		}
		item := byDate[date]
		if item == nil {
			item = &usagestats.AffiliateDailyStat{Date: date}
			byDate[date] = item
		}
		item.Rebate = amount
	}
	_ = rebateRows.Close()
	for _, item := range byDate {
		response.Trend = append(response.Trend, *item)
	}
	sort.Slice(response.Trend, func(i, j int) bool { return response.Trend[i].Date < response.Trend[j].Date })
	return nil
}

func (r *usageLogRepository) GetAffiliateInvitees(ctx context.Context, filters usagestats.AffiliateStatsFilter, inviterID int64) ([]usagestats.AffiliateInviteeStat, error) {
	filters = normalizeReferralStatsFilter(filters)
	byInvitee := make(map[int64]*usagestats.AffiliateInviteeStat)

	if inviterID > 0 {
		profileArgs := []any{}
		search := ""
		if filters.Keyword != "" {
			profileArgs = append(profileArgs, "%"+escapeReferralLike(filters.Keyword)+"%")
			search = fmt.Sprintf(` AND (inviter.email ILIKE $1 ESCAPE '\' OR inviter.username ILIKE $1 ESCAPE '\' OR inviter_ua.aff_code ILIKE $1 ESCAPE '\' OR invitee.email ILIKE $1 ESCAPE '\' OR invitee.username ILIKE $1 ESCAPE '\')`)
		}
		profileArgs = append(profileArgs, inviterID)
		query := `SELECT invitee.id, COALESCE(invitee.email,''), COALESCE(invitee.username,''), invitee_ua.created_at
		FROM user_affiliates invitee_ua
		JOIN users invitee ON invitee.id = invitee_ua.user_id
		JOIN users inviter ON inviter.id = invitee_ua.inviter_id
		LEFT JOIN user_affiliates inviter_ua ON inviter_ua.user_id = inviter.id
		WHERE invitee_ua.inviter_id = $` + fmt.Sprint(len(profileArgs)) + search
		rows, err := r.sql.QueryContext(ctx, query, profileArgs...)
		if err != nil {
			return nil, fmt.Errorf("query affiliate invitee profiles: %w", err)
		}
		for rows.Next() {
			var item usagestats.AffiliateInviteeStat
			var invitedAt sql.NullTime
			if err := rows.Scan(&item.InviteeID, &item.Email, &item.Username, &invitedAt); err != nil {
				_ = rows.Close()
				return nil, err
			}
			if invitedAt.Valid {
				t := invitedAt.Time
				item.InvitedAt = &t
			}
			copyItem := item
			byInvitee[item.InviteeID] = &copyItem
		}
		_ = rows.Close()
	}

	args := []any{filters.StartTime, filters.EndTime}
	where := affiliateUsageWhere(filters, inviterID, &args)
	usageQuery := `SELECT ul.user_id, COALESCE(invitee.email,''), COALESCE(invitee.username,''), COUNT(*),
		COALESCE(SUM(ul.input_tokens),0), COALESCE(SUM(ul.output_tokens),0),
		COALESCE(SUM(COALESCE(ul.cache_creation_tokens,0)+COALESCE(ul.cache_read_tokens,0)),0),
		COALESCE(SUM(COALESCE(ul.input_tokens,0)+COALESCE(ul.output_tokens,0)+COALESCE(ul.cache_creation_tokens,0)+COALESCE(ul.cache_read_tokens,0)),0),
		COALESCE(SUM(ul.total_cost),0), COALESCE(SUM(ul.actual_cost),0), ` + affiliateAccountCostSum + `, MAX(ul.created_at)` +
		affiliateUsageJoins() + where + ` GROUP BY ul.user_id, invitee.email, invitee.username`
	rows, err := r.sql.QueryContext(ctx, usageQuery, args...)
	if err != nil {
		return nil, fmt.Errorf("query affiliate invitee usage: %w", err)
	}
	for rows.Next() {
		var item usagestats.AffiliateInviteeStat
		var lastActive sql.NullTime
		if err := rows.Scan(&item.InviteeID, &item.Email, &item.Username, &item.Requests, &item.InputTokens, &item.OutputTokens,
			&item.CacheTokens, &item.TotalTokens, &item.TotalCost, &item.ActualCost, &item.AccountCost, &lastActive); err != nil {
			_ = rows.Close()
			return nil, err
		}
		if lastActive.Valid {
			t := lastActive.Time
			item.LastActiveAt = &t
		}
		existing := byInvitee[item.InviteeID]
		if existing == nil {
			copyItem := item
			byInvitee[item.InviteeID] = &copyItem
		} else {
			existing.Requests, existing.InputTokens, existing.OutputTokens = item.Requests, item.InputTokens, item.OutputTokens
			existing.CacheTokens, existing.TotalTokens = item.CacheTokens, item.TotalTokens
			existing.TotalCost, existing.ActualCost, existing.AccountCost = item.TotalCost, item.ActualCost, item.AccountCost
			existing.LastActiveAt = item.LastActiveAt
		}
	}
	_ = rows.Close()

	rebateArgs := []any{filters.StartTime, filters.EndTime}
	rebateWhere := affiliateRebateWhere(filters, inviterID, &rebateArgs)
	rebateQuery := `SELECT al.source_user_id, COALESCE(invitee.email,''), COALESCE(invitee.username,''), COALESCE(SUM(al.amount),0)` +
		affiliateRebateJoins() + rebateWhere + ` AND al.source_user_id IS NOT NULL GROUP BY al.source_user_id, invitee.email, invitee.username`
	rebateRows, err := r.sql.QueryContext(ctx, rebateQuery, rebateArgs...)
	if err != nil {
		return nil, fmt.Errorf("query affiliate invitee rebates: %w", err)
	}
	for rebateRows.Next() {
		var id int64
		var email, username string
		var amount float64
		if err := rebateRows.Scan(&id, &email, &username, &amount); err != nil {
			_ = rebateRows.Close()
			return nil, err
		}
		item := byInvitee[id]
		if item == nil {
			item = &usagestats.AffiliateInviteeStat{InviteeID: id, Email: email, Username: username}
			byInvitee[id] = item
		}
		item.PeriodRebate += amount
	}
	_ = rebateRows.Close()

	rechargeArgs := []any{filters.StartTime, filters.EndTime}
	rechargeWhere := affiliateRechargeWhere(filters, inviterID, &rechargeArgs)
	rechargeQuery := `SELECT o.user_id, COALESCE(SUM(o.amount),0)` + affiliateRechargeJoins() + rechargeWhere + ` GROUP BY o.user_id`
	rechargeRows, err := r.sql.QueryContext(ctx, rechargeQuery, rechargeArgs...)
	if err != nil {
		return nil, fmt.Errorf("query affiliate invitee recharge: %w", err)
	}
	for rechargeRows.Next() {
		var id int64
		var amount float64
		if err := rechargeRows.Scan(&id, &amount); err != nil {
			_ = rechargeRows.Close()
			return nil, err
		}
		item := byInvitee[id]
		if item == nil {
			item = &usagestats.AffiliateInviteeStat{InviteeID: id}
			byInvitee[id] = item
		}
		item.PeriodRecharge += amount
	}
	_ = rechargeRows.Close()

	result := make([]usagestats.AffiliateInviteeStat, 0, len(byInvitee))
	for _, item := range byInvitee {
		result = append(result, *item)
	}
	sort.Slice(result, func(i, j int) bool {
		if result[i].ActualCost != result[j].ActualCost {
			return result[i].ActualCost > result[j].ActualCost
		}
		return result[i].PeriodRebate > result[j].PeriodRebate
	})
	return result, nil
}
