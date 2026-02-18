package handlers

import (
	"fmt"
	"net/http"

	"github.com/skip2/go-qrcode"
	"qrprofiles/internal/models"
	"gorm.io/gorm"
)

// -------------------- GENERATE QR --------------------
func GenerateQRCodeHandler(db *gorm.DB, baseURL string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// Get profile slug from query
		slug := r.URL.Query().Get("slug")
		if slug == "" {
			http.Error(w, "Missing slug", http.StatusBadRequest)
			return
		}

		// Lookup profile
		var profile models.Profile
		if err := db.Where("slug = ?", slug).First(&profile).Error; err != nil {
			http.Error(w, "Profile not found", http.StatusNotFound)
			return
		}

		// URL that QR code points to
		targetURL := fmt.Sprintf("%s/p/%s", baseURL, profile.Slug)

		// Generate QR code PNG
		qrPNG, err := qrcode.Encode(targetURL, qrcode.Medium, 256)
		if err != nil {
			http.Error(w, "Failed to generate QR code", http.StatusInternalServerError)
			return
		}

		// Serve PNG
		w.Header().Set("Content-Type", "image/png")
		w.Header().Set("Content-Disposition", fmt.Sprintf("inline; filename=%s.png", profile.Slug))
		w.Write(qrPNG)
	}
}
