package localfs

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/DrummDaddy/document-server/internal/domain"
	"github.com/DrummDaddy/document-server/internal/repository"
	"github.com/google/uuid"
)

type localFS struct {
	uploadDir string
}

func NewLocalFS(uploadDir string) repository.FileStorage {
	return &localFS{uploadDir: uploadDir}
}

func (s *localFS) Save(ctx context.Context, id uuid.UUID, name string, data []byte) error {
	if err := os.MkdirAll(s.uploadDir, 0755); err != nil {
		return domain.NewInternal(err)
	}
	ext := filepath.Ext(name)
	safeName := fmt.Sprintf("%s%s", id.String(), ext)
	filePath := filepath.Join(s.uploadDir, safeName)

	f, err := os.Create(filePath)
	if err != nil {
		return domain.NewInternal(err)
	}
	defer f.Close()
	if _, err := f.Write(data); err != nil {
		return domain.NewInternal(err)
	}
	return nil
}

func (s *localFS) Get(ctx context.Context, id uuid.UUID) ([]byte, string, error) {
	entries, err := os.ReadDir(s.uploadDir)
	if err != nil {
		return nil, "", domain.NewInternal(err)
	}

	var filePath string
	var mime string
	for _, entry := range entries {
		if strings.HasPrefix(entry.Name(), id.String()) {
			filePath = filepath.Join(s.uploadDir, entry.Name())
			ext := filepath.Ext(entry.Name())
			mime = mimeFromExtensions(ext)
			break
		}
	}

	if filePath == "" {
		return nil, "", domain.NewForbidden("files not found")
	}

	data, err := os.ReadFile(filePath)
	if err != nil {
		return nil, "", domain.NewInternal(err)
	}
	return data, mime, nil
}

func (s *localFS) Delete(ctx context.Context, id uuid.UUID) error {
	entries, err := os.ReadDir(s.uploadDir)
	if err != nil {
		return domain.NewInternal(err)
	}
	for _, entry := range entries {
		if strings.HasPrefix(entry.Name(), id.String()) {
			filePath := filepath.Join(s.uploadDir, entry.Name())
			if err := os.Remove(filePath); err != nil {
				return domain.NewInternal(err)
			}
			return nil
		}

	}
	return domain.NewForbidden("files not found")
}

func mimeFromExtensions(ext string) string {
	mimiTypes := map[string]string{
		".jpg":  "image/jpeg",
		".jpeg": "image/jpeg",
		".png":  "image/png",
		".gif":  "image/gif",
		".pdf":  "application/pdf",
		".txt":  "text/plain",
		".json": "application/json",
		".xml":  "application/xml",
		".html": "text/html",
		".csv":  "text/csv",
		".doc":  "application/msword",
		".docx": "application/vnd.openxmlformats-officedocument.wordprocessingml.document",
		".xls":  "application/vnd.ms-excel",
		".xlsx": "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet",
	}
	if mime, ok := mimiTypes[strings.ToLower(ext)]; ok {
		return mime
	}
	return "application/octet-stream"
}
