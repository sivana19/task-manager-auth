// Package middleware holds functions that run BEFORE your
// actual handlers, to check something and either let the
// request continue or block it early.
package middleware

import (
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
)

// In a real production app, this secret would come from an
// environment variable (same idea as MONGODB_URI) - never
// hardcoded and never committed to GitHub. It's hardcoded
// here only to keep this learning project simple to run.
// See the README for how to move this to an env variable.
var jwtSecret = []byte("replace-this-with-a-long-random-secret-in-production")

// Claims is the data we embed INSIDE the token itself. Since
// JWTs are signed (not encrypted), anyone can technically read
// these fields - never put a password or anything truly secret
// in here. UserID/Username/Role are safe and useful to have
// available on every request without a database lookup.
type Claims struct {
	UserID   int    `json:"user_id"`
	Username string `json:"username"`
	Role     string `json:"role"`
	jwt.RegisteredClaims
}

// GenerateToken creates a signed JWT for a user who just
// logged in successfully. The token expires after 24 hours -
// after that, they'd need to log in again.
func GenerateToken(userID int, username string, role string) (string, error) {
	claims := Claims{
		UserID:   userID,
		Username: username,
		Role:     role,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(24 * time.Hour)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString(jwtSecret)
}

// AuthRequired is middleware that checks for a valid JWT on
// every request to a protected route. It expects a header like:
//
//	Authorization: Bearer <token>
//
// If the token is missing, malformed, or expired, the request
// is stopped here with a 401 - the actual handler never runs.
// If it's valid, the user's claims are stored on the context
// so later handlers (and AdminRequired) can read them.
func AuthRequired() gin.HandlerFunc {
	return func(c *gin.Context) {
		header := c.GetHeader("Authorization")
		if header == "" {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "missing Authorization header"})
			c.Abort() // stops the request here - the real handler never runs
			return
		}

		parts := strings.SplitN(header, " ", 2)
		if len(parts) != 2 || parts[0] != "Bearer" {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Authorization header must be: Bearer <token>"})
			c.Abort()
			return
		}
		tokenString := parts[1]

		claims := &Claims{}
		token, err := jwt.ParseWithClaims(tokenString, claims, func(t *jwt.Token) (interface{}, error) {
			return jwtSecret, nil
		})
		if err != nil || !token.Valid {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid or expired token"})
			c.Abort()
			return
		}

		// Make the user's identity available to every handler
		// downstream, so they don't need to re-parse the token.
		c.Set("userID", claims.UserID)
		c.Set("username", claims.Username)
		c.Set("role", claims.Role)

		c.Next() // let the request continue to the actual handler
	}
}

// AdminRequired must run AFTER AuthRequired (it relies on
// "role" already being set on the context). It adds a second
// check on top: authenticated is not enough, you must also be
// an admin.
func AdminRequired() gin.HandlerFunc {
	return func(c *gin.Context) {
		role, exists := c.Get("role")
		if !exists || role != "admin" {
			c.JSON(http.StatusForbidden, gin.H{"error": "admin access required"})
			c.Abort()
			return
		}
		c.Next()
	}
}
