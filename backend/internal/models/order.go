package models

type Order struct {
	ID        string  `json:"id" gorm:"type:uuid;primary_key;default
