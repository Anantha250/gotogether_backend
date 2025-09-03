package database

import (
	"context"
	"fmt"
	"log"
	"os"

	"github.com/redis/go-redis/v9"
)

func ConnectRedis() *redis.Client {
	rdb := redis.NewClient(&redis.Options{
		Addr:     os.Getenv("REDIS_ADDR"),     // use default Addr
		Password: os.Getenv("REDIS_PASSWORD"), // no password set
		DB:       0,                           // use default DB
	})

	result, err := rdb.Ping(context.Background()).Result()
	if err != nil {
		log.Fatal("Failed to connect to Redis:", err)
	}
	fmt.Print(result, "!!!...Redis connected successfully")
	return rdb
}

func CloseRedis(rdb *redis.Client) {
	err := rdb.Close()
	if err != nil {
		log.Fatal("Failed to close Redis connection:", err)
	}
	fmt.Println("Redis connection closed successfully")
}

func Ping(rdb *redis.Client) error {
	_, err := rdb.Ping(context.Background()).Result()

	return err
}
