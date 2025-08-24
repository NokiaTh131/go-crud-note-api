package main

import (
	"fmt"
	"log"
	"notes-api/internal/adapter/handler/middleware"
	handler "notes-api/internal/adapter/handler/user"
	"notes-api/internal/adapter/repository"
	"notes-api/internal/core/domain"
	"notes-api/internal/core/service"
	"os"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/encryptcookie"
	"github.com/joho/godotenv"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

func main() {
	err := godotenv.Load()
	if err != nil {
		log.Fatal("Error loading .env file")
	}
	app := fiber.New()
	app.Use(encryptcookie.New(encryptcookie.Config{
		Key: os.Getenv("COOKIE_KEY"),
	}))
	dsn := fmt.Sprintf(
		"host=%s port=%s user=%s "+"password=%s dbname=%s sslmode=disable",
		os.Getenv("POSTGRES_HOST"),
		os.Getenv("POSTGRES_PORT"),
		os.Getenv("POSTGRES_USER"),
		os.Getenv("POSTGRES_PASSWORD"),
		os.Getenv("POSTGRES_DB"),
	)
	newLogger := logger.New(
		log.New(os.Stdout, "\r\n", log.LstdFlags), // io writer
		logger.Config{
			SlowThreshold: time.Second, // Slow SQL threshold
			LogLevel:      logger.Info, // Log level
			Colorful:      true,        // Enable color
		},
	)
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{
		Logger: newLogger,
	})
	if err != nil {
		panic("failed to connect database")
	}
	db.AutoMigrate(&domain.User{})
	userRepo := repository.NewUserGormRepository(db)
	userService := service.NewUserService(userRepo)
	userHandler := handler.NewUserHandler(userService)

	api := app.Group("/api")

	v1 := api.Group("/v1")
	v1.Post("/login", userHandler.Login)
	v1.Post("/register", userHandler.Register)

	userRoutes := v1.Group("/users")
	userRoutes.Use(middleware.AuthRequired)
	userRoutes.Get("/", userHandler.GetUserByID)
	userRoutes.Patch("/", userHandler.UpdateUser)

	app.Listen(":3333")
}
