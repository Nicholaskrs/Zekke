package service_test

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"template-go/test/fixture"
)

func TestDatabaseCommandExitStatus(t *testing.T) {
	db, cfg := fixture.NewTestDatabase(t)
	dir := t.TempDir()
	binary := filepath.Join(dir, "zekke")
	build := exec.Command("go", "build", "-o", binary, "../..")
	if output, err := build.CombinedOutput(); err != nil {
		t.Fatalf("build command: %v\n%s", err, output)
	}
	configFile := "DB_DRIVER=postgres\nDB_USER=\nDB_PASSWORD=\nDB_NAME=\nDB_HOST=\nDB_PORT=\nDB_TIMEZONE=\n"
	if err := os.WriteFile(filepath.Join(dir, "config.env"), []byte(configFile), 0600); err != nil {
		t.Fatal(err)
	}
	run := func(args ...string) ([]byte, error) {
		cmd := exec.Command(binary, args...)
		cmd.Dir = dir
		cmd.Env = append(os.Environ(),
			"DB_DRIVER=postgres",
			"DB_USER="+cfg.DbUser,
			"DB_PASSWORD="+cfg.DbPassword,
			"DB_NAME="+cfg.DbName,
			"DB_HOST="+cfg.DbHost,
			"DB_PORT="+cfg.DbPort,
			"DB_TIMEZONE="+cfg.DbTimezone,
			"SEED_ADMIN_PASSWORD=command-test-password",
		)
		return cmd.CombinedOutput()
	}

	if output, err := run("migrate"); err != nil {
		t.Fatalf("successful migration exited with error: %v\n%s", err, output)
	}

	// Force a migration write and make new connections read-only.
	if err := db.Exec("ALTER TABLE roles RENAME TO roles_before_command_test").Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Exec(fmt.Sprintf(`ALTER DATABASE "%s" SET default_transaction_read_only = on`, cfg.DbName)).Error; err != nil {
		t.Fatal(err)
	}

	for _, tt := range []struct {
		name, failure string
		args          []string
	}{
		{name: "migration", args: []string{"migrate", "seed"}, failure: "migration failed"},
		{name: "seed", args: []string{"seed"}, failure: "seeding failed"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			output, err := run(tt.args...)
			var exitErr *exec.ExitError
			if !errors.As(err, &exitErr) || exitErr.ExitCode() != 1 {
				t.Fatalf("exit error = %v, want exit status 1\n%s", err, output)
			}
			if !strings.Contains(string(output), tt.failure) {
				t.Fatalf("output does not include %q:\n%s", tt.failure, output)
			}
			if tt.name == "migration" && strings.Contains(string(output), "seeding failed") {
				t.Fatalf("seed ran after migration failed:\n%s", output)
			}
		})
	}
}
