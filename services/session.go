package services

import (
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"fmt"
	"go-auth/models"
	"time"
)

type SessionService struct {
	db *sql.DB
}

func NewSessionService(db *sql.DB) *SessionService {
	return &SessionService{db: db}
}

func (s *SessionService) CreateSession(userID int, authMethod models.AuthMethod) (*models.Session, error) {
	sessionToken, err := s.generateSessionToken()
	if err != nil {
		return nil, fmt.Errorf("failed to generate session token: %w", err)
	}

	isAuthenticated, profileComplete := s.determineSessionStatus(userID, authMethod)
	
	session := &models.Session{
		UserID:          userID,
		SessionToken:    sessionToken,
		AuthMethod:      string(authMethod),
		IsAuthenticated: isAuthenticated,
		ProfileComplete: profileComplete,
		ExpiresAt:       time.Now().Add(24 * time.Hour), // 24 hour session
	}

	query := `
		INSERT INTO sessions (user_id, session_token, auth_method, is_authenticated, profile_complete, expires_at)
		VALUES ($1, $2, $3, $4, $5, $6)
		RETURNING id, created_at, updated_at`

	err = s.db.QueryRow(query, session.UserID, session.SessionToken, session.AuthMethod,
		session.IsAuthenticated, session.ProfileComplete, session.ExpiresAt).
		Scan(&session.ID, &session.CreatedAt, &session.UpdatedAt)

	if err != nil {
		return nil, fmt.Errorf("failed to create session: %w", err)
	}

	return session, nil
}

func (s *SessionService) GetSessionByToken(token string) (*models.Session, error) {
	session := &models.Session{}
	query := `
		SELECT id, user_id, session_token, auth_method, is_authenticated, 
		       profile_complete, expires_at, created_at, updated_at
		FROM sessions 
		WHERE session_token = $1 AND expires_at > NOW()`

	err := s.db.QueryRow(query, token).Scan(
		&session.ID, &session.UserID, &session.SessionToken, &session.AuthMethod,
		&session.IsAuthenticated, &session.ProfileComplete, &session.ExpiresAt,
		&session.CreatedAt, &session.UpdatedAt)

	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("session not found or expired")
		}
		return nil, fmt.Errorf("failed to get session: %w", err)
	}

	return session, nil
}

func (s *SessionService) UpdateSessionStatus(sessionToken string, isAuthenticated, profileComplete bool) error {
	query := `
		UPDATE sessions 
		SET is_authenticated = $1, profile_complete = $2, updated_at = NOW()
		WHERE session_token = $3`

	_, err := s.db.Exec(query, isAuthenticated, profileComplete, sessionToken)
	if err != nil {
		return fmt.Errorf("failed to update session status: %w", err)
	}

	return nil
}

func (s *SessionService) InvalidateSession(sessionToken string) error {
	query := `DELETE FROM sessions WHERE session_token = $1`
	_, err := s.db.Exec(query, sessionToken)
	if err != nil {
		return fmt.Errorf("failed to invalidate session: %w", err)
	}
	return nil
}

func (s *SessionService) CleanupExpiredSessions() error {
	query := `DELETE FROM sessions WHERE expires_at < NOW()`
	_, err := s.db.Exec(query)
	if err != nil {
		return fmt.Errorf("failed to cleanup expired sessions: %w", err)
	}
	return nil
}

func (s *SessionService) determineSessionStatus(userID int, authMethod models.AuthMethod) (bool, bool) {
	var emailVerified bool
	var hasWallet bool
	var email sql.NullString

	// Check user's email verification status
	userQuery := `SELECT email, email_verified FROM users WHERE id = $1`
	s.db.QueryRow(userQuery, userID).Scan(&email, &emailVerified)

	// Check if user has a wallet
	walletQuery := `SELECT COUNT(*) > 0 FROM wallets WHERE user_id = $1`
	s.db.QueryRow(walletQuery, userID).Scan(&hasWallet)

	switch authMethod {
	case models.AuthMethodEmail:
		// Email login: authenticated if email exists, profile complete if email verified
		isAuthenticated := email.Valid
		profileComplete := emailVerified
		return isAuthenticated, profileComplete

	case models.AuthMethodWallet:
		// Wallet login: always authenticated, profile complete if has email and verified
		isAuthenticated := true
		profileComplete := email.Valid && emailVerified
		return isAuthenticated, profileComplete

	case models.AuthMethodGoogle:
		// Google login: always authenticated (Google verifies email), profile complete if email verified
		isAuthenticated := true
		profileComplete := emailVerified
		return isAuthenticated, profileComplete

	case models.AuthMethodHybrid:
		// Hybrid: authenticated if both exist, profile complete if email verified
		isAuthenticated := email.Valid && hasWallet
		profileComplete := emailVerified && hasWallet
		return isAuthenticated, profileComplete

	default:
		return false, false
	}
}

func (s *SessionService) generateSessionToken() (string, error) {
	bytes := make([]byte, 32)
	if _, err := rand.Read(bytes); err != nil {
		return "", err
	}
	return hex.EncodeToString(bytes), nil
}
