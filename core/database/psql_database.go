package database

import (
	"fmt"
	"strings"
	customLog "template-go/core/telemetry/logger"
	"template-go/data/model"
	"template-go/util/config"
	"template-go/util/logtrace"
	"time"

	"github.com/google/uuid"
	"gorm.io/driver/postgres"

	"gorm.io/gorm"
	"gorm.io/gorm/logger"
	"gorm.io/plugin/opentelemetry/tracing"
)

var _ Database = (*PsqlDatabase)(nil)

type PsqlDatabase struct{}

// SetupModels only handles the connection + pool config.
// It no longer runs migrations or seeding automatically.
func (*PsqlDatabase) SetupModels(log customLog.Logger, config *config.Config) *gorm.DB {
	var err error
	var DB *gorm.DB
	trace := &logtrace.LogTrace{
		TraceId: uuid.New().String(),
	}

	// Build a URL DSN so special characters in the credentials are escaped.
	connName := PostgresDSN(*config, config.DbName)

	gormConfig := &gorm.Config{
		SkipDefaultTransaction: true,
	}
	if config.LogType == "1" {
		gormConfig.Logger = logger.Default.LogMode(logger.Info)
	}

	DB, err = gorm.Open(postgres.Open(connName), gormConfig)
	if err != nil {
		log.PanicNoTrace().Msg("Failed to connect to database!")
		panic("Failed to connect to database!")
	}

	if err := DB.Use(tracing.NewPlugin()); err != nil {
		log.WarnNoTrace().Msg(fmt.Sprintf("Failed to attach telemetry plugin: %v", err))
	}

	sqlDB, err := DB.DB()
	if err != nil {
		log.FatalErr(trace, err).Msg("failed to get PSQL DB")
		panic("Get SQL DB failed")
	}

	sqlDB.SetMaxOpenConns(config.DbMaxOpenConns)
	sqlDB.SetMaxIdleConns(config.DbMaxIdleConns)
	sqlDB.SetConnMaxLifetime(15 * time.Minute)

	return DB
}

// MigrateModels runs AutoMigrate. Call this explicitly via the migrate command.
func (*PsqlDatabase) MigrateModels(log customLog.Logger, DB *gorm.DB) error {
	trace := &logtrace.LogTrace{TraceId: uuid.New().String()}

	err := DB.AutoMigrate(
		&model.FcmToken{},
		&model.User{},
		&model.Role{},
		&model.RefreshToken{},
		&model.PrivilegeGroup{},
		&model.UserPrivilegeGroup{},
		&model.Privilege{},
		&model.PrivilegeGroupPrivilege{},
	)
	if err != nil {
		log.ErrorErr(trace, err).Msg("Migration Failed")
		return err
	}
	return nil
}

// SeedModels runs the seeder. Call this explicitly via the seed command.
func (*PsqlDatabase) SeedModels(log customLog.Logger, DB *gorm.DB, cfg *config.Config) error {
	trace := &logtrace.LogTrace{TraceId: uuid.New().String()}

	if err := initSeeder(DB, cfg.SeedAdminPassword, log); err != nil {
		log.ErrorErr(trace, err).Msg("init Seeder failed")
		return err
	}
	return nil
}

// PostgresDSN returns a keyword/value connection string (host=... port=...) for
// the given database. It is not a URL on purpose: GORM's postgres dialector reads
// TimeZone from the raw DSN with a regex and passes it to time.LoadLocation
// without unescaping, so a URL-encoded "Asia%2FJakarta" fails to load.
func PostgresDSN(cfg config.Config, dbName string) string {
	params := [][2]string{
		{"host", cfg.DbHost},
		{"port", cfg.DbPort},
		{"user", cfg.DbUser},
		{"password", cfg.DbPassword},
		{"dbname", dbName},
		{"sslmode", cfg.PostgresSslMode()},
	}
	// Omit an empty TimeZone: GORM would read the quoted '' as the zone name.
	if cfg.DbTimezone != "" {
		params = append(params, [2]string{"TimeZone", cfg.DbTimezone})
	}

	parts := make([]string, 0, len(params))
	for _, p := range params {
		parts = append(parts, p[0]+"="+quoteDSNValue(p[1]))
	}
	return strings.Join(parts, " ")
}

// quoteDSNValue quotes a keyword/value DSN value when libpq requires it: empty
// values and values with whitespace, quotes or backslashes.
func quoteDSNValue(value string) string {
	if value != "" && strings.ContainsAny(value, " \t\n\r'\\") == false {
		return value
	}
	escaped := strings.NewReplacer(`\`, `\\`, `'`, `\'`).Replace(value)
	return "'" + escaped + "'"
}
