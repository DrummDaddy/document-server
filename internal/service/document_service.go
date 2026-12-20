package service

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/DrummDaddy/document-server/internal/cache"
	"github.com/DrummDaddy/document-server/internal/domain"
	"github.com/DrummDaddy/document-server/internal/repository"
	"github.com/google/uuid"
)

type DocumentService struct {
	docRepo   repository.DocumentRepository
	fileStore repository.FileStorage
	cache     cache.Cache
}

type DocumentMeta struct {
	Name     string      `json:"name"`
	HasFile  bool        `json:"file"`
	IsPublic bool        `json:"public"`
	MIME     string      `json:"mime"`
	Grant    []string    `json:"grant"`
	JSON     interface{} `json:"json,omitempty"`
}

func NewDocumentService(
	docRepo repository.DocumentRepository,
	fileStore repository.FileStorage,
	cache cache.Cache) *DocumentService {
	return &DocumentService{
		docRepo:   docRepo,
		fileStore: fileStore,
		cache:     cache,
	}
}

func (s *DocumentService) CreateDocument(ctx context.Context, ownerLogin string, meta *DocumentMeta, fileData []byte) (*domain.Document, error) {
	if meta.Name == "" {
		return nil, domain.NewBadRequest("document name is required")
	}
	if meta.HasFile && len(fileData) == 0 {
		return nil, domain.NewBadRequest("file data is required")
	}
	doc := &domain.Document{
		ID:         uuid.New(),
		OwnerLogin: ownerLogin,
		Name:       meta.Name,
		HasFile:    meta.HasFile,
		IsPublic:   meta.IsPublic,
		MIME:       meta.MIME,
		Grant:      meta.Grant,
		CreatedAt:  time.Now(),
	}
	if meta.JSON != nil {
		jsonBytes, err := json.Marshal(meta.JSON)
		if err != nil {
			return nil, domain.NewBadRequest("invalid json data")
		}
		doc.JSON = jsonBytes
	}

	if meta.HasFile && len(fileData) > 0 {
		if err := s.fileStore.Save(ctx, doc.ID, meta.Name, fileData); err != nil {
			return nil, err
		}
	}
	if err := s.docRepo.Create(ctx, doc); err != nil {
		if meta.HasFile {
			_ = s.fileStore.Delete(ctx, doc.ID)
		}
		return nil, err
	}
	s.cache.InvalidateByPrefix(fmt.Sprintf("docs_list:%s", ownerLogin))
	return doc, nil
}

func (s *DocumentService) GetDocumentList(ctx context.Context, login, key, value string, limit int) ([]*domain.Document, error) {

	cacheKey := fmt.Sprintf("docs_list:%s:%s:%s:%d", login, key, value, limit)

	if cached, ok := s.cache.Get(cacheKey); ok {
		return cached.([]*domain.Document), nil
	}

	docs, err := s.docRepo.ListByOwner(ctx, login, key, value, limit)
	if err != nil {
		return nil, err
	}

	cost := int64(len(docs) * 100)
	s.cache.Set(cacheKey, docs, cost, 5*time.Minute)

	return docs, nil
}
func (s *DocumentService) GetDocument(ctx context.Context, login string, id uuid.UUID) (*domain.Document, []byte, error) {
	cacheKey := fmt.Sprintf("doc:%s", id.String())

	var doc *domain.Document
	if cached, ok := s.cache.Get(cacheKey); ok {
		doc = cached.(*domain.Document)
	} else {
		var err error
		doc, err = s.docRepo.FindByID(ctx, id)
		if err != nil {
			return nil, nil, err
		}
		s.cache.Set(cacheKey, doc, 100, 30*time.Second)
	}

	if !doc.CanAccess(login) {
		return nil, nil, domain.NewForbidden("access denied")
	}

	var fileData []byte
	if doc.HasFile {
		var mime string
		var err error
		fileData, mime, err = s.fileStore.Get(ctx, doc.ID)
		if err != nil {
			return nil, nil, err
		}
		if doc.MIME == "" {
			doc.MIME = mime
		}
	}
	return doc, fileData, nil
}

func (s *DocumentService) DeleteDocument(ctx context.Context, login string, id uuid.UUID) error {
	doc, err := s.docRepo.FindByID(ctx, id)
	if err != nil {
		return err
	}
	if doc.OwnerLogin != login {
		return domain.NewForbidden("only owner can delete document")
	}

	if doc.HasFile {
		if err := s.fileStore.Delete(ctx, doc.ID); err != nil {
			fmt.Printf("WARNING: failed to delete file %s: %v\n", id, err)
		}
	}
	if err := s.docRepo.Delete(ctx, id); err != nil {
		return err
	}

	s.cache.Invalidate(fmt.Sprintf("doc:%s", id.String()))
	s.cache.InvalidateByPrefix(fmt.Sprintf("docs_list:%s", login))
	return nil
}
