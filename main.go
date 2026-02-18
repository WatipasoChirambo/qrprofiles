package main

import (
	"fmt"
	"log"
	"net/http"
	"os"
	"time"
	"html/template"

	"github.com/joho/godotenv"
	"github.com/gorilla/csrf"
	"github.com/go-chi/chi/v5"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"

	"qrprofiles/internal/models"
	"qrprofiles/internal/handlers"
)

var db *gorm.DB

func main() {
	// Load .env
	godotenv.Load()

	// -----------------------------
	// Connect to PostgreSQL with retry
	// -----------------------------
	dsn := os.Getenv("DB_DSN")
	var err error
	var database *gorm.DB

	for i := 0; i < 10; i++ {
		database, err = gorm.Open(postgres.Open(dsn), &gorm.Config{})
		if err == nil {
			break
		}
		log.Printf("Waiting for DB to be ready... (%d/10)\n", i+1)
		time.Sleep(3 * time.Second)
	}

	if err != nil {
		log.Fatal("[error] failed to initialize database:", err)
	}
	db = database

	// -----------------------------
	// Auto-migrate models
	// -----------------------------
	if err := db.AutoMigrate(&models.User{}, &models.Profile{}, &models.QRScan{}); err != nil {
		log.Fatal("[error] failed to migrate tables:", err)
	}
	fmt.Println("Database connected and tables migrated ✅")

	// -----------------------------
	// Chi router + CSRF
	// -----------------------------
	r := chi.NewRouter()

	csrfKey := []byte(os.Getenv("CSRF_KEY"))
	if len(csrfKey) < 32 {
		csrfKey = []byte("32-byte-long-auth-key-123456789012") // dev fallback
	}

	csrfMiddleware := csrf.Protect(
		csrfKey,
		csrf.Secure(false), // HTTP for local dev
		csrf.TrustedOrigins([]string{
			"localhost:8080",
			"127.0.0.1:8080",
		}),
	)


	r.Use(csrfMiddleware)

	// -----------------------------
	// Serve uploads
	// -----------------------------
	fs := http.FileServer(http.Dir("./uploads"))
	r.Handle("/uploads/*", http.StripPrefix("/uploads/", fs))

	// -----------------------------
	// Routes
	// -----------------------------
	r.Get("/", func(w http.ResponseWriter, r *http.Request) {
		tmpl := template.Must(template.ParseFiles("./templates/index.html"))
		if err := tmpl.Execute(w, nil); err != nil {
			http.Error(w, "Failed to render template", http.StatusInternalServerError)
			return
		}
	})

	// Authentication routes
	r.HandleFunc("/register", handlers.RegisterHandler(db))
	r.Get("/subscriptions", handlers.SubscriptionPageHandler())
	r.HandleFunc("/login", handlers.LoginHandler(db))
	r.HandleFunc("/dashboard", handlers.DashboardHandler(db))
	r.HandleFunc("/logout", handlers.LogoutHandler())

	// Profile creation
	r.HandleFunc("/profile/create", handlers.CreateProfileHandler(db))
	r.HandleFunc("/dashboard", handlers.DashboardHandler(db))
	r.HandleFunc("/profile/delete/{slug}", handlers.DeleteProfileHandler(db))
	r.HandleFunc("/profile/edit/{slug}", handlers.EditProfileHandler(db))
	r.HandleFunc("/checkout", handlers.CheckoutHandler(db))
	r.HandleFunc("/checkout/pay", handlers.CheckoutPayHandler(db))


	// Base URL for QR generation
	baseURL := os.Getenv("BASE_URL")
	if baseURL == "" {
		baseURL = "http://localhost:8080"
	}
	r.HandleFunc("/profile/qrcode", handlers.GenerateQRCodeHandler(db, baseURL))

	// Profile pages with slug + analytics
	r.Get("/vcard/{id}", handlers.VCardHandler(db))
	r.HandleFunc("/p/{slug}", handlers.ProfilePageHandler(db))

	// -----------------------------
	// Start server
	// -----------------------------
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	log.Printf("Server running on :%s\n", port)
	if err := http.ListenAndServe(":"+port, r); err != nil {
		log.Fatal("[error] failed to start server:", err)
	}
}