package http

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/DrummDaddy/document-server/internal/cache"
	"github.com/DrummDaddy/document-server/internal/domain"
	"github.com/DrummDaddy/document-server/internal/service"
	"github.com/google/uuid"
)

type mockUserRepository struct {
	users map[string]*domain.User
}

func (m *mockUserRepository) Create(ctx context.Context, user *domain.User) error {
	if _, exists := m.users[user.Login]; exists {
		return domain.NewBadRequest("login already exists")
	}
	m.users[user.Login] = user
	return nil
}

func (m *mockUserRepository) FindByLogin(ctx context.Context, login string) (*domain.User, error) {
	user, exists := m.users[login]
	if !exists {
		return nil, domain.NewUnauthorized("invalid login or password")
	}
	return user, nil
}

type mockDocumentRepository struct {
	docs map[uuid.UUID]*domain.Document
}

func (m *mockDocumentRepository) Create(ctx context.Context, doc *domain.Document) error {
	m.docs[doc.ID] = doc
	return nil
}

func (m *mockDocumentRepository) FindByID(ctx context.Context, id uuid.UUID) (*domain.Document, error) {
	doc, exists := m.docs[id]
	if !exists {
		return nil, domain.NewForbidden("document not found")
	}
	return doc, nil
}

func (m *mockDocumentRepository) ListByOwner(ctx context.Context, ownerLogin string, key, value string, limit int) ([]*domain.Document, error) {
	var docs []*domain.Document
	for _, doc := range m.docs {
		if doc.OwnerLogin == ownerLogin {
			docs = append(docs, doc)
		}
	}
	return docs, nil
}

func (m *mockDocumentRepository) Delete(ctx context.Context, id uuid.UUID) error {
	if _, exists := m.docs[id]; !exists {
		return domain.NewForbidden("document not found")
	}
	delete(m.docs, id)
	return nil
}

type mockFileStorage struct {
	files map[uuid.UUID][]byte
}

func (m *mockFileStorage) Save(ctx context.Context, id uuid.UUID, name string, data []byte) error {
	m.files[id] = data
	return nil
}

func (m *mockFileStorage) Get(ctx context.Context, id uuid.UUID) ([]byte, string, error) {
	data, exists := m.files[id]
	if !exists {
		return nil, "", domain.NewForbidden("file not found")
	}
	return data, "application/octet-stream", nil
}

func (m *mockFileStorage) Delete(ctx context.Context, id uuid.UUID) error {
	if _, exists := m.files[id]; !exists {
		return domain.NewForbidden("file not found")
	}
	delete(m.files, id)
	return nil
}

func setupTestHandler() *Handler {
	userRepo := &mockUserRepository{users: make(map[string]*domain.User)}
	docRepo := &mockDocumentRepository{docs: make(map[uuid.UUID]*domain.Document)}
	fileStore := &mockFileStorage{files: make(map[uuid.UUID][]byte)}
	cacheStore, _ := cache.NewRistrettoCache(1000, 1000000, 5*time.Minute)

	authService := service.NewAuthService(userRepo, "test-admin-token")
	docService := service.NewDocumentService(docRepo, fileStore, cacheStore)

	return NewHandler(authService, docService)
}

func TestRegister(t *testing.T) {
	handler := setupTestHandler()

	body := map[string]string{
		"token": "test-admin-token",
		"login": "testuser123",
		"pswd":  "Test1234!",
	}
	jsonBody, _ := json.Marshal(body)
	req := httptest.NewRequest(http.MethodPost, "/api/register", bytes.NewReader(jsonBody))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	handler.Register(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("expected status 200, got %d", w.Code)
	}

	var resp domain.Response
	json.Unmarshal(w.Body.Bytes(), &resp)
	if resp.Body == nil {
		t.Error("expected response body, got nil")
	}
}

func TestLogin(t *testing.T) {
	handler := setupTestHandler()

	regBody := map[string]string{
		"token": "test-admin-token",
		"login": "testuser123",
		"pswd":  "Test1234!",
	}
	jsonBody, _ := json.Marshal(regBody)
	regReq := httptest.NewRequest(http.MethodPost, "/api/register", bytes.NewReader(jsonBody))
	regReq.Header.Set("Content-Type", "application/json")
	regW := httptest.NewRecorder()
	handler.Register(regW, regReq)

	loginBody := "login=testuser123&pswd=Test1234!"
	loginReq := httptest.NewRequest(http.MethodPost, "/api/auth", bytes.NewBufferString(loginBody))
	loginReq.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	loginW := httptest.NewRecorder()

	handler.Login(loginW, loginReq)

	if loginW.Code != http.StatusOK {
		t.Errorf("expected status 200, got %d", loginW.Code)
	}

	var resp domain.Response
	json.Unmarshal(loginW.Body.Bytes(), &resp)
	if resp.Body == nil {
		t.Error("expected response body with token, got nil")
	}
}
