package main

import (
	"context"
	"database/sql"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"shortener/internal/cache"
	"shortener/internal/repository"
	"shortener/internal/shortener"
	"shortener/internal/validations"
	"syscall"

	"github.com/gin-gonic/gin"
	_ "github.com/jackc/pgx/v5"
	_ "github.com/jackc/pgx/v5/pgconn"
	_ "github.com/jackc/pgx/v5/stdlib"
)

func main() {

	router := gin.Default()

	db, err := createDBConnection()
	if err != nil {
		log.Fatalf("Could not connect to db: %s", err)
	}
	defer db.Close()

	if err := db.Ping(); err != nil {
		log.Fatalf("Could not ping to db: %s", err)
	}

	svc := shortener.New(validations.New(), repository.New(), cache.New(), "http://localhost:5000")

	router.GET("/:shortCode", func(ctx *gin.Context) {
		shortCode := ctx.Param("shortCode")
		redirect, err := svc.Redirect(ctx, shortCode)
		if err != nil {
			if errors.Is(err, shortener.ErrRedirectCodeNotFound) {
				ctx.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
				return
			}
			if errors.Is(err, shortener.ErrRedirectInvalidShortCode) {
				ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
				return
			}
			ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		ctx.JSON(http.StatusFound, redirect)
	}).POST("/api/shorten", func(ctx *gin.Context) {
		shorten, err := svc.Shorten(ctx, ctx.Request.Body)
		if err != nil {
			if errors.Is(err, shortener.ErrShortenerBadRequest) {
				ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
				return
			}
			ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		ctx.JSON(http.StatusCreated, shorten)
	})

	server := &http.Server{
		Addr:    ":8080",
		Handler: router,
	}

	go func() {
		if err := server.ListenAndServe(); err != nil {
			log.Fatalf("Failed to listen and serve: %v", err)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, os.Interrupt, syscall.SIGTERM, syscall.SIGKILL)
	<-quit

	log.Println("Shutting down server...")
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	if err := server.Shutdown(ctx); err != nil {
		log.Fatalf("Server forced to shutdown: %v", err)
	}

	log.Println("Server exiting")
}

func createDBConnection() (*sql.DB, error) {
	return sql.Open("pgx", "postgres://user:password@postgres:5432/shortener?sslmode=disable")
}
