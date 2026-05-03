package main

import (
	"fmt"
	"log"

	"github.com/gin-gonic/gin"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"

	"github.com/yourusername/news-aggregator/config"
	_ "github.com/yourusername/news-aggregator/docs"
	"github.com/yourusername/news-aggregator/internal/handlers"
	"github.com/yourusername/news-aggregator/internal/middleware"
	"github.com/yourusername/news-aggregator/internal/models"
	"github.com/yourusername/news-aggregator/internal/repository"
	"github.com/yourusername/news-aggregator/internal/scheduler"
	"github.com/yourusername/news-aggregator/internal/service"
)

func main() {
	cfg := config.Load()

	db, err := gorm.Open(postgres.Open(cfg.GetDSN()), &gorm.Config{})
	if err != nil {
		log.Fatalf("Не удалось подключиться к БД: %v", err)
	}
	fmt.Println("Подключились к PostgreSQL")

	db.AutoMigrate(&models.Article{}, &models.User{}, &models.Subscription{})

	articleRepo := repository.NewArticleRepository(db)
	articleService := service.NewArticleService(articleRepo)
	articleHandler := handlers.NewArticleHandler(articleService)

	subRepo := repository.NewSubscriptionRepository(db)
	subService := service.NewSubscriptionService(subRepo)
	subHandler := handlers.NewSubscriptionHandler(subService)

	userRepo := repository.NewUserRepository(db)
	authService := service.NewAuthService(userRepo, cfg.JWTSecret)
	authHandler := handlers.NewAuthHandler(authService)

	go articleService.FetchAndSaveAll()
	scheduler.StartRSSScheduler(articleService)

	router := gin.Default()

	v1 := router.Group("/api/v1")
	{

		auth := v1.Group("/auth")
		{
			auth.POST("/register", authHandler.Register)
			auth.POST("/login", authHandler.Login)
		}

		protected := v1.Group("")
		protected.Use(middleware.JWTAuth(cfg.JWTSecret))
		{
			protected.GET("/articles", articleHandler.GetArticles)
			protected.GET("/articles/:id", articleHandler.GetArticleByID)

			protected.POST("/subscriptions", subHandler.Subscribe)
			protected.DELETE("/subscriptions/:id", subHandler.Unsubscribe)
			protected.GET("/subscriptions", subHandler.GetSubscriptions)
		}
	}

	router.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	addr := fmt.Sprintf(":%s", cfg.ServerPort)
	fmt.Printf("Сервер запущен: http://localhost%s\n", addr)
	fmt.Printf("Swagger UI:    http://localhost%s/swagger/index.html\n", addr)

	if err := router.Run(addr); err != nil {
		log.Fatalf("Ошибка запуска: %v", err)
	}
}
