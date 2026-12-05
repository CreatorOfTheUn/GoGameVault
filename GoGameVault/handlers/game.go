package handlers

import (
	"GoGameVault/middleware"
	"GoGameVault/models"
	"html/template"
	"net/http"
	"strconv"

	"gorm.io/gorm"
)

type GamePageData struct {
	Game       models.Game
	IsLoggedIn bool
	IsAdmin    bool
	IsOwned    bool
}

func GameHandler(db *gorm.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {

		id, err := strconv.Atoi(r.URL.Query().Get("id"))
		if err != nil {
			http.Error(w, "Некорректный ID игры", http.StatusBadRequest)
			return
		}

		var game models.Game

		if err := db.First(&game, id).Error; err != nil {
			http.NotFound(w, r)
			return
		}

		data := GamePageData{
			Game: game,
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
				data.IsLoggedIn = true
				data.IsAdmin = user.Role == "admin"

				var purchase models.Purchase

				result := db.Where(
					"user_id = ? AND game_id = ?",
					user.ID,
					game.ID,
				).First(&purchase)

				data.IsOwned = result.Error == nil
			}
		}

		tmpl, err := template.ParseFiles("templates/game.html")
		if err != nil {
			http.Error(w, "Ошибка загрузки страницы", http.StatusInternalServerError)
			return
		}

		if err := tmpl.Execute(w, data); err != nil {
			http.Error(w, "Ошибка отображения страницы", http.StatusInternalServerError)
			return
		}
	}
}

func BuyGameHandler(db *gorm.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {

		if r.Method != http.MethodPost {
			http.Error(w, "Метод не поддерживается", http.StatusMethodNotAllowed)
			return
		}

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

		var user models.User

		if err := db.First(&user, userID).Error; err != nil {
			http.Error(w, "Пользователь не найден", http.StatusUnauthorized)
			return
		}

		if user.Role == "admin" {
			http.Error(w, "Администратор не может покупать игры", http.StatusForbidden)
			return
		}

		gameID, err := strconv.Atoi(r.FormValue("game_id"))
		if err != nil {
			http.Error(w, "Некорректный ID игры", http.StatusBadRequest)
			return
		}

		var game models.Game

		if err := db.First(&game, gameID).Error; err != nil {
			http.NotFound(w, r)
			return
		}

		var existingPurchase models.Purchase

		result := db.Where(
			"user_id = ? AND game_id = ?",
			user.ID,
			game.ID,
		).First(&existingPurchase)

		if result.Error == nil {
			http.Error(w, "Эта игра уже есть в вашей библиотеке", http.StatusConflict)
			return
		}

		if result.Error != gorm.ErrRecordNotFound {
			http.Error(w, "Ошибка проверки покупки", http.StatusInternalServerError)
			return
		}

		purchase := models.Purchase{
			UserID: user.ID,
			GameID: game.ID,
			Price:  game.Price,
		}

		if err := db.Create(&purchase).Error; err != nil {
			http.Error(w, "Не удалось совершить покупку", http.StatusInternalServerError)
			return
		}

		http.Redirect(w, r, "/game?id="+strconv.Itoa(gameID), http.StatusSeeOther)
	}
}
