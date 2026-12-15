package usagestats

import "time"

// AffiliateStatsFilter reuses the bounded date/keyword semantics of referral stats.
type AffiliateStatsFilter = ReferralStatsFilter

type AffiliateStatsTotals struct {
	InviterCount   int64   `json:"inviter_count"`
	InvitedUsers   int64   `json:"invited_users"`
	ActiveUsers    int64   `json:"active_users"`
	Requests       int64   `json:"requests"`
	InputTokens    int64   `json:"input_tokens"`
	OutputTokens   int64   `json:"output_tokens"`
	CacheTokens    int64   `json:"cache_tokens"`
	TotalTokens    int64   `json:"total_tokens"`
	TotalCost      float64 `json:"total_cost"`
	ActualCost     float64 `json:"actual_cost"`
	AccountCost    float64 `json:"account_cost"`
	PeriodRecharge float64 `json:"period_recharge"`
	PeriodRebate   float64 `json:"period_rebate"`
}

type AffiliateInviterStat struct {
	InviterID      int64      `json:"inviter_id"`
	Email          string     `json:"email"`
	Username       string     `json:"username"`
	AffCode        string     `json:"aff_code"`
	TotalInvited   int64      `json:"total_invited"`
	ActiveUsers    int64      `json:"active_users"`
	Requests       int64      `json:"requests"`
	InputTokens    int64      `json:"input_tokens"`
	OutputTokens   int64      `json:"output_tokens"`
	CacheTokens    int64      `json:"cache_tokens"`
	TotalTokens    int64      `json:"total_tokens"`
	TotalCost      float64    `json:"total_cost"`
	ActualCost     float64    `json:"actual_cost"`
	AccountCost    float64    `json:"account_cost"`
	PeriodRecharge float64    `json:"period_recharge"`
	PeriodRebate   float64    `json:"period_rebate"`
	LastActiveAt   *time.Time `json:"last_active_at,omitempty"`
}

type AffiliateDailyStat struct {
	Date        string  `json:"date"`
	Requests    int64   `json:"requests"`
	TotalTokens int64   `json:"total_tokens"`
	TotalCost   float64 `json:"total_cost"`
	ActualCost  float64 `json:"actual_cost"`
	Rebate      float64 `json:"rebate"`
}

type AffiliateStatsResponse struct {
	Totals   AffiliateStatsTotals   `json:"totals"`
	Inviters []AffiliateInviterStat `json:"inviters"`
	Ranking  []AffiliateInviterStat `json:"ranking"`
	Trend    []AffiliateDailyStat   `json:"trend"`
}

type AffiliateInviteeStat struct {
	InviteeID      int64      `json:"invitee_id"`
	Email          string     `json:"email"`
	Username       string     `json:"username"`
	InvitedAt      *time.Time `json:"invited_at,omitempty"`
	Requests       int64      `json:"requests"`
	InputTokens    int64      `json:"input_tokens"`
	OutputTokens   int64      `json:"output_tokens"`
	CacheTokens    int64      `json:"cache_tokens"`
	TotalTokens    int64      `json:"total_tokens"`
	TotalCost      float64    `json:"total_cost"`
	ActualCost     float64    `json:"actual_cost"`
	AccountCost    float64    `json:"account_cost"`
	PeriodRecharge float64    `json:"period_recharge"`
	PeriodRebate   float64    `json:"period_rebate"`
	LastActiveAt   *time.Time `json:"last_active_at,omitempty"`
}
