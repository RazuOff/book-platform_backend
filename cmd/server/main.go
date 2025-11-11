package main

import (
	"log"
	"os"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"

	"server/config"
	"server/internal/handlers"
	"server/internal/infrastructure/database"
	"server/internal/infrastructure/repositories"
	"server/internal/usecases"
	"server/pkg/middleware"
)

func main() {
	config.LoadEnv()

	if err := database.InitDB(); err != nil {
		log.Fatalf("failed to initialize database: %v", err)
	}

	userRepo := repositories.NewUserRepository()
	bookRepo := repositories.NewBookRepository()
	libraryRepo := repositories.NewLibraryRepository()
	chapterRepo := repositories.NewChapterRepository()

	ratingRepo := repositories.NewRatingRepository()

	authUseCase := usecases.NewAuthUseCase(userRepo)
	bookUseCase := usecases.NewBookUseCase(bookRepo, userRepo, ratingRepo)
	libraryUseCase := usecases.NewLibraryUseCase(libraryRepo)
	chapterUseCase := usecases.NewChapterUseCase(chapterRepo, bookRepo)
	ratingUseCase := usecases.NewRatingUseCase(ratingRepo)
	statsUseCase := usecases.NewStatsUseCase(bookRepo, ratingRepo, libraryRepo)

	authHandler := handlers.NewAuthHandler(authUseCase)
	bookHandler := handlers.NewBookHandler(bookUseCase, ratingUseCase)
	libraryHandler := handlers.NewLibraryHandler(libraryUseCase, ratingUseCase)
	chapterHandler := handlers.NewChapterHandler(chapterUseCase)
	ratingHandler := handlers.NewRatingHandler(ratingUseCase)
	statsHandler := handlers.NewStatsHandler(statsUseCase)
	uploadHandler := handlers.NewUploadHandler()

	r := gin.Default()
	r.Use(cors.New(cors.Config{
		AllowOrigins:     []string{"http://localhost:5173", "http://127.0.0.1:5173", "*"},
		AllowMethods:     []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Authorization"},
		ExposeHeaders:    []string{"Content-Length"},
		AllowCredentials: true,
	}))

	_ = os.MkdirAll("uploads/covers", 0755)
	r.Static("/uploads", "uploads")

	// Routes
	api := r.Group("/api")

	api.Use(middleware.OptionalAuth())
	api.POST("/auth/register", authHandler.Register)
	api.POST("/auth/login", authHandler.Login)

	api.GET("/books", bookHandler.ListBooks)
	api.GET("/books/popular", bookHandler.GetPopularBooks)
	api.GET("/books/new", bookHandler.GetNewBooks)
	api.GET("/books/:id", bookHandler.GetBook)
	api.GET("/users/:id/books", bookHandler.ListUserBooks)
	api.GET("/books/:id/chapters", chapterHandler.List)
	api.GET("/chapters/:chapterId", chapterHandler.GetOne)
	api.GET("/books/:id/rating", ratingHandler.GetRating)

	protected := api.Group("")
	protected.Use(middleware.AuthRequired())
	protected.GET("/me/books", bookHandler.ListMyBooks)
	protected.GET("/me/stats", statsHandler.GetMyStats)
	protected.POST("/books", bookHandler.CreateBook)
	protected.PUT("/books/:id", bookHandler.UpdateBook)
	protected.DELETE("/books/:id", bookHandler.DeleteBook)

	protected.GET("/me/library", libraryHandler.ListMyLibrary)
	protected.GET("/library/:bookId", libraryHandler.GetItem)
	protected.POST("/library", libraryHandler.AddOrUpdate)
	protected.DELETE("/library/:bookId", libraryHandler.Remove)

	protected.POST("/books/:id/chapters", chapterHandler.Create)
	protected.PUT("/chapters/:chapterId", chapterHandler.Update)
	protected.DELETE("/chapters/:chapterId", chapterHandler.Delete)

	protected.POST("/books/:id/rating", ratingHandler.SetRating)

	protected.POST("/upload/cover", uploadHandler.UploadCover)

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	if err := r.Run(":" + port); err != nil {
		log.Fatalf("failed to start server: %v", err)
	}
}
