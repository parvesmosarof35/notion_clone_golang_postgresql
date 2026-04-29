package models

import "time"

type User struct {
	ID                int       `json:"id"`
	Email             string    `json:"email"`
	Password          string    `json:"-"` // never return password in JSON
	IsVerified        bool      `json:"is_verified"`
	VerificationToken string    `json:"-"`
	ResetToken        string    `json:"-"`
	ResetTokenExpiry  time.Time `json:"-"`
	CreatedAt         time.Time `json:"created_at"`
}
