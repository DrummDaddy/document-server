package repository

import (
	"context"

	"github.com/DrummDaddy/document-server/internal/domain"
	"github.com/google/uuid"
)

type UserRepository interface {
	Create(ctx context.Context, user *domain.User) error
	FindByLogin(ctx context.Context, login string) (*domain.User, error)
}

type DocumentRepository interface {
	Create(ctx context.Context, document *domain.Document) error
	FindByID(ctx context.Context, id uuid.UUID) (*domain.Document, error)
	ListByOwner(ctx context.Context, ownerLogin string, key, value string, limit int) ([]*domain.Document, error)
	Delete(ctx context.Context, id uuid.UUID) error
}

type FileStorage interface {
	Save(ctx context.Context, id uuid.UUID, name string, data []byte) error
	Get(ctx context.Context, id uuid.UUID) ([]byte, string, error)
	Delete(ctx context.Context, id uuid.UUID) error
}
