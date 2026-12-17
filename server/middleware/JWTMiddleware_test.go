package middleware

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"template-go/base/auth"
	"template-go/base/constants"
	"template-go/base/helpers"
	"template-go/util/config"

	"github.com/gin-gonic/gin"
)

var testConfig = config.Config{
	JwtSecret: "test-secret-that-is-at-least-32-characters",
	JwtIssuer: "zekke-test",
}

func userToken(t *testing.T, id uint) string {
	t.Helper()
	token, err := auth.Sign(&auth.UserClaims{
		ID:               id,
		RegisteredClaims: auth.NewRegisteredClaims(testConfig.JwtIssuer, auth.AudienceUser, time.Now(), time.Minute),
	}, testConfig.JwtSecret)
	if err != nil {
		t.Fatal(err)
	}
	return token
}

func adminToken(t *testing.T, id uint, group string) string {
	t.Helper()
	token, err := auth.Sign(&auth.AdminClaims{
		AdminID:          id,
		PrivilegeGroup:   group,
		RegisteredClaims: auth.NewRegisteredClaims(testConfig.JwtIssuer, auth.AudienceAdmin, time.Now(), time.Minute),
	}, testConfig.JwtSecret)
	if err != nil {
		t.Fatal(err)
	}
	return token
}

// serve runs one GET request through the middleware and returns the status and
// the values the middleware stored in the context.
func serve(authorization string, middleware ...gin.HandlerFunc) (int, map[any]any) {
	gin.SetMode(gin.TestMode)
	var keys map[any]any
	router := gin.New()
	router.GET("/", append(middleware, func(c *gin.Context) {
		keys = map[any]any{}
		for k, v := range c.Keys {
			keys[k] = v
		}
		c.Status(http.StatusOK)
	})...)
	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	if authorization != "" {
		req.Header.Set("Authorization", authorization)
	}
	router.ServeHTTP(w, req)
	return w.Code, keys
}

func TestAuthorizeJWT(t *testing.T) {
	valid := userToken(t, 42)
	tests := []struct {
		name          string
		authorization string
		want          int
	}{
		{"valid user token", "Bearer " + valid, http.StatusOK},
		{"missing header", "", http.StatusUnauthorized},
		{"missing Bearer prefix", valid, http.StatusUnauthorized},
		{"empty bearer token", "Bearer ", http.StatusUnauthorized},
		{"malformed token", "Bearer not.a.token", http.StatusUnauthorized},
		{"admin token", "Bearer " + adminToken(t, 1, "SuperUser"), http.StatusUnauthorized},
		{"user id 0", "Bearer " + userToken(t, 0), http.StatusUnauthorized},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			code, keys := serve(tt.authorization, AuthorizeJWT(testConfig))
			if code != tt.want {
				t.Fatalf("status = %d, want %d", code, tt.want)
			}
			if code == http.StatusOK && keys[constants.ContextUserID] != 42 {
				t.Fatalf("user id in context = %v, want 42", keys[constants.ContextUserID])
			}
		})
	}
}

func TestAuthorizeAdminJWT(t *testing.T) {
	valid := "Bearer " + adminToken(t, 9, "GroupInToken")
	tests := []struct {
		name          string
		authorization string
		want          int
	}{
		{"valid admin token", valid, http.StatusOK},
		{"missing header", "", http.StatusUnauthorized},
		{"user token", "Bearer " + userToken(t, 9), http.StatusUnauthorized},
		{"admin id 0", "Bearer " + adminToken(t, 0, "SuperUser"), http.StatusUnauthorized},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			code, keys := serve(tt.authorization, AuthorizeAdminJWT(testConfig))
			if code != tt.want {
				t.Fatalf("status = %d, want %d", code, tt.want)
			}
			if code != http.StatusOK {
				return
			}
			if keys[constants.ContextAdminID] != 9 {
				t.Fatalf("admin id in context = %v, want 9", keys[constants.ContextAdminID])
			}
			// Without RequireActiveAdmin the group comes from the token.
			if keys[constants.ContextAdminPrivilegeGroup] != "GroupInToken" {
				t.Fatalf("privilege group = %v, want GroupInToken", keys[constants.ContextAdminPrivilegeGroup])
			}
		})
	}
}

func TestRequireActiveAdmin(t *testing.T) {
	active := func(_ context.Context, adminID int) (string, bool, error) {
		if adminID != 9 {
			return "", false, helpers.Err("unexpected admin id")
		}
		return "CurrentGroup", true, nil
	}
	inactive := func(context.Context, int) (string, bool, error) { return "", false, nil }
	failing := func(context.Context, int) (string, bool, error) { return "", false, helpers.Err("db down") }

	valid := "Bearer " + adminToken(t, 9, "GroupInToken")
	tests := []struct {
		name   string
		lookup AdminSessionLookup
		want   int
	}{
		{"active admin", active, http.StatusOK},
		{"account no longer active", inactive, http.StatusUnauthorized},
		{"session lookup fails", failing, http.StatusInternalServerError},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			code, keys := serve(valid, AuthorizeAdminJWT(testConfig), RequireActiveAdmin(tt.lookup))
			if code != tt.want {
				t.Fatalf("status = %d, want %d", code, tt.want)
			}
			if code != http.StatusOK {
				return
			}
			// The group comes from the database, not from the token.
			if keys[constants.ContextAdminPrivilegeGroup] != "CurrentGroup" {
				t.Fatalf("privilege group = %v, want CurrentGroup", keys[constants.ContextAdminPrivilegeGroup])
			}
		})
	}

	t.Run("without AuthorizeAdminJWT", func(t *testing.T) {
		if code, _ := serve(valid, RequireActiveAdmin(active)); code != http.StatusUnauthorized {
			t.Fatalf("status = %d, want 401", code)
		}
	})
}

func TestInternalMiddleware(t *testing.T) {
	cfg := config.Config{ApiKey: "internal-api-key-0123"}
	gin.SetMode(gin.TestMode)
	router := gin.New()
	router.GET("/", InternalMiddleware(cfg), func(c *gin.Context) { c.Status(http.StatusOK) })

	for _, tt := range []struct {
		key  string
		want int
	}{
		{"internal-api-key-0123", http.StatusOK},
		{"", http.StatusUnauthorized},
		{"internal-api-key-0124", http.StatusUnauthorized},
	} {
		w := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodGet, "/", nil)
		if tt.key != "" {
			req.Header.Set("X-API-Key", tt.key)
		}
		router.ServeHTTP(w, req)
		if w.Code != tt.want {
			t.Errorf("X-API-Key %q: status = %d, want %d", tt.key, w.Code, tt.want)
		}
	}
}
