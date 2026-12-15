package repository

import (
	"testing"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/pkg/usagestats"
	"github.com/stretchr/testify/require"
)

func TestAffiliateUsageWhereUsesParametersAndInviterFilter(t *testing.T) {
	args := []any{time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC), time.Date(2026, 12, 13, 0, 0, 0, 0, time.UTC)}
	filters := usagestats.AffiliateStatsFilter{Keyword: "张经理"}
	where := affiliateUsageWhere(filters, 42, &args)
	require.Len(t, args, 4)
	require.Contains(t, where, "invitee_ua.inviter_id IS NOT NULL")
	require.Contains(t, where, "inviter.email ILIKE $3")
	require.Contains(t, where, "invitee.username ILIKE $3")
	require.Contains(t, where, "invitee_ua.inviter_id = $4")
	require.Equal(t, int64(42), args[3])
}

func TestAffiliateRechargeWhereUsesSuccessfulPaidOrders(t *testing.T) {
	args := []any{time.Now(), time.Now().Add(time.Hour)}
	where := affiliateRechargeWhere(usagestats.AffiliateStatsFilter{}, 0, &args)
	require.Contains(t, where, "o.status IN ('COMPLETED','PAID','RECHARGING')")
	require.Contains(t, where, "o.paid_at >= $1")
	require.Contains(t, where, "o.paid_at < $2")
}

func TestAffiliateRebateWhereOnlyUsesAccrual(t *testing.T) {
	args := []any{time.Now(), time.Now().Add(time.Hour)}
	where := affiliateRebateWhere(usagestats.AffiliateStatsFilter{}, 0, &args)
	require.Contains(t, where, "al.action = 'accrue'")
	require.NotContains(t, where, "transfer")
}
