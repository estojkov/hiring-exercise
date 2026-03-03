package main

import (
	"database/sql"
	"errors"
	"log"
	"net/http"
	"shortener/internal/repository"
	"shortener/internal/shortener"
	"shortener/internal/validation"
	"time"

	"github.com/gin-gonic/gin"
	_ "github.com/jackc/pgx/v5"
	_ "github.com/jackc/pgx/v5/pgconn"
	_ "github.com/jackc/pgx/v5/stdlib"
)

func main() {
	router := gin.Default()

	//get base URL
	baseURL := "http://localhost:5000/"

	sqlDB, err := db()
	if err != nil {
		log.Fatalf("failed to connect to database: %v", err)
	}
	shortSvc := shortener.New(
		validation.Url(),
		repository.New(sqlDB),
		baseURL,
		shortener.WithShortCodeLength(6),
		shortener.WithShortCodeRetries(5),
	)

	router.
		POST("/api/shorten", func(c *gin.Context) {
			shorten, err := shortSvc.Shorten(c, c.Request.Body)
			if errors.Is(err, shortener.ErrInvalidURL) {
				c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
				return
			}
			if err != nil {
				c.JSON(http.StatusInternalServerError, gin.H{"error": "internal server error"})
				return
			}

			c.JSON(http.StatusCreated, shorten)

		}).GET("/:shortCode", func(c *gin.Context) {
		shortCode := c.Param("shortCode")
		res, err := shortSvc.Resolve(c, shortCode)
		if errors.Is(err, shortener.ErrCodeNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": "resource not found"})
			return
		}

		c.JSON(http.StatusFound, gin.H{"url": res})
	})

	if err := router.Run(":8080"); err != nil {
		return
	}
}

func db() (*sql.DB, error) {
	db, err := sql.Open("pgx", "postgres://user:password@postgres:5432/shortener?sslmode=disable")
	if err != nil {
		log.Fatalf("failed to connect to database: %v", err)
	}
	db.SetConnMaxLifetime(time.Hour)

	if err := db.Ping(); err != nil {
		return nil, err
	}
	return db, nil
}
