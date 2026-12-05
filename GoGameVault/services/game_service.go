package services

import (
	"GoGameVault/models"

	"gorm.io/gorm"
)

func AddGame(db *gorm.DB, game *models.Game) error {
	result := db.Create(game)

	if result.Error != nil {
		return result.Error
	}

	return nil
}

func GetAllGame(db *gorm.DB) ([]models.Game, error) {
	var games []models.Game
	result := db.Find(&games)

	if result.Error != nil {
		return nil, result.Error
	}

	return games, nil
}

func UpdateGame(db *gorm.DB, game *models.Game) error {
	result := db.Save(game)
	if result.Error != nil {
		return result.Error
	}
	return nil
}

func DeleteGame(db *gorm.DB, game *models.Game) error {
	result := db.Delete(game)
	if result.Error != nil {
		return result.Error
	}
	return nil
}
