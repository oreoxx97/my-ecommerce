package service

import (
	stdErrors "errors"
	"strings"
	"time"

	myerr "my-ecommerce/internal/errors"
	"my-ecommerce/internal/model"
	"my-ecommerce/internal/repository"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"

	"golang.org/x/crypto/bcrypt"
)

type AuthService interface {
	Login(username, password string) (access, refresh string, err error)
	ValidateAccess(tokenStr string) (*model.Claims, error)
	Refresh(refreshToken string) (newAccess, newRefresh string, err error)
	Revoke(refreshToken string) error
}

type authService struct {
	userRepo   repository.UserRepository
	store      repository.TokenStore
	jwtKey     []byte
	accessTTL  time.Duration
	refreshTTL time.Duration
}

func NewAuthService(userRepo repository.UserRepository, store repository.TokenStore) AuthService {
	return &authService{
		userRepo:   userRepo,
		store:      store,
		jwtKey:     []byte(getEnvOrDefault("JWT_SECRET", "dev_secret")),
		accessTTL:  5 * time.Minute,
		refreshTTL: 7 * 24 * time.Hour,
	}
}

func (s *authService) Login(username, password string) (string, string, error) {
	user, _ := s.userRepo.GetByUsername(username)
	if user == nil {
		return "", "", myerr.ErrInvalidCredential
	}

	// เช็ก hash password ด้วย bcrypt
	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(password)); err != nil {
		return "", "", myerr.ErrInvalidCredential
	}

	access, err := s.signAccess(username, s.accessTTL)
	if err != nil {
		return "", "", err
	}
	refresh, err := s.signRefresh(username, s.refreshTTL)
	if err != nil {
		return "", "", err
	}
	return access, refresh, nil
}

func (s *authService) ValidateAccess(tokenStr string) (*model.Claims, error) {
	claims := &model.Claims{}
	token, err := jwt.ParseWithClaims(tokenStr, claims, func(t *jwt.Token) (interface{}, error) {
		return s.jwtKey, nil
	})
	if err != nil || !token.Valid {
		return nil, myerr.ErrInvalidToken
	}
	return claims, nil
}

func (s *authService) Refresh(refreshToken string) (string, string, error) {
	claims := &model.Claims{}
	token, err := jwt.ParseWithClaims(refreshToken, claims, func(t *jwt.Token) (interface{}, error) {
		return s.jwtKey, nil
	})
	if err != nil || !token.Valid {
		return "", "", myerr.ErrInvalidToken
	}

	jti := claims.ID
	if jti == "" {
		return "", "", myerr.ErrInvalidToken
	}

	// ตรวจ revoke และหมดอายุ
	if s.store.IsRevoked(jti) {
		return "", "", myerr.ErrRefreshTokenRevoked
	}
	rec, ok := s.store.GetRefresh(jti)
	if !ok || time.Now().After(rec.Expires) {
		return "", "", myerr.ErrRefreshTokenExpired
	}

	// ออกชุดใหม่ + revoke อันเก่า (rotation)
	s.store.RevokeRefresh(jti)

	newAccess, err := s.signAccess(rec.Username, s.accessTTL)
	if err != nil {
		return "", "", err
	}
	newRefresh, err := s.signRefresh(rec.Username, s.refreshTTL)
	if err != nil {
		return "", "", err
	}
	return newAccess, newRefresh, nil
}

func (s *authService) Revoke(refreshToken string) error {
	claims := &model.Claims{}
	_, err := jwt.ParseWithClaims(refreshToken, claims, func(t *jwt.Token) (interface{}, error) {
		return s.jwtKey, nil
	})
	if err != nil {
		return myerr.ErrInvalidToken
	}
	if claims.ID == "" {
		return myerr.ErrInvalidToken
	}
	s.store.RevokeRefresh(claims.ID)
	return nil
}

func (s *authService) signAccess(username string, ttl time.Duration) (string, error) {
	exp := time.Now().Add(ttl)
	claims := &model.Claims{
		Username: username,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(exp),
			Subject:   username,
			// ไม่มี jti สำหรับ access
		},
	}
	t := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return t.SignedString(s.jwtKey)
}

func (s *authService) signRefresh(username string, ttl time.Duration) (string, error) {
	exp := time.Now().Add(ttl)
	jti := uuid.NewString()
	claims := &model.Claims{
		Username: username,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(exp),
			ID:        jti,
			Subject:   username,
		},
	}
	t := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	s.store.SaveRefresh(jti, username, exp)
	return t.SignedString(s.jwtKey)
}

func getEnvOrDefault(key, def string) string {
	v := strings.TrimSpace(SystemGetenv(key))
	if v == "" {
		return def
	}
	return v
}

// แยกฟังก์ชันนี้ไว้เพื่อให้ test แทนที่ได้ง่าย (ไม่พึ่ง os.Getenv ตรง ๆ)
var SystemGetenv = func(key string) string {
	return ""
}

// (ถ้าอยากใช้ os.Getenv จริง ให้เปลี่ยน SystemGetenv = os.Getenv ใน main.go)
var _ = stdErrors.New // ป้องกัน import stdErrors ว่างเปล่าเมื่อ build บางสถานการณ์
