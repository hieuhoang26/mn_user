package dto

import "time"

type UserCreateReq struct {
	Name     string    `json:"name" binding:"required"`
	Email    string    `json:"email" binding:"required,email"`
	Password string    `json:"password" binding:"required,min=6"`
	DOB      time.Time `json:"dob" binding:"required"`
	Avatar   string    `json:"avatar"`
}

type UserUpdateReq struct {
	Name   string    `json:"name,omitempty"`
	Email  string    `json:"email,omitempty"`
	DOB    time.Time `json:"dob,omitempty"`
	Avatar string    `json:"avatar,omitempty"`
}
type LoginRequest struct {
	Email    string `json:"email" example:"john@example.com"`
	Password string `json:"password" example:"123456"`
}
