package http

import (
	"encoding/json"
	"io"
	"net/http"
	"strconv"
	"strings"

	"github.com/DrummDaddy/document-server/internal/domain"
	"github.com/DrummDaddy/document-server/internal/service"
	"github.com/google/uuid"
)

type Handler struct {
	authService *service.AuthService
	docService  *service.DocumentService
}

func NewHandler(authService *service.AuthService, docService *service.DocumentService) *Handler {
	return &Handler{
		authService: authService,
		docService:  docService,
	}
}

func (h *Handler) Register(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, domain.NewMethodNotAllowed("only POST allowed"))
		return
	}
	var req struct {
		Token string `json:"token"`
		Login string `json:"login"`
		Pswd  string `json:"pswd"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, domain.NewBadRequest("invalid request body"))
		return
	}

	if err := h.authService.Register(r.Context(), req.Token, req.Login, req.Pswd); err != nil {
		writeError(w, err)
		return
	}

	writeSuccess(w, map[string]string{"login": req.Login})
}

func (h *Handler) Login(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, domain.NewMethodNotAllowed("only POST allowed"))
		return
	}
	if err := r.ParseForm(); err != nil {
		writeError(w, domain.NewBadRequest("invalid from data"))
		return
	}
	login := r.FormValue("login")
	pswd := r.FormValue("pswd")

	if login == "" || pswd == "" {
		writeError(w, domain.NewBadRequest("login and password are required"))
		return
	}

	token, err := h.authService.Login(r.Context(), login, pswd)
	if err != nil {
		writeError(w, err)
		return
	}
	writeSuccess(w, map[string]string{"token": token})
}

func (h *Handler) Logout(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodDelete {
		writeError(w, domain.NewMethodNotAllowed("only DELETE allowed"))
		return
	}

	token := strings.TrimPrefix(r.URL.Path, "/api/auth/")
	if token == "" {
		writeError(w, domain.NewBadRequest("token is required"))
		return
	}

	if err := h.authService.Logout(r.Context(), token); err != nil {
		writeError(w, err)
		return
	}

	writeSuccess(w, map[string]bool{token: true})
}

func (h *Handler) CreateDocument(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, domain.NewMethodNotAllowed("only POST allowed"))
		return
	}

	ownerLogin := getUserLogin(r.Context())
	if ownerLogin == "" {
		writeError(w, domain.NewUnauthorized("user not authenticated"))
		return
	}

	if err := r.ParseMultipartForm(32 << 20); err != nil {
		writeError(w, domain.NewBadRequest("invalid multipart form"))
		return
	}

	metaStr := r.FormValue("meta")
	if metaStr == "" {
		writeError(w, domain.NewBadRequest("meta is required"))
		return
	}

	var meta service.DocumentMeta
	if err := json.Unmarshal([]byte(metaStr), &meta); err != nil {
		writeError(w, domain.NewBadRequest("invalid meta data"))
		return
	}

	var jsonData interface{}
	if jsonStr := r.FormValue("json"); jsonStr != "" {
		if err := json.Unmarshal([]byte(jsonStr), &jsonData); err != nil {
			writeError(w, domain.NewBadRequest("invalid json data"))
			return
		}
		meta.JSON = jsonData
	}

	var fileData []byte
	if meta.HasFile {
		file, _, err := r.FormFile("file")
		if err != nil {
			writeError(w, domain.NewBadRequest("invalid file data"))
			return
		}
		defer file.Close()
		fileData, err = io.ReadAll(file)
		if err != nil {
			writeError(w, domain.NewInternal(err))
			return
		}
	}

	doc, err := h.docService.CreateDocument(r.Context(), ownerLogin, &meta, fileData)
	if err != nil {
		writeError(w, err)
		return
	}

	writeData(w, map[string]interface{}{
		"json": doc.JSON,
		"file": doc.Name,
	})
}

func (h *Handler) GetDocumentList(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		writeError(w, domain.NewMethodNotAllowed("only GET and HEAD method is allowed"))
		return
	}

	ownerLogin := getUserLogin(r.Context())

	if login := r.URL.Query().Get("login"); login != "" {
		ownerLogin = login
	}

	key := r.URL.Query().Get("key")
	value := r.URL.Query().Get("value")
	limitStr := r.URL.Query().Get("limit")
	limit := 0
	if limitStr != "" {
		if l, err := strconv.Atoi(limitStr); err == nil {
			limit = l
		}
	}

	docs, err := h.docService.GetDocumentList(r.Context(), ownerLogin, key, value, limit)
	if err != nil {
		writeError(w, err)
		return
	}

	type docDTO struct {
		ID      string   `json:"id"`
		Name    string   `json:"name"`
		MIME    string   `json:"mime"`
		File    bool     `json:"file"`
		Public  bool     `json:"public"`
		Created string   `json:"created"`
		Grant   []string `json:"grant"`
	}

	var docList []docDTO
	for _, doc := range docs {
		docList = append(docList, docDTO{
			ID:      doc.ID.String(),
			Name:    doc.Name,
			MIME:    doc.MIME,
			File:    doc.HasFile,
			Public:  doc.IsPublic,
			Created: doc.CreatedAt.Format("2006-01-02 15:04:05"),
			Grant:   doc.Grant,
		})
	}

	if r.Method == http.MethodHead {
		w.Header().Set("Content-Length", "application/json")
		w.WriteHeader(http.StatusOK)
		return
	}

	writeData(w, map[string]interface{}{
		"docs": docList,
	})
}

func (h *Handler) GetDocument(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		writeError(w, domain.NewMethodNotAllowed("only GET and HEAD method is allowed"))
		return
	}

	idStr := strings.TrimPrefix(r.URL.Path, "/api/docs/")
	id, err := uuid.Parse(idStr)
	if err != nil {
		writeError(w, domain.NewBadRequest("invalid document id"))
		return
	}
	ownerLogin := getUserLogin(r.Context())

	doc, fileData, err := h.docService.GetDocument(r.Context(), ownerLogin, id)
	if err != nil {
		writeError(w, err)
		return
	}

	if doc.HasFile && fileData != nil {
		w.Header().Set("Content-Type", doc.MIME)
		w.Header().Set("Content-Disposition", "inline; filename=\""+doc.Name+"\"")

		if r.Method == http.MethodHead {
			w.Header().Set("Content-Length", strconv.Itoa(len(fileData)))
			w.WriteHeader(http.StatusOK)
			return
		}

		w.WriteHeader(http.StatusOK)
		w.Write(fileData)
		return
	}

	if r.Method == http.MethodHead {
		w.Header().Set("Content-Length", "application/json")
		w.WriteHeader(http.StatusOK)
		return
	}
	writeData(w, doc.JSON)
}

func (h *Handler) DeleteDocument(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodDelete {
		writeError(w, domain.NewMethodNotAllowed("only DELETE method is allowed"))
		return
	}

	idStr := strings.TrimPrefix(r.URL.Path, "/api/docs/")
	id, err := uuid.Parse(idStr)
	if err != nil {
		writeError(w, domain.NewBadRequest("invalid document id"))
		return
	}

	ownerLogin := getUserLogin(r.Context())

	if err := h.docService.DeleteDocument(r.Context(), ownerLogin, id); err != nil {
		writeError(w, err)
		return
	}

	writeSuccess(w, map[string]bool{id.String(): true})
}
