// Package main boots the HTTP server and wires dependencies.
//
// @title           Monday Shortener API
// @version         1.0
// @description     Minimal URL shortener with Redis backend
// @host            localhost:8080
// @BasePath        /
// @schemes         http
package main

import (
	"context"
	"log"
	"net/http"
	"time"

	_ "mondayshortener/docs"

	"github.com/redis/go-redis/v9"

	"mondayshortener/config"
	"mondayshortener/controller"
	"mondayshortener/repository"
	"mondayshortener/router"
	"mondayshortener/service"
)

func main() {
	cfg := config.Load()
	rdb := redis.NewClient(&redis.Options{
		Addr:     cfg.RedisAddr,
		Password: cfg.RedisPassword,
		DB:       cfg.RedisDB,
	})

	if err := pingRedis(rdb); err != nil {
		log.Fatalf("failed to connect redis: %v", err)
	}

	repo := repository.NewRedisRepository(rdb)
	svc := service.NewShortenerService(repo, cfg.BaseURL)
	h := controller.NewHandler(svc)
	r := router.New(h, cfg.JWTSecret)

	addr := ":" + cfg.Port
	log.Printf("starting server at %s", addr)
	if err := http.ListenAndServe(addr, r); err != nil && err != http.ErrServerClosed {
		log.Fatalf("server error: %v", err)
	}
}

func pingRedis(client *redis.Client) error {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	return client.Ping(ctx).Err()
}
