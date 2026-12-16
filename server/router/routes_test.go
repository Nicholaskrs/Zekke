package routes

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"template-go/base/auth"
	"template-go/core"
	healthSvc "template-go/modules/health/svc"
	userSvc "template-go/modules/user/svc"
	"template-go/test/mocks"
	"template-go/util/config"

	"github.com/gin-gonic/gin"
)

var testConfig = config.Config{
	JwtSecret: "test-secret-that-is-at-least-32-characters",
	JwtIssuer: "zekke-test",
	ApiKey:    "internal-api-key-0123",
}

// adminSessionStub answers the admin session lookup; every other method is
// unused by these tests and panics if called.
type adminSessionStub struct {
	userSvc.UserAdminService
	inactive bool
}

func (s adminSessionStub) GetActiveAdminSession(context.Context, *userSvc.GetActiveAdminSessionIn) *userSvc.GetActiveAdminSessionOut {
	out := &userSvc.GetActiveAdminSessionOut{IsActive: !s.inactive, PrivilegeGroup: "SuperUser"}
	out.Success = true
	return out
}

func newTestRouter() *gin.Engine {
	return newTestRouterWith(adminSessionStub{})
}

func newTestRouterWith(adminService userSvc.UserAdminService) *gin.Engine {
	gin.SetMode(gin.TestMode)
	router := gin.New()
	RegisterRoutes(router, &core.HandlerDependencies{
		Config:             testConfig,
		HealthCheckService: healthSvc.NewHealthCheckService(),
		UserService:        &mocks.UserServiceMock{},
		UserAdminService:   adminService,
	})
	return router
}

func userToken(t *testing.T) string {
	t.Helper()
	token, err := auth.Sign(&auth.UserClaims{
		ID:               1,
		RegisteredClaims: auth.NewRegisteredClaims(testConfig.JwtIssuer, auth.AudienceUser, time.Now(), time.Minute),
	}, testConfig.JwtSecret)
	if err != nil {
		t.Fatal(err)
	}
	return token
}

func adminToken(t *testing.T) string {
	t.Helper()
	token, err := auth.Sign(&auth.AdminClaims{
		AdminID:          1,
		RegisteredClaims: auth.NewRegisteredClaims(testConfig.JwtIssuer, auth.AudienceAdmin, time.Now(), time.Minute),
	}, testConfig.JwtSecret)
	if err != nil {
		t.Fatal(err)
	}
	return token
}

// TestRouteAccessBoundaries checks which credentials each route group accepts.
// Requests that pass the middleware send an empty body, so they stop at request
// validation (422/400) before reaching a service.
func TestRouteAccessBoundaries(t *testing.T) {
	router := newTestRouter()
	user, admin := userToken(t), adminToken(t)

	tests := []struct {
		name    string
		method  string
		path    string
		bearer  string
		apiKey  string
		allowed bool
	}{
		{"public health", http.MethodGet, "/api/v1/health", "", "", true},
		{"user login needs no token", http.MethodPost, "/api/v1/auth/login", "", "", true},
		{"user refresh needs no token", http.MethodPost, "/api/v1/user/refresh", "", "", true},
		{"admin login needs no token", http.MethodPost, "/api/admin/auth/login", "", "", true},
		{"admin refresh needs no token", http.MethodPost, "/api/admin/user/refresh", "", "", true},

		{"user route without token", http.MethodPost, "/api/v1/user/fcm-token/insert", "", "", false},
		{"user route with admin token", http.MethodPost, "/api/v1/user/fcm-token/insert", admin, "", false},
		{"user route with user token", http.MethodPost, "/api/v1/user/fcm-token/insert", user, "", true},

		{"admin route without token", http.MethodPost, "/api/admin/user/filter", "", "", false},
		{"admin route with user token", http.MethodPost, "/api/admin/user/filter", user, "", false},
		{"admin route with admin token", http.MethodPost, "/api/admin/user/filter", admin, "", true},
		{"permission route with user token", http.MethodPost, "/api/admin/privilege-group/create", user, "", false},
		{"permission route with admin token", http.MethodPost, "/api/admin/privilege-group/create", admin, "", true},

		{"internal route without API key", http.MethodPost, "/api-internal/v1/user/register", "", "", false},
		{"internal route with a user token", http.MethodPost, "/api-internal/v1/user/register", user, "", false},
		{"internal route with API key", http.MethodPost, "/api-internal/v1/user/register", "", testConfig.ApiKey, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			w := httptest.NewRecorder()
			req := httptest.NewRequest(tt.method, tt.path, strings.NewReader("{}"))
			req.Header.Set("Content-Type", "application/json")
			if tt.bearer != "" {
				req.Header.Set("Authorization", "Bearer "+tt.bearer)
			}
			if tt.apiKey != "" {
				req.Header.Set("X-API-Key", tt.apiKey)
			}
			router.ServeHTTP(w, req)

			if w.Code == http.StatusNotFound {
				t.Fatalf("route not registered (404)")
			}
			if tt.allowed == false {
				if w.Code != http.StatusUnauthorized {
					t.Fatalf("status = %d, want 401", w.Code)
				}
				return
			}
			switch w.Code {
			case http.StatusOK, http.StatusBadRequest, http.StatusUnprocessableEntity:
			default:
				t.Fatalf("status = %d, want the request to pass the middleware and reach validation", w.Code)
			}
		})
	}
}

func TestUnknownRouteIs404(t *testing.T) {
	w := httptest.NewRecorder()
	newTestRouter().ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/api/v1/nope", nil))
	if w.Code != http.StatusNotFound {
		t.Fatalf("status = %d, want 404", w.Code)
	}
}

// TestPrivilegedAdminRoutesRecheckTheAccount checks that a valid admin token of a
// deleted or demoted admin still reads, but cannot use routes that change
// accounts or permissions.
func TestPrivilegedAdminRoutesRecheckTheAccount(t *testing.T) {
	router := newTestRouterWith(adminSessionStub{inactive: true})
	admin := adminToken(t)

	tests := []struct {
		method     string
		path       string
		privileged bool
	}{
		{http.MethodPost, "/api/admin/user/filter", false},
		{http.MethodPost, "/api/admin/user/change-password", false},
		{http.MethodPost, "/api/admin/privilege-group/filter", false},
		{http.MethodPost, "/api/admin/privilege/filter", false},
		{http.MethodDelete, "/api/admin/user/user", true},
		{http.MethodPost, "/api/admin/user/register", true},
		{http.MethodPost, "/api/admin/privilege-group/create", true},
		{http.MethodPost, "/api/admin/privilege-group/assign", true},
		{http.MethodPost, "/api/admin/privilege/assign", true},
	}
	for _, tt := range tests {
		t.Run(tt.method+" "+tt.path, func(t *testing.T) {
			w := httptest.NewRecorder()
			req := httptest.NewRequest(tt.method, tt.path, strings.NewReader("{}"))
			req.Header.Set("Content-Type", "application/json")
			req.Header.Set("Authorization", "Bearer "+admin)
			router.ServeHTTP(w, req)

			if tt.privileged == true && w.Code != http.StatusUnauthorized {
				t.Fatalf("status = %d, want 401 for an inactive admin on a privileged route", w.Code)
			}
			if tt.privileged == false && w.Code == http.StatusUnauthorized {
				t.Fatalf("status = 401, want read routes to trust the token")
			}
		})
	}
}
