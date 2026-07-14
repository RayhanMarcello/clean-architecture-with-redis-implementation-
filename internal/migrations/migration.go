package migrations

import (
	"clean-architecture-cache-redis/internal/entity"
	"fmt"

	"gorm.io/gorm"
)

func RunMigration(db *gorm.DB) error {
	err := db.AutoMigrate(
		&entity.Product{},
		&entity.User{},
	)

	if err != nil {
		return err
	}

	fmt.Println("Database migration success")

	return nil
}
