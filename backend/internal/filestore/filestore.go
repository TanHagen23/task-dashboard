// Package filestore хранит файлы-доказательства на диске. Имя на диске случайное,
// настоящее имя файла лежит только в БД, поэтому путь из запроса не может выйти за папку.
package filestore

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
)

var ErrTooLarge = errors.New("файл больше допустимого размера")

type Store struct {
	dir string
}

// New создаёт папку хранилища, если её нет.
func New(dir string) (*Store, error) {
	if err := os.MkdirAll(dir, 0o750); err != nil {
		return nil, fmt.Errorf("папка файлов %q: %w", dir, err)
	}
	return &Store{dir: dir}, nil
}

var keyPattern = regexp.MustCompile(`^[0-9a-f]{32}$`)

// Save читает не больше max байт; если файл длиннее, ничего не остаётся на диске.
func (s *Store) Save(r io.Reader, max int64) (key string, size int64, err error) {
	raw := make([]byte, 16)
	if _, err := rand.Read(raw); err != nil {
		return "", 0, err
	}
	key = hex.EncodeToString(raw)
	f, err := os.OpenFile(s.path(key), os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o640)
	if err != nil {
		return "", 0, err
	}
	size, err = io.Copy(f, io.LimitReader(r, max+1))
	if cerr := f.Close(); err == nil {
		err = cerr
	}
	if err == nil && size > max {
		err = ErrTooLarge
	}
	if err != nil {
		_ = os.Remove(s.path(key))
		return "", 0, err
	}
	return key, size, nil
}

func (s *Store) Open(key string) (io.ReadCloser, error) {
	if !keyPattern.MatchString(key) {
		return nil, os.ErrNotExist
	}
	f, err := os.Open(s.path(key))
	if err != nil {
		return nil, err
	}
	return f, nil
}

// Delete убирает файл, например когда запись в БД не удалась. Ошибки не важны.
func (s *Store) Delete(key string) {
	if keyPattern.MatchString(key) {
		_ = os.Remove(s.path(key))
	}
}

func (s *Store) path(key string) string { return filepath.Join(s.dir, key) }
