package config

import (
	"fmt"
	"os"
	"strings"

	"github.com/rs/zerolog"
	"github.com/spf13/viper"
)

type Config struct {
	DbUser                      string `mapstructure:"DB_USER"`
	DbPassword                  string `mapstructure:"DB_PASSWORD"`
	DbName                      string `mapstructure:"DB_NAME"`
	DbHost                      string `mapstructure:"DB_HOST"`
	DbPort                      string `mapstructure:"DB_PORT"`
	DbDriver                    string `mapstructure:"DB_DRIVER"`
	DbTimezone                  string `mapstructure:"DB_TIMEZONE"`
	DbSslMode                   string `mapstructure:"DB_SSLMODE"`
	DbMaxOpenConns              int    `mapstructure:"DB_MAX_OPEN_CONNS"`
	DbMaxIdleConns              int    `mapstructure:"DB_MAX_IDLE_CONNS"`
	RedisAddr                   string `mapstructure:"REDIS_ADDR"`
	RedisPort                   string `mapstructure:"REDIS_PORT"`
	RedisPassword               string `mapstructure:"REDIS_PASSWORD"`
	RedisUsername               string `mapstructure:"REDIS_USERNAME"`
	JwtSecret                   string `mapstructure:"JWT_SECRET"`
	JwtIssuer                   string `mapstructure:"JWT_ISSUER"`
	ApiKey                      string `mapstructure:"API_KEY"`
	SeedAdminPassword           string `mapstructure:"SEED_ADMIN_PASSWORD"`
	HostDomain                  string `mapstructure:"HOST_DOMAIN"`
	TrustedProxies              string `mapstructure:"TRUSTED_PROXIES"`
	ServerPort                  string `mapstructure:"SERVER_PORT"`
	LogType                     string `mapstructure:"LOG_TYPE"`
	LogLevel                    string `mapstructure:"LOG_LEVEL"`
	StorageRegion               string `mapstructure:"STORAGE_REGION"`
	StorageBucket               string `mapstructure:"STORAGE_BUCKET"`
	StorageBasePath             string `mapstructure:"STORAGE_BASE_PATH"`
	StorageBaseUrl              string `mapstructure:"STORAGE_BASE_URL"`
	OpenTelemetryMetricsEnabled bool   `mapstructure:"OTEL_METRICS_ENABLED"`
	OpenTelemetryTraceEndPoint  string `mapstructure:"OTEL_TRACE_ENDPOINT"`
}

func LoadConfig(path string) (config Config, err error) {
	v := viper.New()
	v.AddConfigPath(path)
	v.SetConfigName("config")
	v.SetConfigType("env")
	v.AutomaticEnv()

	if err = v.ReadInConfig(); err != nil {
		if _, ok := err.(viper.ConfigFileNotFoundError); ok {
			return config, fmt.Errorf(
				"config.env not found in %q: copy config.env.example to config.env and fill in the values",
				path,
			)
		}
		return config, fmt.Errorf("failed to read config: %w", err)
	}

	err = v.Unmarshal(&config)
	if password, ok := os.LookupEnv("SEED_ADMIN_PASSWORD"); ok {
		config.SeedAdminPassword = password
	}
	return config, err
}

const (
	minJwtSecretLength = 32
	minApiKeyLength    = 16
)

// knownWeakSecrets are values that have been published in this repository's
// example configuration or history and must never be used to sign tokens.
var knownWeakSecrets = map[string]bool{
	"secret":                                         true,
	"SECRETKEY123":                                   true,
	"replace-with-a-long-random-local-value":         true,
	"replace-with-a-random-local-value":              true,
	"change-me-to-a-random-32-byte-or-longer-secret": true,
	"change-me-to-a-random-api-key":                  true,
}

// ValidateSecrets reports an error when the JWT secret or API key is missing,
// too short, or a value that is known to be public. The server refuses to start
// with such values, because anyone who knows them can forge admin tokens.
func (c Config) ValidateSecrets() error {
	if err := validateSecret("JWT_SECRET", c.JwtSecret, minJwtSecretLength); err != nil {
		return err
	}
	return validateSecret("API_KEY", c.ApiKey, minApiKeyLength)
}

func validateSecret(name, value string, minLength int) error {
	switch {
	case value == "":
		return fmt.Errorf("%s is not set", name)
	case knownWeakSecrets[value]:
		return fmt.Errorf("%s uses a published example value; generate a new random secret", name)
	case len(value) < minLength:
		return fmt.Errorf("%s must be at least %d characters long", name, minLength)
	}
	return nil
}

// AllowedOrigins returns the CORS origins listed in HOST_DOMAIN (comma-separated).
func (c Config) AllowedOrigins() []string {
	var origins []string
	for _, origin := range strings.Split(c.HostDomain, ",") {
		if origin = strings.TrimSpace(origin); origin != "" {
			origins = append(origins, strings.TrimRight(origin, "/"))
		}
	}
	return origins
}

// PostgresSslMode returns DB_SSLMODE, defaulting to "require" so connections are
// encrypted unless explicitly disabled (for example for a local database).
func (c Config) PostgresSslMode() string {
	if c.DbSslMode == "" {
		return "require"
	}
	return c.DbSslMode
}

// ZerologLevel returns the configured LOG_LEVEL, defaulting to info.
func (c Config) ZerologLevel() (zerolog.Level, error) {
	if c.LogLevel == "" {
		return zerolog.InfoLevel, nil
	}
	level, err := zerolog.ParseLevel(strings.ToLower(c.LogLevel))
	if err != nil {
		return zerolog.NoLevel, fmt.Errorf("LOG_LEVEL %q is not a valid level", c.LogLevel)
	}
	return level, nil
}

// TrustedProxyList returns the proxies (IPs or CIDRs) in TRUSTED_PROXIES whose
// X-Forwarded-For header is trusted for the client IP. Empty means trust none.
func (c Config) TrustedProxyList() []string {
	var proxies []string
	for _, proxy := range strings.Split(c.TrustedProxies, ",") {
		if proxy = strings.TrimSpace(proxy); proxy != "" {
			proxies = append(proxies, proxy)
		}
	}
	return proxies
}
