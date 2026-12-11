package main

import (
	"errors"
	"reflect"
	"template-go/core/telemetry/logger"
	"template-go/util/config"
	"testing"

	"gorm.io/gorm"
)

type commandTestDatabase struct {
	calls      []string
	migrateErr error
	seedErr    error
}

func (db *commandTestDatabase) SetupModels(_ logger.Logger, _ *config.Config) *gorm.DB {
	return nil
}

func (db *commandTestDatabase) MigrateModels(_ logger.Logger, _ *gorm.DB) error {
	db.calls = append(db.calls, "migrate")
	return db.migrateErr
}

func (db *commandTestDatabase) SeedModels(_ logger.Logger, _ *gorm.DB, _ *config.Config) error {
	db.calls = append(db.calls, "seed")
	return db.seedErr
}

func TestRunCommands(t *testing.T) {
	migrationErr := errors.New("migration error")
	seedingErr := errors.New("seeding error")
	tests := []struct {
		name                string
		args                []string
		migrateErr, seedErr error
		wantErr             error
		wantCalls           []string
		unknown             bool
	}{
		{name: "both succeed", args: []string{"migrate", "seed"}, wantCalls: []string{"migrate", "seed"}},
		{name: "migration stops seed", args: []string{"migrate", "seed"}, migrateErr: migrationErr, wantErr: migrationErr, wantCalls: []string{"migrate"}},
		{name: "seed stops migration", args: []string{"seed", "migrate"}, seedErr: seedingErr, wantErr: seedingErr, wantCalls: []string{"seed"}},
		{name: "seed fails after migration", args: []string{"migrate", "seed"}, seedErr: seedingErr, wantErr: seedingErr, wantCalls: []string{"migrate", "seed"}},
		{name: "unknown stops commands", args: []string{"unknown", "seed"}, unknown: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			db := &commandTestDatabase{migrateErr: tt.migrateErr, seedErr: tt.seedErr}
			err := runCommands(tt.args, config.Config{}, logger.NewZerologLogger("test"), db)
			if tt.unknown {
				if err == nil {
					t.Fatal("expected unknown command to fail")
				}
			} else if !errors.Is(err, tt.wantErr) {
				t.Fatalf("runCommands error = %v, want %v", err, tt.wantErr)
			}
			if !reflect.DeepEqual(db.calls, tt.wantCalls) {
				t.Errorf("commands executed = %v, want %v", db.calls, tt.wantCalls)
			}
		})
	}
}
