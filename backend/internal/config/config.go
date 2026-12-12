// Package config читает настройки из переменных окружения и необязательного файла .env.
package config

import (
	"bufio"
	"errors"
	"fmt"
	"os"
	"strings"
)

type Config struct {
	DatabaseURL  string // обязательно
	HTTPAddr     string // по умолчанию только локальный интерфейс
	SeedPassword string // нужен только команде seed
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
	}
	if c.HTTPAddr == "" {
		c.HTTPAddr = "127.0.0.1:8080"
	}
	if c.DatabaseURL == "" {
		return c, errors.New("не задан DATABASE_URL (см. backend/.env.example)")
	}
	return c, nil
}
