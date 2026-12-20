package http

import (
	"encoding/json"
	"log/slog"
	"net/http"

	"github.com/DrummDaddy/document-server/internal/domain"
)

func writeResponse(w http.ResponseWriter, status int, resp *domain.Response) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)

	if err := json.NewEncoder(w).Encode(resp); err != nil {
		slog.Error("failed to encode response", "error", err)
	}
}

func writeError(w http.ResponseWriter, err error) {
	var appErr *domain.AppError
	if e, ok := err.(*domain.AppError); ok {
		appErr = e
	} else {
		appErr = domain.NewInternal(err)
	}

	writeResponse(w, appErr.HTTPStatus, &domain.Response{
		Err: &domain.APIError{
			Code: appErr.Code,
			Text: appErr.Message,
		},
	})
}

func writeSuccess(w http.ResponseWriter, body any) {
	writeResponse(w, http.StatusOK, &domain.Response{
		Body: body,
	})
}

func writeData(w http.ResponseWriter, data any) {
	writeResponse(w, http.StatusOK, &domain.Response{
		Data: data,
	})
}
