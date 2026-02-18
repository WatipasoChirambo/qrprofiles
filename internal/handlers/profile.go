package handlers

import (
	"fmt"
	"html/template"
	"io"
	"mime/multipart"
	"net/http"
	"os"
	"path/filepath"
	"github.com/gorilla/csrf"
	"strings"
	"time"
	"log"
	"github.com/go-chi/chi/v5"

	"github.com/google/uuid"
	"github.com/skip2/go-qrcode"
	"gorm.io/gorm"

	"qrprofiles/internal/models"
)

var (
	profileTemplate  = template.Must(template.ParseFiles("./templates/create_profile.html"))
)

// -------------------- CREATE PROFILE --------------------
var createProfileTemplate = template.Must(template.ParseFiles("./templates/create_profile.html"))

func CreateProfileHandler(db *gorm.DB) http.HandlerFunc {
    return func(w http.ResponseWriter, r *http.Request) {
        user, err := GetCurrentUser(db, r)
        if err != nil {
            http.Error(w, "Unauthorized", http.StatusUnauthorized)
            return
        }

        if r.Method == http.MethodGet {
            tmpl := template.Must(template.ParseFiles("templates/create_profile.html"))
            tmpl.Execute(w, map[string]interface{}{
                "CSRFField": csrf.TemplateField(r),
            })
            return
        }

        if err := r.ParseMultipartForm(10 << 20); err != nil {
            http.Error(w, "Failed to parse form", http.StatusBadRequest)
            return
        }

        displayName := r.FormValue("display_name")
        profileType := r.FormValue("type")
        bio := r.FormValue("bio")
        phone := r.FormValue("phone")
        website := r.FormValue("website")

        uploadsDir := "./uploads"
        os.MkdirAll(uploadsDir, os.ModePerm)

        var avatarURL, companyLogoURL string
        if profileType == "individual" {
            file, handler, err := r.FormFile("avatar")
            if err == nil {
                defer file.Close()
                filename := fmt.Sprintf("%s_%s", uuid.New().String(), handler.Filename)
                dst := filepath.Join(uploadsDir, filename)
                if err := saveFile(file, dst); err != nil {
                    http.Error(w, "Failed to save avatar", http.StatusInternalServerError)
                    return
                }
                avatarURL = "/uploads/" + filename
            }
        } else if profileType == "company" {
            file, handler, err := r.FormFile("logo")
            if err == nil {
                defer file.Close()
                filename := fmt.Sprintf("%s_%s", uuid.New().String(), handler.Filename)
                dst := filepath.Join(uploadsDir, filename)
                if err := saveFile(file, dst); err != nil {
                    http.Error(w, "Failed to save logo", http.StatusInternalServerError)
                    return
                }
                companyLogoURL = "/uploads/" + filename
            }
        }

        slug := generateSlug(displayName)

        profile := models.Profile{
            ID:             uuid.New(),
            UserID:         user.ID,
            Type:           profileType,
            DisplayName:    displayName,
            Bio:            bio,
            Phone:          phone,
            Website:        website,
            AvatarURL:      avatarURL,
            CompanyLogoURL: companyLogoURL,
            Slug:           slug,
            CreatedAt:      time.Now(),
        }

        if err := db.Create(&profile).Error; err != nil {
            http.Error(w, "Failed to create profile", http.StatusInternalServerError)
            return
        }

        // Generate QR code
        qrDir := filepath.Join(uploadsDir, "qrcodes")
        os.MkdirAll(qrDir, os.ModePerm)
        qrPath := filepath.Join(qrDir, profile.Slug+".png")
        baseURL := os.Getenv("BASE_URL")
        if baseURL == "" {
            baseURL = "http://localhost:8080"
        }
        targetURL := fmt.Sprintf("%s/p/%s", baseURL, profile.Slug)
        if err := qrcode.WriteFile(targetURL, qrcode.Medium, 256, qrPath); err != nil {
            log.Println("Failed to save QR code:", err)
        }

        // Redirect to dashboard
        http.Redirect(w, r, "/dashboard", http.StatusSeeOther)
    }
}

// -------------------- VCARD HANDLER --------------------
func VCardHandler(db *gorm.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id := chi.URLParam(r, "id") // <- get the ID from URL
		if id == "" {
			http.Error(w, "Missing profile ID", http.StatusBadRequest)
			return
		}

		var profile models.Profile
		if err := db.Where("id = ?", id).First(&profile).Error; err != nil {
			http.Error(w, "Profile not found", http.StatusNotFound)
			return
		}

		vcard := fmt.Sprintf(
			`BEGIN:VCARD
VERSION:3.0
FN:%s
TEL;TYPE=CELL:%s
URL:%s
END:VCARD
`, profile.DisplayName, profile.Phone, profile.Website)

		filename := fmt.Sprintf("%s.vcf", profile.Slug)
		w.Header().Set("Content-Type", "text/vcard")
		w.Header().Set("Content-Disposition", fmt.Sprintf("attachment; filename=%s", filename))
		w.Write([]byte(vcard))
	}
}


// -------------------- HELPERS --------------------

// saveFile writes uploaded file to disk
func saveFile(srcFile multipart.File, dst string) error {
	dstFile, err := os.Create(dst)
	if err != nil {
		return err
	}
	defer dstFile.Close()
	_, err = io.Copy(dstFile, srcFile)
	return err
}

// generateSlug creates URL-friendly slug + random suffix
func generateSlug(name string) string {
	slug := strings.ToLower(name)
	slug = strings.ReplaceAll(slug, " ", "-")
	slug = strings.ReplaceAll(slug, "_", "-")
	slug = strings.Map(func(r rune) rune {
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') || r == '-' {
			return r
		}
		return -1
	}, slug)
	return slug + "-" + uuid.New().String()[:8]
}

func DeleteProfileHandler(db *gorm.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
			return
		}

		user, err := GetCurrentUser(db, r)
		if err != nil {
			http.Redirect(w, r, "/login", http.StatusSeeOther)
			return
		}

		slug := strings.TrimPrefix(r.URL.Path, "/profile/delete/")
		var profile models.Profile
		if err := db.Where("slug = ? AND user_id = ?", slug, user.ID).First(&profile).Error; err != nil {
			http.Error(w, "Profile not found", http.StatusNotFound)
			return
		}

		if err := db.Delete(&profile).Error; err != nil {
			http.Error(w, "Failed to delete profile", http.StatusInternalServerError)
			return
		}

		http.Redirect(w, r, "/dashboard", http.StatusSeeOther)
	}
}


func EditProfileHandler(db *gorm.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		user, err := GetCurrentUser(db, r)
		if err != nil {
			http.Redirect(w, r, "/login", http.StatusSeeOther)
			return
		}

		slug := strings.TrimPrefix(r.URL.Path, "/profile/edit/")
		var profile models.Profile
		if err := db.Where("slug = ? AND user_id = ?", slug, user.ID).First(&profile).Error; err != nil {
			http.Error(w, "Profile not found", http.StatusNotFound)
			return
		}

		if r.Method == http.MethodGet {
			tmpl := template.Must(template.ParseFiles("./templates/profile_edit.html"))
			tmpl.Execute(w, profile)
			return
		}

		// POST: update profile
		displayName := r.FormValue("display_name")
		bio := r.FormValue("bio")
		phone := r.FormValue("phone")
		website := r.FormValue("website")

		profile.DisplayName = displayName
		profile.Bio = bio
		profile.Phone = phone
		profile.Website = website

		db.Save(&profile)
		http.Redirect(w, r, "/dashboard", http.StatusSeeOther)
	}
}
