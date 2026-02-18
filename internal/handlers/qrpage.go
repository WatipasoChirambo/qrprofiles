package handlers

import (
	"html/template"
	"net/http"
	"path/filepath"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"

	"qrprofiles/internal/models"
)

type ProfilePageData struct {
	Profile models.Profile
	IP      string
}

// -------------------- PROFILE PAGE + QR ANALYTICS --------------------
func ProfilePageHandler(db *gorm.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		slug := r.URL.Path[len("/p/"):]
		if slug == "" {
			http.NotFound(w, r)
			return
		}

		var profile models.Profile
		if err := db.Where("slug = ?", slug).First(&profile).Error; err != nil {
			http.NotFound(w, r)
			return
		}

		// Log analytics
		ip := r.RemoteAddr
		userAgent := r.UserAgent()
		scan := models.QRScan{
			ID:        uuid.New(),
			ProfileID: profile.ID,
			IPAddress: ip,
			UserAgent: userAgent,
			CreatedAt: time.Now(),
		}
		if err := db.Create(&scan).Error; err != nil {
			// just log warning
			println("Warning: failed to log QR scan:", err.Error())
		}

		// Load template
		tmplPath := filepath.Join("templates", "profile.html")
		tmpl, err := template.ParseFiles(tmplPath)
		if err != nil {
			http.Error(w, "Failed to load template", http.StatusInternalServerError)
			return
		}

		data := ProfilePageData{
			Profile: profile,
			IP:      ip,
		}

		// Execute template
		if err := tmpl.Execute(w, data); err != nil {
			http.Error(w, "Failed to render template", http.StatusInternalServerError)
			return
		}
	}
}
