package service

import (
	"bytes"
	"errors"
	"io"
	"unicode/utf8"

	"taskdashboard/internal/models"
)

// Допустимые файлы-доказательства: документы, таблицы, картинки и архивы. Расширению верим,
// только если первые байты на него похожи: .exe, переименованный в .pdf, не пройдёт.
// Скачиваются файлы всё равно только как вложение (handler.File).
var fileKinds = map[string]func(head []byte, whole bool) bool{
	".pdf":  startsWith(sigPDF),
	".png":  startsWith(sigPNG),
	".jpg":  startsWith(sigJPEG),
	".jpeg": startsWith(sigJPEG),
	".zip":  startsWith(sigZIP, sigZIPEmpty),
	".docx": startsWith(sigZIP), // docx, xlsx, pptx — это zip-архивы
	".xlsx": startsWith(sigZIP),
	".pptx": startsWith(sigZIP),
	".doc":  startsWith(sigOLE), // старые форматы Office
	".xls":  startsWith(sigOLE),
	".ppt":  startsWith(sigOLE),
	".txt":  plainText,
	".csv":  plainText,
}

var (
	sigPDF      = []byte("%PDF-")
	sigPNG      = []byte("\x89PNG\r\n\x1a\n")
	sigJPEG     = []byte{0xFF, 0xD8, 0xFF}
	sigZIP      = []byte("PK\x03\x04")
	sigZIPEmpty = []byte("PK\x05\x06")
	sigOLE      = []byte{0xD0, 0xCF, 0x11, 0xE0, 0xA1, 0xB1, 0x1A, 0xE1}
)

// sniffLen — сколько первых байтов смотрим. Для текста это и есть проверяемая часть.
const sniffLen = 8 << 10

func startsWith(sigs ...[]byte) func([]byte, bool) bool {
	return func(head []byte, _ bool) bool {
		for _, s := range sigs {
			if bytes.HasPrefix(head, s) {
				return true
			}
		}
		return false
	}
}

// plainText: корректный UTF-8 без нулевых байтов. Если файл длиннее окна, последний символ
// мог разрезаться на границе окна — такой обрывок ошибкой не считается.
func plainText(head []byte, whole bool) bool {
	if bytes.IndexByte(head, 0) >= 0 {
		return false
	}
	if !whole {
		for i := len(head) - 1; i >= 0 && i >= len(head)-utf8.UTFMax; i-- {
			if utf8.RuneStart(head[i]) {
				if !utf8.FullRune(head[i:]) {
					head = head[:i]
				}
				break
			}
		}
	}
	return utf8.Valid(head)
}

// checkContent читает начало файла и сверяет его с расширением (ext в нижнем регистре).
// Возвращает поток, который снова начинается с первого байта, — его и сохраняем.
func checkContent(ext string, r io.Reader) (io.Reader, error) {
	matches := fileKinds[ext]
	if matches == nil {
		return nil, models.ErrFileType
	}
	head := make([]byte, sniffLen)
	n, err := io.ReadFull(r, head)
	whole := errors.Is(err, io.EOF) || errors.Is(err, io.ErrUnexpectedEOF)
	if err != nil && !whole {
		return nil, err
	}
	head = head[:n]
	if !matches(head, whole) {
		return nil, models.ErrFileContent
	}
	return io.MultiReader(bytes.NewReader(head), r), nil
}
