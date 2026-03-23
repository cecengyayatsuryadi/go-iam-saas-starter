package main

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"iam/internal/database"
	"iam/internal/handler"
	"iam/internal/middleware"

	"github.com/fatih/color"
	"github.com/joho/godotenv"
)

func main() {
	_ = godotenv.Load()
	database.InitDB()

	mux := http.NewServeMux()
	mux.HandleFunc("/api/register", handler.RegisterHandler)
	mux.HandleFunc("/api/login", handler.LoginHandler)
	mux.HandleFunc("/api/tenant/register", handler.RegisterTenantHandler)

	mux.HandleFunc("/api/me", middleware.AuthMiddleware(func(w http.ResponseWriter, r *http.Request) {
		userID := r.Context().Value("user_id")
		fmt.Fprintf(w, "Halo User ID %v, kamu terautentikasi!", userID)
	}))

	mux.HandleFunc("/api/admin/create-user",
		middleware.AuthMiddleware(
			middleware.HasPermission("iam:user_create", func(w http.ResponseWriter, r *http.Request) {
				fmt.Fprint(w, "Berhasil! Kamu punya izin untuk membuat user.")
			}),
		),
	)

	server := &http.Server{
		Addr:    ":8080",
		Handler: mux,
	}

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt, syscall.SIGTERM)

	go func() {
		color.Cyan("starting iam server on http://localhost%s", server.Addr)
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			color.Red("error: failed to start server: %v", err)
			os.Exit(1)
		}
	}()

	<-stop
	color.Yellow("\nshutting down server gracefully...")

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := server.Shutdown(ctx); err != nil {
		color.Red("error: server shutdown failed: %v", err)
	}

	if database.Conn != nil {
		database.Conn.Close(context.Background())
		color.Yellow("database connection closed")
	}

	color.Green("server stopped successfully")
}
