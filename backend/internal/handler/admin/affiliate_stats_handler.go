package admin

import (
	"strconv"

	"github.com/Wei-Shaw/sub2api/internal/pkg/response"
	"github.com/gin-gonic/gin"
)

// AffiliateStats handles GET /api/v1/admin/affiliates/stats.
func (h *UsageHandler) AffiliateStats(c *gin.Context) {
	filter, ok := parseReferralStatsFilter(c)
	if !ok {
		return
	}
	stats, err := h.usageService.GetAffiliateStats(c.Request.Context(), filter)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, stats)
}

// AffiliateInvitees handles GET /api/v1/admin/affiliates/stats/users.
// inviter_id is optional only so the export can fetch details for all current filters.
func (h *UsageHandler) AffiliateInvitees(c *gin.Context) {
	filter, ok := parseReferralStatsFilter(c)
	if !ok {
		return
	}
	var inviterID int64
	if raw := c.Query("inviter_id"); raw != "" {
		parsed, err := strconv.ParseInt(raw, 10, 64)
		if err != nil || parsed <= 0 {
			response.BadRequest(c, "Invalid inviter_id")
			return
		}
		inviterID = parsed
	}
	users, err := h.usageService.GetAffiliateInvitees(c.Request.Context(), filter, inviterID)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, users)
}
