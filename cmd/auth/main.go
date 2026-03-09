package main

import (
	cacheArticle "PetProject/internal/articles/cache"
	articleHandler "PetProject/internal/articles/handler"
	articleRepository "PetProject/internal/articles/repository"
	articleService "PetProject/internal/articles/service"
	"PetProject/internal/cache"
	"PetProject/internal/config"
	"PetProject/internal/database"
	"PetProject/internal/middleware"
	"PetProject/internal/user/handler"
	"PetProject/internal/user/repository"
	"PetProject/internal/user/service"
	"fmt"
	"github.com/go-chi/chi/v5"
	jwtMiddleware "github.com/go-chi/chi/v5/middleware"
	"log"
	"net/http"
)

func main() {

	cfg := config.Load()

	//Подключение к БД
	dbPool, err := database.NewPostgresPool(cfg.DB_URL)
	if err != nil {
		log.Fatal("Failed to connect to DB", err)
	}
	if err := database.RunMigrations(cfg.DB_URL); err != nil {
		log.Fatal("Failed to migrate database", err)
	}
	defer dbPool.Close()

	//Подключение к redis
	redisClient := cache.NewRedisClient(cfg.RedisAddr)
	articleCache := cacheArticle.NewArticleCache(redisClient)

	r := chi.NewRouter()
	r.Use(jwtMiddleware.Logger)
	r.Use(jwtMiddleware.Recoverer)

	userRepo := repository.NewUserRepository(dbPool)
	authService := service.NewAuthService(userRepo, []byte(cfg.JWT_SECRET))
	authHandler := handler.NewAuthHandler(authService)

	articleRepo := articleRepository.NewArticleRepository(dbPool)
	articleService := articleService.NewArticleService(articleRepo, articleCache)
	articleHandler := articleHandler.NewArticleHandler(articleService)

	jwtMiddleware := middleware.JWTMiddleware([]byte(cfg.JWT_SECRET))

	//Auth
	r.Route("/auth", func(r chi.Router) {
		r.Post("/register", authHandler.Register)
		r.Post("/login", authHandler.Login)
		r.With(jwtMiddleware).Get("/me", authHandler.Me)
	})

	//Articles
	r.Route("/articles", func(r chi.Router) {

		r.Get("/", articleHandler.GetAll)
		r.Get("/{id}", articleHandler.GetID)

		r.With(jwtMiddleware).Post("/create", articleHandler.Create)
		r.With(jwtMiddleware).Delete("/{id}", articleHandler.Delete)
	})

	//Запуск сервера
	fmt.Println("Запуск сервера")
	err = http.ListenAndServe(":"+cfg.Port, r)
	if err != nil {
		fmt.Println("ошибка запуска сервера", err)
	}
}
