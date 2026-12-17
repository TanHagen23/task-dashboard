package models

import "errors"

var (
	ErrNotFound           = errors.New("не найдено")
	ErrInvalidCredentials = errors.New("неверный логин или пароль")
	ErrUnauthenticated    = errors.New("нет действующей сессии")
)
