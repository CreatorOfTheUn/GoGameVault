package main

import (
	"GoGameVault/database"
	"GoGameVault/handlers"
	"GoGameVault/middleware"
	"GoGameVault/models"
	"fmt"
	"log"
	"net/http"
)

func main() {
	http.Handle("/static/", http.StripPrefix("/static/", http.FileServer(http.Dir("static"))))
	db, err := database.Connect()
	if err != nil {
		log.Fatal(err)
	}
	err = db.AutoMigrate(
		&models.Game{},
		&models.User{},
		&models.Purchase{},
	)

	if err != nil {
		log.Fatal(err)
	}
	var admin models.User

	result := db.Where("username = ?", "admin").First(&admin)

	if result.Error != nil {
		admin = models.User{
			Username: "admin",
			Email:    "admin@gamevault.local",
			Password: "admin123",
			Role:     "admin",
		}

		db.Create(&admin)
	}

	http.Handle("/admin/games/add",
		middleware.RequireAuth(
			middleware.RequireAdmin(
				handlers.AddGameHandler(db),
			),
		),
	)
	http.HandleFunc("/", handlers.HomeHandler(db))
	http.HandleFunc("/game", handlers.GameHandler(db))
	http.HandleFunc("/register", handlers.RegisterHandler(db))
	http.HandleFunc("/login", handlers.LoginHandler(db))
	http.HandleFunc("/logout", handlers.LogoutHandler)
	http.Handle("/admin/games/edit", middleware.RequireAuth(middleware.RequireAdmin(handlers.EditGameHandler(db))))
	http.Handle("/admin/games/delete", middleware.RequireAuth(middleware.RequireAdmin(handlers.DeleteGameHandler(db))))
	http.Handle("/buy", middleware.RequireAuth(http.HandlerFunc(handlers.BuyGameHandler(db))))
	http.Handle("/library", middleware.RequireAuth(http.HandlerFunc(handlers.LibraryHandler(db))))
	fmt.Println("Listening on port 8080")

	log.Fatal(http.ListenAndServe(":8080", nil))
}
