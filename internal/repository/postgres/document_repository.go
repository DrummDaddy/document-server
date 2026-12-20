package postgres

import (
	"context"
	"errors"
	"fmt"

	"github.com/DrummDaddy/document-server/internal/domain"
	"github.com/DrummDaddy/document-server/internal/repository"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type documentRepository struct {
	pool *pgxpool.Pool
}

func NewDocumentRepository(pool *pgxpool.Pool) repository.DocumentRepository {
	return &documentRepository{pool: pool}
}

func (r *documentRepository) Create(ctx context.Context, doc *domain.Document) error {
	query := `
 INSERT INTO documents (id, owner_login, name, has_file, is_public, mime, json_data, grant_list, created_at)
 VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)`
	_, err := r.pool.Exec(ctx, query, doc.ID, doc.OwnerLogin, doc.HasFile, doc.IsPublic,
		doc.MIME, doc.JSON, doc.Grant, doc.CreatedAt,
	)
	if err != nil {
		return domain.NewInternal(err)
	}
	return nil
}
func (r *documentRepository) FindByID(ctx context.Context, id uuid.UUID) (*domain.Document, error) {
	query := `
		SELECT id, owner_login, name, has_file, is_public, mime, json_data, grant_list, created_at
		FROM documents
		WHERE id = $1
	`
	var doc domain.Document
	var grantList []string
	err := r.pool.QueryRow(ctx, query, id).Scan(
		&doc.ID, &doc.OwnerLogin, &doc.Name, &doc.HasFile, &doc.IsPublic,
		&doc.MIME, &doc.JSON, &grantList, &doc.CreatedAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, domain.NewForbidden("document not found")
	}
	if err != nil {
		return nil, domain.NewInternal(err)
	}
	doc.Grant = grantList
	return &doc, nil
}

func (r *documentRepository) ListByOwner(ctx context.Context, ownerLogin string, key, value string, limit int) ([]*domain.Document, error) {
	query := `
		SELECT id, owner_login, name, has_file, is_public, mime, json_data, grant_list, created_at
		FROM documents
		WHERE owner_login = $1
	`
	args := []any{ownerLogin}
	argIdx := 2

	if key != "" && value != "" {
		query += fmt.Sprintf(" AND %s = $%d", sanitizeColumn(key), argIdx)
		args = append(args, value)
		argIdx++
	}

	query += " ORDER BY name ASC, created_at DESC"

	if limit > 0 {
		query += fmt.Sprintf(" LIMIT $%d", argIdx)
		args = append(args, limit)
	}

	rows, err := r.pool.Query(ctx, query, args...)
	if err != nil {
		return nil, domain.NewInternal(err)
	}
	defer rows.Close()

	var docs []*domain.Document
	for rows.Next() {
		var doc domain.Document
		var grantList []string
		if err := rows.Scan(
			&doc.ID, &doc.OwnerLogin, &doc.Name, &doc.HasFile, &doc.IsPublic,
			&doc.MIME, &doc.JSON, &grantList, &doc.CreatedAt,
		); err != nil {
			return nil, domain.NewInternal(err)
		}
		doc.Grant = grantList
		docs = append(docs, &doc)
	}
	if err := rows.Err(); err != nil {
		return nil, domain.NewInternal(err)
	}
	return docs, nil
}

func (r *documentRepository) Delete(ctx context.Context, id uuid.UUID) error {
	query := `DELETE FROM documents WHERE id = $1`
	tag, err := r.pool.Exec(ctx, query, id)
	if err != nil {
		return domain.NewInternal(err)
	}
	if tag.RowsAffected() == 0 {
		return domain.NewForbidden("document not found")
	}
	return nil
}

func sanitizeColumn(col string) string {
	allowed := map[string]bool{
		"name": true, "has_file": true, "is_public": true,
	}
	if allowed[col] {
		return col
	}
	return "name"
}
