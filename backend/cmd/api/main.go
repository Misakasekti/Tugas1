package main

import (
	"log"
	"net/http"

	"backend/internal/config"
	deliveryHttp "backend/internal/delivery/http"
	"backend/internal/repository/postgres"
	"backend/internal/usecase"
	"backend/pkg/database"
)

func main() {
	cfg := config.LoadConfig()

	db, err := database.NewPostgresDB(cfg.DBURL)
	if err != nil {
		log.Fatalf("Failed to initialize database: %v", err)
	}
	defer db.Close()

	// Repositories
	userRepo := postgres.NewUserRepository(db)
	productRepo := postgres.NewProductRepository(db)

	// Usecases
	userUC := usecase.NewUserUsecase(userRepo)
	productUC := usecase.NewProductUsecase(productRepo)

	// Router
	mux := deliveryHttp.NewRouter()

	// Handlers wiring
	deliveryHttp.NewUserHandler(mux, userUC)
	deliveryHttp.NewProductHandler(mux, productUC)

	// Server
	log.Printf("Starting server on port %s in %s mode", cfg.Port, cfg.Env)
	server := &http.Server{
		Addr:    ":" + cfg.Port,
		Handler: deliveryHttp.MiddlewareCORS(mux),
	}

	if err := server.ListenAndServe(); err != nil {
		log.Fatalf("Error starting server: %v", err)
	}
}
