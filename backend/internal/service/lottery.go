package service

import (
	"context"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	infraerrors "github.com/Wei-Shaw/sub2api/internal/pkg/errors"
	"github.com/shopspring/decimal"
)

const (
	LotteryDraft  = "draft"
	LotteryActive = "active"
	LotteryPaused = "paused"
	LotteryClosed = "closed"

	LotteryBalance = "balance"
	LotteryNoPrize = "no_prize"

	LotteryFreeSource   = "free"
	LotteryRedeemSource = "redeem_code"
)

var (
	ErrLotteryNotFound          = infraerrors.NotFound("LOTTERY_NOT_FOUND", "activity not found")
	ErrLotteryPrizeNotFound     = infraerrors.NotFound("LOTTERY_PRIZE_NOT_FOUND", "prize not found")
	ErrLotteryInactive          = infraerrors.Conflict("LOTTERY_INACTIVE", "activity is not open for draws")
	ErrLotteryNoChances         = infraerrors.Conflict("LOTTERY_NO_CHANCES", "no remaining draws")
	ErrLotteryOutOfStock        = infraerrors.Conflict("LOTTERY_OUT_OF_STOCK", "no prizes currently available")
	ErrLotterySlugExists        = infraerrors.Conflict("LOTTERY_SLUG_EXISTS", "activity slug already exists")
	ErrLotteryScheduleConflict  = infraerrors.Conflict("LOTTERY_SCHEDULE_CONFLICT", "another activity is published for this time window")
	ErrLotteryRulesLocked       = infraerrors.Conflict("LOTTERY_RULES_LOCKED", "published activity dates, slug and draw limits cannot be changed")
	ErrLotteryPrizeLocked       = infraerrors.Conflict("LOTTERY_PRIZE_LOCKED", "prize type and value are fixed once a draw is recorded")
	ErrLotteryStockBelowAwarded = infraerrors.Conflict("LOTTERY_STOCK_BELOW_AWARDED", "stock_total cannot be less than the number already awarded")
)

type LotteryActivity struct {
	ID                int64           `json:"id"`
	Slug              string          `json:"slug"`
	Name              string          `json:"name"`
	ActivityURL       string          `json:"activity_url"`
	Description       string          `json:"description"`
	Status            string          `json:"status"`
	StartsAt          time.Time       `json:"starts_at"`
	EndsAt            time.Time       `json:"ends_at"`
	MinRedeemValue    decimal.Decimal `json:"min_redeem_value"`
	FreePrizeMaxValue decimal.Decimal `json:"free_prize_max_value"`
	CreatedAt         time.Time       `json:"created_at"`
	UpdatedAt         time.Time       `json:"updated_at"`
}

// StateAt derives the public state from the configured status and time window.
func (a LotteryActivity) StateAt(at time.Time) string {
	switch {
	case a.Status == LotteryDraft:
		return LotteryDraft
	case a.Status == LotteryClosed || !at.Before(a.EndsAt):
		return LotteryClosed
	case a.Status == LotteryPaused:
		return LotteryPaused
	case at.Before(a.StartsAt):
		return "upcoming"
	default:
		return LotteryActive
	}
}

type LotteryActivityInput struct {
	Slug              string           `json:"slug"`
	Name              string           `json:"name"`
	ActivityURL       *string          `json:"activity_url"`
	Description       string           `json:"description"`
	StartsAt          time.Time        `json:"starts_at"`
	EndsAt            time.Time        `json:"ends_at"`
	MinRedeemValue    *decimal.Decimal `json:"min_redeem_value"`
	FreePrizeMaxValue *decimal.Decimal `json:"free_prize_max_value"`
}

type LotteryPrize struct {
	ID         int64           `json:"id"`
	ActivityID int64           `json:"activity_id"`
	Name       string          `json:"name"`
	Kind       string          `json:"kind"`
	Value      decimal.Decimal `json:"value"`
	Weight     int             `json:"weight"`
	SortOrder  int             `json:"sort_order"`
	Enabled    bool            `json:"enabled"`
	StockTotal int64           `json:"stock_total"`
	Awarded    int64           `json:"awarded"`
	Available  int64           `json:"available"`
}

type LotteryPrizeInput struct {
	Name       string          `json:"name"`
	Kind       string          `json:"kind"`
	Value      decimal.Decimal `json:"value"`
	Weight     int             `json:"weight"`
	SortOrder  int32           `json:"sort_order"`
	Enabled    *bool           `json:"enabled"`
	StockTotal *int64          `json:"stock_total"`
}

type LotteryActivityDetail struct {
	Activity LotteryActivity `json:"activity"`
	Prizes   []LotteryPrize  `json:"prizes"`
}

type LotteryEntry struct {
	Slug        string `json:"slug"`
	Name        string `json:"name"`
	ActivityURL string `json:"activity_url"`
}

type LotteryPublicPrize struct {
	ID           int64           `json:"id"`
	Name         string          `json:"name"`
	Kind         string          `json:"kind"`
	Value        decimal.Decimal `json:"value"`
	Weight       int             `json:"weight"`
	SortOrder    int             `json:"sort_order"`
	Available    bool            `json:"available"`
	FreeEligible bool            `json:"free_eligible"`
}

type LotteryUserState struct {
	Activity        LotteryActivity      `json:"activity"`
	State           string               `json:"state"`
	Prizes          []LotteryPublicPrize `json:"prizes"`
	FreeRemaining   int64                `json:"free_remaining"`
	RedeemTotal     decimal.Decimal      `json:"redeem_total"`
	RedeemRemaining int64                `json:"redeem_remaining"`
	RemainingDraws  int64                `json:"remaining_draws"`
	DrawCount       int64                `json:"draw_count"`
	CanDraw         bool                 `json:"can_draw"`
	NextDrawSource  string               `json:"next_draw_source"`
}

type LotteryDrawRecord struct {
	ID                     int64            `json:"id"`
	ActivityID             int64            `json:"activity_id"`
	UserID                 int64            `json:"user_id"`
	Source                 string           `json:"source"`
	SourceRedeemTotal      *decimal.Decimal `json:"source_redeem_total,omitempty"`
	SourceRedeemThreshold  *decimal.Decimal `json:"source_redeem_threshold,omitempty"`
	SourceRedeemDrawNumber *int64           `json:"source_redeem_draw_number,omitempty"`
	PrizeID                int64            `json:"prize_id"`
	PrizeKind              string           `json:"prize_kind"`
	PrizeName              string           `json:"prize_name"`
	PrizeValue             decimal.Decimal  `json:"prize_value"`
	CreatedAt              time.Time        `json:"created_at"`
}

type LotteryAdminDrawRecord struct {
	LotteryDrawRecord
	Email    string `json:"email"`
	Username string `json:"username"`
}

type LotteryRepository interface {
	CreateActivity(context.Context, LotteryActivityInput) (LotteryActivity, error)
	UpdateActivity(context.Context, int64, LotteryActivityInput) (LotteryActivity, error)
	SetActivityStatus(context.Context, int64, string) (LotteryActivity, error)
	ListActivities(context.Context, int, int) ([]LotteryActivity, int64, error)
	GetActivity(context.Context, int64) (LotteryActivityDetail, error)
	CreatePrize(context.Context, int64, LotteryPrizeInput) (LotteryPrize, error)
	UpdatePrize(context.Context, int64, int64, LotteryPrizeInput) (LotteryPrize, error)
	ListDraws(context.Context, int64, *int64, int, int) ([]LotteryAdminDrawRecord, int64, error)
	GetCurrentEntry(context.Context) (*LotteryEntry, error)
	GetUserState(context.Context, string, int64) (LotteryUserState, error)
	ListUserDraws(context.Context, string, int64, int, int) ([]LotteryDrawRecord, int64, error)
	Draw(context.Context, string, int64, string) (LotteryDrawRecord, error)
}

type LotteryService struct {
	repo                 LotteryRepository
	billingCacheService  *BillingCacheService
	authCacheInvalidator APIKeyAuthCacheInvalidator
}

func NewLotteryService(repo LotteryRepository, billingCacheService *BillingCacheService, authCacheInvalidator APIKeyAuthCacheInvalidator) *LotteryService {
	return &LotteryService{
		repo: repo, billingCacheService: billingCacheService, authCacheInvalidator: authCacheInvalidator,
	}
}

var (
	lotterySlugPattern       = regexp.MustCompile("^[a-z0-9][a-z0-9-]{0,63}$")
	lotteryRequestKeyPattern = regexp.MustCompile("^[A-Za-z0-9._:-]{1,128}$")
)

func validLotteryAmount(value decimal.Decimal) bool {
	if !value.IsPositive() {
		return value.IsZero()
	}
	// Match NUMERIC(20, 8) without expanding values expressed with an exponent.
	coefficient := value.Coefficient().String()
	integerPlaces := int64(len(coefficient)) + int64(value.Exponent())
	fractionalPlaces := int64(len(strings.TrimRight(coefficient, "0"))) - integerPlaces
	return integerPlaces <= 12 && fractionalPlaces <= 8
}

func validLotteryActivityURL(raw string) bool {
	if raw == "" {
		return true
	}
	if utf8.RuneCountInString(raw) > 2048 || strings.ContainsRune(raw, '\\') ||
		strings.ContainsFunc(raw, unicode.IsSpace) || strings.ContainsFunc(raw, unicode.IsControl) {
		return false
	}
	parsed, err := url.Parse(raw)
	if err != nil || parsed.User != nil {
		return false
	}
	if strings.HasPrefix(raw, "/") {
		return !strings.HasPrefix(raw, "//")
	}
	if port := parsed.Port(); port != "" {
		if _, err := strconv.ParseUint(port, 10, 16); err != nil {
			return false
		}
	}
	return (parsed.Scheme == "http" || parsed.Scheme == "https") && parsed.Hostname() != ""
}

func normalizeLotteryActivity(in LotteryActivityInput) (LotteryActivityInput, error) {
	in.Slug = strings.TrimSpace(in.Slug)
	in.Name = strings.TrimSpace(in.Name)
	in.Description = strings.TrimSpace(in.Description)
	in.StartsAt = in.StartsAt.UTC().Truncate(time.Microsecond)
	in.EndsAt = in.EndsAt.UTC().Truncate(time.Microsecond)
	if !lotterySlugPattern.MatchString(in.Slug) || in.Name == "" || utf8.RuneCountInString(in.Name) > 120 ||
		utf8.RuneCountInString(in.Description) > 10000 || in.StartsAt.IsZero() || !in.EndsAt.After(in.StartsAt) {
		return in, infraerrors.BadRequest("LOTTERY_INVALID_ACTIVITY", "valid slug, name and activity time window are required")
	}
	if in.ActivityURL != nil {
		link := strings.TrimSpace(*in.ActivityURL)
		if !validLotteryActivityURL(link) {
			return in, infraerrors.BadRequest("LOTTERY_INVALID_ACTIVITY_URL", "activity_url must be an HTTP(S) URL or a site-root path")
		}
		in.ActivityURL = &link
	}
	if in.MinRedeemValue == nil {
		value := decimal.NewFromInt(100)
		in.MinRedeemValue = &value
	}
	if !validLotteryAmount(*in.MinRedeemValue) || !in.MinRedeemValue.IsPositive() {
		return in, infraerrors.BadRequest("LOTTERY_INVALID_THRESHOLD", "min_redeem_value must be positive with at most 8 decimal places")
	}
	if in.FreePrizeMaxValue != nil && !validLotteryAmount(*in.FreePrizeMaxValue) {
		return in, infraerrors.BadRequest("LOTTERY_INVALID_FREE_PRIZE_LIMIT", "free_prize_max_value must be nonnegative with at most 8 decimal places")
	}
	if in.FreePrizeMaxValue != nil && in.FreePrizeMaxValue.IsZero() {
		value := decimal.Zero
		in.FreePrizeMaxValue = &value
	}
	return in, nil
}

func normalizeLotteryPrize(in LotteryPrizeInput) (LotteryPrizeInput, error) {
	in.Name = strings.TrimSpace(in.Name)
	if in.Name == "" || utf8.RuneCountInString(in.Name) > 120 || in.Weight < 1 || in.Weight > 1000000 {
		return in, infraerrors.BadRequest("LOTTERY_INVALID_PRIZE", "prize name and weight between 1 and 1000000 are required")
	}
	if !validLotteryAmount(in.Value) ||
		(in.Kind == LotteryBalance && !in.Value.IsPositive()) ||
		(in.Kind == LotteryNoPrize && !in.Value.IsZero()) ||
		(in.Kind != LotteryBalance && in.Kind != LotteryNoPrize) {
		return in, infraerrors.BadRequest("LOTTERY_INVALID_PRIZE", "balance requires a positive value and no_prize requires zero")
	}
	if in.StockTotal != nil && (*in.StockTotal < 0 || (in.Kind == LotteryNoPrize && *in.StockTotal != 0)) {
		return in, infraerrors.BadRequest("LOTTERY_INVALID_STOCK", "stock_total must be nonnegative; no_prize has unlimited stock and uses zero")
	}
	if in.Kind == LotteryNoPrize {
		in.Value = decimal.Zero
	}
	return in, nil
}

func (s *LotteryService) CreateActivity(ctx context.Context, in LotteryActivityInput) (LotteryActivity, error) {
	in, err := normalizeLotteryActivity(in)
	if err != nil {
		return LotteryActivity{}, err
	}
	if in.FreePrizeMaxValue == nil {
		value := decimal.New(30, -2)
		in.FreePrizeMaxValue = &value
	}
	return s.repo.CreateActivity(ctx, in)
}

func (s *LotteryService) UpdateActivity(ctx context.Context, id int64, in LotteryActivityInput) (LotteryActivity, error) {
	in, err := normalizeLotteryActivity(in)
	if err != nil {
		return LotteryActivity{}, err
	}
	return s.repo.UpdateActivity(ctx, id, in)
}

func (s *LotteryService) SetActivityStatus(ctx context.Context, id int64, status string) (LotteryActivity, error) {
	switch status {
	case LotteryActive, LotteryPaused, LotteryClosed:
		return s.repo.SetActivityStatus(ctx, id, status)
	default:
		return LotteryActivity{}, infraerrors.BadRequest("LOTTERY_INVALID_STATUS", "status must be active, paused or closed")
	}
}

func (s *LotteryService) ListActivities(ctx context.Context, page, size int) ([]LotteryActivity, int64, error) {
	return s.repo.ListActivities(ctx, page, size)
}

func (s *LotteryService) GetActivity(ctx context.Context, id int64) (LotteryActivityDetail, error) {
	return s.repo.GetActivity(ctx, id)
}

func (s *LotteryService) CreatePrize(ctx context.Context, activityID int64, in LotteryPrizeInput) (LotteryPrize, error) {
	in, err := normalizeLotteryPrize(in)
	if err != nil {
		return LotteryPrize{}, err
	}
	return s.repo.CreatePrize(ctx, activityID, in)
}

func (s *LotteryService) UpdatePrize(ctx context.Context, activityID, prizeID int64, in LotteryPrizeInput) (LotteryPrize, error) {
	in, err := normalizeLotteryPrize(in)
	if err != nil {
		return LotteryPrize{}, err
	}
	return s.repo.UpdatePrize(ctx, activityID, prizeID, in)
}

func (s *LotteryService) ListDraws(ctx context.Context, activityID int64, userID *int64, page, size int) ([]LotteryAdminDrawRecord, int64, error) {
	return s.repo.ListDraws(ctx, activityID, userID, page, size)
}

func (s *LotteryService) GetCurrentEntry(ctx context.Context) (*LotteryEntry, error) {
	return s.repo.GetCurrentEntry(ctx)
}

func (s *LotteryService) GetUserState(ctx context.Context, slug string, userID int64) (LotteryUserState, error) {
	return s.repo.GetUserState(ctx, slug, userID)
}

func (s *LotteryService) ListUserDraws(ctx context.Context, slug string, userID int64, page, size int) ([]LotteryDrawRecord, int64, error) {
	return s.repo.ListUserDraws(ctx, slug, userID, page, size)
}

func (s *LotteryService) Draw(ctx context.Context, slug string, userID int64, requestKey string) (LotteryDrawRecord, error) {
	if !lotteryRequestKeyPattern.MatchString(requestKey) {
		return LotteryDrawRecord{}, infraerrors.BadRequest("LOTTERY_REQUEST_KEY_REQUIRED", "a valid Idempotency-Key header is required")
	}
	record, err := s.repo.Draw(ctx, slug, userID, requestKey)
	if err != nil {
		return LotteryDrawRecord{}, err
	}
	if record.PrizeKind == LotteryBalance {
		// A replay may follow a committed draw whose original response was lost.
		// Invalidate the caches again without awarding any additional balance.
		cacheCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
		defer cancel()
		if s.billingCacheService != nil {
			_ = s.billingCacheService.InvalidateUserBalance(cacheCtx, userID)
		}
		if s.authCacheInvalidator != nil {
			s.authCacheInvalidator.InvalidateAuthCacheByUserID(cacheCtx, userID)
		}
	}
	return record, nil
}
