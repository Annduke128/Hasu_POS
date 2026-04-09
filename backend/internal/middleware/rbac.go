package middleware

import (
	"net/http"
	"strings"

	"github.com/annduke/hasu-pos/backend/internal/auth"
	"github.com/go-chi/chi/v5"
)

// Role constants matching DB CHECK constraint
const (
	RoleBranchStaff   = "branch_staff"
	RoleBranchManager = "branch_manager"
	RoleHQAdmin       = "hq_admin"
)

// RequireRole restricts access to users with one of the specified roles.
// Must be placed after JWTAuth middleware.
func RequireRole(roles ...string) func(http.Handler) http.Handler {
	roleSet := make(map[string]bool, len(roles))
	for _, r := range roles {
		roleSet[r] = true
	}
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			role, ok := r.Context().Value(auth.ContextKeyRole).(string)
			if !ok || role == "" {
				writeAuthError(w, http.StatusUnauthorized, "unauthorized")
				return
			}
			if !roleSet[role] {
				writeAuthError(w, http.StatusForbidden, "insufficient permissions")
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}

// RequireHQ restricts access to hq_admin role only.
func RequireHQ(next http.Handler) http.Handler {
	return RequireRole(RoleHQAdmin)(next)
}

// RequireBranch restricts access to branch_staff or branch_manager.
func RequireBranch(next http.Handler) http.Handler {
	return RequireRole(RoleBranchStaff, RoleBranchManager)(next)
}

// BranchIsolation ensures branch users can only access their own branch data.
// For branch users: validates {branchID} URL param matches their branch_id from JWT.
// For HQ users: allows access to any branch.
// Must be placed after JWTAuth middleware.
func BranchIsolation(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		role, _ := r.Context().Value(auth.ContextKeyRole).(string)

		// HQ can access all branches
		if role == RoleHQAdmin {
			next.ServeHTTP(w, r)
			return
		}

		// Branch users: check URL param matches their branch
		urlBranchID := chi.URLParam(r, "branchID")
		if urlBranchID == "" {
			// No branchID in URL — continue (the handler can use context branch_id)
			next.ServeHTTP(w, r)
			return
		}

		contextBranchID, ok := r.Context().Value(auth.ContextKeyBranchID).(string)
		if !ok || contextBranchID == "" {
			writeAuthError(w, http.StatusUnauthorized, "unauthorized")
			return
		}

		if urlBranchID != contextBranchID {
			writeAuthError(w, http.StatusForbidden, "access denied: branch mismatch")
			return
		}

		next.ServeHTTP(w, r)
	})
}

// APIKeyAuth validates X-API-Key header for export endpoints.
// The API key is read from the EXPORT_API_KEY environment variable.
func APIKeyAuth(apiKey string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			key := r.Header.Get("X-API-Key")
			if key == "" {
				writeAuthError(w, http.StatusUnauthorized, "missing API key")
				return
			}
			if key != apiKey {
				writeAuthError(w, http.StatusUnauthorized, "invalid API key")
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}

// HQReadOnly allows HQ admin only GET requests + specific write endpoints
// (SKU conflict approval). For branch roles, it passes through.
func HQReadOnly(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		role, _ := r.Context().Value(auth.ContextKeyRole).(string)

		// Only applies to HQ users
		if role != RoleHQAdmin {
			next.ServeHTTP(w, r)
			return
		}

		// HQ can always do GET/HEAD/OPTIONS
		if r.Method == http.MethodGet || r.Method == http.MethodHead || r.Method == http.MethodOptions {
			next.ServeHTTP(w, r)
			return
		}

		// HQ can write to specific endpoints (SKU conflict approval, force)
		path := r.URL.Path
		if isHQWriteAllowed(path) {
			next.ServeHTTP(w, r)
			return
		}

		writeAuthError(w, http.StatusForbidden, "HQ accounts are read-only except for SKU conflict actions")
	})
}

// isHQWriteAllowed checks if a path is in the HQ write allowlist
func isHQWriteAllowed(path string) bool {
	allowedPrefixes := []string{
		"/api/v1/conflicts/",  // approve, reject, force
		"/api/v1/auth/logout", // always allow logout
	}
	for _, prefix := range allowedPrefixes {
		if strings.HasPrefix(path, prefix) {
			return true
		}
	}
	return false
}

// GetBranchIDFromContext extracts the branch_id from request context.
// Useful for handlers that need to filter data by branch.
func GetBranchIDFromContext(r *http.Request) string {
	branchID, _ := r.Context().Value(auth.ContextKeyBranchID).(string)
	return branchID
}

// GetRoleFromContext extracts the role from request context.
func GetRoleFromContext(r *http.Request) string {
	role, _ := r.Context().Value(auth.ContextKeyRole).(string)
	return role
}

// GetAccountIDFromContext extracts the account_id from request context.
func GetAccountIDFromContext(r *http.Request) string {
	accountID, _ := r.Context().Value(auth.ContextKeyAccountID).(string)
	return accountID
}

// IsHQ checks if the current user is an HQ admin.
func IsHQ(r *http.Request) bool {
	return GetRoleFromContext(r) == RoleHQAdmin
}
