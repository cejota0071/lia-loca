package handlers

import (
	"net/http"
	"time"

	"lia-loca/backend/internal/models"
	"lia-loca/backend/internal/utils"
	"lia-loca/backend/internal/middleware"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
	"github.com/golang-jwt/jwt/v5"
)

type AuthHandler struct {
	DB *gorm.DB
	JWTSecret string
}

type LoginRequest struct {
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password
