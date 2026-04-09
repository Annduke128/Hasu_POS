package auth

import "time"

// Account represents a user account from the DB
type Account struct {
    ID           string     `json:"id"`
    BranchID     string     `json:"branch_id"`
    Phone        string     `json:"phone"`
    Email        *string    `json:"email,omitempty"`
    PasswordHash string     `json:"-"`
    FullName     string     `json:"full_name"`
    Role         string     `json:"role"`
    IsActive     bool       `json:"is_active"`
    LastLoginAt  *time.Time `json:"last_login_at,omitempty"`
    CreatedAt    time.Time  `json:"created_at"`
    UpdatedAt    time.Time  `json:"updated_at"`
}

// Claims is the JWT payload
type Claims struct {
    AccountID string `json:"account_id"`
    BranchID  string `json:"branch_id"`
    Role      string `json:"role"`
    TokenType string `json:"token_type"` // "access" or "refresh"
}

// LoginRequest is the login payload
type LoginRequest struct {
    Phone    string `json:"phone"`
    Password string `json:"password"`
}

// LoginResponse is the login response
type LoginResponse struct {
    AccessToken  string  `json:"access_token"`
    RefreshToken string  `json:"refresh_token"`
    ExpiresIn    int64   `json:"expires_in"` // seconds
    Account      Account `json:"account"`
}

// RefreshRequest is the refresh token payload
type RefreshRequest struct {
    RefreshToken string `json:"refresh_token"`
}

// RefreshResponse is the new token response
type RefreshResponse struct {
    AccessToken string `json:"access_token"`
    ExpiresIn   int64  `json:"expires_in"`
}

// ForgotPasswordRequest is the forgot password payload
type ForgotPasswordRequest struct {
    Phone string `json:"phone"`
}
