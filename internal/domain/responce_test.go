package domain

import (
	"encoding/json"
	"testing"
)

func TestResponseSerialization(t *testing.T) {
	tests := []struct {
		name     string
		response Response
		expected string
	}{
		{
			name: "error response",
			response: Response{
				Err: &APIError{Code: 400, Text: "bad request"},
			},
			expected: `{"error":{"code":400,"text":"bad request"}}`,
		},
		{
			name: "success response with body",
			response: Response{
				Body: map[string]string{"token": "abc123"},
			},
			expected: `{"response":{"token":"abc123"}}`,
		},
		{
			name: "data response",
			response: Response{
				Data: map[string]interface{}{"docs": []string{}},
			},
			expected: `{"data":{"docs":[]}}`,
		},
		{
			name:     "empty response",
			response: Response{},
			expected: `{}`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			data, err := json.Marshal(tt.response)
			if err != nil {
				t.Fatalf("failed to marshal: %v", err)
			}
			if string(data) != tt.expected {
				t.Errorf("got %s, want %s", string(data), tt.expected)
			}
		})
	}
}
