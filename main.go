package main

import (
	"log"
	"net/http"
	"supermarket/handler"
	"supermarket/internal/authenticator"
	"supermarket/internal/configuration"
	"supermarket/repository"
	"supermarket/repository/mysql"
	"supermarket/service"
)

func main() {

	// Load configuration
	config, err := configuration.NewConfiguration()
	if err != nil {
		log.Fatalf("Failed to load configuration: %v", err)
	}

	// Initialize database
	db, err := mysql.NewMySqlDB(config)
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}
	defer db.Close()

	err = repository.Migrate("mysql", db)
	if err != nil {
		log.Fatalf("Failed to apply migration: %v", err)
	}

	// Initialize services, and handlers
	authencicator := authenticator.NewAuthenticator(config.SecretKey)
	service := service.NewService(config, authencicator, db)
	middleware := handler.NewMiddleware(authencicator)

	mux := http.NewServeMux()
	handler.NewUserHandler(mux, middleware, service)
	handler.NewProductHandler(mux, middleware, service)
	handler.NewOrderHandler(mux, middleware, service)
	handler.NewItemHandler(mux, middleware, service)

	// Start HTTP server
	addres := ":" + config.Port
	log.Printf("Starting server on %s", addres)
	log.Fatal(http.ListenAndServe(addres, mux))
}
