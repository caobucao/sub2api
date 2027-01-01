package repository

import (
	"context"
	"crypto/rand"
	"database/sql"
	"errors"
	"fmt"
	"math/big"
	"strconv"
	"time"

	infraerrors "github.com/Wei-Shaw/sub2api/internal/pkg/errors"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/shopspring/decimal"
)

const lotteryBySlug = `SELECT ` + lotteryActivityColumns + ` FROM lottery_activities WHERE slug=$1 AND status <> 'draft'`

const lotteryDrawColumns = `
d.id, d.activity_id, d.user_id, d.source, d.source_redeem_total, d.source_redeem_threshold,
d.source_redeem_draw_number, d.prize_id, d.prize_kind, d.prize_name, d.prize_value, d.created_at`

type lotteryQualification struct {
	freeDrawsUsed   int64
	redeemDrawsUsed int64
	redeemTotal     decimal.Decimal
	redeemRemaining int64
}

func getLotteryQualification(ctx context.Context, tx *sql.Tx, a service.LotteryActivity, userID int64) (lotteryQualification, error) {
	var q lotteryQualification
	// used_by and used_at are set together when redemption succeeds and survive
	// administrative expiry. div uses exact numeric integer division. Leave room
	// for the free draw when the result exceeds the range of the API counters.
	err := tx.QueryRowContext(ctx, `
WITH redeemed AS (
    SELECT COALESCE(SUM(value), 0) AS total
    FROM redeem_codes
    WHERE used_by=$1 AND used_at >= $2 AND used_at < $3
      AND type='balance' AND value > 0 AND value <> 'NaN'::numeric
), spent AS (
    SELECT COUNT(*) FILTER (WHERE source='free') AS free_draws,
           COUNT(*) FILTER (WHERE source='redeem_code') AS redeem_draws
    FROM lottery_draw_records
    WHERE activity_id=$4 AND user_id=$1
)
SELECT free_draws, redeem_draws, total,
       LEAST(GREATEST(div(total, $5::numeric) - redeem_draws, 0), 9223372036854775806)::bigint
FROM redeemed CROSS JOIN spent`, userID, a.StartsAt, a.EndsAt, a.ID, a.MinRedeemValue).
		Scan(&q.freeDrawsUsed, &q.redeemDrawsUsed, &q.redeemTotal, &q.redeemRemaining)
	return q, err
}

func lotteryPrizeAvailable(prize service.LotteryPrize, maxValue *decimal.Decimal) bool {
	return prize.Enabled && (prize.Kind == service.LotteryNoPrize || prize.Available > 0) &&
		(maxValue == nil || prize.Value.LessThanOrEqual(*maxValue))
}

func lotteryHasStock(prizes []service.LotteryPrize, maxValue *decimal.Decimal) bool {
	for _, prize := range prizes {
		if lotteryPrizeAvailable(prize, maxValue) {
			return true
		}
	}
	return false
}

func lotteryDrawSource(q lotteryQualification, prizes []service.LotteryPrize, freeMaxValue decimal.Decimal) (string, error) {
	if q.freeDrawsUsed == 0 && lotteryHasStock(prizes, &freeMaxValue) {
		return service.LotteryFreeSource, nil
	}
	// Preserve the free chance when its eligible prize pool is exhausted.
	if q.redeemRemaining > 0 && lotteryHasStock(prizes, nil) {
		return service.LotteryRedeemSource, nil
	}
	if q.freeDrawsUsed == 0 || q.redeemRemaining > 0 {
		return "", service.ErrLotteryOutOfStock
	}
	return "", service.ErrLotteryNoChances
}

func lotteryTime(ctx context.Context, db lotteryQuerier) (time.Time, error) {
	var now time.Time
	err := db.QueryRowContext(ctx, `SELECT clock_timestamp()`).Scan(&now)
	return now, err
}

func (r *lotteryRepository) GetCurrentEntry(ctx context.Context) (*service.LotteryEntry, error) {
	var entry service.LotteryEntry
	err := r.db.QueryRowContext(ctx, `
SELECT slug, name, activity_url FROM lottery_activities
WHERE status = 'active' AND starts_at <= statement_timestamp() AND ends_at > statement_timestamp()
ORDER BY starts_at DESC, id DESC LIMIT 1`).Scan(&entry.Slug, &entry.Name, &entry.ActivityURL)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &entry, nil
}

func (r *lotteryRepository) GetUserState(ctx context.Context, slug string, userID int64) (service.LotteryUserState, error) {
	tx, err := r.db.BeginTx(ctx, &sql.TxOptions{Isolation: sql.LevelRepeatableRead, ReadOnly: true})
	if err != nil {
		return service.LotteryUserState{}, err
	}
	defer func() { _ = tx.Rollback() }()

	a, err := scanLotteryActivity(tx.QueryRowContext(ctx, lotteryBySlug, slug))
	if err != nil {
		return service.LotteryUserState{}, err
	}
	now, err := lotteryTime(ctx, tx)
	if err != nil {
		return service.LotteryUserState{}, err
	}
	prizes, err := listLotteryPrizes(ctx, tx, a.ID)
	if err != nil {
		return service.LotteryUserState{}, err
	}
	state := service.LotteryUserState{
		Activity: a,
		State:    a.StateAt(now),
		Prizes:   make([]service.LotteryPublicPrize, 0, len(prizes)),
	}
	for _, p := range prizes {
		if p.Enabled {
			state.Prizes = append(state.Prizes, service.LotteryPublicPrize{
				ID: p.ID, Name: p.Name, Kind: p.Kind, Value: p.Value, Weight: p.Weight, SortOrder: p.SortOrder,
				Available:    lotteryPrizeAvailable(p, nil),
				FreeEligible: p.Value.LessThanOrEqual(a.FreePrizeMaxValue),
			})
		}
	}

	qualification, err := getLotteryQualification(ctx, tx, a, userID)
	if err != nil {
		return service.LotteryUserState{}, err
	}
	state.DrawCount = qualification.freeDrawsUsed + qualification.redeemDrawsUsed
	state.FreeRemaining = 1 - qualification.freeDrawsUsed
	state.RedeemTotal = qualification.redeemTotal
	state.RedeemRemaining = qualification.redeemRemaining
	state.RemainingDraws = state.FreeRemaining + state.RedeemRemaining
	if state.State == service.LotteryActive {
		source, drawErr := lotteryDrawSource(qualification, prizes, a.FreePrizeMaxValue)
		state.NextDrawSource = source
		state.CanDraw = drawErr == nil
	}
	return state, tx.Commit()
}

func lotteryDrawDestinations(d *service.LotteryDrawRecord) []any {
	return []any{&d.ID, &d.ActivityID, &d.UserID, &d.Source, &d.SourceRedeemTotal,
		&d.SourceRedeemThreshold, &d.SourceRedeemDrawNumber, &d.PrizeID, &d.PrizeKind, &d.PrizeName,
		&d.PrizeValue, &d.CreatedAt}
}

func scanLotteryDraw(row rowScanner) (service.LotteryDrawRecord, error) {
	var d service.LotteryDrawRecord
	err := row.Scan(lotteryDrawDestinations(&d)...)
	return d, err
}

func scanLotteryAdminDraw(row rowScanner) (service.LotteryAdminDrawRecord, error) {
	var d service.LotteryAdminDrawRecord
	dest := append(lotteryDrawDestinations(&d.LotteryDrawRecord), &d.Email, &d.Username)
	err := row.Scan(dest...)
	return d, err
}

func (r *lotteryRepository) ListUserDraws(ctx context.Context, slug string, userID int64, page, size int) ([]service.LotteryDrawRecord, int64, error) {
	a, err := scanLotteryActivity(r.db.QueryRowContext(ctx, lotteryBySlug, slug))
	if err != nil {
		return nil, 0, err
	}
	const query = `SELECT ` + lotteryDrawColumns + ` FROM lottery_draw_records d`
	return listLotteryDraws(ctx, r.db, a.ID, &userID, page, size, query, scanLotteryDraw)
}

func (r *lotteryRepository) ListDraws(ctx context.Context, activityID int64, userID *int64, page, size int) ([]service.LotteryAdminDrawRecord, int64, error) {
	var id int64
	if err := r.db.QueryRowContext(ctx, `SELECT id FROM lottery_activities WHERE id=$1`, activityID).Scan(&id); err != nil {
		return nil, 0, translatePersistenceError(err, service.ErrLotteryNotFound, nil)
	}
	const query = `SELECT ` + lotteryDrawColumns + `, COALESCE(u.email, ''), COALESCE(u.username, '')
FROM lottery_draw_records d
LEFT JOIN users u ON u.id=d.user_id AND u.deleted_at IS NULL`
	return listLotteryDraws(ctx, r.db, activityID, userID, page, size, query, scanLotteryAdminDraw)
}

func listLotteryDraws[T any](ctx context.Context, db *sql.DB, activityID int64, userID *int64, page, size int,
	query string, scan func(rowScanner) (T, error),
) ([]T, int64, error) {
	var total int64
	err := db.QueryRowContext(ctx, `
SELECT COUNT(*) FROM lottery_draw_records
WHERE activity_id=$1 AND ($2::bigint IS NULL OR user_id=$2)`, activityID, userID).Scan(&total)
	if err != nil {
		return nil, 0, err
	}
	rows, err := db.QueryContext(ctx, query+`
WHERE d.activity_id=$1 AND ($2::bigint IS NULL OR d.user_id=$2)
ORDER BY d.id DESC LIMIT $3 OFFSET $4`, activityID, userID, size, (page-1)*size)
	if err != nil {
		return nil, 0, err
	}
	defer func() { _ = rows.Close() }()

	items := make([]T, 0)
	for rows.Next() {
		item, err := scan(rows)
		if err != nil {
			return nil, 0, err
		}
		items = append(items, item)
	}
	return items, total, rows.Err()
}

func (r *lotteryRepository) Draw(ctx context.Context, slug string, userID int64, requestKey string) (service.LotteryDrawRecord, error) {
	tx, err := r.db.BeginTx(ctx, &sql.TxOptions{Isolation: sql.LevelReadCommitted})
	if err != nil {
		return service.LotteryDrawRecord{}, err
	}
	defer func() { _ = tx.Rollback() }()

	// Serialize a user's draws. The activity lock also serializes inventory and
	// configuration changes. Read eligibility after the locks for a fresh count.
	if _, err := tx.ExecContext(ctx, `SELECT pg_advisory_xact_lock($1)`, advisoryLockHash("lottery-draw:"+strconv.FormatInt(userID, 10))); err != nil {
		return service.LotteryDrawRecord{}, err
	}
	a, err := scanLotteryActivity(tx.QueryRowContext(ctx, lotteryBySlug+` FOR UPDATE`, slug))
	if err != nil {
		return service.LotteryDrawRecord{}, err
	}
	existing, err := scanLotteryDraw(tx.QueryRowContext(ctx, `
SELECT `+lotteryDrawColumns+` FROM lottery_draw_records d
WHERE d.activity_id=$1 AND d.user_id=$2 AND d.request_key=$3`, a.ID, userID, requestKey))
	if err == nil {
		return existing, tx.Commit()
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return service.LotteryDrawRecord{}, err
	}

	now, err := lotteryTime(ctx, tx)
	if err != nil {
		return service.LotteryDrawRecord{}, err
	}
	if a.StateAt(now) != service.LotteryActive {
		return service.LotteryDrawRecord{}, service.ErrLotteryInactive
	}
	qualification, err := getLotteryQualification(ctx, tx, a, userID)
	if err != nil {
		return service.LotteryDrawRecord{}, err
	}
	prizes, err := listLotteryPrizes(ctx, tx, a.ID)
	if err != nil {
		return service.LotteryDrawRecord{}, err
	}
	source, err := lotteryDrawSource(qualification, prizes, a.FreePrizeMaxValue)
	if err != nil {
		return service.LotteryDrawRecord{}, err
	}
	record := service.LotteryDrawRecord{ActivityID: a.ID, UserID: userID, Source: source}
	var maxPrizeValue *decimal.Decimal
	if source == service.LotteryFreeSource {
		maxPrizeValue = &a.FreePrizeMaxValue
	} else {
		drawNumber := qualification.redeemDrawsUsed + 1
		record.SourceRedeemTotal = &qualification.redeemTotal
		record.SourceRedeemThreshold = &a.MinRedeemValue
		record.SourceRedeemDrawNumber = &drawNumber
	}

	index, err := pickLotteryPrize(prizes, maxPrizeValue)
	if err != nil {
		return service.LotteryDrawRecord{}, err
	}
	prize := prizes[index]
	record.PrizeID, record.PrizeKind, record.PrizeName, record.PrizeValue = prize.ID, prize.Kind, prize.Name, prize.Value

	// The account must still exist and be active when the draw commits.
	var status string
	err = tx.QueryRowContext(ctx, `
SELECT status FROM users WHERE id=$1 AND deleted_at IS NULL FOR UPDATE`, userID).Scan(&status)
	if err != nil {
		return service.LotteryDrawRecord{}, translatePersistenceError(err, service.ErrUserNotFound, nil)
	}
	if status != service.StatusActive {
		return service.LotteryDrawRecord{}, infraerrors.Forbidden("USER_INACTIVE", "user account is not active")
	}

	// Recheck the time after waiting for the user lock.
	record.CreatedAt, err = lotteryTime(ctx, tx)
	if err != nil {
		return service.LotteryDrawRecord{}, err
	}
	if a.StateAt(record.CreatedAt) != service.LotteryActive {
		return service.LotteryDrawRecord{}, service.ErrLotteryInactive
	}

	err = tx.QueryRowContext(ctx, `
UPDATE lottery_prizes
SET awarded=awarded+1, updated_at=clock_timestamp()
WHERE id=$1 AND activity_id=$2 AND enabled AND (kind='no_prize' OR awarded<stock_total)
RETURNING id`, prize.ID, a.ID).Scan(&record.PrizeID)
	if errors.Is(err, sql.ErrNoRows) {
		return service.LotteryDrawRecord{}, service.ErrLotteryOutOfStock
	}
	if err != nil {
		return service.LotteryDrawRecord{}, err
	}

	if prize.Kind == service.LotteryBalance {
		// Promotional awards only change the spendable balance. Accumulate the
		// exact decimal amount atomically, including for overdrawn accounts.
		err = tx.QueryRowContext(ctx, `
UPDATE users SET balance=balance+$1, updated_at=clock_timestamp()
WHERE id=$2 AND deleted_at IS NULL
RETURNING id`, prize.Value, userID).Scan(&record.UserID)
		if err != nil {
			return service.LotteryDrawRecord{}, fmt.Errorf("credit lottery prize: %w", translatePersistenceError(err, service.ErrUserNotFound, nil))
		}
	}

	err = tx.QueryRowContext(ctx, `
INSERT INTO lottery_draw_records (activity_id, user_id, request_key, source, source_redeem_total, source_redeem_threshold,
    source_redeem_draw_number, prize_id, prize_kind, prize_name, prize_value, created_at)
VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12)
RETURNING id, created_at`, a.ID, userID, requestKey, record.Source, record.SourceRedeemTotal, record.SourceRedeemThreshold,
		record.SourceRedeemDrawNumber, prize.ID, prize.Kind, prize.Name, prize.Value, record.CreatedAt).
		Scan(&record.ID, &record.CreatedAt)
	if err != nil {
		return service.LotteryDrawRecord{}, err
	}
	if err := tx.Commit(); err != nil {
		return service.LotteryDrawRecord{}, fmt.Errorf("commit lottery draw: %w", err)
	}
	return record, nil
}

func pickLotteryPrize(prizes []service.LotteryPrize, maxValue *decimal.Decimal) (int, error) {
	var total int64
	for _, prize := range prizes {
		if lotteryPrizeAvailable(prize, maxValue) {
			total += int64(prize.Weight)
		}
	}
	if total == 0 {
		return 0, service.ErrLotteryOutOfStock
	}
	random, err := rand.Int(rand.Reader, big.NewInt(total))
	if err != nil {
		return 0, err
	}
	ticket := random.Int64()
	for index, prize := range prizes {
		if lotteryPrizeAvailable(prize, maxValue) {
			ticket -= int64(prize.Weight)
			if ticket < 0 {
				return index, nil
			}
		}
	}
	return 0, service.ErrLotteryOutOfStock
}
