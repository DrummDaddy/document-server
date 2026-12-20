package domain

import (
	"fmt"
	"time"

	"github.com/google/uuid"
)

type User struct {
	ID           uuid.UUID
	Login        string
	PasswordHash []byte
	CreatedAt    time.Time
}

type Document struct {
	ID         uuid.UUID
	OwnerLogin string
	Name       string
	HasFile    bool
	IsPublic   bool
	MIME       string
	JSON       []byte
	Grant      []string
	CreatedAt  time.Time
}

func (d *Document) CanAccess(login string) bool {
	if d.IsPublic || d.OwnerLogin == login {
		return true
	}
	for _, g := range d.Grant {
		if g == login {
			return true
		}
	}
	return false
}

func ValidateLogin(login string) error {
	if len(login) < 8 {
		return fmt.Errorf("login must be at least 8 characters")
	}
	for _, r := range login {
		isLetter := (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z')
		isDigit := r >= '0' && r <= '9'
		if !isLetter && !isDigit {
			return fmt.Errorf("login must contain only letters and digits")
		}
	}
	return nil

}

func ValidatePassword(pswd string) error {
	if len(pswd) < 8 {
		return fmt.Errorf("password must be at least 8 characters")
	}
	var lower, upper, digit, special bool
	for _, r := range pswd {
		switch {
		case r >= 'a' && r <= 'z':
			lower = true
		case r >= 'A' && r <= 'Z':
			upper = true
		case r >= '0' && r <= '9':
			digit = true
		default:
			special = true
		}
	}
	if !lower || !upper {
		return fmt.Errorf("password must contain letters in different cases")
	}
	if !digit {
		return fmt.Errorf("password must contain at least one digit")
	}
	if !special {
		return fmt.Errorf("password must contain at least one special character")
	}
	return nil
}
