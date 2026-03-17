package models

import (
	"time"

	"gorm.io/gorm"
)

type Lead struct {
	gorm.Model
	Name      string    `json:"name" gorm:"size:100;not null"`
	Phone     string    `json:"phone" gorm:"size:20;not null"`
	Email     string    `json:"email" gorm:"size:100"`
	Message   string    `json:"message" gorm:"type:text"`
	Source    string    `json:"source" gorm:"size:50;default:'web'"`
	Converted bool      `json:"converted" gorm:"default:false"`
	CreatedAt time.Time `json:"created_at"`
}
