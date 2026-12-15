package admin

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/Wei-Shaw/sub2api/internal/pkg/adminaccess"
	"github.com/Wei-Shaw/sub2api/internal/pkg/usagestats"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

type referralStatsRepoStub struct {
	service.UsageLogRepository
}

func (r *referralStatsRepoStub) GetReferralStats(context.Context, usagestats.ReferralStatsFilter) (*usagestats.ReferralStatsResponse, error) {
	return &usagestats.ReferralStatsResponse{
		Channels: []usagestats.ReferralChannelStat{},
		Ranking:  []usagestats.ReferralChannelStat{},
		Trend:    []usagestats.ReferralDailyStat{},
	}, nil
}

func (r *referralStatsRepoStub) GetReferralUsers(context.Context, usagestats.ReferralStatsFilter) ([]usagestats.ReferralUserStat, error) {
	return []usagestats.ReferralUserStat{}, nil
}

func (r *referralStatsRepoStub) GetAffiliateStats(context.Context, usagestats.AffiliateStatsFilter) (*usagestats.AffiliateStatsResponse, error) {
	return &usagestats.AffiliateStatsResponse{Inviters: []usagestats.AffiliateInviterStat{}, Ranking: []usagestats.AffiliateInviterStat{}, Trend: []usagestats.AffiliateDailyStat{}}, nil
}

func (r *referralStatsRepoStub) GetAffiliateInvitees(context.Context, usagestats.AffiliateStatsFilter, int64) ([]usagestats.AffiliateInviteeStat, error) {
	return []usagestats.AffiliateInviteeStat{}, nil
}

func newReferralStatsTestRouter(policy *adminaccess.Policy) *gin.Engine {
	gin.SetMode(gin.TestMode)
	repo := &referralStatsRepoStub{}
	usageService := service.NewUsageService(repo, nil, nil, nil)
	handler := NewUsageHandler(usageService, nil, nil, nil)
	router := gin.New()
	router.GET("/api/v1/admin/usage/referral-stats", func(c *gin.Context) {
		if policy != nil {
			principal := &adminaccess.Principal{Policy: *policy}
			c.Request = c.Request.WithContext(adminaccess.WithPrincipal(c.Request.Context(), principal))
		}
		c.Next()
	}, handler.ReferralStats)
	router.GET("/api/v1/admin/usage/referral-users", func(c *gin.Context) {
		if policy != nil {
			principal := &adminaccess.Principal{Policy: *policy}
			c.Request = c.Request.WithContext(adminaccess.WithPrincipal(c.Request.Context(), principal))
		}
		c.Next()
	}, handler.ReferralUsers)
	router.GET("/api/v1/admin/affiliates/stats", func(c *gin.Context) {
		if policy != nil {
			principal := &adminaccess.Principal{Policy: *policy}
			c.Request = c.Request.WithContext(adminaccess.WithPrincipal(c.Request.Context(), principal))
		}
		c.Next()
	}, handler.AffiliateStats)
	return router
}

func referralPolicy(permissions ...string) *adminaccess.Policy {
	return &adminaccess.Policy{GlobalPermissions: permissions}
}

func TestReferralStatsScopedAdminRequiresBothPermissions(t *testing.T) {
	cases := []struct {
		name       string
		policy     *adminaccess.Policy
		wantStatus int
	}{
		{name: "jwt administrator", policy: nil, wantStatus: http.StatusOK},
		{name: "usage only", policy: referralPolicy("usage.read"), wantStatus: http.StatusForbidden},
		{name: "users only", policy: referralPolicy("users.read"), wantStatus: http.StatusForbidden},
		{name: "both permissions", policy: referralPolicy("usage.read", "users.read"), wantStatus: http.StatusOK},
		{name: "full access", policy: &adminaccess.Policy{FullAccess: true}, wantStatus: http.StatusOK},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			router := newReferralStatsTestRouter(tc.policy)
			req := httptest.NewRequest(http.MethodGet, "/api/v1/admin/usage/referral-stats?start_date=2026-12-01&end_date=2026-12-12", nil)
			rec := httptest.NewRecorder()
			router.ServeHTTP(rec, req)
			require.Equal(t, tc.wantStatus, rec.Code, rec.Body.String())
		})
	}
}

func TestAffiliateStatsScopedAdminRequiresBothPermissions(t *testing.T) {
	cases := []struct {
		name       string
		policy     *adminaccess.Policy
		wantStatus int
	}{
		{name: "jwt administrator", policy: nil, wantStatus: http.StatusOK},
		{name: "usage only", policy: referralPolicy("usage.read"), wantStatus: http.StatusForbidden},
		{name: "users only", policy: referralPolicy("users.read"), wantStatus: http.StatusForbidden},
		{name: "both permissions", policy: referralPolicy("usage.read", "users.read"), wantStatus: http.StatusOK},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			router := newReferralStatsTestRouter(tc.policy)
			req := httptest.NewRequest(http.MethodGet, "/api/v1/admin/affiliates/stats?start_date=2026-12-01&end_date=2026-12-12", nil)
			rec := httptest.NewRecorder()
			router.ServeHTTP(rec, req)
			require.Equal(t, tc.wantStatus, rec.Code, rec.Body.String())
		})
	}
}

func TestReferralStatsRejectsInvalidDateRange(t *testing.T) {
	router := newReferralStatsTestRouter(referralPolicy("usage.read", "users.read"))
	req := httptest.NewRequest(http.MethodGet, "/api/v1/admin/usage/referral-stats?start_date=2026-12-12&end_date=2026-12-01", nil)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	require.Equal(t, http.StatusBadRequest, rec.Code)
}
