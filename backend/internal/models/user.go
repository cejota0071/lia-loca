package models

import (
	"time"
	"gorm.io/gorm"
)

type User struct {
	gorm.Model
	Name     string `json:"name" gorm:"size:100;not null"`
	Email    string `json:"email" gorm:"uniqueIndex;size:100;not null"`
	Password string `json:"-" gorm:"size:255;not null"`
	Phone    string `json:"phone" gorm:"size:20"`
	IsAdmin  bool   `json:"is_admin" gorm:"default:false"`
	LastLogin time.Time `json:"last_login"`
}
