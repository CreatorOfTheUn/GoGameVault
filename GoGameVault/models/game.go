package models

type Game struct {
	ID          uint   `gorm:"primaryKey"`
	Title       string `gorm:"not null"`
	Description string
	Price       float64
	Genre       string
	Developer   string
	Discount    float64
}
