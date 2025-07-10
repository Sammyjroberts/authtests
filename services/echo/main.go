package main

import (
	"context"
	"net/http"
	"os"
	"time"

	"echo/middleware"
	"echo/providers"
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
func NewEcho(keto *providers.KetoClient, logger *zap.Logger) *echo.Echo {
	e := echo.New()

	// Public routes (no auth required)
	e.GET("/ping", func(c echo.Context) error {
		return c.JSON(http.StatusOK, map[string]string{"message": "pong"})
	})

	// Auth check endpoint that redirects to frontend
	e.GET("/auth-check", func(c echo.Context) error {
		// This endpoint is used to trigger authentication
		// After auth, it redirects to the frontend
		return c.Redirect(http.StatusFound, "http://localhost:5173")
	})

	// echo every request back to the caller (public)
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

	// Protected routes - Files namespace
	filesGroup := e.Group("/files")

	// View files - requires "view" permission
	filesGroup.GET("/:id", func(c echo.Context) error {
		fileID := c.Param("id")
		return c.JSON(http.StatusOK, map[string]any{
			"message": "File retrieved successfully",
			"file_id": fileID,
			"action":  "view",
		})
	}, middleware.RequirePermission(keto, logger, middleware.AuthConfig{
		Namespace: "files",
		Relation:  "viewers",
	}))

	// Edit files - requires "edit" permission
	filesGroup.PUT("/:id", func(c echo.Context) error {
		fileID := c.Param("id")
		var body map[string]any
		_ = c.Bind(&body)

		return c.JSON(http.StatusOK, map[string]any{
			"message": "File updated successfully",
			"file_id": fileID,
			"action":  "edit",
			"data":    body,
		})
	}, middleware.RequirePermission(keto, logger, middleware.AuthConfig{
		Namespace: "files",
		Relation:  "owners",
	}))

	// Delete files - requires "delete" permission
	filesGroup.DELETE("/:id", func(c echo.Context) error {
		fileID := c.Param("id")
		return c.JSON(http.StatusOK, map[string]any{
			"message": "File deleted successfully",
			"file_id": fileID,
			"action":  "delete",
		})
	}, middleware.RequirePermission(keto, logger, middleware.AuthConfig{
		Namespace: "files",
		Relation:  "owners",
	}))

	// Protected routes - Groups namespace
	groupsGroup := e.Group("/groups")

	// View groups - requires "view" permission
	groupsGroup.GET("/:id", func(c echo.Context) error {
		groupID := c.Param("id")
		return c.JSON(http.StatusOK, map[string]any{
			"message": "Group retrieved successfully",
			"group_id": groupID,
			"action":   "view",
		})
	}, middleware.RequirePermission(keto, logger, middleware.AuthConfig{
		Namespace: "groups",
		Relation:  "members",
	}))

	// Add member to group - requires "add_member" permission
	groupsGroup.POST("/:id/members", func(c echo.Context) error {
		groupID := c.Param("id")
		var body map[string]any
		_ = c.Bind(&body)

		return c.JSON(http.StatusOK, map[string]any{
			"message":  "Member added successfully",
			"group_id": groupID,
			"action":   "add_member",
			"member":   body,
		})
	}, middleware.RequirePermission(keto, logger, middleware.AuthConfig{
		Namespace: "groups",
		Relation:  "admins",
	}))

	// Organizations namespace
	orgsGroup := e.Group("/organizations")

	// View organization - requires "view" permission
	orgsGroup.GET("/:id", func(c echo.Context) error {
		orgID := c.Param("id")
		return c.JSON(http.StatusOK, map[string]any{
			"message": "Organization retrieved successfully",
			"org_id":  orgID,
			"action":  "view",
		})
	}, middleware.RequirePermission(keto, logger, middleware.AuthConfig{
		Namespace: "organizations",
		Relation:  "members",
	}))

	// Permission management endpoints
	permsGroup := e.Group("/permissions")

	// Check permission (public but requires auth headers)
	permsGroup.POST("/check", func(c echo.Context) error {
		var req struct {
			Namespace string `json:"namespace"`
			Object    string `json:"object"`
			Relation  string `json:"relation"`
		}

		if err := c.Bind(&req); err != nil {
			return c.JSON(http.StatusBadRequest, map[string]string{"error": "invalid request"})
		}

		userID := middleware.GetUserIDFromContext(c)
		if userID == "" {
			return c.JSON(http.StatusUnauthorized, map[string]string{"error": "no user ID found"})
		}

		allowed, err := keto.CheckPermission(c.Request().Context(), req.Namespace, req.Object, req.Relation, userID)
		if err != nil {
			return c.JSON(http.StatusInternalServerError, map[string]string{"error": "permission check failed"})
		}

		return c.JSON(http.StatusOK, map[string]any{
			"allowed":   allowed,
			"namespace": req.Namespace,
			"object":    req.Object,
			"relation":  req.Relation,
			"subject":   userID,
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
			providers.NewKetoClient,
			NewEcho,
		),
		fx.Invoke(startHTTP),
	).Run()
}
