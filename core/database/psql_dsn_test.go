package database

import (
	"regexp"
	"testing"
	"time"

	"template-go/util/config"

	"github.com/jackc/pgx/v5/pgconn"
)

// gormTimeZoneMatcher is the regex gorm.io/driver/postgres uses to read the
// TimeZone from the DSN before passing it to time.LoadLocation.
var gormTimeZoneMatcher = regexp.MustCompile("(time_zone|TimeZone|timezone)=(.*?)($|&| )")

func TestPostgresDSN(t *testing.T) {
	for _, timezone := range []string{"Asia/Jakarta", "Etc/GMT+7", "UTC"} {
		t.Run(timezone, func(t *testing.T) {
			cfg := config.Config{
				DbHost:     "db.local",
				DbPort:     "5433",
				DbUser:     "app user",
				DbPassword: `p@ss w'o\rd=&%2F`,
				DbSslMode:  "disable",
				DbTimezone: timezone,
			}
			dsn := PostgresDSN(cfg, "zekke")

			// The driver reads every value back unchanged.
			parsed, err := pgconn.ParseConfig(dsn)
			if err != nil {
				t.Fatalf("pgconn.ParseConfig(%q) error = %v", dsn, err)
			}
			if parsed.Host != "db.local" || parsed.Port != 5433 || parsed.Database != "zekke" {
				t.Errorf("host/port/db = %s/%d/%s", parsed.Host, parsed.Port, parsed.Database)
			}
			if parsed.User != cfg.DbUser || parsed.Password != cfg.DbPassword {
				t.Errorf("user/password = %q/%q, want %q/%q", parsed.User, parsed.Password, cfg.DbUser, cfg.DbPassword)
			}
			if got := parsed.RuntimeParams["TimeZone"]; got != timezone {
				t.Errorf("TimeZone runtime param = %q, want %q", got, timezone)
			}

			// GORM's own timezone extraction must yield a loadable zone.
			match := gormTimeZoneMatcher.FindStringSubmatch(dsn)
			if len(match) < 3 || match[2] != timezone {
				t.Fatalf("GORM reads TimeZone %q from %q, want %q", match, dsn, timezone)
			}
			if _, err := time.LoadLocation(match[2]); err != nil {
				t.Fatalf("time.LoadLocation(%q) error = %v", match[2], err)
			}
		})
	}
}

func TestPostgresDSN_OmitsEmptyTimeZone(t *testing.T) {
	dsn := PostgresDSN(config.Config{DbHost: "h", DbPort: "5432", DbUser: "u", DbPassword: "", DbSslMode: "disable"}, "d")
	if gormTimeZoneMatcher.MatchString(dsn) == true {
		t.Fatalf("DSN %q has a TimeZone although none is configured", dsn)
	}
	if _, err := pgconn.ParseConfig(dsn); err != nil {
		t.Fatalf("pgconn.ParseConfig(%q) error = %v", dsn, err)
	}
}
