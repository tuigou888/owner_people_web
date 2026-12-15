package service

import (
	"errors"
	"time"

	"github.com/golang-jwt/jwt/v5"

	"blog-api/internal/config"
)

type AuthService struct{ Cfg *config.Config }

func (s *AuthService) Login(username, password string) (string, error) {
	if username != s.Cfg.AdminUser || password != s.Cfg.AdminPass {
		return "", errors.New("用户名或密码错误")
	}
	claims := jwt.MapClaims{
		"sub": username,
		"exp": time.Now().Add(s.Cfg.JWTTTL).Unix(),
	}
	return jwt.NewWithClaims(jwt.SigningMethodHS256, claims).
		SignedString([]byte(s.Cfg.JWTSecret))
}
