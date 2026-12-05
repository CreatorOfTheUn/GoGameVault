package handlers

import (
	"GoGameVault/models"
	"html/template"
	"net/http"
	"strconv"

	"gorm.io/gorm"
)

func AddGameHandler(db *gorm.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodGet {
			http.ServeFile(w, r, "templates/add_game.html")
			return
		}

		if r.Method == http.MethodPost {
			err := r.ParseForm()
			if err != nil {
				http.Error(w, "Ошибка чтения формы", http.StatusBadRequest)
				return
			}
			price, err := strconv.ParseFloat(r.FormValue("price"), 64)
			if err != nil {
				http.Error(w, "Некорректная цена", http.StatusBadRequest)
				return
			}

			game := models.Game{
				Title:       r.FormValue("title"),
				Description: r.FormValue("description"),
				Price:       price,
				Genre:       r.FormValue("genre"),
				Developer:   r.FormValue("developer"),
			}
			result := db.Create(&game)
			if result.Error != nil {
				http.Error(w, "Не удалось создать игру", http.StatusInternalServerError)
				return
			}
			http.Redirect(w, r, "/", http.StatusSeeOther)
			return
		}
		http.Error(w, "Метод не поддерживается", http.StatusMethodNotAllowed)
	}
}

func EditGameHandler(db *gorm.DB) http.HandlerFunc {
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

		if r.Method == http.MethodGet {
			tmpl, err := template.ParseFiles("templates/edit_game.html")
			if err != nil {
				http.Error(w, "Ошибка загрузки страницы", http.StatusInternalServerError)
				return
			}

			tmpl.Execute(w, game)
			return
		}

		if r.Method == http.MethodPost {
			if err := r.ParseForm(); err != nil {
				http.Error(w, "Ошибка чтения формы", http.StatusBadRequest)
				return
			}

			price, err := strconv.ParseFloat(r.FormValue("price"), 64)
			if err != nil {
				http.Error(w, "Некорректная цена", http.StatusBadRequest)
				return
			}

			game.Title = r.FormValue("title")
			game.Description = r.FormValue("description")
			game.Price = price
			game.Genre = r.FormValue("genre")
			game.Developer = r.FormValue("developer")

			if err := db.Save(&game).Error; err != nil {
				http.Error(w, "Не удалось обновить игру", http.StatusInternalServerError)
				return
			}

			http.Redirect(w, r, "/", http.StatusSeeOther)
			return
		}

		http.Error(w, "Метод не поддерживается", http.StatusMethodNotAllowed)
	}
}

func DeleteGameHandler(db *gorm.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {

		if r.Method != http.MethodPost {
			http.Error(w, "Метод не поддерживается", http.StatusMethodNotAllowed)
			return
		}

		id, err := strconv.Atoi(r.FormValue("id"))
		if err != nil {
			http.Error(w, "Некорректный ID игры", http.StatusBadRequest)
			return
		}

		result := db.Delete(&models.Game{}, id)

		if result.Error != nil {
			http.Error(w, "Не удалось удалить игру", http.StatusInternalServerError)
			return
		}

		if result.RowsAffected == 0 {
			http.NotFound(w, r)
			return
		}

		http.Redirect(w, r, "/", http.StatusSeeOther)
	}
}
