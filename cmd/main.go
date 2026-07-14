package main

import (
	"clean-architecture-cache-redis/internal/config"
	"clean-architecture-cache-redis/internal/migrations"
	"fmt"
	"log"

	"github.com/joho/godotenv"
)

func main() {
	if err := godotenv.Load(); err != nil {
		log.Fatal("cannot load env")
	}

	db, err := config.NewDatabase()
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("mysql connected")
	migrations.RunMigration(db)

	_, err = config.NewRedis()
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("redis connected")
}
