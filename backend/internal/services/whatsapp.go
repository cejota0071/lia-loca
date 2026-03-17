package services

import (
	"fmt"
	"net/url"
)

func GenerateWhatsAppLink(phone string, message string) string {
	base := "https://wa.me/55" + phone
	return fmt.Sprintf("%s?text=%s", base
