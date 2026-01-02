package models

import (
	"time"
)

type User struct {
	ID            int       `json:"id" db:"id"`
	Email         *string   `json:"email" db:"email"`
	PasswordHash  *string   `json:"-" db:"password_hash"`
	EmailVerified bool      `json:"email_verified" db:"email_verified"`
	GoogleID      *string   `json:"google_id,omitempty" db:"google_id"`
	GoogleEmail   *string   `json:"google_email,omitempty" db:"google_email"`
	Name          *string   `json:"name,omitempty" db:"name"`
	Picture       *string   `json:"picture,omitempty" db:"picture"`
	CreatedAt     time.Time `json:"created_at" db:"created_at"`
	UpdatedAt     time.Time `json:"updated_at" db:"updated_at"`
	Wallets       []Wallet  `json:"wallets,omitempty"`
}

type Wallet struct {
	ID            int       `json:"id" db:"id"`
	UserID        int       `json:"user_id" db:"user_id"`
	WalletAddress string    `json:"wallet_address" db:"wallet_address"`
	WalletType    string    `json:"wallet_type" db:"wallet_type"`
	IsPrimary     bool      `json:"is_primary" db:"is_primary"`
	CreatedAt     time.Time `json:"created_at" db:"created_at"`
	UpdatedAt     time.Time `json:"updated_at" db:"updated_at"`
}

type Session struct {
	ID               int       `json:"id" db:"id"`
	UserID           int       `json:"user_id" db:"user_id"`
	SessionToken     string    `json:"session_token" db:"session_token"`
	AuthMethod       string    `json:"auth_method" db:"auth_method"` // 'email', 'wallet', 'hybrid'
	IsAuthenticated  bool      `json:"is_authenticated" db:"is_authenticated"`
	ProfileComplete  bool      `json:"profile_complete" db:"profile_complete"`
	ExpiresAt        time.Time `json:"expires_at" db:"expires_at"`
	CreatedAt        time.Time `json:"created_at" db:"created_at"`
	UpdatedAt        time.Time `json:"updated_at" db:"updated_at"`
}

type AuthMethod string

const (
	AuthMethodEmail  AuthMethod = "email"
	AuthMethodWallet AuthMethod = "wallet"
	AuthMethodHybrid AuthMethod = "hybrid"
	AuthMethodGoogle AuthMethod = "google"
)

type JWTClaims struct {
	UserID          int        `json:"user_id"`
	SessionToken    string     `json:"session_token"`
	AuthMethod      AuthMethod `json:"auth_method"`
	IsAuthenticated bool       `json:"is_authenticated"`
	ProfileComplete bool       `json:"profile_complete"`
	ExpiresAt       int64      `json:"exp"`
	IssuedAt        int64      `json:"iat"`
}

type LoginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type WalletLoginRequest struct {
	WalletAddress string `json:"wallet_address"`
	Signature     string `json:"signature"`
	Message       string `json:"message"`
}

type RegisterRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type GoogleUserInfo struct {
	ID            string `json:"id"`
	Email         string `json:"email"`
	VerifiedEmail bool   `json:"verified_email"`
	Name          string `json:"name"`
	GivenName     string `json:"given_name"`
	FamilyName    string `json:"family_name"`
	Picture       string `json:"picture"`
	Locale        string `json:"locale"`
}
