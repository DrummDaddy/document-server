package domain

import (
	"testing"
)

func TestValidateLogin(t *testing.T) {
	tests := []struct {
		name    string
		login   string
		wantErr bool
		errMsg  string
	}{
		{
			name:    "valid login with letters and digits",
			login:   "testuser123",
			wantErr: false,
		},
		{
			name:    "valid login with uppercase",
			login:   "TestUser123",
			wantErr: false,
		},
		{
			name:    "too short login",
			login:   "short",
			wantErr: true,
			errMsg:  "login must be at least 8 characters",
		},
		{
			name:    "login with special characters",
			login:   "test_user!",
			wantErr: true,
			errMsg:  "login must contain only letters and digits",
		},
		{
			name:    "login with spaces",
			login:   "test user",
			wantErr: true,
			errMsg:  "login must contain only letters and digits",
		},
		{
			name:    "login with cyrillic",
			login:   "тестюзер",
			wantErr: true,
			errMsg:  "login must contain only letters and digits",
		},
		{
			name:    "empty login",
			login:   "",
			wantErr: true,
			errMsg:  "login must be at least 8 characters",
		},
		{
			name:    "exactly 8 characters",
			login:   "test1234",
			wantErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := ValidateLogin(tt.login)
			if (err != nil) != tt.wantErr {
				t.Errorf("ValidateLogin() error = %v, wantErr %v", err, tt.wantErr)
			}
			if err != nil && tt.errMsg != "" && err.Error() != tt.errMsg {
				t.Errorf("ValidateLogin() error = %v, wantErrMsg %v", err.Error(), tt.errMsg)
			}
		})
	}
}

func TestValidatePassword(t *testing.T) {
	tests := []struct {
		name    string
		pswd    string
		wantErr bool
		errMsg  string
	}{
		{
			name:    "valid password",
			pswd:    "Test1234!",
			wantErr: false,
		},
		{
			name:    "too short password",
			pswd:    "Test1!",
			wantErr: true,
			errMsg:  "password must be at least 8 characters",
		},
		{
			name:    "no uppercase",
			pswd:    "test1234!",
			wantErr: true,
			errMsg:  "password must contain letters in different cases",
		},
		{
			name:    "no lowercase",
			pswd:    "TEST1234!",
			wantErr: true,
			errMsg:  "password must contain letters in different cases",
		},
		{
			name:    "no digit",
			pswd:    "Testtest!",
			wantErr: true,
			errMsg:  "password must contain at least one digit",
		},
		{
			name:    "no special character",
			pswd:    "Test1234",
			wantErr: true,
			errMsg:  "password must contain at least one special character",
		},
		{
			name:    "empty password",
			pswd:    "",
			wantErr: true,
			errMsg:  "password must be at least 8 characters",
		},
		{
			name:    "exactly 8 characters",
			pswd:    "Test123!",
			wantErr: false,
		},
		{
			name:    "multiple special characters",
			pswd:    "Test123!@#",
			wantErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := ValidatePassword(tt.pswd)
			if (err != nil) != tt.wantErr {
				t.Errorf("ValidatePassword() error = %v, wantErr %v", err, tt.wantErr)
			}
			if err != nil && tt.errMsg != "" && err.Error() != tt.errMsg {
				t.Errorf("ValidatePassword() error = %v, wantErrMsg %v", err.Error(), tt.errMsg)
			}
		})
	}
}
