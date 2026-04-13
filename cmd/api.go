package main

import (
	"log"
	"net/http"
	"time"

	repo "github.com/KimAdrian/ecom/internal/adapters/postgresql/sqlc"
	"github.com/KimAdrian/ecom/internal/orders"
	"github.com/KimAdrian/ecom/internal/products"
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/jackc/pgx/v5"
)

type application struct {
	config config
	db *pgx.Conn
}

type config struct {
	addr string
	db   dbConfig
}

type dbConfig struct {
	dsn string
}

func (app *application) mount() http.Handler {
	router := chi.NewRouter()

	// A good base middleware stack
	router.Use(middleware.RequestID)
	router.Use(middleware.RealIP)
	router.Use(middleware.Logger)
	router.Use(middleware.Recoverer)

	// Set a timeout value on the request context (ctx), that will signal
	// through ctx.Done() that the request has timed out and further
	// processing should be stopped.
	router.Use(middleware.Timeout(60 * time.Second))

	router.Get("/health", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("All good"))
	})

	productService := products.NewService(repo.New(app.db))
	productsHandler := products.NewHandler(productService)
	router.Get("/products", productsHandler.ListProducts)
	router.Get("/products/{productID}", productsHandler.FindProductByID)

	orderService := orders.NewService(repo.New(app.db), app.db)
	ordersHandler := orders.NewHandler(orderService)
	router.Post("/orders", ordersHandler.PlaceOrder)

	return router
}

func (app *application) run(h http.Handler) error {
	httpServer := &http.Server{
		Addr:         app.config.addr,
		Handler:      h,
		WriteTimeout: time.Second * 30,
		ReadTimeout:  time.Second * 10,
		IdleTimeout:  time.Minute,
	}

	log.Printf("Server has started at address %s", app.config.addr)

	return httpServer.ListenAndServe()
}
