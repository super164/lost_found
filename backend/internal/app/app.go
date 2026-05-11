package app

import (
	"time"

	"github.com/golang-jwt/jwt/v5"
	"lost-found-server/internal/models"
	"gorm.io/gorm"
)

type App struct {
	DB        *gorm.DB
	JWTSecret []byte
}

func New(db *gorm.DB, jwtSecret []byte) *App {
	return &App{DB: db, JWTSecret: jwtSecret}
}

type Claims struct {
	UID          uint   `json:"uid"`
	Role         string `json:"role"`
	TokenVersion int64  `json:"tokenVersion"`
	jwt.RegisteredClaims
}

func (a *App) SignToken(u *models.User) (string, error) {
	claims := Claims{
		UID:          u.ID,
		Role:         u.Role,
		TokenVersion: u.TokenVersion,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(24 * time.Hour)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
		},
	}
	t := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return t.SignedString(a.JWTSecret)
}

