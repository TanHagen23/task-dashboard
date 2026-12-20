package filestore

import (
	"errors"
	"io"
	"os"
	"strings"
	"testing"
)

func TestSaveOpenDelete(t *testing.T) {
	s, err := New(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	key, size, err := s.Save(strings.NewReader("акт приёмки"), 1024)
	if err != nil || size != int64(len("акт приёмки")) {
		t.Fatalf("Save: %v, %d", err, size)
	}
	f, err := s.Open(key)
	if err != nil {
		t.Fatal(err)
	}
	data, _ := io.ReadAll(f)
	f.Close()
	if string(data) != "акт приёмки" {
		t.Errorf("прочитано %q", data)
	}
	s.Delete(key)
	if _, err := s.Open(key); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("после удаления файл открывается: %v", err)
	}
}

func TestSaveRejectsLargeAndLeavesNothing(t *testing.T) {
	dir := t.TempDir()
	s, _ := New(dir)
	if _, _, err := s.Save(strings.NewReader(strings.Repeat("x", 11)), 10); !errors.Is(err, ErrTooLarge) {
		t.Fatalf("ожидался ErrTooLarge, получено %v", err)
	}
	// ровно max проходит
	if _, _, err := s.Save(strings.NewReader(strings.Repeat("x", 10)), 10); err != nil {
		t.Fatal(err)
	}
	entries, _ := os.ReadDir(dir)
	if len(entries) != 1 {
		t.Errorf("в папке %d файлов, ожидался один", len(entries))
	}
}

func TestOpenRejectsPathTricks(t *testing.T) {
	s, _ := New(t.TempDir())
	for _, key := range []string{"", "../secret", "..\\secret", "a/b", strings.Repeat("g", 32), strings.Repeat("a", 31)} {
		if _, err := s.Open(key); !errors.Is(err, os.ErrNotExist) {
			t.Errorf("ключ %q: ожидалось ErrNotExist, получено %v", key, err)
		}
	}
}
