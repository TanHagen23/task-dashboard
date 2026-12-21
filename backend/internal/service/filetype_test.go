package service

import (
	"errors"
	"io"
	"strings"
	"testing"

	"taskdashboard/internal/models"
)

// Начала настоящих файлов каждого допустимого типа.
var (
	realPDF  = "%PDF-1.7\n%\xe2\xe3\xcf\xd3\n1 0 obj"
	realPNG  = "\x89PNG\r\n\x1a\n\x00\x00\x00\rIHDR"
	realJPEG = "\xff\xd8\xff\xe0\x00\x10JFIF\x00"
	realZIP  = "PK\x03\x04\x14\x00\x06\x00"               // и docx, xlsx, pptx
	realOLE  = "\xd0\xcf\x11\xe0\xa1\xb1\x1a\xe1\x00\x00" // старые doc, xls, ppt
	realEXE  = "MZ\x90\x00\x03\x00\x00\x00\x04\x00"
)

func TestCheckContentAcceptsRealFiles(t *testing.T) {
	cases := map[string]string{
		".pdf": realPDF, ".png": realPNG, ".jpg": realJPEG, ".jpeg": realJPEG,
		".zip": realZIP, ".docx": realZIP, ".xlsx": realZIP, ".pptx": realZIP,
		".doc": realOLE, ".xls": realOLE, ".ppt": realOLE,
		".txt": "Акт выполненных работ.\r\nПодпись: ___",
		".csv": "\ufeffномер;статус\nПР-2026-001;done\n", // с BOM, как сохраняет Excel
	}
	cases[".zip"] = "PK\x05\x06" + strings.Repeat("\x00", 18) // пустой архив тоже zip
	for ext, body := range cases {
		r, err := checkContent(ext, strings.NewReader(body))
		if err != nil {
			t.Errorf("%s отклонён: %v", ext, err)
			continue
		}
		// после проверки поток снова начинается с первого байта: сохраняется файл целиком
		if got, _ := io.ReadAll(r); string(got) != body {
			t.Errorf("%s: поток после проверки изменился", ext)
		}
	}
}

func TestCheckContentRejectsMismatch(t *testing.T) {
	cases := []struct{ ext, body string }{
		{".pdf", realEXE}, // .exe, переименованный в .pdf
		{".docx", realEXE},
		{".doc", realEXE},
		{".jpg", realEXE},
		{".png", realJPEG}, // картинка не того типа
		{".pdf", realZIP},
		{".xlsx", realOLE}, // старый формат под новым расширением
		{".zip", ""},       // пустой файл не архив
		{".txt", realEXE},  // нулевые байты
		{".csv", "номер;статус\n\xff\xfe битая кодировка"},
		{".txt", "Windows-1251: \xc0\xea\xf2"},
	}
	for _, c := range cases {
		if _, err := checkContent(c.ext, strings.NewReader(c.body)); !errors.Is(err, models.ErrFileContent) {
			t.Errorf("%s с содержимым %q: %v, ожидался отказ", c.ext, c.body[:min(len(c.body), 12)], err)
		}
	}
	if _, err := checkContent(".exe", strings.NewReader(realEXE)); !errors.Is(err, models.ErrFileType) {
		t.Errorf(".exe: %v", err)
	}
}

// Длинный текст: смотрим только начало, и русская буква, разрезанная границей окна, не ошибка.
func TestCheckContentLongText(t *testing.T) {
	body := strings.Repeat("a", sniffLen-1) + "Я" + strings.Repeat("б", 100) // «Я» — 2 байта, второй за окном
	r, err := checkContent(".txt", strings.NewReader(body))
	if err != nil {
		t.Fatalf("длинный текст отклонён: %v", err)
	}
	if got, _ := io.ReadAll(r); string(got) != body {
		t.Error("длинный текст сохранится не целиком")
	}
	bad := strings.Repeat("a", 100) + "\x00" + strings.Repeat("a", sniffLen)
	if _, err := checkContent(".txt", strings.NewReader(bad)); !errors.Is(err, models.ErrFileContent) {
		t.Errorf("нулевой байт в начале длинного файла: %v", err)
	}
}

func TestFileNameStripsFormatChars(t *testing.T) {
	cases := map[string]string{
		"акт\u202efdp.txt":            "актfdp.txt", // U+202E развернул бы имя в «актtxt.pdf»
		"\u200bотчёт\u200d.pdf":       "отчёт.pdf",  // нулевой ширины
		"\ufeffтаблица.xlsx":          "таблица.xlsx",
		"C:\\Users\\a\\акт\u2066.pdf": "акт.pdf",
	}
	for raw, want := range cases {
		got, err := fileName(raw)
		if err != nil || got != want {
			t.Errorf("%q: получилось %q, %v; ожидалось %q", raw, got, err, want)
		}
	}
	// после чистки расширение настоящее: подмена через U+202E не даёт .pdf у .exe
	if _, err := fileName("счёт\u202efdp.exe"); !errors.Is(err, models.ErrFileType) {
		t.Errorf("скрытый .exe: %v", err)
	}
}
