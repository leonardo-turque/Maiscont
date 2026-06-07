package service

import (
	"fmt"
	"io"
	"mime/multipart"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"maiscont/internal/domain"
)

type LocalStorage struct {
	UploadDir string
	OutputDir string
}

func NewLocalStorage(uploadDir, outputDir string) (*LocalStorage, error) {
	for _, dir := range []string{uploadDir, outputDir} {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return nil, err
		}
	}
	return &LocalStorage{UploadDir: uploadDir, OutputDir: outputDir}, nil
}

func (s *LocalStorage) SaveUpload(fileHeader *multipart.FileHeader) (string, func(), error) {
	src, err := fileHeader.Open()
	if err != nil {
		return "", func() {}, err
	}
	defer src.Close()

	name := safeFilename(fileHeader.Filename)
	if name == "" {
		return "", func() {}, fmt.Errorf("nome de arquivo inválido")
	}
	dstPath := filepath.Join(s.UploadDir, fmt.Sprintf("%d_%s", time.Now().UnixNano(), name))
	dst, err := os.Create(dstPath)
	if err != nil {
		return "", func() {}, err
	}
	defer dst.Close()
	if _, err := io.Copy(dst, src); err != nil {
		_ = os.Remove(dstPath)
		return "", func() {}, err
	}
	cleanup := func() { _ = os.Remove(dstPath) }
	return dstPath, cleanup, nil
}

func (s *LocalStorage) OutputPath(filename string) string {
	return filepath.Join(s.OutputDir, safeFilename(filename))
}

func (s *LocalStorage) ListOutputs() ([]domain.ProcessedFile, error) {
	entries, err := os.ReadDir(s.OutputDir)
	if err != nil {
		return nil, err
	}
	files := make([]domain.ProcessedFile, 0)
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		info, err := entry.Info()
		if err != nil {
			continue
		}
		created := info.ModTime()
		files = append(files, domain.ProcessedFile{
			Name:      entry.Name(),
			Date:      created.Format("02/01/2006 15:04:05"),
			SizeBytes: info.Size(),
			Path:      filepath.Join(s.OutputDir, entry.Name()),
			CreatedAt: created,
		})
	}
	sort.Slice(files, func(i, j int) bool {
		return files[i].CreatedAt.After(files[j].CreatedAt)
	})
	return files, nil
}

func (s *LocalStorage) OpenOutput(filename string) (*os.File, os.FileInfo, error) {
	name := safeFilename(filename)
	if name == "" || name != filename {
		return nil, nil, fmt.Errorf("arquivo inválido")
	}
	path := filepath.Join(s.OutputDir, name)
	info, err := os.Stat(path)
	if err != nil {
		return nil, nil, err
	}
	if info.IsDir() {
		return nil, nil, fmt.Errorf("arquivo inválido")
	}
	file, err := os.Open(path)
	if err != nil {
		return nil, nil, err
	}
	return file, info, nil
}

func safeFilename(name string) string {
	name = filepath.Base(strings.TrimSpace(name))
	name = strings.ReplaceAll(name, "\\", "_")
	name = strings.ReplaceAll(name, "/", "_")
	name = strings.Map(func(r rune) rune {
		if r == '_' || r == '-' || r == '.' || r == ' ' || (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') {
			return r
		}
		return '_'
	}, name)
	return strings.Trim(name, ". ")
}
