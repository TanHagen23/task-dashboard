// Package config читает настройки из переменных окружения и необязательного файла .env.
package config

import (
	"bufio"
	"errors"
	"fmt"
	"net"
	"os"
	"strings"
)

type Config struct {
	DatabaseURL  string // обязательно
	HTTPAddr     string // по умолчанию только локальный интерфейс
	SeedPassword string // нужен только команде seed
	JWTSecret    string // нужен только команде serve
	DevMode      bool   // APP_ENV=dev: быстрый вход по ролям без пароля
	CookieSecure bool   // COOKIE_SECURE=true, когда приложение открыто по HTTPS
	UploadDir    string // папка файлов-доказательств; по умолчанию uploads рядом с backend
}

const minSecretLen = 32

// ValidateServe проверяет то, без чего нельзя запускать сервер.
func (c Config) ValidateServe() error {
	if len(c.JWTSecret) < minSecretLen || strings.HasPrefix(c.JWTSecret, "CHANGE_ME") {
		return fmt.Errorf("задайте JWT_SECRET в backend/.env: минимум %d случайных символов", minSecretLen)
	}
	if c.DevMode && !isLoopback(c.HTTPAddr) {
		return fmt.Errorf("APP_ENV=dev разрешает вход без пароля, поэтому HTTP_ADDR должен быть локальным, а не %q", c.HTTPAddr)
	}
	return nil
}

func isLoopback(addr string) bool {
	host, _, err := net.SplitHostPort(addr)
	if err != nil {
		return false
	}
	ip := net.ParseIP(host)
	return host == "localhost" || (ip != nil && ip.IsLoopback())
}

// LoadDotEnv читает KEY=VALUE из файла, не перекрывая уже заданные переменные окружения.
// Отсутствие файла — не ошибка.
func LoadDotEnv(path string) error {
	f, err := os.Open(path)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	defer f.Close()

	sc := bufio.NewScanner(f)
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		k, v, ok := strings.Cut(line, "=")
		if !ok {
			return fmt.Errorf("%s: строка без «=»: %q", path, line)
		}
		k = strings.TrimSpace(k)
		if _, set := os.LookupEnv(k); !set {
			os.Setenv(k, strings.Trim(strings.TrimSpace(v), `"'`))
		}
	}
	return sc.Err()
}

func Load() (Config, error) {
	c := Config{
		DatabaseURL:  os.Getenv("DATABASE_URL"),
		HTTPAddr:     os.Getenv("HTTP_ADDR"),
		SeedPassword: os.Getenv("SEED_PASSWORD"),
		JWTSecret:    os.Getenv("JWT_SECRET"),
		DevMode:      os.Getenv("APP_ENV") == "dev",
		CookieSecure: os.Getenv("COOKIE_SECURE") == "true",
		UploadDir:    os.Getenv("UPLOAD_DIR"),
	}
	if c.UploadDir == "" {
		c.UploadDir = "uploads"
	}
	if c.HTTPAddr == "" {
		c.HTTPAddr = "127.0.0.1:8080"
	}
	if c.DatabaseURL == "" {
		return c, errors.New("не задан DATABASE_URL (см. backend/.env.example)")
	}
	return c, nil
}
