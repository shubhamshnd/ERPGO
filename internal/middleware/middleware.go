package middleware

import (
	"fmt"
	"log"
	"net/http"
	"strconv"
	"time"

	"github.com/gin-contrib/sessions"
	"github.com/gin-contrib/sessions/cookie"
	"github.com/gin-gonic/gin"
)

// CORS middleware for handling cross-origin requests
func CORS() gin.HandlerFunc {
	return gin.HandlerFunc(func(c *gin.Context) {
		c.Header("Access-Control-Allow-Origin", "*")
		c.Header("Access-Control-Allow-Credentials", "true")
		c.Header("Access-Control-Allow-Headers", "Content-Type, Content-Length, Accept-Encoding, X-CSRF-Token, Authorization, accept, origin, Cache-Control, X-Requested-With")
		c.Header("Access-Control-Allow-Methods", "POST, OPTIONS, GET, PUT, DELETE, PATCH")

		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(204)
			return
		}

		c.Next()
	})
}

// RequestLogger logs all HTTP requests
func RequestLogger() gin.HandlerFunc {
	return gin.LoggerWithFormatter(func(param gin.LogFormatterParams) string {
		return fmt.Sprintf("%s - [%s] \"%s %s %s %d %s \"%s\" %s\"\n",
			param.ClientIP,
			param.TimeStamp.Format(time.RFC1123),
			param.Method,
			param.Path,
			param.Request.Proto,
			param.StatusCode,
			param.Latency,
			param.Request.UserAgent(),
			param.ErrorMessage,
		)
	})
}

// SessionStore creates a session store
func SessionStore(secretKey string) sessions.Store {
	store := cookie.NewStore([]byte(secretKey))
	store.Options(sessions.Options{
		Path:     "/",
		MaxAge:   86400 * 7, // 7 days
		HttpOnly: true,
		Secure:   false, // Set to true in production with HTTPS
		SameSite: http.SameSiteLaxMode,
	})
	return store
}

// AuthRequired middleware checks if user is authenticated
func AuthRequired() gin.HandlerFunc {
	return func(c *gin.Context) {
		session := sessions.Default(c)
		userID := session.Get("user_id")
		
		if userID == nil {
			if isAPIRequest(c) {
				c.JSON(http.StatusUnauthorized, gin.H{
					"error":   "Unauthorized",
					"message": "Authentication required",
				})
			} else {
				c.Redirect(http.StatusFound, "/login")
			}
			c.Abort()
			return
		}

		// Convert userID to uint and set in context
		if userIDStr, ok := userID.(string); ok {
			if id, err := strconv.ParseUint(userIDStr, 10, 32); err == nil {
				c.Set("user_id", uint(id))
			}
		} else if userIDInt, ok := userID.(int); ok {
			c.Set("user_id", uint(userIDInt))
		} else if userIDUint, ok := userID.(uint); ok {
			c.Set("user_id", userIDUint)
		}

		// Set other user session data
		c.Set("username", session.Get("username"))
		c.Set("is_admin", session.Get("is_admin"))
		c.Set("session_id", session.Get("session_id"))

		c.Next()
	}
}

// AdminRequired middleware checks if user is an admin
func AdminRequired() gin.HandlerFunc {
	return func(c *gin.Context) {
		isAdmin, exists := c.Get("is_admin")
		if !exists || !isAdmin.(bool) {
			if isAPIRequest(c) {
				c.JSON(http.StatusForbidden, gin.H{
					"error":   "Forbidden",
					"message": "Admin access required",
				})
			} else {
				c.HTML(http.StatusForbidden, "error.html", gin.H{
					"title":   "Access Denied",
					"message": "Admin access required",
				})
			}
			c.Abort()
			return
		}
		c.Next()
	}
}

// SetUserContext middleware enriches context with user information
func SetUserContext() gin.HandlerFunc {
	return func(c *gin.Context) {
		session := sessions.Default(c)
		
		// Set user context data
		c.Set("user_id", session.Get("user_id"))
		c.Set("username", session.Get("username"))
		c.Set("is_admin", session.Get("is_admin"))
		c.Set("full_name", session.Get("full_name"))
		c.Set("session_id", session.Get("session_id"))
		
		c.Next()
	}
}

// RateLimiter creates a simple rate limiting middleware
func RateLimiter(requestsPerMinute int) gin.HandlerFunc {
	clients := make(map[string][]time.Time)
	
	return func(c *gin.Context) {
		clientIP := c.ClientIP()
		now := time.Now()
		
		// Clean old requests (older than 1 minute)
		if requests, exists := clients[clientIP]; exists {
			var validRequests []time.Time
			for _, reqTime := range requests {
				if now.Sub(reqTime) < time.Minute {
					validRequests = append(validRequests, reqTime)
				}
			}
			clients[clientIP] = validRequests
		}
		
		// Check if rate limit exceeded
		if len(clients[clientIP]) >= requestsPerMinute {
			c.JSON(http.StatusTooManyRequests, gin.H{
				"error":   "Rate limit exceeded",
				"message": "Too many requests, please try again later",
			})
			c.Abort()
			return
		}
		
		// Add current request
		clients[clientIP] = append(clients[clientIP], now)
		
		c.Next()
	}
}

// SecurityHeaders adds security headers to responses
func SecurityHeaders() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Header("X-Content-Type-Options", "nosniff")
		c.Header("X-Frame-Options", "DENY")
		c.Header("X-XSS-Protection", "1; mode=block")
		c.Header("Referrer-Policy", "strict-origin-when-cross-origin")
		c.Header("Content-Security-Policy", "default-src 'self'; script-src 'self' 'unsafe-inline' https://openui5.hana.ondemand.com; style-src 'self' 'unsafe-inline' https://openui5.hana.ondemand.com; font-src 'self' https://openui5.hana.ondemand.com")
		
		c.Next()
	}
}

// RecoveryMiddleware handles panics gracefully
func RecoveryMiddleware() gin.HandlerFunc {
	return gin.CustomRecovery(func(c *gin.Context, recovered interface{}) {
		log.Printf("Panic recovered: %v", recovered)
		
		if isAPIRequest(c) {
			c.JSON(http.StatusInternalServerError, gin.H{
				"error":   "Internal Server Error",
				"message": "An unexpected error occurred",
			})
		} else {
			c.HTML(http.StatusInternalServerError, "error.html", gin.H{
				"title":   "System Error",
				"message": "An unexpected error occurred. Please try again.",
			})
		}
	})
}

// AuditLogger middleware logs user actions for audit trail
func AuditLogger() gin.HandlerFunc {
	return func(c *gin.Context) {
		// Skip logging for static files and health checks
		if shouldSkipAudit(c.Request.URL.Path) {
			c.Next()
			return
		}

		start := time.Now()
		c.Next()
		
		// Log the request after it's processed
		go func() {
			userID, _ := c.Get("user_id")
			username, _ := c.Get("username")
			
			log.Printf("AUDIT: User %v (%v) %s %s - Status: %d - Duration: %v - IP: %s",
				userID, username, c.Request.Method, c.Request.URL.Path,
				c.Writer.Status(), time.Since(start), c.ClientIP())
		}()
	}
}

// EntityPermissionCheck middleware validates entity-level permissions
func EntityPermissionCheck(action string) gin.HandlerFunc {
	return func(c *gin.Context) {
		entityCode := c.Param("entity")
		if entityCode == "" {
			c.Next()
			return
		}

		_, exists := c.Get("user_id")
		if !exists {
			c.JSON(http.StatusUnauthorized, gin.H{
				"error": "User not authenticated",
			})
			c.Abort()
			return
		}

		// TODO: Implement actual permission check with database
		// This would require database connection in middleware
		// For now, we'll implement this check in handlers
		
		c.Set("required_action", action)
		c.Next()
	}
}

// ContentType middleware ensures proper content type for API requests
func ContentType() gin.HandlerFunc {
	return func(c *gin.Context) {
		if isAPIRequest(c) && c.Request.Method != "GET" {
			contentType := c.GetHeader("Content-Type")
			if contentType != "" && contentType != "application/json" {
				c.JSON(http.StatusUnsupportedMediaType, gin.H{
					"error":   "Unsupported Media Type",
					"message": "Content-Type must be application/json",
				})
				c.Abort()
				return
			}
		}
		c.Next()
	}
}

// ValidateEntityExists middleware checks if entity exists and is active
func ValidateEntityExists() gin.HandlerFunc {
	return func(c *gin.Context) {
		entityCode := c.Param("entity")
		if entityCode == "" {
			c.Next()
			return
		}

		// TODO: Implement entity validation with database
		// This would require database connection in middleware
		// For now, we'll implement this check in handlers
		
		c.Set("entity_code", entityCode)
		c.Next()
	}
}

// Helper functions

// isAPIRequest checks if the request is for API endpoints
func isAPIRequest(c *gin.Context) bool {
	return c.Request.URL.Path[:4] == "/api" || 
		   c.GetHeader("Accept") == "application/json" ||
		   c.GetHeader("Content-Type") == "application/json"
}

// shouldSkipAudit determines if a request should be excluded from audit logging
func shouldSkipAudit(path string) bool {
	skipPaths := []string{
		"/static/",
		"/favicon.ico",
		"/health",
		"/ping",
		"/metrics",
	}
	
	for _, skipPath := range skipPaths {
		if len(path) >= len(skipPath) && path[:len(skipPath)] == skipPath {
			return true
		}
	}
	
	return false
}

// GetUserID safely extracts user ID from context
func GetUserID(c *gin.Context) (uint, bool) {
	userID, exists := c.Get("user_id")
	if !exists {
		return 0, false
	}
	
	if id, ok := userID.(uint); ok {
		return id, true
	}
	
	return 0, false
}

// GetSessionID safely extracts session ID from context
func GetSessionID(c *gin.Context) string {
	sessionID, exists := c.Get("session_id")
	if !exists {
		return ""
	}
	
	if id, ok := sessionID.(string); ok {
		return id
	}
	
	return ""
}

// IsAdmin checks if current user is admin
func IsAdmin(c *gin.Context) bool {
	isAdmin, exists := c.Get("is_admin")
	if !exists {
		return false
	}
	
	if admin, ok := isAdmin.(bool); ok {
		return admin
	}
	
	return false
}