package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoadSeedAdminPassword(t *testing.T) {
	tests := []struct {
		name, file, env, want string
		setEnv                bool
	}{
		{name: "missing", file: "DB_DRIVER=postgres\n"},
		{name: "file", file: "SEED_ADMIN_PASSWORD=file-password\n", want: "file-password"},
		{name: "environment without file key", file: "DB_DRIVER=postgres\n", env: "env-password", setEnv: true, want: "env-password"},
		{name: "environment overrides file", file: "SEED_ADMIN_PASSWORD=file-password\n", env: "env-password", setEnv: true, want: "env-password"},
		{name: "empty environment overrides file", file: "SEED_ADMIN_PASSWORD=file-password\n", setEnv: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Setenv("SEED_ADMIN_PASSWORD", tt.env)
			if !tt.setEnv {
				if err := os.Unsetenv("SEED_ADMIN_PASSWORD"); err != nil {
					t.Fatal(err)
				}
			}
			dir := t.TempDir()
			if err := os.WriteFile(filepath.Join(dir, "config.env"), []byte(tt.file), 0600); err != nil {
				t.Fatal(err)
			}
			cfg, err := LoadConfig(dir)
			if err != nil {
				t.Fatal(err)
			}
			if cfg.SeedAdminPassword != tt.want {
				t.Errorf("seed password = %q, want %q", cfg.SeedAdminPassword, tt.want)
			}
		})
	}
}
