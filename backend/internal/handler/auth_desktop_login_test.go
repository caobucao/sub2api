//go:build unit

package handler

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

func TestDesktopLoginRequiresPasswordAndSecondFactor(t *testing.T) {
	cache := &oauthPendingFlowTotpCacheStub{}
	h, client := newOAuthPendingFlowTestHandlerWithDependencies(t, oauthPendingFlowTestHandlerOptions{
		settingValues: map[string]string{
			service.SettingKeyTotpEnabled:                  "true",
			service.SettingKeyTencentCaptchaEnabled:        "true",
			service.SettingKeyTencentCaptchaAppID:          "123456789",
			service.SettingKeyTencentCaptchaAppSecretKey:   "test-app",
			service.SettingKeyTencentCaptchaCloudSecretID:  "test-id",
			service.SettingKeyTencentCaptchaCloudSecretKey: "test-key",
		},
		totpCache:     cache,
		totpEncryptor: oauthPendingFlowTotpEncryptorStub{},
	})
	h.authService.SetTencentCaptchaService(service.NewTencentCaptchaService(h.settingSvc, &oauthCaptchaVerifier{}))
	hash, err := h.authService.HashPassword("test-password")
	require.NoError(t, err)
	_, err = client.User.Create().SetEmail("desktop@example.com").SetUsername("desktop").
		SetPasswordHash(hash).SetStatus(service.StatusActive).SetRole(service.RoleUser).
		SetTotpEnabled(true).Save(t.Context())
	require.NoError(t, err)

	login := func(path, password string, handle gin.HandlerFunc) *httptest.ResponseRecorder {
		w := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(w)
		body := strings.NewReader(`{"email":"desktop@example.com","password":"` + password + `"}`)
		c.Request = httptest.NewRequest(http.MethodPost, "/api/v1/auth/"+path, body)
		c.Request.Header.Set("Content-Type", "application/json")
		handle(c)
		return w
	}

	web := login("login", "test-password", h.Login)
	require.Equal(t, http.StatusBadRequest, web.Code)
	require.Contains(t, web.Body.String(), "TENCENT_CAPTCHA_VERIFICATION_FAILED")
	invalid := login("loginWithoutCaptcha", "incorrect", h.LoginWithoutCaptcha)
	require.Equal(t, http.StatusUnauthorized, invalid.Code)
	valid := login("loginWithoutCaptcha", "test-password", h.LoginWithoutCaptcha)
	require.Equal(t, http.StatusOK, valid.Code)
	data := decodeJSONResponseData(t, valid)
	require.Equal(t, true, data["requires_2fa"])
	require.NotEmpty(t, data["temp_token"])
	require.NotContains(t, data, "access_token")
	require.NotContains(t, data, "refresh_token")
}
