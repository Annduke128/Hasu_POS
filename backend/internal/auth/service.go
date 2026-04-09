package auth

import (
    "context"
    "errors"
    "fmt"
    "log"
    "time"

    "github.com/golang-jwt/jwt/v5"
    "github.com/jackc/pgx/v5/pgxpool"
    "golang.org/x/crypto/bcrypt"

    "github.com/annduke/hasu-pos/backend/internal/redis"
)

var (
    ErrInvalidCredentials = errors.New("invalid credentials")
    ErrAccountInactive    = errors.New("account is inactive")
    ErrInvalidToken       = errors.New("invalid or expired token")
    ErrTokenBlacklisted   = errors.New("token has been revoked")
)

const (
    AccessTokenDuration  = 15 * time.Minute
    RefreshTokenDuration = 7 * 24 * time.Hour
    refreshKeyPrefix     = "refresh:"
    blacklistKeyPrefix   = "blacklist:"
)

type Service struct {
    db        *pgxpool.Pool
    redis     *redis.Client
    jwtSecret []byte
}

func NewService(db *pgxpool.Pool, redis *redis.Client, jwtSecret string) *Service {
    return &Service{
        db:        db,
        redis:     redis,
        jwtSecret: []byte(jwtSecret),
    }
}

// HashPassword hashes a password with bcrypt
func HashPassword(password string) (string, error) {
    hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
    if err != nil {
        return "", fmt.Errorf("hash password: %w", err)
    }
    return string(hash), nil
}

// CheckPassword compares a bcrypt hash with a password
func CheckPassword(hash, password string) bool {
    return bcrypt.CompareHashAndPassword([]byte(hash), []byte(password)) == nil
}

// generateToken creates a JWT with claims
func (s *Service) generateToken(claims Claims, duration time.Duration) (string, error) {
    now := time.Now()
    token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
        "account_id": claims.AccountID,
        "branch_id":  claims.BranchID,
        "role":       claims.Role,
        "token_type": claims.TokenType,
        "iat":        now.Unix(),
        "exp":        now.Add(duration).Unix(),
    })
    return token.SignedString(s.jwtSecret)
}

// ValidateToken parses and validates a JWT, returns claims
func (s *Service) ValidateToken(tokenString string) (*Claims, error) {
    token, err := jwt.Parse(tokenString, func(t *jwt.Token) (interface{}, error) {
        if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
            return nil, fmt.Errorf("unexpected signing method: %v", t.Header["alg"])
        }
        return s.jwtSecret, nil
    })
    if err != nil {
        return nil, ErrInvalidToken
    }
    mapClaims, ok := token.Claims.(jwt.MapClaims)
    if !ok || !token.Valid {
        return nil, ErrInvalidToken
    }
    return &Claims{
        AccountID: mapClaims["account_id"].(string),
        BranchID:  mapClaims["branch_id"].(string),
        Role:      mapClaims["role"].(string),
        TokenType: mapClaims["token_type"].(string),
    }, nil
}

// Login authenticates a user and returns tokens
func (s *Service) Login(ctx context.Context, phone, password string) (*LoginResponse, error) {
    var account Account
    err := s.db.QueryRow(ctx,
        `SELECT id, branch_id, phone, email, password_hash, full_name, role, is_active, last_login_at, created_at, updated_at
         FROM accounts WHERE phone = $1`, phone,
    ).Scan(
        &account.ID, &account.BranchID, &account.Phone, &account.Email,
        &account.PasswordHash, &account.FullName, &account.Role, &account.IsActive,
        &account.LastLoginAt, &account.CreatedAt, &account.UpdatedAt,
    )
    if err != nil {
        return nil, ErrInvalidCredentials
    }
    if !account.IsActive {
        return nil, ErrAccountInactive
    }
    if !CheckPassword(account.PasswordHash, password) {
        return nil, ErrInvalidCredentials
    }

    // Generate tokens
    accessClaims := Claims{AccountID: account.ID, BranchID: account.BranchID, Role: account.Role, TokenType: "access"}
    refreshClaims := Claims{AccountID: account.ID, BranchID: account.BranchID, Role: account.Role, TokenType: "refresh"}

    accessToken, err := s.generateToken(accessClaims, AccessTokenDuration)
    if err != nil {
        return nil, fmt.Errorf("generate access token: %w", err)
    }
    refreshToken, err := s.generateToken(refreshClaims, RefreshTokenDuration)
    if err != nil {
        return nil, fmt.Errorf("generate refresh token: %w", err)
    }

    // Store refresh token in Redis
    err = s.redis.Set(ctx, refreshKeyPrefix+account.ID, refreshToken, RefreshTokenDuration)
    if err != nil {
        return nil, fmt.Errorf("store refresh token: %w", err)
    }

    // Update last_login_at
    _, _ = s.db.Exec(ctx, `UPDATE accounts SET last_login_at = NOW() WHERE id = $1`, account.ID)

    return &LoginResponse{
        AccessToken:  accessToken,
        RefreshToken: refreshToken,
        ExpiresIn:    int64(AccessTokenDuration.Seconds()),
        Account:      account,
    }, nil
}

// RefreshToken generates a new access token from a valid refresh token
func (s *Service) RefreshToken(ctx context.Context, refreshToken string) (*RefreshResponse, error) {
    claims, err := s.ValidateToken(refreshToken)
    if err != nil {
        return nil, ErrInvalidToken
    }
    if claims.TokenType != "refresh" {
        return nil, ErrInvalidToken
    }

    // Check if the refresh token matches what's stored in Redis
    stored, err := s.redis.Get(ctx, refreshKeyPrefix+claims.AccountID)
    if err != nil {
        return nil, fmt.Errorf("check refresh token: %w", err)
    }
    if stored == "" || stored != refreshToken {
        return nil, ErrTokenBlacklisted
    }

    // Check blacklist
    blacklisted, err := s.redis.Exists(ctx, blacklistKeyPrefix+refreshToken)
    if err != nil {
        return nil, fmt.Errorf("check blacklist: %w", err)
    }
    if blacklisted {
        return nil, ErrTokenBlacklisted
    }

    // Generate new access token
    newAccessClaims := Claims{
        AccountID: claims.AccountID,
        BranchID:  claims.BranchID,
        Role:      claims.Role,
        TokenType: "access",
    }
    newAccessToken, err := s.generateToken(newAccessClaims, AccessTokenDuration)
    if err != nil {
        return nil, fmt.Errorf("generate access token: %w", err)
    }

    return &RefreshResponse{
        AccessToken: newAccessToken,
        ExpiresIn:   int64(AccessTokenDuration.Seconds()),
    }, nil
}

// ForgotPassword sends a mock password reset email
func (s *Service) ForgotPassword(ctx context.Context, phone string) error {
    var email *string
    err := s.db.QueryRow(ctx, `SELECT email FROM accounts WHERE phone = $1 AND is_active = true`, phone).Scan(&email)
    if err != nil {
        // Don't reveal if account exists
        log.Printf("[AUTH] Forgot password requested for phone: %s (account not found or inactive)", phone)
        return nil
    }
    if email == nil || *email == "" {
        log.Printf("[AUTH] Forgot password requested for phone: %s (no email on file)", phone)
        return nil
    }

    // MOCK: In production, send real email
    log.Printf("[AUTH-MOCK] Password reset email sent to %s for phone %s (expires in 30min)", *email, phone)
    return nil
}

// Logout invalidates the refresh token
func (s *Service) Logout(ctx context.Context, accountID string) error {
    // Get current refresh token to blacklist
    refreshToken, err := s.redis.Get(ctx, refreshKeyPrefix+accountID)
    if err != nil {
        return fmt.Errorf("get refresh token: %w", err)
    }
    if refreshToken != "" {
        // Blacklist the refresh token for its remaining TTL
        _ = s.redis.Set(ctx, blacklistKeyPrefix+refreshToken, "1", RefreshTokenDuration)
    }
    // Delete the stored refresh token
    return s.redis.Delete(ctx, refreshKeyPrefix+accountID)
}
