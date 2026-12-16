package database_test

import (
	"context"
	"testing"
	"time"

	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/wait"

	"template-go/base/constants"
	appDatabase "template-go/core/database"
	"template-go/core/telemetry/logger"
	"template-go/data/model"
	permissionRepo "template-go/modules/permission/repository"
	permissionSvc "template-go/modules/permission/svc"
	userRepo "template-go/modules/user/repository"
	userSvc "template-go/modules/user/svc"
	"template-go/util/config"
	"template-go/util/logtrace"
)

// TestMySQL_MigrateSeedAndLogin runs the production migrations and seeder against a
// real MySQL server, with a timezone that contains a slash, and then logs the seeded
// administrator in. It guards the MySQL path, which the PostgreSQL service tests do
// not cover.
func TestMySQL_MigrateSeedAndLogin(t *testing.T) {
	if testing.Short() == true {
		t.Skip("starts a MySQL container")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Minute)
	defer cancel()

	container, err := testcontainers.GenericContainer(ctx, testcontainers.GenericContainerRequest{
		ContainerRequest: testcontainers.ContainerRequest{
			Image:        "mysql:8.4",
			ExposedPorts: []string{"3306/tcp"},
			Env: map[string]string{
				"MYSQL_DATABASE":      "zekke",
				"MYSQL_USER":          "zekke_test",
				"MYSQL_PASSWORD":      "zekke/test pass", // slash and space must be escaped in the DSN
				"MYSQL_ROOT_PASSWORD": "root",
			},
			WaitingFor: wait.ForLog("port: 3306  MySQL Community Server").WithStartupTimeout(150 * time.Second),
		},
		Started: true,
	})
	if err != nil {
		t.Fatalf("start MySQL container: %v", err)
	}
	t.Cleanup(func() { _ = container.Terminate(context.Background()) })

	host, err := container.Host(ctx)
	if err != nil {
		t.Fatal(err)
	}
	port, err := container.MappedPort(ctx, "3306/tcp")
	if err != nil {
		t.Fatal(err)
	}

	const seedPassword = "mysql-seed-password"
	cfg := config.Config{
		DbUser:            "zekke_test",
		DbPassword:        "zekke/test pass",
		DbHost:            host,
		DbPort:            port.Port(),
		DbName:            "zekke",
		DbDriver:          "mysql",
		DbTimezone:        "Asia/Jakarta",
		DbMaxOpenConns:    4,
		DbMaxIdleConns:    2,
		JwtSecret:         "mysql-test-secret-mysql-test-secret",
		JwtIssuer:         "zekke-mysql-test",
		SeedAdminPassword: seedPassword,
	}

	log := logger.NewZerologLogger("mysql-test")
	engine := appDatabase.NewEngine(&cfg)
	db := engine.SetupModels(log, &cfg)
	sqlDB, err := db.DB()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = sqlDB.Close() })

	// Migrations must succeed and be repeatable.
	for i := 0; i < 2; i++ {
		if err := engine.MigrateModels(log, db); err != nil {
			t.Fatalf("migrate (run %d): %v", i+1, err)
		}
	}
	if err := engine.SeedModels(log, db, &cfg); err != nil {
		t.Fatalf("seed: %v", err)
	}

	var admin model.User
	if err := db.Where("username = ?", "superuser").First(&admin).Error; err != nil {
		t.Fatalf("seeded superuser not found: %v", err)
	}
	if admin.Role != constants.RoleAdmin {
		t.Fatalf("superuser role = %q, want %q", admin.Role, constants.RoleAdmin)
	}

	permissionService := permissionSvc.NewPermissionAdminService(*permissionRepo.NewPermissionStorage(db))
	adminService := userSvc.NewUserAdminService(*userRepo.NewUserStorage(db), permissionService, cfg)

	login := adminService.LoginUserAdmin(ctx, &userSvc.LoginUserAdminIn{
		Trace:    &logtrace.LogTrace{TraceId: "mysql-test"},
		Username: "superuser",
		Password: seedPassword,
	})
	if login.Success == false {
		t.Fatalf("login failed: %d %s", login.ErrorCode, login.ErrorMessage)
	}

	refresh := adminService.Refresh(ctx, &userSvc.AdminRefreshIn{
		Trace:        &logtrace.LogTrace{TraceId: "mysql-test"},
		RefreshToken: login.RefreshToken,
	})
	if refresh.Success == false {
		t.Fatalf("refresh failed: %d %s", refresh.ErrorCode, refresh.ErrorMessage)
	}
}
