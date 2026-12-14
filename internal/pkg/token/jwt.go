package token

import (
	"errors"
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
)

const (
	AccessTokenTTL  = 15 * time.Minute
	RefreshTokenTTL = 7 * 24 * time.Hour
	issuer          = "payment-ledger-engine"
)

var ErrInvalidToken = errors.New("invalid token")

type Manager struct {
	secret []byte
}

type Pair struct {
	AccessToken  string
	RefreshToken string
}

type claims struct {
	TokenType string `json:"token_type"`
	jwt.RegisteredClaims
}

func NewManager(secret string) (*Manager, error) {
	if len(secret) < 32 {
		return nil, errors.New("JWT secret must be at least 32 bytes")
	}

	return &Manager{secret: []byte(secret)}, nil
}

func (m *Manager) IssuePair(subject uuid.UUID) (Pair, error) {
	access, err := m.issue(subject, "access", AccessTokenTTL)
	if err != nil {
		return Pair{}, err
	}

	refresh, err := m.issue(subject, "refresh", RefreshTokenTTL)
	if err != nil {
		return Pair{}, err
	}

	return Pair{AccessToken: access, RefreshToken: refresh}, nil
}

func (m *Manager) IssueAccess(subject uuid.UUID) (string, error) {
	return m.issue(subject, "access", AccessTokenTTL)
}

func (m *Manager) ParseAccess(raw string) (uuid.UUID, error) {
	return m.parse(raw, "access")
}

func (m *Manager) ParseRefresh(raw string) (uuid.UUID, error) {
	return m.parse(raw, "refresh")
}

func (m *Manager) issue(subject uuid.UUID, tokenType string, ttl time.Duration) (string, error) {
	now := time.Now()
	tokenClaims := claims{
		TokenType: tokenType,
		RegisteredClaims: jwt.RegisteredClaims{
			Issuer:    issuer,
			Subject:   subject.String(),
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(now.Add(ttl)),
		},
	}

	signed, err := jwt.NewWithClaims(jwt.SigningMethodHS256, tokenClaims).SignedString(m.secret)
	if err != nil {
		return "", fmt.Errorf("sign %s token: %w", tokenType, err)
	}

	return signed, nil
}

func (m *Manager) parse(raw, expectedType string) (uuid.UUID, error) {
	parsed, err := jwt.ParseWithClaims(
		raw,
		&claims{},
		func(parsed *jwt.Token) (any, error) {
			if parsed.Method != jwt.SigningMethodHS256 {
				return nil, ErrInvalidToken
			}
			return m.secret, nil
		},
		jwt.WithValidMethods([]string{jwt.SigningMethodHS256.Alg()}),
		jwt.WithIssuer(issuer),
		jwt.WithExpirationRequired(),
	)
	if err != nil || !parsed.Valid {
		return uuid.Nil, ErrInvalidToken
	}

	tokenClaims, ok := parsed.Claims.(*claims)
	if !ok || tokenClaims.TokenType != expectedType {
		return uuid.Nil, ErrInvalidToken
	}

	subject, err := uuid.Parse(tokenClaims.Subject)
	if err != nil {
		return uuid.Nil, ErrInvalidToken
	}

	return subject, nil
}
