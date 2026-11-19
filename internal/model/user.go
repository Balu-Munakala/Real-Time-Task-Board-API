package model

import "github.com/Balu-Munakala/Real-Time-Task-Board-API/internal/base"

type Role string

const (
	RoleRL        Role = "reporting_lead"
	RoleDeveloper Role = "developer"
	RoleTester    Role = "tester"
	RoleBA        Role = "business_analyst"
)

type User struct {
	base.Base
	Username     string `json:"username" db:"username"`
	Name         string `json:"name" db:"name"`
	Email        string `json:"email" db:"email"`
	Role         Role   `json:"role" db:"role"`
	PasswordHash string `json:"password_hash" db:"password_hash"`
}
