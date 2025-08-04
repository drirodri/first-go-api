package models

import (
	"fmt"
	"time"
)

type UserRole string

const (
	UserRoleUser UserRole = "user"
	UserRoleAdmin UserRole = "admin"
)

type User struct {
	ID       int       `json:"id"`
	UserName string    `json:"username"`
	Email    string    `json:"email"`
	Password string    `json:"password"`
	Created  time.Time `json:"created"`
	Updated  time.Time    `json:"updated"`
	Role     UserRole  `json:"role"`
}

func (r UserRole) IsValid() bool {
    switch r {
    case UserRoleUser, UserRoleAdmin:
        return true
    default:
        return false
    }
}

func UserRoleFromString(roleStr string) (UserRole, error) {
    role := UserRole(roleStr)
    if !role.IsValid() {
        return UserRoleUser, fmt.Errorf("invalid role: %s", roleStr)
    }
    return role, nil
}
