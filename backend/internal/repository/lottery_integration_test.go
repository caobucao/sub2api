//go:build integration

package repository

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/config"
	"github.com/Wei-Shaw/sub2api/internal/handler"
	adminhandler "github.com/Wei-Shaw/sub2api/internal/handler/admin"
	infraerrors "github.com/Wei-Shaw/sub2api/internal/pkg/errors"
	"github.com/Wei-Shaw/sub2api/internal/server/middleware"
	"github.com/Wei-Shaw/sub2api/internal/server/routes"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/gin-gonic/gin"
	"github.com/shopspring/decimal"
	"github.com/stretchr/testify/require"
)

func TestLotteryRedemptionQualification(t *testing.T) {
	ctx := t.Context()
	lottery := service.NewLotteryService(NewLotteryRepository(integrationDB), nil, nil)
	user := mustCreateUser(t, integrationEntClient, &service.User{})
	inviter := mustCreateUser(t, integrationEntClient, &service.User{})
	affiliates := NewAffiliateRepository(integrationEntClient, integrationDB)
	_, err := affiliates.EnsureUserAffiliate(ctx, inviter.ID)
	require.NoError(t, err)
	_, err = affiliates.EnsureUserAffiliate(ctx, user.ID)
	require.NoError(t, err)
	bound, err := affiliates.BindInviter(ctx, user.ID, inviter.ID)
	require.NoError(t, err)
	require.True(t, bound)
	userRepo := NewUserRepository(integrationEntClient, integrationDB)
	redeemRepo := NewRedeemCodeRepository(integrationEntClient)
	redeem := service.NewRedeemService(redeemRepo, userRepo, nil, nil, nil, integrationEntClient, nil, nil)
	activity := createLotteryTestActivity(t, lottery)
	otherFreeLimit := decimal.NewFromInt(150)
	other, err := lottery.CreateActivity(ctx, service.LotteryActivityInput{
		Slug: activity.Slug + "-other", Name: "元旦测试活动 2",
		StartsAt: activity.StartsAt, EndsAt: activity.EndsAt,
		FreePrizeMaxValue: &otherFreeLimit,
	})
	require.NoError(t, err)
	closeLotteryTestActivityOnCleanup(t, lottery, other.ID)

	_, err = lottery.CreatePrize(ctx, activity.ID, service.LotteryPrizeInput{
		Name: "谢谢参与", Kind: service.LotteryNoPrize, Weight: 1,
	})
	require.NoError(t, err)
	one := int64(1)
	_, err = lottery.CreatePrize(ctx, other.ID, service.LotteryPrizeInput{
		Name: "150 USD", Kind: service.LotteryBalance, Value: decimal.NewFromInt(150), Weight: 1, StockTotal: &one,
	})
	require.NoError(t, err)
	_, err = lottery.SetActivityStatus(ctx, other.ID, service.LotteryActive)
	require.NoError(t, err)
	win, err := lottery.Draw(ctx, other.Slug, user.ID, "other-free")
	require.NoError(t, err)
	require.Equal(t, service.LotteryBalance, win.PrizeKind)
	require.True(t, decimal.NewFromInt(150).Equal(win.PrizeValue))
	creditedUser, err := userRepo.GetByID(ctx, user.ID)
	require.NoError(t, err)
	require.EqualValues(t, 150, creditedUser.Balance)
	require.Zero(t, creditedUser.TotalRecharged)
	var count int64
	require.NoError(t, integrationDB.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM redeem_codes WHERE used_by=$1`, user.ID).Scan(&count))
	require.Zero(t, count, "lottery awards must not create redemption records")
	require.NoError(t, integrationDB.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM user_affiliate_ledger WHERE source_user_id=$1`, user.ID).Scan(&count))
	require.Zero(t, count, "lottery awards must not accrue invite rebates")

	_, err = lottery.SetActivityStatus(ctx, other.ID, service.LotteryClosed)
	require.NoError(t, err)
	_, err = lottery.SetActivityStatus(ctx, activity.ID, service.LotteryActive)
	require.NoError(t, err)
	initialState, err := lottery.GetUserState(ctx, activity.Slug, user.ID)
	require.NoError(t, err)
	require.EqualValues(t, 1, initialState.FreeRemaining)
	require.Zero(t, initialState.RedeemRemaining, "the 150 USD award must not qualify for a paid draw")
	require.True(t, initialState.RedeemTotal.IsZero())
	paid := createLotteryTestCode(t, service.RedeemTypeBalance, 100)
	_, err = redeem.Redeem(ctx, user.ID, paid.Code)
	require.NoError(t, err)
	atStart := createLotteryTestCode(t, service.RedeemTypeBalance, 100)
	belowThreshold := createLotteryTestCode(t, service.RedeemTypeBalance, 99.99999999)
	beforeStart := createLotteryTestCode(t, service.RedeemTypeBalance, 200)
	atEnd := createLotteryTestCode(t, service.RedeemTypeBalance, 200)
	nonBalance := createLotteryTestCode(t, service.RedeemTypeConcurrency, 200)
	adminCredit := createLotteryTestCode(t, service.AdjustmentTypeAdminBalance, 200)
	negative := createLotteryTestCode(t, service.RedeemTypeBalance, -200)
	createLotteryTestCode(t, service.RedeemTypeBalance, 200) // Unused.
	for _, fixture := range []struct {
		id int64
		at time.Time
	}{
		{atStart.ID, activity.StartsAt},
		{belowThreshold.ID, activity.StartsAt},
		{beforeStart.ID, activity.StartsAt.Add(-time.Microsecond)},
		{atEnd.ID, activity.EndsAt},
		{nonBalance.ID, activity.StartsAt},
		{adminCredit.ID, activity.StartsAt},
		{negative.ID, activity.StartsAt},
	} {
		_, err := integrationDB.ExecContext(ctx, `
UPDATE redeem_codes SET used_by=$1, used_at=$2, status='used' WHERE id=$3`, user.ID, fixture.at, fixture.id)
		require.NoError(t, err)
	}
	// Expiring a used code does not reverse the redemption.
	_, err = integrationDB.ExecContext(ctx, `UPDATE redeem_codes SET status='expired' WHERE id=$1`, atStart.ID)
	require.NoError(t, err)

	state, err := lottery.GetUserState(ctx, activity.Slug, user.ID)
	require.NoError(t, err)
	require.EqualValues(t, 1, state.FreeRemaining)
	require.EqualValues(t, 2, state.RedeemRemaining)
	totalRedeemed := decimal.RequireFromString("299.99999999")
	require.True(t, totalRedeemed.Equal(state.RedeemTotal), state.RedeemTotal.String())
	require.True(t, state.CanDraw)
	free, err := lottery.Draw(ctx, activity.Slug, user.ID, "free")
	require.NoError(t, err)
	require.Equal(t, service.LotteryFreeSource, free.Source)
	require.Equal(t, service.LotteryNoPrize, free.PrizeKind)
	require.True(t, free.PrizeValue.IsZero())
	require.Nil(t, free.SourceRedeemDrawNumber)

	type drawResult struct {
		key  string
		draw service.LotteryDrawRecord
		err  error
	}
	drawCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	start := make(chan struct{})
	results := make(chan drawResult, 3)
	for _, key := range []string{"paid-1", "paid-2", "paid-3"} {
		go func() {
			<-start
			draw, err := lottery.Draw(drawCtx, activity.Slug, user.ID, key)
			results <- drawResult{key: key, draw: draw, err: err}
		}()
	}
	close(start)
	var successful int
	for range 3 {
		result := <-results
		if errors.Is(result.err, service.ErrLotteryNoChances) {
			continue
		}
		require.NoError(t, result.err)
		require.Equal(t, service.LotteryRedeemSource, result.draw.Source)
		require.NotNil(t, result.draw.SourceRedeemTotal)
		require.True(t, totalRedeemed.Equal(*result.draw.SourceRedeemTotal))
		require.NotNil(t, result.draw.SourceRedeemThreshold)
		require.True(t, decimal.NewFromInt(100).Equal(*result.draw.SourceRedeemThreshold))
		retry, err := lottery.Draw(ctx, activity.Slug, user.ID, result.key)
		require.NoError(t, err)
		require.Equal(t, result.draw.ID, retry.ID)
		require.Equal(t, result.draw.SourceRedeemDrawNumber, retry.SourceRedeemDrawNumber)
		successful++
	}
	require.Equal(t, 2, successful)
	history, count, err := lottery.ListUserDraws(ctx, activity.Slug, user.ID, 1, 20)
	require.NoError(t, err)
	require.EqualValues(t, 3, count)
	require.Len(t, history, 3)
	require.NotNil(t, history[0].SourceRedeemDrawNumber)
	require.EqualValues(t, 2, *history[0].SourceRedeemDrawNumber)
	require.NotNil(t, history[1].SourceRedeemDrawNumber)
	require.EqualValues(t, 1, *history[1].SourceRedeemDrawNumber)
	_, err = lottery.Draw(ctx, activity.Slug, user.ID, "exhausted")
	require.ErrorIs(t, err, service.ErrLotteryNoChances)
	creditedUser, err = userRepo.GetByID(ctx, user.ID)
	require.NoError(t, err)
	require.EqualValues(t, 250, creditedUser.Balance)
	require.EqualValues(t, 100, creditedUser.TotalRecharged)
	state, err = lottery.GetUserState(ctx, other.Slug, user.ID)
	require.NoError(t, err)
	require.EqualValues(t, 2, state.RedeemRemaining, "a closed activity retains its redemption totals for the configured window")

	lastFraction := createLotteryTestCode(t, service.RedeemTypeBalance, 0.00000001)
	_, err = redeem.Redeem(ctx, user.ID, lastFraction.Code)
	require.NoError(t, err)
	state, err = lottery.GetUserState(ctx, activity.Slug, user.ID)
	require.NoError(t, err)
	require.EqualValues(t, 1, state.RedeemRemaining)
	draw, err := lottery.Draw(ctx, activity.Slug, user.ID, "paid-at-300")
	require.NoError(t, err)
	require.NotNil(t, draw.SourceRedeemTotal)
	require.True(t, decimal.NewFromInt(300).Equal(*draw.SourceRedeemTotal))
	require.NotNil(t, draw.SourceRedeemDrawNumber)
	require.EqualValues(t, 3, *draw.SourceRedeemDrawNumber)
}

func TestLotteryCumulativeRedemption(t *testing.T) {
	ctx := t.Context()
	lottery := service.NewLotteryService(NewLotteryRepository(integrationDB), nil, nil)
	userRepo := NewUserRepository(integrationEntClient, integrationDB)
	redeem := service.NewRedeemService(NewRedeemCodeRepository(integrationEntClient), userRepo, nil, nil, nil, integrationEntClient, nil, nil)
	activity := createLotteryTestActivity(t, lottery)
	_, err := lottery.CreatePrize(ctx, activity.ID, service.LotteryPrizeInput{
		Name: "谢谢参与", Kind: service.LotteryNoPrize, Weight: 1,
	})
	require.NoError(t, err)
	_, err = lottery.SetActivityStatus(ctx, activity.ID, service.LotteryActive)
	require.NoError(t, err)

	type step struct {
		amount  float64
		chances int64
	}
	for _, tc := range []struct {
		name  string
		steps []step
	}{
		{"one 200 USD code funds two draws", []step{{200, 2}}},
		{"two 50 USD codes fund one draw", []step{{50, 0}, {50, 1}}},
		{"redeeming another 100 USD does not restore a spent draw", []step{{100, 1}, {100, 1}}},
		{"unused amount carries over to the next redemption", []step{{150, 1}, {50, 1}}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ctx := t.Context()
			user := mustCreateUser(t, integrationEntClient, &service.User{})
			draw, err := lottery.Draw(ctx, activity.Slug, user.ID, "free")
			require.NoError(t, err)
			require.Equal(t, service.LotteryFreeSource, draw.Source)

			for i, step := range tc.steps {
				code := createLotteryTestCode(t, service.RedeemTypeBalance, step.amount)
				_, err := redeem.Redeem(ctx, user.ID, code.Code)
				require.NoError(t, err)
				state, err := lottery.GetUserState(ctx, activity.Slug, user.ID)
				require.NoError(t, err)
				require.Equal(t, step.chances, state.RedeemRemaining)
				require.Equal(t, step.chances, state.RemainingDraws)
				require.Equal(t, step.chances > 0, state.CanDraw)

				for j := range step.chances {
					key := fmt.Sprintf("redeem-%d-draw-%d", i, j)
					draw, err := lottery.Draw(ctx, activity.Slug, user.ID, key)
					require.NoError(t, err)
					require.Equal(t, service.LotteryRedeemSource, draw.Source)
				}
				_, err = lottery.Draw(ctx, activity.Slug, user.ID, "exhausted-"+strconv.Itoa(i))
				require.ErrorIs(t, err, service.ErrLotteryNoChances)
			}
		})
	}
}

func TestLotteryFreePrizeLimit(t *testing.T) {
	ctx := t.Context()
	lottery := service.NewLotteryService(NewLotteryRepository(integrationDB), nil, nil)
	userRepo := NewUserRepository(integrationEntClient, integrationDB)
	redeem := service.NewRedeemService(NewRedeemCodeRepository(integrationEntClient), userRepo, nil, nil, nil, integrationEntClient, nil, nil)
	activity := createLotteryTestActivity(t, lottery)
	limit := decimal.RequireFromString("0.30")
	require.True(t, activity.FreePrizeMaxValue.Equal(limit))

	one := int64(1)
	high, err := lottery.CreatePrize(ctx, activity.ID, service.LotteryPrizeInput{
		Name: "100 USD", Kind: service.LotteryBalance, Value: decimal.NewFromInt(100), Weight: 1000000, StockTotal: &one,
	})
	require.NoError(t, err)
	aboveLimit, err := lottery.CreatePrize(ctx, activity.ID, service.LotteryPrizeInput{
		Name: "Above limit", Kind: service.LotteryBalance, Value: decimal.RequireFromString("0.30000001"),
		Weight: 1000000, StockTotal: &one,
	})
	require.NoError(t, err)
	atLimit, err := lottery.CreatePrize(ctx, activity.ID, service.LotteryPrizeInput{
		Name: "0.30 USD", Kind: service.LotteryBalance, Value: limit, Weight: 1, StockTotal: &one,
	})
	require.NoError(t, err)
	_, err = lottery.SetActivityStatus(ctx, activity.ID, service.LotteryActive)
	require.NoError(t, err)
	higherLimit := decimal.NewFromInt(100)
	_, err = lottery.UpdateActivity(ctx, activity.ID, service.LotteryActivityInput{
		Slug: activity.Slug, Name: activity.Name, StartsAt: activity.StartsAt, EndsAt: activity.EndsAt,
		FreePrizeMaxValue: &higherLimit,
	})
	require.ErrorIs(t, err, service.ErrLotteryRulesLocked)

	firstUser := mustCreateUser(t, integrationEntClient, &service.User{})
	paid := createLotteryTestCode(t, service.RedeemTypeBalance, 100)
	_, err = redeem.Redeem(ctx, firstUser.ID, paid.Code)
	require.NoError(t, err)
	state, err := lottery.GetUserState(ctx, activity.Slug, firstUser.ID)
	require.NoError(t, err)
	require.EqualValues(t, 1, state.FreeRemaining)
	require.EqualValues(t, 1, state.RedeemRemaining)
	require.Equal(t, service.LotteryFreeSource, state.NextDrawSource)
	require.True(t, state.CanDraw)
	require.Len(t, state.Prizes, 3)
	require.Equal(t, high.ID, state.Prizes[0].ID)
	require.True(t, state.Prizes[0].Available)
	require.False(t, state.Prizes[0].FreeEligible)
	require.Equal(t, aboveLimit.ID, state.Prizes[1].ID)
	require.False(t, state.Prizes[1].FreeEligible)
	require.Equal(t, atLimit.ID, state.Prizes[2].ID)
	require.True(t, state.Prizes[2].FreeEligible)

	free, err := lottery.Draw(ctx, activity.Slug, firstUser.ID, "free")
	require.NoError(t, err)
	require.Equal(t, service.LotteryFreeSource, free.Source)
	require.Equal(t, atLimit.ID, free.PrizeID)
	require.True(t, free.PrizeValue.Equal(limit))
	state, err = lottery.GetUserState(ctx, activity.Slug, firstUser.ID)
	require.NoError(t, err)
	require.Equal(t, service.LotteryRedeemSource, state.NextDrawSource)
	require.EqualValues(t, 1, state.RedeemRemaining)
	require.False(t, state.Prizes[2].Available)
	draw, err := lottery.Draw(ctx, activity.Slug, firstUser.ID, "paid")
	require.NoError(t, err)
	require.Equal(t, service.LotteryRedeemSource, draw.Source)
	require.True(t, draw.PrizeValue.GreaterThan(limit))

	// Only above-limit prizes remain. A free chance alone cannot claim them.
	secondUser := mustCreateUser(t, integrationEntClient, &service.User{})
	state, err = lottery.GetUserState(ctx, activity.Slug, secondUser.ID)
	require.NoError(t, err)
	require.EqualValues(t, 1, state.FreeRemaining)
	require.False(t, state.CanDraw)
	require.Empty(t, state.NextDrawSource)
	_, err = lottery.Draw(ctx, activity.Slug, secondUser.ID, "no-free-stock")
	require.ErrorIs(t, err, service.ErrLotteryOutOfStock)
	_, count, err := lottery.ListUserDraws(ctx, activity.Slug, secondUser.ID, 1, 20)
	require.NoError(t, err)
	require.Zero(t, count)

	paid = createLotteryTestCode(t, service.RedeemTypeBalance, 100)
	_, err = redeem.Redeem(ctx, secondUser.ID, paid.Code)
	require.NoError(t, err)
	state, err = lottery.GetUserState(ctx, activity.Slug, secondUser.ID)
	require.NoError(t, err)
	require.True(t, state.CanDraw)
	require.Equal(t, service.LotteryRedeemSource, state.NextDrawSource)
	draw, err = lottery.Draw(ctx, activity.Slug, secondUser.ID, "paid")
	require.NoError(t, err)
	require.Equal(t, service.LotteryRedeemSource, draw.Source)
	require.True(t, draw.PrizeValue.GreaterThan(limit))
	state, err = lottery.GetUserState(ctx, activity.Slug, secondUser.ID)
	require.NoError(t, err)
	require.EqualValues(t, 1, state.FreeRemaining)
	require.Zero(t, state.RedeemRemaining)
	require.False(t, state.CanDraw)

	// The free chance is still usable when an eligible prize becomes available.
	noPrize, err := lottery.CreatePrize(ctx, activity.ID, service.LotteryPrizeInput{
		Name: "谢谢参与", Kind: service.LotteryNoPrize, Weight: 1,
	})
	require.NoError(t, err)
	state, err = lottery.GetUserState(ctx, activity.Slug, secondUser.ID)
	require.NoError(t, err)
	require.True(t, state.CanDraw)
	require.Equal(t, service.LotteryFreeSource, state.NextDrawSource)
	require.True(t, state.Prizes[3].FreeEligible)
	free, err = lottery.Draw(ctx, activity.Slug, secondUser.ID, "free")
	require.NoError(t, err)
	require.Equal(t, noPrize.ID, free.PrizeID)
	require.Equal(t, service.LotteryFreeSource, free.Source)
	require.True(t, free.PrizeValue.IsZero())
	state, err = lottery.GetUserState(ctx, activity.Slug, secondUser.ID)
	require.NoError(t, err)
	require.Zero(t, state.RemainingDraws)
}

func TestLotteryConcurrentPrizeAllocation(t *testing.T) {
	ctx := t.Context()
	lottery := service.NewLotteryService(NewLotteryRepository(integrationDB), nil, nil)
	activity := createLotteryTestActivity(t, lottery)
	one := int64(1)
	prize, err := lottery.CreatePrize(ctx, activity.ID, service.LotteryPrizeInput{
		Name: "100 USD", Kind: service.LotteryBalance, Value: decimal.NewFromInt(100), Weight: 1, StockTotal: &one,
	})
	require.NoError(t, err)
	prize, err = lottery.UpdatePrize(ctx, activity.ID, prize.ID, service.LotteryPrizeInput{
		Name: "100 USD (updated)", Kind: service.LotteryBalance,
		Value: decimal.RequireFromString("100.000000000"), Weight: 2,
	})
	require.NoError(t, err)
	require.EqualValues(t, 1, prize.StockTotal)
	require.EqualValues(t, 1, prize.Available)
	freeLimit := decimal.NewFromInt(100)
	updated, err := lottery.UpdateActivity(ctx, activity.ID, service.LotteryActivityInput{
		Slug: activity.Slug, Name: activity.Name, Description: "抽奖测试",
		StartsAt: activity.StartsAt, EndsAt: activity.EndsAt,
		FreePrizeMaxValue: &freeLimit,
	})
	require.NoError(t, err)
	require.True(t, updated.FreePrizeMaxValue.Equal(freeLimit))
	emptyPrize, err := lottery.CreatePrize(ctx, activity.ID, service.LotteryPrizeInput{
		Name: "另一档 200 USD", Kind: service.LotteryBalance, Value: decimal.NewFromInt(200), Weight: 1,
	})
	require.NoError(t, err)
	require.Zero(t, emptyPrize.Available)
	_, err = lottery.SetActivityStatus(ctx, activity.ID, service.LotteryActive)
	require.NoError(t, err)
	updated, err = lottery.UpdateActivity(ctx, activity.ID, service.LotteryActivityInput{
		Slug: activity.Slug, Name: activity.Name, Description: "抽奖测试（已发布）",
		StartsAt: activity.StartsAt, EndsAt: activity.EndsAt,
	})
	require.NoError(t, err)
	require.True(t, updated.FreePrizeMaxValue.Equal(freeLimit))
	_, err = lottery.UpdateActivity(ctx, activity.ID, service.LotteryActivityInput{
		Slug: activity.Slug, Name: activity.Name,
		StartsAt: activity.StartsAt, EndsAt: activity.EndsAt.Add(time.Hour),
	})
	require.ErrorIs(t, err, service.ErrLotteryRulesLocked)

	firstUser := mustCreateUser(t, integrationEntClient, &service.User{})
	secondUser := mustCreateUser(t, integrationEntClient, &service.User{})
	type drawResult struct {
		userID int64
		draw   service.LotteryDrawRecord
		err    error
	}
	drawConcurrently := func(userIDs ...int64) []drawResult {
		start := make(chan struct{})
		results := make(chan drawResult, len(userIDs))
		for _, userID := range userIDs {
			go func() {
				<-start
				drawCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
				defer cancel()
				draw, err := lottery.Draw(drawCtx, activity.Slug, userID, "concurrent-request")
				results <- drawResult{userID, draw, err}
			}()
		}
		close(start)
		completed := make([]drawResult, 0, len(userIDs))
		for range userIDs {
			completed = append(completed, <-results)
		}
		return completed
	}
	results := drawConcurrently(firstUser.ID, secondUser.ID)
	winner, waiting := results[0], results[1]
	if errors.Is(winner.err, service.ErrLotteryOutOfStock) {
		winner, waiting = waiting, winner
	}
	require.NoError(t, winner.err)
	require.Equal(t, prize.ID, winner.draw.PrizeID)
	require.True(t, decimal.NewFromInt(100).Equal(winner.draw.PrizeValue))
	require.ErrorIs(t, waiting.err, service.ErrLotteryOutOfStock)

	state, err := lottery.GetUserState(ctx, activity.Slug, waiting.userID)
	require.NoError(t, err)
	require.EqualValues(t, 1, state.FreeRemaining)
	require.False(t, state.CanDraw)
	_, total, err := lottery.ListUserDraws(ctx, activity.Slug, waiting.userID, 1, 20)
	require.NoError(t, err)
	require.Zero(t, total)
	winnerHistory, total, err := lottery.ListUserDraws(ctx, activity.Slug, winner.userID, 1, 20)
	require.NoError(t, err)
	require.EqualValues(t, 1, total)
	require.Equal(t, winner.draw.ID, winnerHistory[0].ID)

	zero := int64(0)
	_, err = lottery.UpdatePrize(ctx, activity.ID, prize.ID, service.LotteryPrizeInput{
		Name: prize.Name, Kind: prize.Kind, Value: prize.Value, Weight: prize.Weight, StockTotal: &zero,
	})
	require.ErrorIs(t, err, service.ErrLotteryStockBelowAwarded)
	_, err = lottery.UpdatePrize(ctx, activity.ID, prize.ID, service.LotteryPrizeInput{
		Name: prize.Name, Kind: prize.Kind, Value: decimal.NewFromInt(200), Weight: prize.Weight,
	})
	require.ErrorIs(t, err, service.ErrLotteryPrizeLocked)

	two := int64(2)
	prize, err = lottery.UpdatePrize(ctx, activity.ID, prize.ID, service.LotteryPrizeInput{
		Name: prize.Name, Kind: prize.Kind, Value: prize.Value, Weight: prize.Weight, StockTotal: &two,
	})
	require.NoError(t, err)
	require.EqualValues(t, 1, prize.Awarded)
	require.EqualValues(t, 1, prize.Available)
	retries := drawConcurrently(waiting.userID, waiting.userID)
	require.NoError(t, retries[0].err)
	require.NoError(t, retries[1].err)
	require.Equal(t, retries[0].draw.ID, retries[1].draw.ID)
	require.Equal(t, prize.ID, retries[0].draw.PrizeID)
	require.Equal(t, prize.ID, retries[1].draw.PrizeID)

	adminHistory, total, err := lottery.ListDraws(ctx, activity.ID, nil, 1, 20)
	require.NoError(t, err)
	require.EqualValues(t, 2, total)
	for _, draw := range adminHistory {
		require.Equal(t, prize.ID, draw.PrizeID)
	}
	detail, err := lottery.GetActivity(ctx, activity.ID)
	require.NoError(t, err)
	require.Len(t, detail.Prizes, 2)
	require.EqualValues(t, 2, detail.Prizes[0].StockTotal)
	require.EqualValues(t, 2, detail.Prizes[0].Awarded)
	require.Zero(t, detail.Prizes[0].Available)
	userRepo := NewUserRepository(integrationEntClient, integrationDB)
	for _, id := range []int64{winner.userID, waiting.userID} {
		account, err := userRepo.GetByID(ctx, id)
		require.NoError(t, err)
		require.EqualValues(t, 100, account.Balance)
		require.Zero(t, account.TotalRecharged)
	}
}

func TestLotteryAtomicBalanceCredit(t *testing.T) {
	ctx := t.Context()
	lottery := service.NewLotteryService(NewLotteryRepository(integrationDB), nil, nil)
	activity := createLotteryTestActivity(t, lottery)
	user := mustCreateUser(t, integrationEntClient, &service.User{Balance: -200})
	userRepo := NewUserRepository(integrationEntClient, integrationDB)
	amount := decimal.RequireFromString("150.12345678")
	_, err := lottery.UpdateActivity(ctx, activity.ID, service.LotteryActivityInput{
		Slug: activity.Slug, Name: activity.Name, StartsAt: activity.StartsAt, EndsAt: activity.EndsAt,
		FreePrizeMaxValue: &amount,
	})
	require.NoError(t, err)
	one := int64(1)
	prize, err := lottery.CreatePrize(ctx, activity.ID, service.LotteryPrizeInput{
		Name: "Balance prize", Kind: service.LotteryBalance, Value: amount, Weight: 1, StockTotal: &one,
	})
	require.NoError(t, err)
	_, err = lottery.SetActivityStatus(ctx, activity.ID, service.LotteryActive)
	require.NoError(t, err)

	// Fail the final draw-record write, after inventory and balance have changed
	// in the transaction, to verify that both changes are rolled back.
	_, err = integrationDB.ExecContext(ctx, fmt.Sprintf(`
ALTER TABLE lottery_draw_records ADD CONSTRAINT lottery_test_reject_draw
CHECK (activity_id <> %d OR request_key <> 'forced-record-failure')`, activity.ID))
	require.NoError(t, err)
	t.Cleanup(func() {
		_, err := integrationDB.ExecContext(context.Background(),
			`ALTER TABLE lottery_draw_records DROP CONSTRAINT IF EXISTS lottery_test_reject_draw`)
		require.NoError(t, err)
	})

	_, err = lottery.Draw(ctx, activity.Slug, user.ID, "forced-record-failure")
	require.ErrorContains(t, err, "lottery_test_reject_draw")
	detail, err := lottery.GetActivity(ctx, activity.ID)
	require.NoError(t, err)
	require.Zero(t, detail.Prizes[0].Awarded)
	require.EqualValues(t, 1, detail.Prizes[0].Available)
	state, err := lottery.GetUserState(ctx, activity.Slug, user.ID)
	require.NoError(t, err)
	require.EqualValues(t, 1, state.FreeRemaining)
	require.Zero(t, state.DrawCount)
	account, err := userRepo.GetByID(ctx, user.ID)
	require.NoError(t, err)
	require.EqualValues(t, -200, account.Balance)

	_, err = integrationDB.ExecContext(ctx, `ALTER TABLE lottery_draw_records DROP CONSTRAINT lottery_test_reject_draw`)
	require.NoError(t, err)

	// A concurrent billing deduction must not be overwritten by the award,
	// even if the user will still have a negative balance afterward.
	debitDone := make(chan error, 1)
	go func() { debitDone <- userRepo.DeductBalance(ctx, user.ID, 2.25) }()
	draw, err := lottery.Draw(ctx, activity.Slug, user.ID, "forced-record-failure")
	require.NoError(t, <-debitDone)
	require.NoError(t, err)
	require.True(t, amount.Equal(draw.PrizeValue))
	_, err = lottery.SetActivityStatus(ctx, activity.ID, service.LotteryClosed)
	require.NoError(t, err)
	_, err = lottery.Draw(ctx, activity.Slug, user.ID, "while-closed")
	require.ErrorIs(t, err, service.ErrLotteryInactive)
	replay, err := lottery.Draw(ctx, activity.Slug, user.ID, "forced-record-failure")
	require.NoError(t, err)
	require.Equal(t, draw.ID, replay.ID)

	var balance, totalRecharged decimal.Decimal
	require.NoError(t, integrationDB.QueryRowContext(ctx,
		`SELECT balance, total_recharged FROM users WHERE id=$1`, user.ID).Scan(&balance, &totalRecharged))
	require.True(t, decimal.RequireFromString("-52.12654322").Equal(balance), balance.String())
	require.True(t, totalRecharged.IsZero())
	detail, err = lottery.GetActivity(ctx, activity.ID)
	require.NoError(t, err)
	require.EqualValues(t, 1, detail.Prizes[0].Awarded)
	require.Zero(t, detail.Prizes[0].Available)
	_, count, err := lottery.ListUserDraws(ctx, activity.Slug, user.ID, 1, 20)
	require.NoError(t, err)
	require.EqualValues(t, 1, count)

	_, err = lottery.SetActivityStatus(ctx, activity.ID, service.LotteryActive)
	require.ErrorIs(t, err, service.ErrLotteryOutOfStock)
	two := int64(2)
	restocked, err := lottery.UpdatePrize(ctx, activity.ID, prize.ID, service.LotteryPrizeInput{
		Name: prize.Name, Kind: prize.Kind, Value: prize.Value, Weight: prize.Weight, StockTotal: &two,
	})
	require.NoError(t, err)
	require.EqualValues(t, 1, restocked.Awarded)
	require.EqualValues(t, 1, restocked.Available)
	reopened, err := lottery.SetActivityStatus(ctx, activity.ID, service.LotteryActive)
	require.NoError(t, err)
	require.Equal(t, service.LotteryActive, reopened.Status)
	state, err = lottery.GetUserState(ctx, activity.Slug, user.ID)
	require.NoError(t, err)
	require.EqualValues(t, 1, state.DrawCount)
	require.Zero(t, state.FreeRemaining)
	_, err = lottery.Draw(ctx, activity.Slug, user.ID, "after-reopening")
	require.ErrorIs(t, err, service.ErrLotteryNoChances)
}

func TestLotteryActivityScheduling(t *testing.T) {
	ctx := t.Context()
	lottery := service.NewLotteryService(NewLotteryRepository(integrationDB), nil, nil)
	first := createLotteryTestActivity(t, lottery)
	createScheduledActivity := func(suffix, name string, startsAt, endsAt time.Time) service.LotteryActivity {
		t.Helper()
		activity, err := lottery.CreateActivity(ctx, service.LotteryActivityInput{
			Slug: first.Slug + suffix, Name: name, StartsAt: startsAt, EndsAt: endsAt,
		})
		require.NoError(t, err)
		closeLotteryTestActivityOnCleanup(t, lottery, activity.ID)
		return activity
	}
	second := createScheduledActivity("-overlap", "重叠活动", first.StartsAt, first.EndsAt)
	following := createScheduledActivity("-next", "下一场活动", first.EndsAt, first.EndsAt.Add(time.Hour))
	expired := createScheduledActivity("-expired", "已到期活动", first.StartsAt.Add(-time.Hour), first.StartsAt)
	for _, activity := range []service.LotteryActivity{first, second, following, expired} {
		_, err := lottery.CreatePrize(ctx, activity.ID, service.LotteryPrizeInput{
			Name: "谢谢参与", Kind: service.LotteryNoPrize, Weight: 1,
		})
		require.NoError(t, err)
	}
	current, err := lottery.GetCurrentEntry(ctx)
	require.NoError(t, err)
	require.Nil(t, current)

	type statusResult struct {
		activity service.LotteryActivity
		err      error
	}
	start := make(chan struct{})
	results := make(chan statusResult, 2)
	activationCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	for _, activity := range []service.LotteryActivity{first, second} {
		go func() {
			<-start
			_, err := lottery.SetActivityStatus(activationCtx, activity.ID, service.LotteryActive)
			results <- statusResult{activity, err}
		}()
	}
	close(start)
	winner, loser := <-results, <-results
	if winner.err != nil {
		winner, loser = loser, winner
	}
	require.NoError(t, winner.err)
	require.ErrorIs(t, loser.err, service.ErrLotteryScheduleConflict)
	require.Equal(t, winner.activity.Name, infraerrors.FromError(loser.err).Metadata["activityName"])

	_, err = lottery.SetActivityStatus(ctx, following.ID, service.LotteryActive)
	require.NoError(t, err, "adjacent windows can both be published")
	current, err = lottery.GetCurrentEntry(ctx)
	require.NoError(t, err)
	require.Equal(t, &service.LotteryEntry{Slug: winner.activity.Slug, Name: winner.activity.Name}, current)

	_, err = lottery.SetActivityStatus(ctx, winner.activity.ID, service.LotteryPaused)
	require.NoError(t, err)
	current, err = lottery.GetCurrentEntry(ctx)
	require.NoError(t, err)
	require.Nil(t, current, "a paused activity and a future activity have no current entry")
	_, err = lottery.SetActivityStatus(ctx, loser.activity.ID, service.LotteryActive)
	require.NoError(t, err)
	_, err = lottery.SetActivityStatus(ctx, winner.activity.ID, service.LotteryActive)
	require.ErrorIs(t, err, service.ErrLotteryScheduleConflict)
	_, err = lottery.SetActivityStatus(ctx, winner.activity.ID, service.LotteryClosed)
	require.NoError(t, err)
	_, err = lottery.SetActivityStatus(ctx, winner.activity.ID, service.LotteryActive)
	require.ErrorIs(t, err, service.ErrLotteryScheduleConflict)
	_, err = lottery.SetActivityStatus(ctx, loser.activity.ID, service.LotteryClosed)
	require.NoError(t, err)
	current, err = lottery.GetCurrentEntry(ctx)
	require.NoError(t, err)
	require.Nil(t, current)
	_, err = lottery.SetActivityStatus(ctx, winner.activity.ID, service.LotteryActive)
	require.NoError(t, err)
	current, err = lottery.GetCurrentEntry(ctx)
	require.NoError(t, err)
	require.Equal(t, &service.LotteryEntry{Slug: winner.activity.Slug, Name: winner.activity.Name}, current)

	_, err = lottery.SetActivityStatus(ctx, expired.ID, service.LotteryClosed)
	require.NoError(t, err)
	_, err = lottery.SetActivityStatus(ctx, expired.ID, service.LotteryActive)
	require.ErrorIs(t, err, service.ErrLotteryInactive)
}

func TestLotteryActivityLink(t *testing.T) {
	ctx := t.Context()
	lottery := service.NewLotteryService(NewLotteryRepository(integrationDB), nil, nil)
	now := time.Now().UTC().Truncate(time.Microsecond)
	link := "/newyear-2027/recap.html"
	input := service.LotteryActivityInput{
		Slug: "lottery-link", Name: "活动链接测试", ActivityURL: &link,
		StartsAt: now.Add(-time.Hour), EndsAt: now.Add(time.Hour),
	}
	activity, err := lottery.CreateActivity(ctx, input)
	require.NoError(t, err)
	closeLotteryTestActivityOnCleanup(t, lottery, activity.ID)
	require.Equal(t, link, activity.ActivityURL)

	_, err = lottery.CreatePrize(ctx, activity.ID, service.LotteryPrizeInput{
		Name: "谢谢参与", Kind: service.LotteryNoPrize, Weight: 1,
	})
	require.NoError(t, err)
	_, err = lottery.SetActivityStatus(ctx, activity.ID, service.LotteryActive)
	require.NoError(t, err)

	entry, err := lottery.GetCurrentEntry(ctx)
	require.NoError(t, err)
	require.Equal(t, &service.LotteryEntry{Slug: input.Slug, Name: input.Name, ActivityURL: link}, entry)

	link = "https://api.example.test/activities/new-year.html"
	activity, err = lottery.UpdateActivity(ctx, activity.ID, input)
	require.NoError(t, err)
	require.Equal(t, link, activity.ActivityURL)
	input.ActivityURL = nil
	activity, err = lottery.UpdateActivity(ctx, activity.ID, input)
	require.NoError(t, err)
	require.Equal(t, link, activity.ActivityURL, "older clients can omit the URL")
	entry, err = lottery.GetCurrentEntry(ctx)
	require.NoError(t, err)
	require.Equal(t, link, entry.ActivityURL)

	link = ""
	input.ActivityURL = &link
	activity, err = lottery.UpdateActivity(ctx, activity.ID, input)
	require.NoError(t, err)
	require.Empty(t, activity.ActivityURL)
	require.Equal(t, service.LotteryActive, activity.Status)
	entry, err = lottery.GetCurrentEntry(ctx)
	require.NoError(t, err)
	require.Empty(t, entry.ActivityURL)
}

func TestLotteryHTTPPermissions(t *testing.T) {
	ctx := t.Context()
	lottery := service.NewLotteryService(NewLotteryRepository(integrationDB), nil, nil)
	activity := createLotteryTestActivity(t, lottery)

	userRepo := NewUserRepository(integrationEntClient, integrationDB)
	users := service.NewUserService(userRepo, nil, nil, nil)
	cfg := &config.Config{JWT: config.JWTConfig{Secret: "test-lottery-jwt", ExpireHour: 1}}
	auth := service.NewAuthService(nil, nil, nil, nil, cfg, nil, nil, nil, nil, nil, nil, nil, nil)
	newToken := func(user *service.User) string {
		token, err := auth.GenerateToken(ctx, user)
		require.NoError(t, err)
		return token
	}
	winner := mustCreateUser(t, integrationEntClient, &service.User{Username: "lottery-winner"})
	winnerToken := newToken(winner)
	otherToken := newToken(mustCreateUser(t, integrationEntClient, &service.User{}))
	adminToken := newToken(mustCreateUser(t, integrationEntClient, &service.User{Role: service.RoleAdmin}))

	gin.SetMode(gin.TestMode)
	router := gin.New()
	v1 := router.Group("/api/v1")
	h := &handler.Handlers{
		Lottery: handler.NewLotteryHandler(lottery),
		Admin:   &handler.AdminHandlers{Lottery: adminhandler.NewLotteryHandler(lottery)},
	}
	audit := middleware.NewAuditLogMiddleware(nil)
	routes.RegisterUserRoutes(v1, h, middleware.NewJWTAuthMiddleware(auth, users, nil, nil), audit, nil, nil)
	routes.RegisterAdminRoutes(v1, h, middleware.NewAdminAuthMiddleware(auth, users, nil, nil), audit,
		middleware.StepUpAuthMiddleware(func(c *gin.Context) { c.Next() }), nil, nil)

	entryPath := "/api/v1/lotteries"
	userPath := entryPath + "/" + activity.Slug
	adminPath := "/api/v1/admin/lotteries/" + strconv.FormatInt(activity.ID, 10)
	winnerQuery := "?user_id=" + strconv.FormatInt(winner.ID, 10)
	prizeJSON := `{"name":"0.30 USD","kind":"balance","value":"0.30","weight":1,"stock_total":1}`
	for _, tc := range []struct {
		name, method, path, token, body string
		status                          int
		showAward                       bool
	}{
		{"anonymous entry", http.MethodGet, entryPath, "", "", http.StatusUnauthorized, false},
		{"anonymous state", http.MethodGet, userPath, "", "", http.StatusUnauthorized, false},
		{"anonymous draw", http.MethodPost, userPath + "/draw", "", "", http.StatusUnauthorized, false},
		{"player cannot create prize", http.MethodPost, adminPath + "/prizes", winnerToken, prizeJSON, http.StatusForbidden, false},
		{"admin creates prize", http.MethodPost, adminPath + "/prizes", adminToken, prizeJSON, http.StatusCreated, false},
		{"draft has no entry", http.MethodGet, entryPath, winnerToken, "", http.StatusOK, false},
		{"admin activates activity", http.MethodPut, adminPath + "/status", adminToken, `{"status":"active"}`, http.StatusOK, false},
		{"player reads entry", http.MethodGet, entryPath, winnerToken, "", http.StatusOK, false},
		{"player reads state", http.MethodGet, userPath, winnerToken, "", http.StatusOK, false},
		{"player draws", http.MethodPost, userPath + "/draw", winnerToken, "", http.StatusOK, true},
		{"player retries draw", http.MethodPost, userPath + "/draw", winnerToken, "", http.StatusOK, true},
		{"winner reads own award", http.MethodGet, userPath + "/draws", winnerToken, "", http.StatusOK, true},
		{"another user reads history", http.MethodGet, userPath + "/draws" + winnerQuery, otherToken, "", http.StatusOK, false},
		{"player blocked from admin", http.MethodGet, adminPath + "/draws", winnerToken, "", http.StatusForbidden, false},
		{"admin reads draw records", http.MethodGet, adminPath + "/draws", adminToken, "", http.StatusOK, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			request := httptest.NewRequest(tc.method, tc.path, strings.NewReader(tc.body))
			if tc.body != "" {
				request.Header.Set("Content-Type", "application/json")
			}
			if tc.token != "" {
				request.Header.Set("Authorization", "Bearer "+tc.token)
			}
			request.Header.Set("Idempotency-Key", "activity-http-test")
			result := httptest.NewRecorder()
			router.ServeHTTP(result, request)
			require.Equal(t, tc.status, result.Code, result.Body.String())
			if tc.status == http.StatusOK || tc.status == http.StatusCreated {
				require.Equal(t, "private, no-store", result.Header().Get("Cache-Control"))
			}
			if tc.showAward {
				require.Contains(t, result.Body.String(), `"prize_kind":"balance"`)
				require.Contains(t, result.Body.String(), `"prize_value":"0.3"`)
			} else {
				require.NotContains(t, result.Body.String(), `"prize_kind":"balance"`)
			}
			if tc.name == "admin reads draw records" {
				require.Contains(t, result.Body.String(), `"email":"`+winner.Email+`"`)
				require.Contains(t, result.Body.String(), `"username":"`+winner.Username+`"`)
			} else if tc.showAward {
				require.NotContains(t, result.Body.String(), `"email":`)
				require.NotContains(t, result.Body.String(), `"username":`)
			}
			if tc.name == "player reads state" {
				require.Contains(t, result.Body.String(), `"free_prize_max_value":"0.3"`)
				require.Contains(t, result.Body.String(), `"free_eligible":true`)
				require.Contains(t, result.Body.String(), `"next_draw_source":"free"`)
			}
			if tc.name == "draft has no entry" {
				require.Contains(t, result.Body.String(), `"data":null`)
			}
			if tc.name == "player reads entry" {
				require.Contains(t, result.Body.String(), `"slug":"`+activity.Slug+`"`)
				require.Contains(t, result.Body.String(), `"name":"`+activity.Name+`"`)
				require.NotContains(t, result.Body.String(), `"free_prize_max_value"`)
			}
			require.NotContains(t, result.Body.String(), `"redeem_code":`)
		})
	}
	account, err := userRepo.GetByID(ctx, winner.ID)
	require.NoError(t, err)
	require.EqualValues(t, 0.3, account.Balance)
	require.Zero(t, account.TotalRecharged)

	require.NoError(t, userRepo.Delete(ctx, winner.ID))
	history, total, err := lottery.ListDraws(ctx, activity.ID, &winner.ID, 1, 20)
	require.NoError(t, err)
	require.EqualValues(t, 1, total)
	require.Len(t, history, 1)
	require.Equal(t, winner.ID, history[0].UserID)
	require.Empty(t, history[0].Email)
	require.Empty(t, history[0].Username)
}

func createLotteryTestActivity(t *testing.T, lottery *service.LotteryService) service.LotteryActivity {
	t.Helper()
	now := time.Now().UTC().Truncate(time.Microsecond)
	a, err := lottery.CreateActivity(t.Context(), service.LotteryActivityInput{
		Slug: "lottery-" + strconv.FormatInt(now.UnixNano(), 36), Name: "元旦测试活动",
		StartsAt: now.Add(-time.Hour), EndsAt: now.Add(time.Hour),
	})
	require.NoError(t, err)
	closeLotteryTestActivityOnCleanup(t, lottery, a.ID)
	return a
}

func closeLotteryTestActivityOnCleanup(t *testing.T, lottery *service.LotteryService, id int64) {
	t.Helper()
	t.Cleanup(func() {
		_, err := lottery.SetActivityStatus(context.Background(), id, service.LotteryClosed)
		require.NoError(t, err)
	})
}

func createLotteryTestCode(t *testing.T, kind string, value float64) *service.RedeemCode {
	t.Helper()
	code, err := service.GenerateRedeemCode()
	require.NoError(t, err)
	item := &service.RedeemCode{Code: code, Type: kind, Value: value, Status: service.StatusUnused}
	repo := NewRedeemCodeRepository(integrationEntClient)
	require.NoError(t, repo.Create(t.Context(), item))
	t.Cleanup(func() {
		require.NoError(t, repo.Delete(context.Background(), item.ID))
	})
	return item
}
