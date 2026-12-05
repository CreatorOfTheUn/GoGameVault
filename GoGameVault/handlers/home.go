package handlers

import (
	"GoGameVault/middleware"
	"GoGameVault/models"
	"GoGameVault/services"
	"html/template"
	"net/http"

	"gorm.io/gorm"
)

type HomePageData struct {
	Games      []models.Game
	Username   string
	IsLoggedIn bool
	IsAdmin    bool
}

func HomeHandler(db *gorm.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {

		games, err := services.GetAllGame(db)
		if err != nil {
			http.Error(w, "Ошибка загрузки игр", http.StatusInternalServerError)
			return
		}

		data := HomePageData{
			Games: games,
		}

		session, err := middleware.Store.Get(r, "gamevault-session")
		if err != nil {
			http.Error(w, "Ошибка сессии", http.StatusInternalServerError)
			return
		}

		userID := session.Values["user_id"]

		if userID != nil {
			var user models.User

			if db.First(&user, userID).Error == nil {
				data.Username = user.Username
				data.IsLoggedIn = true
				data.IsAdmin = user.Role == "admin"
			}
		}

		tmpl, err := template.ParseFiles("templates/index.html")
		if err != nil {
			http.Error(w, "Ошибка загрузки страницы", http.StatusInternalServerError)
			return
		}

		err = tmpl.Execute(w, data)
		if err != nil {
			http.Error(w, "Ошибка отображения страницы", http.StatusInternalServerError)
			return
		}
	}
}
