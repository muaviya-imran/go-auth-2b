package services

import (
	"fmt"
	"go-auth/models"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

type JWTService struct {
	secretKey []byte
}

func NewJWTService(secretKey string) *JWTService {
	return &JWTService{
		secretKey: []byte(secretKey),
	}
}

func (j *JWTService) GenerateToken(session *models.Session) (string, error) {
	claims := &models.JWTClaims{
		UserID:          session.UserID,
		SessionToken:    session.SessionToken,
		AuthMethod:      models.AuthMethod(session.AuthMethod),
		IsAuthenticated: session.IsAuthenticated,
		ProfileComplete: session.ProfileComplete,
		ExpiresAt:       session.ExpiresAt.Unix(),
		IssuedAt:        time.Now().Unix(),
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"user_id":          claims.UserID,
		"session_token":    claims.SessionToken,
		"auth_method":      claims.AuthMethod,
		"is_authenticated": claims.IsAuthenticated,
		"profile_complete": claims.ProfileComplete,
		"exp":              claims.ExpiresAt,
		"iat":              claims.IssuedAt,
	})

	return token.SignedString(j.secretKey)
}

func (j *JWTService) ValidateToken(tokenString string) (*models.JWTClaims, error) {
	token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
		}
		return j.secretKey, nil
	})

	if err != nil {
		return nil, err
	}

	if !token.Valid {
		return nil, fmt.Errorf("invalid token")
	}

	claims, ok := token.Claims.(jwt.MapClaims)
	if !ok {
		return nil, fmt.Errorf("invalid token claims")
	}

	return &models.JWTClaims{
		UserID:          int(claims["user_id"].(float64)),
		SessionToken:    claims["session_token"].(string),
		AuthMethod:      models.AuthMethod(claims["auth_method"].(string)),
		IsAuthenticated: claims["is_authenticated"].(bool),
		ProfileComplete: claims["profile_complete"].(bool),
		ExpiresAt:       int64(claims["exp"].(float64)),
		IssuedAt:        int64(claims["iat"].(float64)),
	}, nil
}

func (j *JWTService) RefreshToken(oldClaims *models.JWTClaims, newSession *models.Session) (string, error) {
	return j.GenerateToken(newSession)
}
