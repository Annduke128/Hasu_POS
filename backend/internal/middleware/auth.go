package middleware

import (
    "context"
    "encoding/json"
    "net/http"
    "strings"

    "github.com/annduke/hasu-pos/backend/internal/auth"
)

// JWTAuth middleware verifies JWT access tokens from Authorization header
func JWTAuth(authService *auth.Service) func(http.Handler) http.Handler {
    return func(next http.Handler) http.Handler {
        return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
            // Extract token from Authorization: Bearer <token>
            authHeader := r.Header.Get("Authorization")
            if authHeader == "" {
                writeAuthError(w, http.StatusUnauthorized, "missing authorization header")
                return
            }

            parts := strings.SplitN(authHeader, " ", 2)
            if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") {
                writeAuthError(w, http.StatusUnauthorized, "invalid authorization format")
                return
            }

            tokenString := parts[1]
            if tokenString == "" {
                writeAuthError(w, http.StatusUnauthorized, "missing token")
                return
            }

            // Validate the token
            claims, err := authService.ValidateToken(tokenString)
            if err != nil {
                writeAuthError(w, http.StatusUnauthorized, "invalid or expired token")
                return
            }

            // Only accept access tokens (not refresh)
            if claims.TokenType != "access" {
                writeAuthError(w, http.StatusUnauthorized, "invalid token type")
                return
            }

            // Inject claims into context
            ctx := r.Context()
            ctx = context.WithValue(ctx, auth.ContextKeyAccountID, claims.AccountID)
            ctx = context.WithValue(ctx, auth.ContextKeyBranchID, claims.BranchID)
            ctx = context.WithValue(ctx, auth.ContextKeyRole, claims.Role)

            next.ServeHTTP(w, r.WithContext(ctx))
        })
    }
}

func writeAuthError(w http.ResponseWriter, status int, message string) {
    w.Header().Set("Content-Type", "application/json")
    w.WriteHeader(status)
    json.NewEncoder(w).Encode(map[string]string{"error": message})
}
