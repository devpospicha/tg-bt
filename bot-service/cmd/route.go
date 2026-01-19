package main

import (
	"net/http"

	"bot-service/config"
	"bot-service/delivery/middleware"

	//routers "bot-service/delivery/router"
	"bot-service/utils"

	"github.com/gorilla/mux"
	"github.com/rs/cors"
	httpSwagger "github.com/swaggo/http-swagger"
)

func InitRoutes(cfg config.Config, s *Services) http.Handler {
	r := mux.NewRouter()

	// Middleware
	r.Use(middleware.LoggingMiddleware)
	r.Use(utils.AuthMiddlewareWithWhiteList(whitelist))
	r.PathPrefix("/docs/").Handler(http.StripPrefix("/docs/", http.FileServer(http.Dir("./docs"))))

	// Swagger documentation
	r.PathPrefix("/swagger/").Handler(httpSwagger.Handler(httpSwagger.URL("/docs/swagger.json")))

	// Public routes
	//routers.SetupSalesRouter(r, s.Sale)
	//routers.SetupTableRouter(r, s.Tables)
	//routers.SetupSaleShiftRouter(r, s.Shift)

	// CORS configuration
	corsHandler := cors.New(cors.Options{
		AllowedOrigins:   []string{"http://localhost", "*"},
		AllowedMethods:   []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowedHeaders:   []string{"*"},
		ExposedHeaders:   []string{"*"},
		AllowCredentials: true,
	})

	return corsHandler.Handler(r)
}

func StartHTTPServer(port string, handler http.Handler) error {

	return http.ListenAndServe(":"+port, handler)
}
