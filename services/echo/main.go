package main

import (
	"context"
	"net/http"
	"os"
	"time"

	"github.com/labstack/echo/v4"
	"go.uber.org/fx"
	"go.uber.org/zap"
)

// --- Providers -------------------------------------------------------------

// NewLogger returns a production‑ready zap logger.
func NewLogger() (*zap.Logger, error) {
	return zap.NewProduction()
}

// NewEcho sets up the Echo engine and basic routes.
func NewEcho() *echo.Echo {
	e := echo.New()

	// health‑check
	e.GET("/ping", func(c echo.Context) error {
		return c.JSON(http.StatusOK, map[string]string{"message": "pong"})
	})

	// echo every request back to the caller
	e.Any("/echo", func(c echo.Context) error {
		var body map[string]any
		// Ignore bind errors for non‑JSON payloads.
		_ = c.Bind(&body)

		return c.JSON(http.StatusOK, map[string]any{
			"method":  c.Request().Method,
			"path":    c.Path(),
			"headers": c.Request().Header,
			"query":   c.QueryParams(),
			"body":    body,
		})
	})

	return e
}

// --- Lifecycle -------------------------------------------------------------

type serverParams struct {
	fx.In
	Lifecycle fx.Lifecycle
	Logger    *zap.Logger
	Echo      *echo.Echo
}

// startHTTP attaches the HTTP server to the Fx lifecycle.
func startHTTP(p serverParams) {
	srv := &http.Server{
		Addr:    ":" + env("PORT", "3001"),
		Handler: p.Echo,
	}

	p.Lifecycle.Append(fx.Hook{
		OnStart: func(ctx context.Context) error {
			go func() {
				if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
					p.Logger.Fatal("http server failed", zap.Error(err))
				}
			}()
			p.Logger.Info("HTTP server started", zap.String("addr", srv.Addr))
			return nil
		},
		OnStop: func(ctx context.Context) error {
			ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
			defer cancel()
			p.Logger.Info("Shutting down HTTP server")
			return srv.Shutdown(ctx)
		},
	})
}

// --- Helpers ---------------------------------------------------------------

func env(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}

// --- Entry‑point -----------------------------------------------------------

func main() {
	fx.New(
		fx.Provide(
			NewLogger,
			NewEcho,
		),
		fx.Invoke(startHTTP),
	).Run()
}
