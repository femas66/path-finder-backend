package authconfig

import (
	"errors"
	"strings"
	"time"

	"haji-koding/path-finder/internal/entity"

	"github.com/golang-jwt/jwt/v5"
	"github.com/spf13/viper"
)

// ErrMissingJWTSecret indicates jwt.secret is not configured.
var ErrMissingJWTSecret = errors.New("jwt.secret wajib dikonfigurasi melalui JWT_SECRET atau config.json")

// JWTSecret is shared by token signing and verification so neither can fall back
// to a hardcoded secret when configuration is missing.
func JWTSecret(config *viper.Viper) (string, error) {
	if config == nil {
		return "", ErrMissingJWTSecret
	}
	secret := config.GetString("jwt.secret")
	if strings.TrimSpace(secret) == "" {
		return "", ErrMissingJWTSecret
	}
	return secret, nil
}

// GenerateToken signs an HS256 JWT token for user using jwt.secret and
// jwt.expire (defaulting to 86400 seconds when unset or non-positive).
func GenerateToken(config *viper.Viper, user *entity.User) (string, error) {
	secret, err := JWTSecret(config)
	if err != nil {
		return "", err
	}
	if user == nil {
		return "", errors.New("user wajib diisi untuk membuat token")
	}

	expireSeconds := config.GetInt("jwt.expire")
	if expireSeconds <= 0 {
		expireSeconds = 86400
	}

	now := time.Now()
	claims := jwt.MapClaims{
		"user_id": user.ID,
		"name":    user.Name,
		"email":   user.Email,
		"role":    user.Role,
		"exp":     now.Add(time.Duration(expireSeconds) * time.Second).Unix(),
		"iat":     now.Unix(),
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte(secret))
}
