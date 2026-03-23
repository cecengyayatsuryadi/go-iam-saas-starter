package main

import (
	"fmt"
	"log"
	"net/http"

	"iam/internal/database"
	"iam/internal/handler"
	"iam/internal/middleware"

	"github.com/joho/godotenv"
)

func main() {
	_ = godotenv.Load()
	database.InitDB()

	// --- ROUTES ---
	http.HandleFunc("/api/register", handler.RegisterHandler)
	http.HandleFunc("/api/login", handler.LoginHandler)
	
	// SaaS Tenant Route
	http.HandleFunc("/api/tenant/register", handler.RegisterTenantHandler)
	
	// Route Protected
	http.HandleFunc("/api/me", middleware.AuthMiddleware(func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, "Halo, kamu terverifikasi!")
	}))

	port := ":8080"
	fmt.Printf("🚀 IAM Server (Structured) jalan di http://localhost%s\n", port)
	log.Fatal(http.ListenAndServe(port, nil))
}
