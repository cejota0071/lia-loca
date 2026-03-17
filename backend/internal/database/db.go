package database

import (
	"fmt"
	"os"

	"gorm.io/gorm"
	"gorm.io/driver/postgres"
	"gorm.io/driver/mongo"
)

func Connect() *gorm.DB {
	// MongoDB Atlas priority
	mongoURI := os.Getenv("MONGODB_URI")
	if mongoURI != "" {
		db, err := gorm.Open(mongo.Open(mongoURI), &gorm.Config{})
		if err
