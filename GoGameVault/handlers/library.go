package handlers

import (
	"GoGameVault/middleware"
	"GoGameVault/models"
	"html/template"
	"net/http"

	"gorm.io/gorm"
)

func LibraryHandler(db *gorm.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {

		session, err := middleware.Store.Get(r, "gamevault-session")
		if err != nil {
			http.Error(w, "Ошибка сессии", http.StatusInternalServerError)
			return
		}

		userID, ok := session.Values["user_id"].(uint)
		if !ok {
			http.Error(w, "Необходимо войти в аккаунт", http.StatusUnauthorized)
			return
		}

		var purchases []models.Purchase

		if err := db.Where("user_id = ?", userID).
			Find(&purchases).Error; err != nil {
			http.Error(w, "Ошибка загрузки библиотеки", http.StatusInternalServerError)
			return
		}

		var games []models.Game

		for _, purchase := range purchases {
			var game models.Game

			if err := db.First(&game, purchase.GameID).Error; err == nil {
				games = append(games, game)
			}
		}

		tmpl, err := template.ParseFiles("templates/library.html")
		if err != nil {
			http.Error(w, "Ошибка загрузки страницы", http.StatusInternalServerError)
			return
		}

		if err := tmpl.Execute(w, games); err != nil {
			http.Error(w, "Ошибка отображения библиотеки", http.StatusInternalServerError)
			return
		}
	}
}
