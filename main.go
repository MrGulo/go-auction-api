package main

import (
	"Real-Time_Bidding_API/database"
	"Real-Time_Bidding_API/handlers"
	"context"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"
)

func main() {
	database.InitDB()
	database.InitRedis()

	go handlers.HandleMessages()
	go handlers.AuctionCloserWorker()

	mux := http.NewServeMux()

	mux.HandleFunc("POST /register", handlers.RegisterHandler)
	mux.HandleFunc("POST /login", handlers.LoginHandler)
	mux.HandleFunc("GET /ws", handlers.WsHandler)

	mux.HandleFunc("POST /lots", handlers.AuthMiddleware(handlers.CreateLotHandler))
	mux.HandleFunc("GET /lots", handlers.GetActiveLotsHandler)

	mux.HandleFunc("POST /bids", handlers.AuthMiddleware(handlers.MakeBidHandler))

	fmt.Println("Server running on port 8080...")

	srv := &http.Server{
		Addr:    ":8080",
		Handler: mux,
	}

	go func() {
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			fmt.Println("Error server:", err)
		}
	}()

	quit := make(chan os.Signal, 1)

	signal.Notify(quit, os.Interrupt, syscall.SIGTERM)

	<-quit

	fmt.Println("Shutting down server...")
	
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	srv.Shutdown(ctx)
	database.DB.Close()
	database.RDB.Close()

	fmt.Println("Server gracefully stopped")
}
