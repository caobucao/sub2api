package admin

import (
	"strings"
	"time"
	"unicode/utf8"

	"github.com/Wei-Shaw/sub2api/internal/pkg/adminaccess"
	"github.com/Wei-Shaw/sub2api/internal/pkg/response"
	"github.com/Wei-Shaw/sub2api/internal/pkg/timezone"
	"github.com/Wei-Shaw/sub2api/internal/pkg/usagestats"
	"github.com/gin-gonic/gin"
)

// Scoped admin keys are route-filtered by adminaccess, but this report joins
// usage/cost data with user contact details. Require both global permissions,
// not either one. JWT administrators already pass AdminAuthMiddleware.
func canReadReferralStats(c *gin.Context) bool {
	principal := adminaccess.RestrictedFromContext(c.Request.Context())
	if principal == nil {
		return true
	}
	hasUsage := containsGlobalAdminPermission(principal.Policy.GlobalPermissions, "usage.read")
	hasUsers := containsGlobalAdminPermission(principal.Policy.GlobalPermissions, "users.read")
	return hasUsage && hasUsers
}

func containsGlobalAdminPermission(permissions []string, wanted string) bool {
	for _, permission := range permissions {
		if permission == wanted {
			return true
		}
	}
	return false
}

func referralStatsTimezone(c *gin.Context) (*time.Location, string) {
	name := strings.TrimSpace(c.Query("timezone"))
	if name == "" {
		name = timezone.Name()
	}
	if loc, err := time.LoadLocation(name); err == nil {
		return loc, name
	}
	loc, _ := time.LoadLocation("Asia/Shanghai")
	return loc, "Asia/Shanghai"
}

func parseReferralStatsFilter(c *gin.Context) (usagestats.ReferralStatsFilter, bool) {
	if !canReadReferralStats(c) {
		response.Forbidden(c, "需要同时具备 usage.read 和 users.read 权限")
		return usagestats.ReferralStatsFilter{}, false
	}

	loc, tzName := referralStatsTimezone(c)
	now := time.Now().In(loc)
	startDate := strings.TrimSpace(c.Query("start_date"))
	endDate := strings.TrimSpace(c.Query("end_date"))
	if startDate == "" && endDate == "" {
		start := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, loc)
		startDate = start.Format("2006-01-02")
		endDate = start.AddDate(0, 1, 0).Format("2006-01-02")
	}
	if startDate == "" || endDate == "" {
		response.BadRequest(c, "start_date 和 end_date 必须同时提供，格式 YYYY-MM-DD")
		return usagestats.ReferralStatsFilter{}, false
	}
	start, err := time.ParseInLocation("2006-01-02", startDate, loc)
	if err != nil {
		response.BadRequest(c, "Invalid start_date format, use YYYY-MM-DD")
		return usagestats.ReferralStatsFilter{}, false
	}
	end, err := time.ParseInLocation("2006-01-02", endDate, loc)
	if err != nil {
		response.BadRequest(c, "Invalid end_date format, use YYYY-MM-DD")
		return usagestats.ReferralStatsFilter{}, false
	}
	end = end.AddDate(0, 0, 1) // Half-open range; includes the selected end date.
	if !end.After(start) {
		response.BadRequest(c, "end_date must be on or after start_date")
		return usagestats.ReferralStatsFilter{}, false
	}

	keyword := strings.TrimSpace(c.Query("keyword"))
	if utf8.RuneCountInString(keyword) > 128 {
		response.BadRequest(c, "keyword must not exceed 128 characters")
		return usagestats.ReferralStatsFilter{}, false
	}
	note := strings.TrimSpace(c.Query("note"))
	if utf8.RuneCountInString(note) > 255 {
		response.BadRequest(c, "note must not exceed 255 characters")
		return usagestats.ReferralStatsFilter{}, false
	}

	return usagestats.ReferralStatsFilter{
		StartTime:  start,
		EndTime:    end,
		Keyword:    keyword,
		Note:       note,
		Unassigned: c.Query("unassigned") == "true",
		Timezone:   tzName,
	}, true
}

// ReferralStats handles GET /api/v1/admin/usage/referral-stats.
func (h *UsageHandler) ReferralStats(c *gin.Context) {
	filter, ok := parseReferralStatsFilter(c)
	if !ok {
		return
	}
	stats, err := h.usageService.GetReferralStats(c.Request.Context(), filter)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, stats)
}

// ReferralUsers handles GET /api/v1/admin/usage/referral-users.
func (h *UsageHandler) ReferralUsers(c *gin.Context) {
	filter, ok := parseReferralStatsFilter(c)
	if !ok {
		return
	}
	if filter.Note == "" && !filter.Unassigned {
		response.BadRequest(c, "note or unassigned=true is required")
		return
	}
	users, err := h.usageService.GetReferralUsers(c.Request.Context(), filter)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, users)
}
