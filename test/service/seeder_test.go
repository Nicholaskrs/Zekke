package service_test

import (
	"strings"
	"testing"

	"template-go/base/helpers"
	"template-go/core/database"
	"template-go/core/telemetry/logger"
	"template-go/data/model"
	"template-go/test/fixture"
)

type seedTestLogger struct {
	logger.Logger
	warnings []string
}

type seedWarning struct {
	logger.Log
	parent *seedTestLogger
}

func (l *seedTestLogger) WarnNoTrace() logger.Log {
	return &seedWarning{Log: l.Logger.WarnNoTrace(), parent: l}
}

func (l *seedWarning) Msg(message string) {
	l.parent.warnings = append(l.parent.warnings, message)
}

func TestSeedAdministratorPassword(t *testing.T) {
	tests := []struct {
		name, configured, password string
		warn                       bool
	}{
		{name: "default when empty", password: "toor", warn: true},
		{name: "explicit default", configured: "toor", password: "toor", warn: true},
		{name: "custom password", configured: "custom-password", password: "custom-password"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			db, cfg := fixture.NewTestDatabase(t)
			cfg.SeedAdminPassword = tt.configured
			log := &seedTestLogger{Logger: logger.NewZerologLogger("seed-test")}
			engine := database.NewEngine(&cfg)
			if err := engine.SeedModels(log, db, &cfg); err != nil {
				t.Fatal(err)
			}
			if (len(log.warnings) > 0) != tt.warn {
				t.Fatalf("warnings = %v, want warning: %v", log.warnings, tt.warn)
			}
			if tt.warn && (!strings.Contains(log.warnings[0], "SEED_ADMIN_PASSWORD") || !strings.Contains(log.warnings[0], "production")) {
				t.Errorf("warning does not explain production risk: %q", log.warnings[0])
			}

			var user model.User
			if err := db.Where("username = ?", "superuser").First(&user).Error; err != nil {
				t.Fatal(err)
			}
			if !helpers.VerifyPassword(tt.password, user.Password) {
				t.Fatal("seeded password does not match configured or default password")
			}
			oldHash := user.Password
			cfg.SeedAdminPassword = "replacement-password"
			if err := engine.SeedModels(log, db, &cfg); err != nil {
				t.Fatal(err)
			}
			if err := db.Where("username = ?", "superuser").First(&user).Error; err != nil {
				t.Fatal(err)
			}
			if user.Password != oldHash || !helpers.VerifyPassword(tt.password, user.Password) {
				t.Fatal("reseeding changed the existing administrator password")
			}
		})
	}
}

func TestSeedRejectsPasswordAdminLoginCannotAccept(t *testing.T) {
	db, cfg := fixture.NewTestDatabase(t)
	cfg.SeedAdminPassword = "password-\u00e9"
	log := logger.NewZerologLogger("seed-test")
	if err := database.NewEngine(&cfg).SeedModels(log, db, &cfg); err == nil {
		t.Fatal("expected a non-ASCII seed password to be rejected")
	}
	var count int64
	if err := db.Model(&model.User{}).Count(&count).Error; err != nil {
		t.Fatal(err)
	}
	if count != 0 {
		t.Fatal("invalid seed password created a user")
	}
}
