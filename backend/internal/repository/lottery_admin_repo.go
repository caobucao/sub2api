package repository

import (
	"context"
	"database/sql"
	"errors"

	"github.com/Wei-Shaw/sub2api/internal/service"
)

type lotteryRepository struct {
	db *sql.DB
}

func NewLotteryRepository(db *sql.DB) service.LotteryRepository {
	return &lotteryRepository{db: db}
}

type lotteryQuerier interface {
	QueryContext(context.Context, string, ...any) (*sql.Rows, error)
	QueryRowContext(context.Context, string, ...any) *sql.Row
}

const lotteryActivityColumns = `id, slug, name, activity_url, description, status, starts_at, ends_at, min_redeem_value, free_prize_max_value, created_at, updated_at`

func scanLotteryActivity(row rowScanner) (service.LotteryActivity, error) {
	var a service.LotteryActivity
	err := row.Scan(&a.ID, &a.Slug, &a.Name, &a.ActivityURL, &a.Description, &a.Status, &a.StartsAt, &a.EndsAt,
		&a.MinRedeemValue, &a.FreePrizeMaxValue, &a.CreatedAt, &a.UpdatedAt)
	return a, translatePersistenceError(err, service.ErrLotteryNotFound, service.ErrLotterySlugExists)
}

func (r *lotteryRepository) CreateActivity(ctx context.Context, in service.LotteryActivityInput) (service.LotteryActivity, error) {
	return scanLotteryActivity(r.db.QueryRowContext(ctx, `
INSERT INTO lottery_activities (slug, name, description, starts_at, ends_at, min_redeem_value, free_prize_max_value, activity_url)
VALUES ($1, $2, $3, $4, $5, $6, $7, COALESCE($8, ''))
RETURNING `+lotteryActivityColumns, in.Slug, in.Name, in.Description, in.StartsAt, in.EndsAt,
		in.MinRedeemValue, in.FreePrizeMaxValue, in.ActivityURL))
}

func lockLotteryActivity(ctx context.Context, tx *sql.Tx, id int64) (service.LotteryActivity, error) {
	return scanLotteryActivity(tx.QueryRowContext(ctx, `SELECT `+lotteryActivityColumns+` FROM lottery_activities WHERE id=$1 FOR UPDATE`, id))
}

func (r *lotteryRepository) UpdateActivity(ctx context.Context, id int64, in service.LotteryActivityInput) (service.LotteryActivity, error) {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return service.LotteryActivity{}, err
	}
	defer func() { _ = tx.Rollback() }()

	a, err := lockLotteryActivity(ctx, tx, id)
	if err != nil {
		return service.LotteryActivity{}, err
	}
	if in.FreePrizeMaxValue == nil {
		in.FreePrizeMaxValue = &a.FreePrizeMaxValue
	}
	if a.Status != service.LotteryDraft && (a.Slug != in.Slug ||
		!a.StartsAt.Equal(in.StartsAt) || !a.EndsAt.Equal(in.EndsAt) ||
		!a.MinRedeemValue.Equal(*in.MinRedeemValue) || !a.FreePrizeMaxValue.Equal(*in.FreePrizeMaxValue)) {
		return service.LotteryActivity{}, service.ErrLotteryRulesLocked
	}
	updated, err := scanLotteryActivity(tx.QueryRowContext(ctx, `
UPDATE lottery_activities
SET slug=$2, name=$3, description=$4, starts_at=$5, ends_at=$6, min_redeem_value=$7,
    free_prize_max_value=$8, activity_url=COALESCE($9, activity_url), updated_at=clock_timestamp()
WHERE id=$1
RETURNING `+lotteryActivityColumns, id, in.Slug, in.Name, in.Description, in.StartsAt, in.EndsAt,
		in.MinRedeemValue, in.FreePrizeMaxValue, in.ActivityURL))
	if err != nil {
		return service.LotteryActivity{}, err
	}
	return updated, tx.Commit()
}

func (r *lotteryRepository) SetActivityStatus(ctx context.Context, id int64, status string) (service.LotteryActivity, error) {
	tx, err := r.db.BeginTx(ctx, &sql.TxOptions{Isolation: sql.LevelReadCommitted})
	if err != nil {
		return service.LotteryActivity{}, err
	}
	defer func() { _ = tx.Rollback() }()

	// Serialize status changes so overlapping activities cannot both be published.
	if _, err := tx.ExecContext(ctx, `SELECT pg_advisory_xact_lock($1)`, advisoryLockHash("lottery-activity-schedule")); err != nil {
		return service.LotteryActivity{}, err
	}
	a, err := lockLotteryActivity(ctx, tx, id)
	if err != nil {
		return service.LotteryActivity{}, err
	}
	if a.Status == status && status != service.LotteryActive {
		return a, tx.Commit()
	}
	if status == service.LotteryPaused && a.Status != service.LotteryActive {
		return service.LotteryActivity{}, service.ErrLotteryInactive
	}
	if status == service.LotteryActive {
		now, err := lotteryTime(ctx, tx)
		if err != nil {
			return service.LotteryActivity{}, err
		}
		if !now.Before(a.EndsAt) {
			return service.LotteryActivity{}, service.ErrLotteryInactive
		}
		var conflictingName string
		err = tx.QueryRowContext(ctx, `
SELECT name FROM lottery_activities
WHERE id <> $1 AND status = 'active'
  AND starts_at < $2 AND ends_at > GREATEST($3::timestamptz, $4::timestamptz)
ORDER BY starts_at, id LIMIT 1`, a.ID, a.EndsAt, a.StartsAt, now).Scan(&conflictingName)
		if err == nil {
			return service.LotteryActivity{}, service.ErrLotteryScheduleConflict.WithMetadata(map[string]string{
				"activityName": conflictingName,
			})
		}
		if !errors.Is(err, sql.ErrNoRows) {
			return service.LotteryActivity{}, err
		}
		if a.Status == status {
			return a, tx.Commit()
		}
		prizes, err := listLotteryPrizes(ctx, tx, id)
		if err != nil {
			return service.LotteryActivity{}, err
		}
		if !lotteryHasStock(prizes, nil) {
			return service.LotteryActivity{}, service.ErrLotteryOutOfStock
		}
	}
	updated, err := scanLotteryActivity(tx.QueryRowContext(ctx, `
UPDATE lottery_activities SET status=$2, updated_at=clock_timestamp() WHERE id=$1
RETURNING `+lotteryActivityColumns, id, status))
	if err != nil {
		return service.LotteryActivity{}, err
	}
	return updated, tx.Commit()
}

func (r *lotteryRepository) ListActivities(ctx context.Context, page, size int) ([]service.LotteryActivity, int64, error) {
	var total int64
	if err := r.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM lottery_activities`).Scan(&total); err != nil {
		return nil, 0, err
	}
	rows, err := r.db.QueryContext(ctx, `
SELECT `+lotteryActivityColumns+` FROM lottery_activities ORDER BY id DESC LIMIT $1 OFFSET $2`, size, (page-1)*size)
	if err != nil {
		return nil, 0, err
	}
	defer func() { _ = rows.Close() }()

	activities := make([]service.LotteryActivity, 0)
	for rows.Next() {
		a, err := scanLotteryActivity(rows)
		if err != nil {
			return nil, 0, err
		}
		activities = append(activities, a)
	}
	return activities, total, rows.Err()
}

func (r *lotteryRepository) GetActivity(ctx context.Context, id int64) (service.LotteryActivityDetail, error) {
	a, err := scanLotteryActivity(r.db.QueryRowContext(ctx, `SELECT `+lotteryActivityColumns+` FROM lottery_activities WHERE id=$1`, id))
	if err != nil {
		return service.LotteryActivityDetail{}, err
	}
	prizes, err := listLotteryPrizes(ctx, r.db, id)
	return service.LotteryActivityDetail{Activity: a, Prizes: prizes}, err
}

const lotteryPrizeColumns = `p.id, p.activity_id, p.name, p.kind, p.value, p.weight, p.sort_order, p.enabled,
p.stock_total, p.awarded, CASE WHEN p.kind='balance' THEN p.stock_total-p.awarded ELSE 0 END`

func scanLotteryPrize(row rowScanner) (service.LotteryPrize, error) {
	var p service.LotteryPrize
	err := row.Scan(&p.ID, &p.ActivityID, &p.Name, &p.Kind, &p.Value, &p.Weight, &p.SortOrder, &p.Enabled,
		&p.StockTotal, &p.Awarded, &p.Available)
	return p, translatePersistenceError(err, service.ErrLotteryPrizeNotFound, nil)
}

func listLotteryPrizes(ctx context.Context, db lotteryQuerier, activityID int64) ([]service.LotteryPrize, error) {
	rows, err := db.QueryContext(ctx, `
SELECT `+lotteryPrizeColumns+`
FROM lottery_prizes p
WHERE p.activity_id=$1
ORDER BY p.sort_order, p.id`, activityID)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()

	prizes := make([]service.LotteryPrize, 0)
	for rows.Next() {
		p, err := scanLotteryPrize(rows)
		if err != nil {
			return nil, err
		}
		prizes = append(prizes, p)
	}
	return prizes, rows.Err()
}

func lockLotteryActivityForPrizeEdit(ctx context.Context, tx *sql.Tx, id int64) error {
	a, err := lockLotteryActivity(ctx, tx, id)
	if err != nil || a.Status != service.LotteryClosed {
		return err
	}
	now, err := lotteryTime(ctx, tx)
	if err != nil {
		return err
	}
	if !now.Before(a.EndsAt) {
		return service.ErrLotteryInactive
	}
	return nil
}

func (r *lotteryRepository) CreatePrize(ctx context.Context, activityID int64, in service.LotteryPrizeInput) (service.LotteryPrize, error) {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return service.LotteryPrize{}, err
	}
	defer func() { _ = tx.Rollback() }()

	if err := lockLotteryActivityForPrizeEdit(ctx, tx, activityID); err != nil {
		return service.LotteryPrize{}, err
	}
	prize, err := scanLotteryPrize(tx.QueryRowContext(ctx, `
INSERT INTO lottery_prizes AS p (activity_id, name, kind, value, weight, sort_order, enabled, stock_total)
VALUES ($1, $2, $3, $4, $5, $6, COALESCE($7, TRUE), COALESCE($8::bigint, 0))
RETURNING `+lotteryPrizeColumns, activityID, in.Name, in.Kind, in.Value, in.Weight, in.SortOrder, in.Enabled, in.StockTotal))
	if err != nil {
		return service.LotteryPrize{}, err
	}
	return prize, tx.Commit()
}

func (r *lotteryRepository) UpdatePrize(ctx context.Context, activityID, prizeID int64, in service.LotteryPrizeInput) (service.LotteryPrize, error) {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return service.LotteryPrize{}, err
	}
	defer func() { _ = tx.Rollback() }()

	if err := lockLotteryActivityForPrizeEdit(ctx, tx, activityID); err != nil {
		return service.LotteryPrize{}, err
	}

	current, err := scanLotteryPrize(tx.QueryRowContext(ctx, `
SELECT `+lotteryPrizeColumns+` FROM lottery_prizes p WHERE activity_id=$1 AND id=$2`, activityID, prizeID))
	if err != nil {
		return service.LotteryPrize{}, err
	}
	if current.Awarded > 0 && (current.Kind != in.Kind || !current.Value.Equal(in.Value)) {
		return service.LotteryPrize{}, service.ErrLotteryPrizeLocked
	}
	stock := current.StockTotal
	if in.StockTotal != nil {
		stock = *in.StockTotal
	}
	if in.Kind == service.LotteryNoPrize {
		stock = 0
	} else if stock < current.Awarded {
		return service.LotteryPrize{}, service.ErrLotteryStockBelowAwarded
	}

	prize, err := scanLotteryPrize(tx.QueryRowContext(ctx, `
UPDATE lottery_prizes p
SET name=$3, kind=$4, value=$5, weight=$6, sort_order=$7, enabled=COALESCE($8, enabled),
    stock_total=$9, updated_at=clock_timestamp()
WHERE activity_id=$1 AND id=$2
RETURNING `+lotteryPrizeColumns, activityID, prizeID, in.Name, in.Kind, in.Value, in.Weight, in.SortOrder, in.Enabled, stock))
	if err != nil {
		return service.LotteryPrize{}, err
	}
	return prize, tx.Commit()
}
