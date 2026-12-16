package config

import (
	"reflect"
	"strings"
	"testing"
)

func TestValidateSecrets(t *testing.T) {
	strongJwt := strings.Repeat("j", minJwtSecretLength)
	strongKey := strings.Repeat("k", minApiKeyLength)
	tests := []struct {
		name    string
		jwt     string
		apiKey  string
		wantErr string
	}{
		{"strong values", strongJwt, strongKey, ""},
		{"missing JWT secret", "", strongKey, "JWT_SECRET is not set"},
		{"published JWT secret", "secret", strongKey, "published example value"},
		{"short JWT secret", strongJwt[1:], strongKey, "at least 32"},
		{"missing API key", strongJwt, "", "API_KEY is not set"},
		{"published API key", strongJwt, "SECRETKEY123", "published example value"},
		{"short API key", strongJwt, strongKey[1:], "at least 16"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := Config{JwtSecret: tt.jwt, ApiKey: tt.apiKey}.ValidateSecrets()
			if tt.wantErr == "" {
				if err != nil {
					t.Fatalf("ValidateSecrets() error = %v", err)
				}
				return
			}
			if err == nil || !strings.Contains(err.Error(), tt.wantErr) {
				t.Fatalf("ValidateSecrets() error = %v, want it to contain %q", err, tt.wantErr)
			}
		})
	}
}

func TestListSettings(t *testing.T) {
	cfg := Config{
		HostDomain:     " https://a.example/ ,,https://b.example",
		TrustedProxies: "10.0.0.1, 10.1.0.0/16 ",
	}
	if got, want := cfg.AllowedOrigins(), []string{"https://a.example", "https://b.example"}; !reflect.DeepEqual(got, want) {
		t.Errorf("AllowedOrigins() = %v, want %v", got, want)
	}
	if got, want := cfg.TrustedProxyList(), []string{"10.0.0.1", "10.1.0.0/16"}; !reflect.DeepEqual(got, want) {
		t.Errorf("TrustedProxyList() = %v, want %v", got, want)
	}
	if got := (Config{}).AllowedOrigins(); got != nil {
		t.Errorf("empty AllowedOrigins() = %v, want none", got)
	}
}

func TestDefaults(t *testing.T) {
	if got := (Config{}).PostgresSslMode(); got != "require" {
		t.Errorf("default PostgresSslMode() = %q, want require", got)
	}
	if got := (Config{DbSslMode: "disable"}).PostgresSslMode(); got != "disable" {
		t.Errorf("PostgresSslMode() = %q, want disable", got)
	}
	if level, err := (Config{}).ZerologLevel(); err != nil || level.String() != "info" {
		t.Errorf("default ZerologLevel() = %v, %v; want info", level, err)
	}
	if level, err := (Config{LogLevel: "DEBUG"}).ZerologLevel(); err != nil || level.String() != "debug" {
		t.Errorf("ZerologLevel(DEBUG) = %v, %v; want debug", level, err)
	}
	if _, err := (Config{LogLevel: "loud"}).ZerologLevel(); err == nil {
		t.Error("ZerologLevel(loud) accepted an invalid level")
	}
}
