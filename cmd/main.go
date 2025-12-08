package main

import (
	"fmt"
	"log"

	"github.com/gin-gonic/gin"
	"github.com/jmoiron/sqlx"

	_ "github.com/lib/pq"

	"library-api/internal/books"
	"library-api/internal/config"
	"library-api/internal/loans"
	"library-api/internal/readers"
)

func main() {
	// Загружаем конфиг
	cfg := config.LoadConfig()

	// Подключаемся к PostgreSQL
	db, err := sqlx.Connect(
		"postgres",
		fmt.Sprintf(
			"host=%s port=%s user=%s password=%s dbname=%s sslmode=%s",
			cfg.DB.Host,
			cfg.DB.Port,
			cfg.DB.User,
			cfg.DB.Password,
			cfg.DB.Name,
			cfg.DB.SSLMode,
		),
	)
	if err != nil {
		log.Fatalf("cannot connect to database: %v", err)
	}

	log.Println("Connected to PostgreSQL")

	// Создаём storage → service → handler для READERS
	readerStorage := readers.NewSQLStorage(db)
	readerService := readers.NewService(readerStorage)
	readerHandler := readers.NewHandler(readerService)

	// Создаём storage → service → handler Для BOOKS
	booksStorage := books.NewSQLStorage(db)
	booksService := books.NewService(booksStorage)
	booksHandler := books.NewHandler(booksService)

	// Создаём storage → service → handler Для LOANS
	loansStorage := loans.NewSQLStorage(db)
	loansService := loans.NewService(loansStorage, readerService, booksService)
	loansHandler := loans.NewHandler(loansService)
	// Инициализируем Gin
	r := gin.Default()

	// Регистрируем маршруты
	readerHandler.RegisterRoutes(r)
	booksHandler.RegisterRoutes(r)
	loansHandler.RegisterRoutes(r)

	// Запускаем сервер
	addr := ":" + cfg.App.Port
	log.Println("Server running on", addr)

	if err := r.Run(addr); err != nil {
		log.Fatalf("server error: %v", err)
	}
}
