package main

import (
	"fmt"
	"log"
	handler "notes-api/internal/adapter/handler/user"
	"notes-api/internal/adapter/repository"
	"notes-api/internal/core/domain"
	"notes-api/internal/core/service"
	"os"
	"time"

	"github.com/gofiber/fiber/v2"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

const (
	host     = "localhost"
	port     = 5432
	user     = "root"
	password = "12345678"
	dbname   = "notes"
)

func main() {
	// Create Connection to Database
	app := fiber.New()
	dsn := fmt.Sprintf("host=%s port=%d user=%s "+"password=%s dbname=%s sslmode=disable", host, port, user, password, dbname)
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

	userRoutes := v1.Group("/users")
	userRoutes.Post("/", userHandler.CreateUser)

	app.Listen(":3333")
}
