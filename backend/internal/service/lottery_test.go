//go:build unit

package service

import (
	"context"
	"testing"
	"time"

	infraerrors "github.com/Wei-Shaw/sub2api/internal/pkg/errors"
	"github.com/shopspring/decimal"
	"github.com/stretchr/testify/require"
)

type lotteryDrawRepoStub struct {
	LotteryRepository
	record LotteryDrawRecord
	err    error
}

func (r *lotteryDrawRepoStub) Draw(context.Context, string, int64, string) (LotteryDrawRecord, error) {
	return r.record, r.err
}

func TestLotteryDrawInvalidatesBalanceCaches(t *testing.T) {
	repo := &lotteryDrawRepoStub{
		record: LotteryDrawRecord{ID: 1, UserID: 42, PrizeKind: LotteryBalance, PrizeValue: decimal.NewFromInt(100)},
	}
	billingCache := &mockBillingCache{}
	authCache := &mockAuthCacheInvalidator{}
	lottery := NewLotteryService(repo, &BillingCacheService{cache: billingCache}, authCache)

	// A successful replay must refresh both caches as well.
	for range 2 {
		draw, err := lottery.Draw(t.Context(), "newyear", 42, "same-request")
		require.NoError(t, err)
		require.EqualValues(t, 1, draw.ID)
	}
	require.EqualValues(t, 2, billingCache.invalidateCallCount.Load())
	require.Equal(t, []int64{42, 42}, authCache.invalidatedUserIDs)

	repo.record = LotteryDrawRecord{ID: 2, UserID: 42, PrizeKind: LotteryNoPrize}
	_, err := lottery.Draw(t.Context(), "newyear", 42, "no-prize")
	require.NoError(t, err)

	repo.err = ErrLotteryNoChances
	_, err = lottery.Draw(t.Context(), "newyear", 42, "no-chances")
	require.ErrorIs(t, err, ErrLotteryNoChances)
	require.EqualValues(t, 2, billingCache.invalidateCallCount.Load())
	require.Equal(t, []int64{42, 42}, authCache.invalidatedUserIDs)
}

func TestLotteryFreePrizeLimitValidation(t *testing.T) {
	startsAt := time.Now()
	for _, tc := range []struct {
		name  string
		value string
		valid bool
	}{
		{"zero", "0", true},
		{"custom amount", "0.50000001", true},
		{"maximum amount", "999999999999.99999999", true},
		{"negative amount", "-0.01", false},
		{"too many decimal places", "0.300000001", false},
		{"above maximum amount", "1000000000000", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			limit := decimal.RequireFromString(tc.value)
			activity, err := normalizeLotteryActivity(LotteryActivityInput{
				Slug: "newyear", Name: "New Year", StartsAt: startsAt, EndsAt: startsAt.Add(time.Hour),
				FreePrizeMaxValue: &limit,
			})
			if tc.valid {
				require.NoError(t, err)
				require.NotNil(t, activity.FreePrizeMaxValue)
				require.True(t, activity.FreePrizeMaxValue.Equal(limit))
			} else {
				require.Equal(t, "LOTTERY_INVALID_FREE_PRIZE_LIMIT", infraerrors.Reason(err))
			}
		})
	}
}

func TestLotteryActivityURLValidation(t *testing.T) {
	startsAt := time.Now()
	for _, tc := range []struct {
		raw, want string
		valid     bool
	}{
		{"  ", "", true},
		{" /newyear-2027/recap.html ", "/newyear-2027/recap.html", true},
		{"https://api.example.test/recap.html?year=2027#prizes", "https://api.example.test/recap.html?year=2027#prizes", true},
		{"http://127.0.0.1:18081/recap.html", "http://127.0.0.1:18081/recap.html", true},
		{"recap.html", "", false},
		{"//other.example.test/recap.html", "", false},
		{"/\\other.example.test/recap.html", "", false},
		{"/\t/other.example.test/recap.html", "", false},
		{"javascript:alert(1)", "", false},
		{"https://admin@api.example.test/recap.html", "", false},
		{"https://api.example.test:99999/recap.html", "", false},
	} {
		t.Run(tc.raw, func(t *testing.T) {
			activity, err := normalizeLotteryActivity(LotteryActivityInput{
				Slug: "newyear", Name: "New Year", ActivityURL: &tc.raw,
				StartsAt: startsAt, EndsAt: startsAt.Add(time.Hour),
			})
			if !tc.valid {
				require.Equal(t, "LOTTERY_INVALID_ACTIVITY_URL", infraerrors.Reason(err))
				return
			}
			require.NoError(t, err)
			require.NotNil(t, activity.ActivityURL)
			require.Equal(t, tc.want, *activity.ActivityURL)
		})
	}
}

func TestLotteryPrizeStockValidation(t *testing.T) {
	negative, zero, one := int64(-1), int64(0), int64(1)
	for _, tc := range []struct {
		name  string
		kind  string
		value decimal.Decimal
		stock *int64
		valid bool
	}{
		{"balance with finite stock", LotteryBalance, decimal.NewFromInt(100), &one, true},
		{"balance awaiting restock", LotteryBalance, decimal.NewFromInt(100), &zero, true},
		{"negative stock", LotteryBalance, decimal.NewFromInt(100), &negative, false},
		{"unlimited no prize", LotteryNoPrize, decimal.Zero, nil, true},
		{"finite no prize", LotteryNoPrize, decimal.Zero, &one, false},
		{"too many decimal places", LotteryBalance, decimal.RequireFromString("0.000000001"), &one, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			_, err := normalizeLotteryPrize(LotteryPrizeInput{
				Name: "prize", Kind: tc.kind, Value: tc.value, Weight: 1, StockTotal: tc.stock,
			})
			if tc.valid {
				require.NoError(t, err)
			} else {
				require.Error(t, err)
			}
		})
	}
}
