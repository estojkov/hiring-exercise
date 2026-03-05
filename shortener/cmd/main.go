package main

import (
	"context"
	"database/sql"
	"log"
	"net/http"
	"os"
	"os/signal"
	"shortener/internal/cache"
	"shortener/internal/repository"
	"shortener/internal/shortener"
	"shortener/internal/validations"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"
	_ "github.com/jackc/pgx/v5"
	_ "github.com/jackc/pgx/v5/pgconn"
	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/redis/go-redis/v9"
)

const baseUrl = "http://localhost:5000"

func main() {
	router := gin.Default()

	db, err := createDBConnection()
	if err != nil {
		log.Fatalf("Could not connect to database: %v", err)
	}
	defer db.Close()

	if err := db.Ping(); err != nil {
		log.Fatalf("Could not ping the database: %v", err)
	}

	rdb := redis.NewClient(&redis.Options{
		Addr: "redis:6379",
	})

	sh := shortener.New(validations.New(), repository.New(db), cache.New(rdb), baseUrl)

	router.POST("/api/shorten", func(ctx *gin.Context) {
		shorten, err := sh.Shorten(ctx, ctx.Request.Body)
		if err != nil {
			ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		ctx.JSON(http.StatusCreated, shorten)
	})

	router.POST("/api/shorten/v2", func(ctx *gin.Context) {
		shorten, err := sh.ShortenV2(ctx, ctx.Request.Body)
		if err != nil {
			ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		ctx.JSON(http.StatusCreated, shorten)
	})

	srv := &http.Server{
		Addr:    ":8080",
		Handler: router,
	}

	go func() {
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("listen: %s\n", err)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	log.Println("Shutting down server...")

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := srv.Shutdown(ctx); err != nil {
		log.Fatal("Server forced to shutdown:", err)
	}

	log.Println("Server exited")
}

func createDBConnection() (*sql.DB, error) {
	db, err := sql.Open("pgx", "postgres://user:password@postgres:5432/shortener?sslmode=disable")
	if err != nil {
		return nil, err
	}
	return db, nil
}
