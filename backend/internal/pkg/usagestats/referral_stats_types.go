package usagestats

import "time"

// ReferralStatsFilter controls referral/channel customer aggregation.
// Keyword matches user email, username or notes. Note selects one exact
// trimmed note; Unassigned selects users with blank notes.
type ReferralStatsFilter struct {
	StartTime  time.Time
	EndTime    time.Time
	Keyword    string
	Note       string
	Unassigned bool
	Timezone   string
}

type ReferralStatsTotals struct {
	ChannelCount int64   `json:"channel_count"`
	ActiveUsers  int64   `json:"active_users"`
	Requests     int64   `json:"requests"`
	InputTokens  int64   `json:"input_tokens"`
	OutputTokens int64   `json:"output_tokens"`
	CacheTokens  int64   `json:"cache_tokens"`
	TotalTokens  int64   `json:"total_tokens"`
	TotalCost    float64 `json:"total_cost"`
	ActualCost   float64 `json:"actual_cost"`
	AccountCost  float64 `json:"account_cost"`
}

type ReferralChannelStat struct {
	Note         string     `json:"note"`
	Unassigned   bool       `json:"unassigned"`
	UserCount    int64      `json:"user_count"`
	Requests     int64      `json:"requests"`
	InputTokens  int64      `json:"input_tokens"`
	OutputTokens int64      `json:"output_tokens"`
	CacheTokens  int64      `json:"cache_tokens"`
	TotalTokens  int64      `json:"total_tokens"`
	TotalCost    float64    `json:"total_cost"`
	ActualCost   float64    `json:"actual_cost"`
	AccountCost  float64    `json:"account_cost"`
	LastActiveAt *time.Time `json:"last_active_at,omitempty"`
}

type ReferralDailyStat struct {
	Date        string  `json:"date"`
	Requests    int64   `json:"requests"`
	TotalTokens int64   `json:"total_tokens"`
	TotalCost   float64 `json:"total_cost"`
	ActualCost  float64 `json:"actual_cost"`
}

type ReferralStatsResponse struct {
	Totals   ReferralStatsTotals   `json:"totals"`
	Channels []ReferralChannelStat `json:"channels"`
	Ranking  []ReferralChannelStat `json:"ranking"`
	Trend    []ReferralDailyStat   `json:"trend"`
}

type ReferralUserStat struct {
	UserID       int64      `json:"user_id"`
	Email        string     `json:"email"`
	Username     string     `json:"username"`
	Notes        string     `json:"notes"`
	Requests     int64      `json:"requests"`
	InputTokens  int64      `json:"input_tokens"`
	OutputTokens int64      `json:"output_tokens"`
	CacheTokens  int64      `json:"cache_tokens"`
	TotalTokens  int64      `json:"total_tokens"`
	TotalCost    float64    `json:"total_cost"`
	ActualCost   float64    `json:"actual_cost"`
	AccountCost  float64    `json:"account_cost"`
	LastActiveAt *time.Time `json:"last_active_at,omitempty"`
}
