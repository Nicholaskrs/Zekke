package database

import (
	"fmt"
	"net"
	customLog "template-go/core/telemetry/logger"
	"template-go/data/model"
	"template-go/util/config"
	"template-go/util/logtrace"
	"time"
	_ "time/tzdata" // DB_TIMEZONE must load even on images without tzdata

	mysqlDriver "github.com/go-sql-driver/mysql"
	"github.com/google/uuid"

	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
	"gorm.io/plugin/opentelemetry/tracing"
)

var _ Database = (*MysqlDatabase)(nil)

type MysqlDatabase struct{}

// SetupModels only handles the connection + pool config.
func (*MysqlDatabase) SetupModels(log customLog.Logger, config *config.Config) *gorm.DB {
	var err error
	var DB *gorm.DB
	trace := &logtrace.LogTrace{
		TraceId: uuid.New().String(),
	}

	loc, err := time.LoadLocation(config.DbTimezone)
	if err != nil {
		log.FatalErr(trace, err).Msg("invalid DB_TIMEZONE")
		panic("invalid DB_TIMEZONE")
	}

	// Build the DSN with the driver's formatter so the password and the timezone
	// (e.g. "Asia/Jakarta", which contains a slash) are escaped correctly.
	dsn := mysqlDriver.Config{
		User:                 config.DbUser,
		Passwd:               config.DbPassword,
		Net:                  "tcp",
		Addr:                 net.JoinHostPort(config.DbHost, config.DbPort),
		DBName:               config.DbName,
		ParseTime:            true,
		Loc:                  loc,
		AllowNativePasswords: true,
	}
	connName := dsn.FormatDSN()

	gormConfig := &gorm.Config{
		SkipDefaultTransaction: true,
	}
	if config.LogType == "1" {
		gormConfig.Logger = logger.Default.LogMode(logger.Info)
	}

	DB, err = gorm.Open(mysql.Open(connName), gormConfig)
	if err != nil {
		log.PanicNoTrace().Msg("Failed to connect to database!")
		panic("Failed to connect to database!")
	}

	if err := DB.Use(tracing.NewPlugin()); err != nil {
		log.WarnNoTrace().Msg(fmt.Sprintf("Failed to attach telemetry plugin: %v", err))
	}

	sqlDB, err := DB.DB()
	if err != nil {
		log.FatalErr(trace, err).Msg("failed to get SQL DB")
		panic("Get SQL DB failed")
	}

	sqlDB.SetMaxOpenConns(config.DbMaxOpenConns)
	sqlDB.SetMaxIdleConns(config.DbMaxIdleConns)
	sqlDB.SetConnMaxLifetime(15 * time.Minute)

	return DB
}

// MigrateModels runs AutoMigrate. Call this explicitly via the migrate command.
func (*MysqlDatabase) MigrateModels(log customLog.Logger, DB *gorm.DB) error {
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
func (*MysqlDatabase) SeedModels(log customLog.Logger, DB *gorm.DB, cfg *config.Config) error {
	trace := &logtrace.LogTrace{TraceId: uuid.New().String()}

	if err := initSeeder(DB, cfg.SeedAdminPassword, log); err != nil {
		log.ErrorErr(trace, err).Msg("init Seeder failed")
		return err
	}
	return nil
}
