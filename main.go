package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"template-go/base/helpers"
	"template-go/core"
	"template-go/core/database"
	"template-go/core/telemetry/logger"
	"template-go/core/telemetry/metric"
	"template-go/core/telemetry/trace"
	"template-go/server/middleware"
	routes "template-go/server/router"
	"template-go/util/config"
	"time"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"github.com/rs/zerolog"
)

func main() {
	loadConfig, err := config.LoadConfig(".")
	if err != nil {
		log.Fatal("cannot load config:", err)
	}

	level, err := loadConfig.ZerologLevel()
	if err != nil {
		log.Fatal("invalid configuration: ", err)
	}
	zerolog.SetGlobalLevel(level)
	logger := logger.NewZerologLogger("Main")

	// Handle CLI subcommands: go run main.go  migrate | seed | migrate seed
	if args := os.Args[1:]; len(args) > 0 {
		if err := runCommands(args, loadConfig, logger, database.NewEngine(&loadConfig)); err != nil {
			logger.ErrorNoTrace().Msg(err.Error())
			os.Exit(1)
		}
		return
	}

	if err := runServer(loadConfig, logger); err != nil {
		logger.ErrorNoTrace().Msg(err.Error())
		os.Exit(1)
	}
}

// shutdownTimeout bounds how long in-flight requests get to finish on shutdown.
const shutdownTimeout = 15 * time.Second

// runServer starts the HTTP server and shuts it down gracefully on SIGINT/SIGTERM,
// letting in-flight requests finish and flushing traces before returning.
func runServer(loadConfig config.Config, logger logger.Logger) error {
	if err := loadConfig.ValidateSecrets(); err != nil {
		return fmt.Errorf("insecure configuration: %w", err)
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	shutdownTracing, err := trace.Init(ctx, loadConfig)
	if err != nil {
		return err
	}
	defer func() {
		flushCtx, cancel := context.WithTimeout(context.Background(), shutdownTimeout)
		defer cancel()
		if err := shutdownTracing(flushCtx); err != nil {
			logger.ErrorNoTrace().Msg("trace shutdown: " + err.Error())
		}
	}()

	metricsHandler, err := metric.Init(ctx, loadConfig)
	if err != nil {
		return err
	}

	db := database.NewEngine(&loadConfig).SetupModels(logger, &loadConfig)
	if sqlDB, err := db.DB(); err == nil {
		defer sqlDB.Close()
	}

	router := gin.New()
	// By default gin trusts X-Forwarded-For from any peer, so clients could spoof
	// their IP and escape per-IP rate limits. Trust only the configured proxies.
	if err := router.SetTrustedProxies(loadConfig.TrustedProxyList()); err != nil {
		return fmt.Errorf("invalid TRUSTED_PROXIES: %w", err)
	}
	router.Use(trace.GinHandler)
	router.Use(logger.RouterLogger())
	router.Use(metric.GinMiddleware())
	// Registered after the logger and metrics so a recovered panic is still
	// recorded by them as a 500 response.
	router.Use(middleware.Recovery(logger))

	// CORS is only enabled for the origins listed in HOST_DOMAIN. Authentication uses
	// the Authorization header (no cookies), so credentials are not allowed.
	if origins := loadConfig.AllowedOrigins(); len(origins) > 0 {
		router.Use(cors.New(cors.Config{
			AllowOrigins:     origins,
			AllowMethods:     []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"},
			AllowHeaders:     []string{"Origin", "Authorization", "Content-Type"},
			ExposeHeaders:    []string{"Content-Length"},
			AllowCredentials: false,
			MaxAge:           12 * time.Hour,
		}))
	} else {
		logger.WarnNoTrace().Msg("HOST_DOMAIN is empty: cross-origin browser requests are not allowed")
	}

	deps := core.InitClient(loadConfig, db)

	routes.RegisterRoutes(router, deps)
	metric.RegisterRoutes(router, metricsHandler, loadConfig)

	server := &http.Server{
		Addr:              loadConfig.ServerPort,
		Handler:           router,
		ReadHeaderTimeout: 10 * time.Second,
	}

	serveErr := make(chan error, 1)
	go func() {
		logger.InfoNoTrace().Msg("listening on " + loadConfig.ServerPort)
		serveErr <- server.ListenAndServe()
	}()

	select {
	case err := <-serveErr:
		if errors.Is(err, http.ErrServerClosed) == false {
			return fmt.Errorf("http server: %w", err)
		}
		return nil
	case <-ctx.Done():
		logger.InfoNoTrace().Msg("shutting down")
	}

	shutdownCtx, cancel := context.WithTimeout(context.Background(), shutdownTimeout)
	defer cancel()
	if err := server.Shutdown(shutdownCtx); err != nil {
		return fmt.Errorf("http server shutdown: %w", err)
	}
	return nil
}

// runCommands handles one-off DB operations (migrate/seed) without booting
// the full server, tracing, or metrics stack.
func runCommands(args []string, cfg config.Config, logger logger.Logger, engine database.Database) error {
	db := engine.SetupModels(logger, &cfg)

	for _, cmd := range args {
		switch cmd {
		case "migrate":
			if err := engine.MigrateModels(logger, db); err != nil {
				return helpers.Wrap(err)
			}
		case "seed":
			if err := engine.SeedModels(logger, db, &cfg); err != nil {
				return helpers.Wrap(err)
			}
		default:
			return helpers.Err(fmt.Sprintf("unknown command: %s", cmd))
		}
	}
	return nil
}
