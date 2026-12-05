package models

type Purchase struct {
	ID     uint `gorm:"primaryKey"`
	UserID uint `gorm:"not null"`
	GameID uint `gorm:"not null"`
	Price  float64
}
