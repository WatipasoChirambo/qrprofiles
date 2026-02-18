package handlers

import (
	"html/template"
	"net/http"

	"gorm.io/gorm"
	"qrprofiles/internal/models"
)

var dashboardTemplate = template.Must(template.ParseFiles("./templates/dashboard.html"))

type DashboardData struct {
	User     models.User
	Profiles []models.Profile
}


// ---------------- DASHBOARD ----------------
func DashboardHandler(db *gorm.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		user, err := GetCurrentUser(db, r)
		if err != nil {
			http.Redirect(w, r, "/login", http.StatusSeeOther)
			return
		}

		// Load user profiles
		var profiles []models.Profile
		db.Where("user_id = ?", user.ID).Find(&profiles)

		dashboardTemplate.Execute(w, map[string]interface{}{
			"User":     user,
			"Profiles": profiles,
		})
	}
}