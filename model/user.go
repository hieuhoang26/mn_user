package model

import (
	"time"

	"gorm.io/gorm"
)

// Add Tags to Struct Fields
type User struct {
	Id        int            `json:"id" gorm:"primaryKey;autoIncrement"`
	Name      string         `json:"name"`
	Email     string         `json:"email" gorm:"type:varchar(255);unique"`
	Password  string         `json:"-"`
	DOB       time.Time      `json:"dob"`
	Avatar    string         `json:"avatar"`
	CreatedAt *time.Time     `json:"created_at"` // may null
	UpdatedAt *time.Time     `json:"updated_at,omitempty"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`
}
