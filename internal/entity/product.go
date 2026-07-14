package entity

import "time"

type Product struct {
	ID        uint `gorm:"primaryKey"`
	Name      string
	Price     int
	CreatedAt time.Time
	UpdatedAt time.Time
}

type User struct {
	ID   uint `gorm:"primaryKey"`
	Name string
}
