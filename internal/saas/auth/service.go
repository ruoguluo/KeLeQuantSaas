package auth

import (
	"errors"
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"

	"github.com/KeLeQuantSaas/KeLeQuantSaas/internal/saas/store"
)

// Claims holds the JWT payload.
type Claims struct {
	UserID uint   `json:"user_id"`
	Role   string `json:"role"`
	jwt.RegisteredClaims
}

// Service handles JWT signing, parsing, and user authentication.
type Service struct {
	secret      []byte
	expiryHours int
	db          *gorm.DB
}

// NewService creates an auth service with the given secret and expiry.
// An optional *gorm.DB can be passed to enable user registration/login.
func NewService(secret string, expiryHours int, db ...*gorm.DB) *Service {
	s := &Service{
		secret:      []byte(secret),
		expiryHours: expiryHours,
	}
	if len(db) > 0 && db[0] != nil {
		s.db = db[0]
	}
	return s
}

// HashPassword returns a bcrypt hash of the given password.
func (s *Service) HashPassword(password string) (string, error) {
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return "", fmt.Errorf("hash password: %w", err)
	}
	return string(hash), nil
}

// VerifyPassword compares a bcrypt hash with a plaintext password.
func (s *Service) VerifyPassword(hash, password string) error {
	return bcrypt.CompareHashAndPassword([]byte(hash), []byte(password))
}

// RegisterUser creates a new user with the given email and password.
// Returns an error if the email is already taken or if no DB is configured.
func (s *Service) RegisterUser(email, password string) (*store.User, error) {
	if s.db == nil {
		return nil, errors.New("database not configured")
	}

	hash, err := s.HashPassword(password)
	if err != nil {
		return nil, err
	}

	user := &store.User{
		Email:        email,
		PasswordHash: hash,
		Role:         "user",
		Plan:         "free",
	}

	if err := s.db.Create(user).Error; err != nil {
		return nil, fmt.Errorf("register user: %w", err)
	}
	return user, nil
}

// LoginUser authenticates a user by email and password, returning a signed JWT and the user record.
func (s *Service) LoginUser(email, password string) (string, *store.User, error) {
	if s.db == nil {
		return "", nil, errors.New("database not configured")
	}

	var user store.User
	if err := s.db.Where("email = ?", email).First(&user).Error; err != nil {
		return "", nil, fmt.Errorf("login: %w", err)
	}

	if err := s.VerifyPassword(user.PasswordHash, password); err != nil {
		return "", nil, errors.New("invalid credentials")
	}

	token, err := s.SignToken(user.ID, user.Role)
	if err != nil {
		return "", nil, fmt.Errorf("login sign token: %w", err)
	}

	return token, &user, nil
}

// SignToken creates a signed JWT for the given user.
func (s *Service) SignToken(userID uint, role string) (string, error) {
	now := time.Now()
	claims := Claims{
		UserID: userID,
		Role:   role,
		RegisteredClaims: jwt.RegisteredClaims{
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(now.Add(time.Duration(s.expiryHours) * time.Hour)),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString(s.secret)
}

// ParseToken validates a JWT string and returns the claims.
func (s *Service) ParseToken(tokenStr string) (*Claims, error) {
	token, err := jwt.ParseWithClaims(tokenStr, &Claims{}, func(t *jwt.Token) (interface{}, error) {
		if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", t.Header["alg"])
		}
		return s.secret, nil
	})
	if err != nil {
		return nil, fmt.Errorf("parse token: %w", err)
	}

	claims, ok := token.Claims.(*Claims)
	if !ok || !token.Valid {
		return nil, fmt.Errorf("invalid token claims")
	}

	return claims, nil
}
