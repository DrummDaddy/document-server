package domain

import "fmt"

type APIError struct {
	Code int    `json:"code"`
	Text string `json:"text"`
}

type Response struct {
	Err  *APIError `json:"error,omitempty"`
	Body any       `json:"response,omitempty"`
	Data any       `json:"data,omitempty"`
}

type AppError struct {
	HTTPStatus int
	Code       int
	Message    string
	inner      error
}

func (e *AppError) Error() string {
	if e.inner == nil {
		return fmt.Sprintf("%s: %v", e.Message, e.inner)
	}
	return e.Message
}

func (e *AppError) Unwrap() error {
	return e.inner
}

func NewBadRequest(msg string) *AppError {
	return &AppError{
		HTTPStatus: 400,
		Code:       400,
		Message:    msg,
	}
}
func NewUnauthorized(msg string) *AppError {
	return &AppError{
		HTTPStatus: 401,
		Code:       401,
		Message:    msg,
	}
}
func NewForbidden(msg string) *AppError {
	return &AppError{
		HTTPStatus: 403,
		Code:       403,
		Message:    msg,
	}
}

func NewMethodNotAllowed(msg string) *AppError {
	return &AppError{
		HTTPStatus: 405,
		Code:       405,
		Message:    msg,
	}
}

func NewNotImplemented(msg string) *AppError {
	return &AppError{
		HTTPStatus: 501,
		Code:       501,
		Message:    msg,
	}
}

func NewInternal(inner error) *AppError {
	return &AppError{
		HTTPStatus: 500,
		Code:       500,
		Message:    "Internal server error",
		inner:      inner,
	}
}
