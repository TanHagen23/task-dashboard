package config

import (
	"strings"
	"testing"
)

func TestValidateServe(t *testing.T) {
	secret := strings.Repeat("s", 32)
	cases := []struct {
		name   string
		cfg    Config
		wantOK bool
	}{
		{"всё задано", Config{JWTSecret: secret, HTTPAddr: "127.0.0.1:8080"}, true},
		{"нет секрета", Config{HTTPAddr: "127.0.0.1:8080"}, false},
		{"короткий секрет", Config{JWTSecret: secret[:31], HTTPAddr: "127.0.0.1:8080"}, false},
		{"секрет из примера", Config{JWTSecret: "CHANGE_ME" + secret, HTTPAddr: "127.0.0.1:8080"}, false},
		{"dev на 127.0.0.1", Config{JWTSecret: secret, DevMode: true, HTTPAddr: "127.0.0.1:8080"}, true},
		{"dev на localhost", Config{JWTSecret: secret, DevMode: true, HTTPAddr: "localhost:8080"}, true},
		{"dev на всех интерфейсах", Config{JWTSecret: secret, DevMode: true, HTTPAddr: "0.0.0.0:8080"}, false},
		{"dev без хоста", Config{JWTSecret: secret, DevMode: true, HTTPAddr: ":8080"}, false},
		{"без dev можно в сеть", Config{JWTSecret: secret, HTTPAddr: "0.0.0.0:8080"}, true},
	}
	for _, c := range cases {
		if err := c.cfg.ValidateServe(); (err == nil) != c.wantOK {
			t.Errorf("%s: err = %v", c.name, err)
		}
	}
}
