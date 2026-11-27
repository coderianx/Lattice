// Command backend runs the Lattice API server: it loads .env, connects
// the database, serves the router on :8080, and shuts down gracefully on
// SIGINT/SIGTERM.
package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/coderianx/Lattice/backend/internal/handlers"
	"github.com/coderianx/Lattice/backend/internal/store"
	"github.com/joho/godotenv"
)

func main() {
	err := godotenv.Load()

	if err != nil {
		log.Fatalf("config: load .env file: %v", err)
	}

	err = store.ConnectDatabase()

	if err != nil {
		log.Fatal(err)
	}

	err = store.CreateTables()

	if err != nil {
		log.Fatal(err)
	}

	server := &http.Server{
		Addr:    ":8080",
		Handler: handlers.APIRouter(uiHandler()),
	}

	go func() {
		log.Println("server: listening on :8080")

		err := server.ListenAndServe()

		if err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatalf("server: %v", err)
		}
	}()

	quit := make(chan os.Signal, 1)

	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)

	<-quit

	log.Println("server: shutting down")

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)

	defer cancel()

	err = server.Shutdown(ctx)

	if err != nil {
		log.Fatalf("server: forced shutdown: %v", err)
	}

	store.DB.Close()

	log.Println("server: stopped")
}
