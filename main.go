package main

import (
	"fmt"
	"log"
	"notes-api/internal/adapter/handler/middleware"
	note_handler "notes-api/internal/adapter/handler/note"
	user_handler "notes-api/internal/adapter/handler/user"
	"notes-api/internal/adapter/repository"
	"notes-api/internal/core/domain"
	"notes-api/internal/core/service"
	"os"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/encryptcookie"
	"github.com/gofiber/fiber/v2/middleware/logger"
	"github.com/joho/godotenv"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func main() {
	err := godotenv.Load()
	if err != nil {
		log.Fatal("Error loading .env file")
	}
	app := fiber.New()
	app.Use(logger.New())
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
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{
		// Logger: newLogger,
	})
	if err != nil {
		panic("failed to connect database")
	}
	db.AutoMigrate(&domain.User{}, &domain.Note{})
	userRepo := repository.NewUserGormRepository(db)
	userService := service.NewUserService(userRepo)
	userHandler := user_handler.NewUserHandler(userService)

	noteRepo := repository.NewNoteGormRepository(db)
	noteService := service.NewNoteService(noteRepo)
	noteHandler := note_handler.NewNoteHandler(noteService)
	api := app.Group("/api")

	v1 := api.Group("/v1")
	v1.Post("/login", userHandler.Login)
	v1.Post("/logout", userHandler.Logout)
	v1.Post("/register", userHandler.Register)

	userRoutes := v1.Group("/users")
	userRoutes.Use(middleware.AuthRequired)
	userRoutes.Get("/", userHandler.GetUserByID)
	userRoutes.Patch("/", userHandler.UpdateUser)
	userRoutes.Delete("/", userHandler.DeleteUser)

	noteRoutes := v1.Group("/notes")
	noteRoutes.Use(middleware.AuthRequired)
	noteRoutes.Post("/", noteHandler.CreateNote)
	noteRoutes.Get("/", noteHandler.GetNotesByUserID)
	noteRoutes.Delete("/:id", noteHandler.DeleteNote)
	noteRoutes.Get("/:id", noteHandler.GetNote)
	noteRoutes.Patch("/:id", noteHandler.UpdateNote)

	app.Listen(":3333")
}
