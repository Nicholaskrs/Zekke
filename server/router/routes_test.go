package routes

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"template-go/core"
	healthSvc "template-go/modules/health/svc"
	"template-go/util/config"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt"
)

func TestRouteAccessBoundaries(t *testing.T) {
	gin.SetMode(gin.TestMode)
	const secret = "test-jwt-secret"
	const apiKey = "test-api-key"

	router := gin.New()
	RegisterRoutes(router, &core.HandlerDependencies{
		Config:             config.Config{JwtSecret: secret, ApiKey: apiKey},
		HealthCheckService: healthSvc.NewHealthCheckService(),
	})

	signToken := func(claims jwt.MapClaims) string {
		t.Helper()
		claims["exp"] = time.Now().Add(time.Hour).Unix()
		token, err := jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString([]byte(secret))
		if err != nil {
			t.Fatal(err)
		}
		return "Bearer " + token
	}
	userToken := signToken(jwt.MapClaims{"ID": 1})
	adminToken := signToken(jwt.MapClaims{"AdminID": 1, "PrivilegeGroup": "Admin"})

	tests := []struct {
		name, method, path, authorization, apiKey string
		want                                      int
	}{
		{"public health", "GET", "/api/v1/health", "", "", http.StatusOK},
		{"public login", "POST", "/api/v1/auth/login", "", "", http.StatusUnprocessableEntity},
		{"admin login", "POST", "/api/admin/auth/login", "", "", http.StatusUnprocessableEntity},
		{"user health", "GET", "/api/v1/auth/health", "", "", http.StatusUnauthorized},
		{"user profile", "GET", "/api/v1/user/profile", "", "", http.StatusUnauthorized},
		{"user refresh", "POST", "/api/v1/user/refresh", "", "", http.StatusUnauthorized},
		{"insert fcm token", "POST", "/api/v1/user/fcm-token/insert", "", "", http.StatusUnauthorized},
		{"delete fcm token", "POST", "/api/v1/user/fcm-token/delete", "", "", http.StatusUnauthorized},
		{"admin filter user", "POST", "/api/admin/user/filter", "", "", http.StatusUnauthorized},
		{"admin delete user", "DELETE", "/api/admin/user/user", "", "", http.StatusUnauthorized},
		{"admin refresh", "POST", "/api/admin/user/refresh", "", "", http.StatusUnauthorized},
		{"admin change password", "POST", "/api/admin/user/change-password", "", "", http.StatusUnauthorized},
		{"admin register", "POST", "/api/admin/user/register", "", "", http.StatusUnauthorized},
		{"admin filter groups", "POST", "/api/admin/privilege-group/filter", "", "", http.StatusUnauthorized},
		{"admin create group", "POST", "/api/admin/privilege-group/create", "", "", http.StatusUnauthorized},
		{"admin assign group", "POST", "/api/admin/privilege-group/assign", "", "", http.StatusUnauthorized},
		{"admin assign privilege", "POST", "/api/admin/privilege/assign", "", "", http.StatusUnauthorized},
		{"admin filter privileges", "POST", "/api/admin/privilege/filter", "", "", http.StatusUnauthorized},
		{"internal register", "POST", "/api-internal/v1/user/register", "", "", http.StatusUnauthorized},
		{"invalid internal key", "POST", "/api-internal/v1/user/register", "", "wrong", http.StatusUnauthorized},
		{"api key is not user auth", "GET", "/api/v1/auth/health", "", apiKey, http.StatusUnauthorized},
		{"api key is not admin auth", "POST", "/api/admin/user/register", "", apiKey, http.StatusUnauthorized},
		{"user jwt is not internal auth", "POST", "/api-internal/v1/user/register", userToken, "", http.StatusUnauthorized},
		{"valid user jwt", "GET", "/api/v1/auth/health", userToken, "", http.StatusOK},
		{"valid admin jwt", "POST", "/api/admin/user/register", adminToken, "", http.StatusUnprocessableEntity},
		{"valid internal key", "POST", "/api-internal/v1/user/register", "", apiKey, http.StatusUnprocessableEntity},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(tt.method, tt.path, strings.NewReader("{}"))
			req.Header.Set("Content-Type", "application/json")
			if tt.authorization != "" {
				req.Header.Set("Authorization", tt.authorization)
			}
			if tt.apiKey != "" {
				req.Header.Set("X-API-Key", tt.apiKey)
			}
			recorder := httptest.NewRecorder()
			router.ServeHTTP(recorder, req)
			if recorder.Code != tt.want {
				t.Errorf("status = %d, want %d; body = %s", recorder.Code, tt.want, recorder.Body.String())
			}
		})
	}
}
