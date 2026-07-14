package config

import (
	"context"
	"fmt"
	"os"
	"strconv"

	"github.com/joho/godotenv"
	"github.com/redis/go-redis/v9"
)

func NewRedis() (*redis.Client, error) {
	err := godotenv.Load()
	if err != nil {
		return nil, err
	}
	db, _ := strconv.Atoi(os.Getenv("REDIS_DB"))
	host := os.Getenv("REDIS_HOST")
	rdb := redis.NewClient(&redis.Options{
		Addr:     host + ":" + os.Getenv("REDIS_PORT"),
		Password: os.Getenv("REDIS_PASSWORD"),
		DB:       db,
	})

	_, err = rdb.Ping(context.Background()).Result()
	if err != nil {
		return nil, err
	}

	err = rdb.Set(context.Background(), "foo", "bar", 0).Err()
	if err != nil {
		panic(err)
	}

	val, err := rdb.Get(context.Background(), "foo").Result()
	if err != nil {
		panic(err)
	}
	fmt.Println("foo", val)
	return rdb, nil
}
