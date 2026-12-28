package service

import (
	"context"
	"errors"
	"strconv"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"

	"taskdashboard/internal/clock"
	"taskdashboard/internal/domain"
	"taskdashboard/internal/models"
)

type userRepo interface {
	ByLogin(ctx context.Context, login string) (models.Credentials, error)
	ByID(ctx context.Context, id int) (models.User, error)
	FirstByRole(ctx context.Context, role domain.Role) (models.User, error)
}

type AuthService struct {
	users  userRepo
	secret []byte
	ttl    time.Duration
	clock  clock.Clock
	// хеш-заглушка: для неизвестного логина тратим столько же времени, сколько для известного
	dummyHash []byte
}

func NewAuthService(users userRepo, secret string, ttl time.Duration, clk clock.Clock) (*AuthService, error) {
	dummy, err := bcrypt.GenerateFromPassword([]byte("нет такого пользователя"), bcrypt.DefaultCost)
	if err != nil {
		return nil, err
	}
	return &AuthService{users: users, secret: []byte(secret), ttl: ttl, clock: clk, dummyHash: dummy}, nil
}

// Login проверяет пароль и выдаёт токен. Неизвестный логин и неверный пароль неотличимы.
func (s *AuthService) Login(ctx context.Context, login, password string) (models.User, string, error) {
	cred, err := s.users.ByLogin(ctx, login)
	if errors.Is(err, models.ErrNotFound) {
		_ = bcrypt.CompareHashAndPassword(s.dummyHash, []byte(password))
		return models.User{}, "", models.ErrInvalidCredentials
	}
	if err != nil {
		return models.User{}, "", err
	}
	if bcrypt.CompareHashAndPassword([]byte(cred.PasswordHash), []byte(password)) != nil {
		return models.User{}, "", models.ErrInvalidCredentials
	}
	// об отключении говорим только тому, кто знает пароль: логины перебором не проверить
	if cred.User.Disabled {
		return models.User{}, "", models.ErrAccountDisabled
	}
	token, err := s.issue(cred.User)
	return cred.User, token, err
}

// LoginAsRole входит без пароля. Вызывается только из dev-маршрута.
func (s *AuthService) LoginAsRole(ctx context.Context, role domain.Role) (models.User, string, error) {
	user, err := s.users.FirstByRole(ctx, role)
	if err != nil {
		return models.User{}, "", err
	}
	token, err := s.issue(user)
	return user, token, err
}

func (s *AuthService) issue(u models.User) (string, error) {
	now := s.clock.Now()
	return jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.RegisteredClaims{
		Subject:   strconv.Itoa(u.ID),
		IssuedAt:  jwt.NewNumericDate(now),
		ExpiresAt: jwt.NewNumericDate(now.Add(s.ttl)),
	}).SignedString(s.secret)
}

// Authenticate проверяет токен и читает пользователя из БД. Роль берётся из БД, а не из токена,
// поэтому смена роли, отключение и удаление пользователя действуют сразу.
func (s *AuthService) Authenticate(ctx context.Context, token string) (models.User, error) {
	var claims jwt.RegisteredClaims
	_, err := jwt.ParseWithClaims(token, &claims, func(*jwt.Token) (any, error) { return s.secret, nil },
		jwt.WithValidMethods([]string{jwt.SigningMethodHS256.Alg()}),
		jwt.WithExpirationRequired(),
		jwt.WithTimeFunc(s.clock.Now))
	if err != nil {
		return models.User{}, models.ErrUnauthenticated
	}
	id, err := strconv.Atoi(claims.Subject)
	if err != nil {
		return models.User{}, models.ErrUnauthenticated
	}
	user, err := s.users.ByID(ctx, id)
	if errors.Is(err, models.ErrNotFound) {
		return models.User{}, models.ErrUnauthenticated
	}
	if err == nil && user.Disabled {
		return models.User{}, models.ErrUnauthenticated // отключили — действующая сессия перестаёт работать сразу
	}
	return user, err
}
