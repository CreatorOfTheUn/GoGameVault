package handlers

import (
	"GoGameVault/middleware"
	"GoGameVault/models"
	"html/template"
	"net/http"

	"github.com/gorilla/sessions"

	"gorm.io/gorm"
)

func RegisterHandler(db *gorm.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodGet {
			tmpl, err := template.ParseFiles("templates/register.html")
			if err != nil {
				http.Error(w, "Ошибка загрузки страницы", http.StatusInternalServerError)
				return
			}

			tmpl.Execute(w, nil)
			return
		}

		if r.Method != http.MethodPost {
			http.Error(w, "Метод не поддерживается", http.StatusMethodNotAllowed)
			return
		}

		if err := r.ParseForm(); err != nil {
			http.Error(w, "Ошибка чтения формы", http.StatusBadRequest)
			return
		}

		user := models.User{
			Username: r.FormValue("username"),
			Email:    r.FormValue("email"),
			Password: r.FormValue("password"),
			Role:     "user",
		}

		if user.Username == "" || user.Email == "" || user.Password == "" {
			http.Error(w, "Заполните все поля", http.StatusBadRequest)
			return
		}

		if err := db.Create(&user).Error; err != nil {
			http.Error(w, "Не удалось зарегистрировать пользователя", http.StatusBadRequest)
			return
		}

		http.Redirect(w, r, "/login", http.StatusSeeOther)
	}
}

func LoginHandler(db *gorm.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodGet {
			tmpl, err := template.ParseFiles("templates/login.html")
			if err != nil {
				http.Error(w, "Ошибка загрузки страницы", http.StatusInternalServerError)
				return
			}

			tmpl.Execute(w, nil)
			return
		}

		if r.Method != http.MethodPost {
			http.Error(w, "Метод не поддерживается", http.StatusMethodNotAllowed)
			return
		}

		if err := r.ParseForm(); err != nil {
			http.Error(w, "Ошибка чтения формы", http.StatusBadRequest)
			return
		}

		username := r.FormValue("username")
		password := r.FormValue("password")

		var user models.User

		result := db.Where(
			"username = ? AND password = ?",
			username,
			password,
		).First(&user)

		if result.Error != nil {
			http.Error(w, "Неверный логин или пароль", http.StatusUnauthorized)
			return
		}

		session, err := middleware.Store.Get(r, "gamevault-session")
		if err != nil {
			http.Error(w, "Ошибка сессии", http.StatusInternalServerError)
			return
		}

		session.Values["user_id"] = user.ID
		session.Values["role"] = user.Role

		session.Options = &sessions.Options{
			Path:     "/",
			MaxAge:   86400,
			HttpOnly: true,
			SameSite: http.SameSiteLaxMode,
		}

		if err := session.Save(r, w); err != nil {
			http.Error(w, "Не удалось сохранить сессию", http.StatusInternalServerError)
			return
		}

		tmpl, err := template.ParseFiles("templates/login_success.html")
		if err != nil {
			http.Error(w, "Ошибка загрузки страницы", http.StatusInternalServerError)
			return
		}

		tmpl.Execute(w, user.Username)
	}
}

func LogoutHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Метод не поддерживается", http.StatusMethodNotAllowed)
		return
	}

	session, err := middleware.Store.Get(r, "gamevault-session")
	if err != nil {
		http.Error(w, "Ошибка сессии", http.StatusInternalServerError)
		return
	}

	session.Values["user_id"] = nil
	session.Values["role"] = nil

	session.Options.MaxAge = -1

	if err := session.Save(r, w); err != nil {
		http.Error(w, "Не удалось завершить сессию", http.StatusInternalServerError)
		return
	}

	http.Redirect(w, r, "/", http.StatusSeeOther)
}
