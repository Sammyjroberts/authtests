package middleware

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"

	"echo/providers"
	"github.com/labstack/echo/v4"
	"go.uber.org/zap"
)

type AuthConfig struct {
	Namespace string
	Object    string
	Relation  string
}

func RequirePermission(keto *providers.KetoClient, logger *zap.Logger, config AuthConfig) echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			userID := GetUserIDFromContext(c)
			if userID == "" {
				logger.Warn("No user ID found in request")
				return c.JSON(http.StatusUnauthorized, map[string]string{
					"error": "unauthorized",
				})
			}

			namespace := config.Namespace
			object := config.Object
			relation := config.Relation

			if object == "" {
				object = c.Param("id")
				if object == "" {
					object = c.Param("*")
				}
			}

			allowed, err := keto.CheckPermission(c.Request().Context(), namespace, object, relation, userID)
			if err != nil {
				logger.Error("Failed to check permission",
					zap.Error(err),
					zap.String("namespace", namespace),
					zap.String("object", object),
					zap.String("relation", relation),
					zap.String("user", userID))
				return c.JSON(http.StatusInternalServerError, map[string]string{
					"error": "permission check failed",
				})
			}

			// If the primary relation check fails, try checking if user is owner (for files)
			if !allowed && namespace == "files" && relation == "viewers" {
				allowed, err = keto.CheckPermission(c.Request().Context(), namespace, object, "owners", userID)
				if err != nil {
					logger.Error("Failed to check owner permission",
						zap.Error(err),
						zap.String("namespace", namespace),
						zap.String("object", object),
						zap.String("user", userID))
					return c.JSON(http.StatusInternalServerError, map[string]string{
						"error": "permission check failed",
					})
				}
			}

			if !allowed {
				logger.Warn("Permission denied",
					zap.String("namespace", namespace),
					zap.String("object", object),
					zap.String("relation", relation),
					zap.String("user", userID))
				return c.JSON(http.StatusForbidden, map[string]string{
					"error": "forbidden",
				})
			}

			logger.Debug("Permission granted",
				zap.String("namespace", namespace),
				zap.String("object", object),
				zap.String("relation", relation),
				zap.String("user", userID))

			return next(c)
		}
	}
}

func GetUserIDFromContext(c echo.Context) string {
	// Priority order for user identification:
	// 1. Extract subject from X-Userinfo (APISIX OIDC plugin format)
	// 2. Extract subject from X-Id-Token JWT (APISIX OIDC plugin format)  
	// 3. X-Auth-Request-Subject (traditional auth proxy format)
	// 4. X-Auth-Request-User (Kratos user ID)
	
	// Try to extract user ID from X-Userinfo header (base64 encoded JSON)
	userInfo := c.Request().Header.Get("X-Userinfo")
	if userInfo != "" {
		if decoded, err := base64.StdEncoding.DecodeString(userInfo); err == nil {
			var info map[string]interface{}
			if err := json.Unmarshal(decoded, &info); err == nil {
				if sub, ok := info["sub"].(string); ok && sub != "" {
					fmt.Printf("Found user ID from X-Userinfo: %s\n", sub)
					return sub
				}
			}
		}
	}
	
	// Try to extract user ID from X-Id-Token JWT
	idToken := c.Request().Header.Get("X-Id-Token")
	if idToken != "" {
		// Simple JWT parsing - split by dots and decode payload
		parts := strings.Split(idToken, ".")
		if len(parts) >= 2 {
			if decoded, err := base64.RawURLEncoding.DecodeString(parts[1]); err == nil {
				var payload map[string]interface{}
				if err := json.Unmarshal(decoded, &payload); err == nil {
					if sub, ok := payload["sub"].(string); ok && sub != "" {
						fmt.Printf("Found user ID from X-Id-Token: %s\n", sub)
						return sub
					}
				}
			}
		}
	}

	// Traditional auth proxy headers
	subject := c.Request().Header.Get("X-Auth-Request-Subject")
	if subject != "" {
		return subject
	}

	userID := c.Request().Header.Get("X-Auth-Request-User")
	if userID != "" {
		return userID
	}

	email := c.Request().Header.Get("X-Auth-Request-Email")
	if email != "" {
		return email
	}

	authHeader := c.Request().Header.Get("Authorization")
	if authHeader != "" && strings.HasPrefix(authHeader, "Bearer ") {
		return strings.TrimPrefix(authHeader, "Bearer ")
	}

	fmt.Printf("No user ID found in any header format\n")
	return ""
}