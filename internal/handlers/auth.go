package handlers

import (
	"fmt"
	"html/template"
	"net/http"
	"time"

	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"

	"github.com/gorilla/csrf"
	"github.com/gorilla/sessions"
	"qrprofiles/internal/models"
)

var (
	registerTemplate = template.Must(template.ParseFiles("./templates/register.html"))
	loginTemplate    = template.Must(template.ParseFiles("./templates/login.html"))
	checkoutTemplate = template.Must(template.ParseFiles("./templates/checkout.html"))

	store = sessions.NewCookieStore([]byte("super-secret-key")) // env key in production
)

// ---------------- REGISTER ----------------
func RegisterHandler(db *gorm.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodGet {
			plan := r.URL.Query().Get("plan")
			if plan == "" {
				plan = "starter"
			}
			registerTemplate.Execute(w, map[string]interface{}{
				"CSRFField": csrf.TemplateField(r),
				"Plan":      plan,
			})
			return
		}

		if err := r.ParseForm(); err != nil {
			http.Error(w, "Invalid form submission", http.StatusBadRequest)
			return
		}

		username := r.FormValue("username")
		email := r.FormValue("email")
		password := r.FormValue("password")
		plan := r.FormValue("plan")
		billingCycle := r.FormValue("billing_cycle")

		if username == "" || email == "" || password == "" {
			http.Error(w, "All fields are required", http.StatusBadRequest)
			return
		}

		if plan == "" {
			plan = "starter"
		}
		if billingCycle == "" {
			billingCycle = "monthly"
		}

		// ---------------- PLAN PRICING ----------------
		var amount int
		switch plan {
		case "starter":
			amount = 0
		case "pro":
			if billingCycle == "yearly" {
				amount = 48000
			} else {
				amount = 5000
			}
		case "business":
			if billingCycle == "yearly" {
				amount = 144000
			} else {
				amount = 15000
			}
		default:
			http.Error(w, "Invalid subscription plan", http.StatusBadRequest)
			return
		}

		// ---------------- HASH PASSWORD ----------------
		hashed, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
		if err != nil {
			http.Error(w, "Failed to hash password", http.StatusInternalServerError)
			return
		}

		// ---------------- CREATE USER ----------------
		user := models.User{
			ID:           uuid.New(),
			Username:     username,
			Email:        email,
			PasswordHash: string(hashed),
			Plan:         plan,
			BillingCycle: billingCycle,
			AmountPaid:   amount,
		}

		if err := db.Create(&user).Error; err != nil {
			http.Error(w, "Failed to register user: "+err.Error(), http.StatusInternalServerError)
			return
		}

		// Redirect
		if amount == 0 {
			http.Redirect(w, r, "/dashboard", http.StatusSeeOther)
			return
		}
		http.Redirect(w, r, fmt.Sprintf("/checkout?user_id=%s", user.ID.String()), http.StatusSeeOther)
	}
}

// ---------------- SUBSCRIPTIONS PAGE ----------------
func SubscriptionPageHandler() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		tmpl := template.Must(template.ParseFiles("./templates/subscriptions.html"))
		tmpl.Execute(w, map[string]interface{}{
			"CSRFField": csrf.TemplateField(r),
		})
	}
}

// ---------------- LOGIN ----------------
func LoginHandler(db *gorm.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodGet {
			loginTemplate.Execute(w, map[string]interface{}{
				"CSRFField": csrf.TemplateField(r),
			})
			return
		}

		email := r.FormValue("email")
		password := r.FormValue("password")

		var user models.User
		if err := db.Where("email = ?", email).First(&user).Error; err != nil {
			http.Error(w, "Invalid credentials", http.StatusUnauthorized)
			return
		}

		if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(password)); err != nil {
			http.Error(w, "Invalid credentials", http.StatusUnauthorized)
			return
		}

		session, _ := store.Get(r, "session")
		session.Values["user_id"] = user.ID.String()
		session.Save(r, w)

		http.Redirect(w, r, "/dashboard", http.StatusSeeOther)
	}
}

// ---------------- CHECKOUT ----------------
func CheckoutHandler(db *gorm.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		userID := r.URL.Query().Get("user_id")
		if userID == "" {
			http.Error(w, "Missing user ID", http.StatusBadRequest)
			return
		}

		uid, err := uuid.Parse(userID)
		if err != nil {
			http.Error(w, "Invalid user ID", http.StatusBadRequest)
			return
		}

		var user models.User
		if err := db.First(&user, "id = ?", uid).Error; err != nil {
			http.Error(w, "User not found", http.StatusNotFound)
			return
		}

		checkoutTemplate.Execute(w, map[string]interface{}{
			"CSRFField": csrf.TemplateField(r),
			"User":      user,
			"Amount":    user.AmountPaid,
		})
	}
}

// ---------------- COMPLETE PAYMENT ----------------
func CheckoutPayHandler(db *gorm.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {

		if r.Method != http.MethodPost {
			http.Error(w, "Invalid request method", http.StatusMethodNotAllowed)
			return
		}

		userID := r.URL.Query().Get("user_id")
		if userID == "" {
			http.Error(w, "Missing user ID", http.StatusBadRequest)
			return
		}

		uid, err := uuid.Parse(userID)
		if err != nil {
			http.Error(w, "Invalid user ID", http.StatusBadRequest)
			return
		}

		var user models.User
		if err := db.First(&user, "id = ?", uid).Error; err != nil {
			http.Error(w, "User not found", http.StatusNotFound)
			return
		}

		// ✅ Simulate payment success
		user.SubscriptionActive = true
		user.UpdatedAt = time.Now()

		if err := db.Save(&user).Error; err != nil {
			http.Error(w, "Failed to activate subscription", http.StatusInternalServerError)
			return
		}

		// ✅ Create session
		session, err := store.Get(r, "session")
		if err != nil {
			http.Error(w, "Failed to create session", http.StatusInternalServerError)
			return
		}

		session.Values["user_id"] = user.ID.String()
		session.Options = &sessions.Options{
			Path:     "/",
			MaxAge:   86400 * 7, // 7 days
			HttpOnly: true,
		}

		if err := session.Save(r, w); err != nil {
			http.Error(w, "Failed to save session", http.StatusInternalServerError)
			return
		}

		http.Redirect(w, r, "/dashboard", http.StatusSeeOther)
	}
}

// ---------------- LOGOUT ----------------
func LogoutHandler() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		session, _ := store.Get(r, "session")
		session.Options.MaxAge = -1
		session.Save(r, w)
		http.Redirect(w, r, "/login", http.StatusSeeOther)
	}
}

// ---------------- GET CURRENT USER ----------------
func GetCurrentUser(db *gorm.DB, r *http.Request) (*models.User, error) {
	session, _ := store.Get(r, "session")
	id, ok := session.Values["user_id"].(string)
	if !ok {
		return nil, fmt.Errorf("unauthorized")
	}

	uid, err := uuid.Parse(id)
	if err != nil {
		return nil, fmt.Errorf("unauthorized")
	}

	var user models.User
	if err := db.First(&user, "id = ?", uid).Error; err != nil {
		return nil, fmt.Errorf("unauthorized")
	}
	return &user, nil
}
