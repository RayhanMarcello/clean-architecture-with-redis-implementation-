package main

import (
	"clean-architecture-cache-redis/internal/cache"
	"clean-architecture-cache-redis/internal/config"
	"clean-architecture-cache-redis/internal/handler"
	"clean-architecture-cache-redis/internal/migrations"
	"clean-architecture-cache-redis/internal/repository"
	"clean-architecture-cache-redis/internal/router"
	"clean-architecture-cache-redis/internal/service"
	"fmt"
	"log"
	"net/http"
	"os"

	"github.com/joho/godotenv"
)

func main() {
	if err := godotenv.Load(); err != nil {
		log.Fatal("cannot load env")
	}
	// load mysql
	db, err := config.NewDatabase()
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("mysql connected")
	migrations.RunMigration(db)

	// load redis
	redisClient, err := config.NewRedis()
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("redis connected")

	// redis
	redis := cache.NewRedisCache(redisClient)

	// repos
	repository := repository.NewProductRepository(db)
	// service
	service := service.NewProuctService(repository, redis)
	// handler
	handler := handler.NewHandlerProduct(service)
	// routes
	route := router.NewRouter(handler)

	server := &http.Server{
		Addr:    fmt.Sprintf(":%s", os.Getenv("APP_PORT")),
		Handler: route,
	}
	log.Fatal(server.ListenAndServe())

}
