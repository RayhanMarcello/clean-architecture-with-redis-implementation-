package entity

import "time"

type Product struct {
	ID        uint `gorm:"primaryKey"`
	Name      string
	Price     int
	CreatedAt time.Time // Automatically managed by GORM for creation time
	UpdatedAt time.Time
}
